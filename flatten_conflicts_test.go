// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package analysis

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-openapi/analysis/internal/antest"
	"github.com/go-openapi/spec"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

// Flatten used to delete a definition renamed with OAIGen while some $ref still pointed to it, or inside it.
func TestFlatten_RemoteNameConflicts(t *testing.T) {
	t.Parallel()

	for _, minimal := range []bool{true, false} {
		mode := "full"
		if minimal {
			mode = "minimal"
		}

		t.Run(mode+" with a schema that refers to itself", func(t *testing.T) {
			t.Parallel()

			// iterate, since a regression may depend on the iteration order of maps
			for range 20 {
				sp := flattenConflicts(t, "self.yaml", minimal)

				assert.Len(t, sp.Definitions, 2)
				assert.MapContainsT(t, sp.Definitions["Pet"].Properties, "local")

				// the conflict is resolved without any OAIGen name
				const ref = "#/definitions/getAOKBody"
				pet := sp.Definitions["getAOKBody"]
				assert.MapContainsT(t, pet.Properties, "remote")
				assert.EqualT(t, ref, refOf(pet.Properties["parent"]))
				assert.EqualT(t, ref, refOf(*pet.Properties["children"].Items.Schema))
				assert.EqualT(t, ref, refOf(*responseSchema(t, sp, "/a")))
				assert.EqualT(t, ref, refOf(*responseSchema(t, sp, "/b")))
			}
		})

		t.Run(mode+" with a schema that refers to another one", func(t *testing.T) {
			t.Parallel()

			for range 20 {
				sp := flattenConflicts(t, "nested.yaml", minimal)

				inner := deref(t, sp, *responseSchema(t, sp, "/a"))
				assertType(t, inner, "integer")
				outer := deref(t, sp, *responseSchema(t, sp, "/b"))
				assertType(t, outer, "boolean")
				assertType(t, deref(t, sp, outer.Properties["inner"]), "integer")

				assert.MapNotContainsT(t, sp.Definitions, "innerOAIGen")
				assert.MapNotContainsT(t, sp.Definitions, "outerOAIGen")
			}
		})

		t.Run(mode+" with a cycle entered from a third schema", func(t *testing.T) {
			t.Parallel()

			for range 20 {
				sp := flattenConflicts(t, "cycle.yaml", minimal)

				for _, name := range []string{"Entry", "Chain", "Ring", "next"} {
					assert.MapContainsT(t, sp.Definitions[name].Properties, "local")
				}

				current := deref(t, sp, *responseSchema(t, sp, "/a"))
				for _, expected := range []string{"number", "integer", "boolean", "integer", "boolean"} {
					assertType(t, current, expected)
					current = deref(t, sp, current.Properties["next"])
				}
			}
		})

		t.Run(mode+" with schemas that refer to each other", func(t *testing.T) {
			t.Parallel()

			var first string
			for range 20 {
				sp := flattenConflicts(t, "mutual.yaml", minimal)

				assert.MapContainsT(t, sp.Definitions["Owner"].Properties, "local")
				assert.MapContainsT(t, sp.Definitions["Dog"].Properties, "local")

				// follow owner -> dog -> owner -> dog, then dog -> owner
				owner := deref(t, sp, *responseSchema(t, sp, "/a"))
				for range 2 {
					assertType(t, owner, "integer")
					dog := deref(t, sp, owner.Properties["dog"])
					assertType(t, dog, "boolean")
					owner = deref(t, sp, dog.Properties["owner"])
				}
				dog := deref(t, sp, *responseSchema(t, sp, "/b"))
				assertType(t, dog, "boolean")
				assertType(t, deref(t, sp, dog.Properties["owner"]), "integer")

				result := antest.AsJSON(t, sp)
				if first == "" {
					first = result
				}
				require.JSONEqT(t, first, result)
			}
		})
	}
}

func TestFlatten_RemoteContainerConflicts(t *testing.T) {
	t.Parallel()

	for _, minimal := range []bool{true, false} {
		t.Run(fmt.Sprintf("with minimal %t", minimal), func(t *testing.T) {
			t.Parallel()

			for range 20 {
				sp := flattenConflicts(t, "containers.yaml", minimal)

				self := deref(t, sp, *responseSchema(t, sp, "/self"))
				assert.True(t, self.Type.Contains("array"))
				assert.EqualT(t, refOf(*responseSchema(t, sp, "/self")), refOf(*self.Items.Schema))

				current := deref(t, sp, *responseSchema(t, sp, "/cycle"))
				for range 2 {
					assert.True(t, current.Type.Contains("array"))
					current = deref(t, sp, *current.Items.Schema)
					assert.True(t, current.Type.Contains("object"))
					current = deref(t, sp, *current.AdditionalProperties.Schema)
				}

				for name := range sp.Definitions {
					assert.StringNotContainsT(t, strings.ToLower(name), "oaigen")
				}
			}
		})
	}
}

// An OAIGen name remains when the name built from the place of the schema is already taken.
func TestFlatten_LastResortOAIGen(t *testing.T) {
	var logCapture bytes.Buffer
	log.SetOutput(&logCapture)
	defer log.SetOutput(os.Stdout)

	bp := filepath.Join("testdata", "oaigen", "conflicts", "last-resort.yaml")
	sp := antest.LoadOrFail(t, bp)
	require.NoError(t, Flatten(FlattenOpts{Spec: New(sp), BasePath: bp, Minimal: true, Verbose: true}))

	require.Len(t, sp.Definitions, 3)
	assert.MapContainsT(t, sp.Definitions["Pet"].Properties, "local")
	assert.MapContainsT(t, sp.Definitions["getAOKBody"].Properties, "local")

	const name = "getAOKBodyOAIGen"
	assertType(t, sp.Definitions[name], "integer")
	assert.EqualT(t, "#/definitions/"+name, refOf(*responseSchema(t, sp, "/a")))
	assert.EqualT(t, "#/definitions/"+name, refOf(*responseSchema(t, sp, "/b")))

	assert.StringContainsT(t, logCapture.String(), "warning: duplicate flattened definition name resolved as "+name)
}

func flattenConflicts(t *testing.T, fixture string, minimal bool) *spec.Swagger {
	t.Helper()

	bp := filepath.Join("testdata", "oaigen", "conflicts", fixture)
	sp := antest.LoadOrFail(t, bp)
	an := New(sp)
	require.NoError(t, Flatten(FlattenOpts{Spec: an, BasePath: bp, Minimal: minimal}))

	for _, ref := range an.AllRefs() {
		_, err := spec.ResolveRef(sp, &ref)
		require.NoErrorf(t, err, "unresolved $ref: %s", ref.String())
	}

	return sp
}
