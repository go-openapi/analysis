// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package analysis

import (
	"path/filepath"
	"testing"

	"github.com/go-openapi/analysis/internal/antest"
	"github.com/go-openapi/spec"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

// Flatten used to fail when it named an inline schema while a $ref pointed inside this schema.
func TestFlatten_NestedPointers(t *testing.T) {
	t.Parallel()

	bp := filepath.Join("testdata", "pointers", "fixture-nested-pointers.yaml")

	for _, minimal := range []bool{true, false} {
		name := "full"
		if minimal {
			name = "minimal"
		}

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var first string
			for range 20 { // a regression may depend on the iteration order of maps
				sp := antest.LoadOrFail(t, bp)
				an := New(sp)
				require.NoError(t, Flatten(FlattenOpts{Spec: an, BasePath: bp, Minimal: minimal}))

				for _, ref := range an.AllRefs() {
					assert.EqualT(t, definitionsPath, filepath.ToSlash(filepath.Dir(ref.String())))
					_, err := spec.ResolveRef(sp, &ref)
					require.NoError(t, err)
				}

				outer := deref(t, sp, *responseSchema(t, sp, "/outer"))
				assertType(t, outer, "integer")

				inner := deref(t, sp, *responseSchema(t, sp, "/inner"))
				assertType(t, inner, "boolean")
				assertType(t, deref(t, sp, outer.Properties["inner"]), "boolean")

				// this caller is itself inside a schema that moves
				assertType(t, deref(t, sp, outer.Properties["sibling"]), "boolean")

				leaf := deref(t, sp, *responseSchema(t, sp, "/leaf"))
				assert.True(t, leaf.Type.Contains("boolean"))

				fromDefinition := deref(t, sp, *responseSchema(t, sp, "/definition"))
				assert.True(t, fromDefinition.Type.Contains("number"))

				result := antest.AsJSON(t, sp)
				if first == "" {
					first = result
				}
				require.JSONEqT(t, first, result)
			}
		})
	}
}

func TestFlatten_RecursivePointer(t *testing.T) {
	t.Parallel()

	bp := filepath.Join("testdata", "pointers", "fixture-recursive-pointer.yaml")
	sp := antest.LoadOrFail(t, bp)
	require.NoError(t, Flatten(FlattenOpts{Spec: New(sp), BasePath: bp, Minimal: true}))

	const ref = "#/definitions/getAOKBody"
	assert.EqualT(t, ref, refOf(*responseSchema(t, sp, "/a")))
	assert.EqualT(t, ref, refOf(*sp.Definitions["getAOKBody"].Items.Schema))
}

func responseSchema(t *testing.T, sp *spec.Swagger, path string) *spec.Schema {
	t.Helper()

	sch := sp.Paths.Paths[path].Get.Responses.StatusCodeResponses[200].Schema
	require.NotNil(t, sch)

	return sch
}

func refOf(sch spec.Schema) string {
	return sch.Ref.String()
}

func deref(t *testing.T, sp *spec.Swagger, sch spec.Schema) spec.Schema {
	t.Helper()

	if refOf(sch) == "" {
		return sch
	}

	resolved, err := spec.ResolveRef(sp, &sch.Ref)
	require.NoError(t, err)

	return *resolved
}

func assertType(t *testing.T, sch spec.Schema, expected string) {
	t.Helper()

	remote, ok := sch.Properties["remote"]
	require.True(t, ok)
	assert.True(t, remote.Type.Contains(expected))
}
