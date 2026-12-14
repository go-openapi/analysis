// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package analysis

import (
	"bytes"
	"log"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-openapi/analysis/internal/antest"
	"github.com/go-openapi/jsonpointer"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestFlatten_Diagnostics(t *testing.T) {
	t.Parallel()

	conflicts := filepath.Join("testdata", "oaigen", "conflicts")

	for _, tt := range []struct {
		name         string
		fixture      string
		removeUnused bool
		expected     []Diagnostic
	}{
		{
			name:    "with an OAIGen name",
			fixture: filepath.Join(conflicts, "last-resort.yaml"),
			expected: []Diagnostic{{
				Severity: SeverityWarning,
				Code:     CodeFlattenGeneratedName,
				Location: "/definitions/getAOKBodyOAIGen",
				Message: `definition has the generated name "getAOKBodyOAIGen": ` +
					`"pet" (remote.yaml#/definitions/pet) conflicts with "Pet", then "getAOKBody" is already taken; ` +
					`add x-go-name to this schema to choose the name of its Go type`,
			}},
		},
		{
			name:    "with an OAIGen name and x-go-name",
			fixture: filepath.Join(conflicts, "go-name.yaml"),
			expected: []Diagnostic{{
				Severity: SeverityHint,
				Code:     CodeFlattenGeneratedName,
				Location: "/definitions/getAOKBodyOAIGen",
				Message: `definition has the generated name "getAOKBodyOAIGen": ` +
					`"named" (remote.yaml#/definitions/named) conflicts with "Named", then "getAOKBody" is already taken`,
			}},
		},
		{
			name:    "with conflicts resolved by another name or inlined",
			fixture: filepath.Join(conflicts, "nested.yaml"),
			expected: []Diagnostic{
				{
					Severity: SeverityHint,
					Code:     CodeFlattenNameConflict,
					Location: "/definitions/getAOKBody",
					Message:  `schema renamed to "getAOKBody": "inner" (remote.yaml#/definitions/inner) conflicts with "Inner"`,
				},
				{
					Severity: SeverityHint,
					Code:     CodeFlattenNameConflict,
					Location: "/paths/~1b/get/responses/200/schema",
					Message:  `schema inlined: "outer" (remote.yaml#/definitions/outer) conflicts with "Outer"`,
				},
			},
		},
		{
			name:    "with definitions that only refer to a remote schema of the same name",
			fixture: filepath.Join("testdata", "oaigen", "test3-swagger.yaml"),
		},
		{
			name:    "with a response used as a schema",
			fixture: filepath.Join("testdata", "bugs", "1602", "fixture-1602-1.yaml"),
			expected: []Diagnostic{{
				Severity: SeverityWarning,
				Code:     CodeFlattenRefNotSchema,
				Message:  `found $ref "#/responses/noSchemaResponse" (response) interpreted as schema`,
			}},
		},
		{
			name:         "with unused definitions",
			fixture:      filepath.Join("testdata", "unmapped", "collide-root.json"),
			removeUnused: true,
			expected: []Diagnostic{
				{SeverityWarning, CodeFlattenUnusedRemoved, `removed unused definition "deep"`, "/definitions/deep"},
				{SeverityWarning, CodeFlattenUnusedRemoved, `removed unused definition "holder"`, "/definitions/holder"},
				{SeverityWarning, CodeFlattenUnusedRemoved, `removed unused definition "leaf"`, "/definitions/leaf"},
				{SeverityWarning, CodeFlattenUnusedRemoved, `removed unused definition "leafOAIGen"`, "/definitions/leafOAIGen"},
			},
		},
		{
			name:         "with unused definitions with a name to escape",
			fixture:      filepath.Join("testdata", "definitions", "escaped-names.yaml"),
			removeUnused: true,
			expected: []Diagnostic{
				{SeverityWarning, CodeFlattenUnusedRemoved, `removed unused definition "unused pet"`, "/definitions/unused pet"},
				{SeverityWarning, CodeFlattenUnusedRemoved, `removed unused definition "unused/pet"`, "/definitions/unused~1pet"},
				{SeverityWarning, CodeFlattenUnusedRemoved, `removed unused definition "unused{pet}"`, "/definitions/unused{pet}"},
			},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// iterate, since the order must not depend on the iteration order of maps
			for range 10 {
				sp := antest.LoadOrFail(t, tt.fixture)
				var got []Diagnostic
				require.NoError(t, Flatten(FlattenOpts{
					Spec: New(sp), BasePath: tt.fixture, Minimal: true, RemoveUnused: tt.removeUnused,
					OnDiagnostic: func(d Diagnostic) { got = append(got, d) },
				}))
				require.Equal(t, tt.expected, got)
			}
		})
	}
}

// Diagnostics point to an existing place of the flattened spec.
func TestFlatten_DiagnosticLocations(t *testing.T) {
	t.Parallel()

	for _, fixture := range []string{
		filepath.Join("testdata", "oaigen", "fixture-oaigen.yaml"),
		filepath.Join("testdata", "oaigen", "conflicts", "cycle.yaml"),
		filepath.Join("testdata", "oaigen", "conflicts", "containers.yaml"),
		filepath.Join("testdata", "bugs", "remote-absolute", "swagger-with-ref.json"),
	} {
		for _, minimal := range []bool{true, false} {
			sp := antest.LoadOrFail(t, fixture)
			var got []Diagnostic
			require.NoError(t, Flatten(FlattenOpts{
				Spec: New(sp), BasePath: fixture, Minimal: minimal,
				OnDiagnostic: func(d Diagnostic) { got = append(got, d) },
			}))

			require.NotEmpty(t, got)
			for _, diagnostic := range got {
				pointer, err := jsonpointer.New(diagnostic.Location)
				require.NoError(t, err)
				_, _, err = pointer.Get(sp)
				require.NoErrorf(t, err, "no such location: %s", diagnostic)
			}
		}
	}
}

func TestFlatten_DiagnosticsReplaceLogs(t *testing.T) {
	var logCapture bytes.Buffer
	log.SetOutput(&logCapture)
	defer log.SetOutput(os.Stdout)

	bp := filepath.Join("testdata", "oaigen", "conflicts", "last-resort.yaml")
	count := 0
	require.NoError(t, Flatten(FlattenOpts{
		Spec: New(antest.LoadOrFail(t, bp)), BasePath: bp, Minimal: true, Verbose: true,
		OnDiagnostic: func(Diagnostic) { count++ },
	}))

	assert.EqualT(t, 1, count)
	assert.Empty(t, logCapture.String())
}

func TestDiagnostic_String(t *testing.T) {
	t.Parallel()

	assert.EqualT(t, "-: hint: text [code]", Diagnostic{Code: "code", Message: "text"}.String())
	assert.EqualT(t, "/definitions/a: info: text [code]",
		Diagnostic{Severity: SeverityInfo, Code: "code", Message: "text", Location: "/definitions/a"}.String())
	assert.EqualT(t, "warning", SeverityWarning.String())
	assert.EqualT(t, "error", SeverityError.String())
	assert.EqualT(t, "severity(12)", Severity(12).String())
}
