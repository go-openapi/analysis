// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package diff

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-openapi/analysis"
	"github.com/go-openapi/analysis/internal/antest"
	"github.com/go-openapi/jsonpointer"
	"github.com/go-openapi/spec"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

// Each breaking change gives a warning, with a location that exists in one of the specs.
func TestDiagnostics_Fixtures(t *testing.T) {
	t.Parallel()

	fixtures, err := filepath.Glob(filepath.Join("testdata", "*.v1.json"))
	require.NoError(t, err)
	require.NotEmpty(t, fixtures)

	for _, fixture := range fixtures {
		t.Run(filepath.Base(fixture), func(t *testing.T) {
			t.Parallel()

			before := antest.LoadOrFail(t, fixture)
			after := antest.LoadOrFail(t, strings.Replace(fixture, ".v1.", ".v2.", 1))
			jsonBefore, jsonAfter := document(t, before), document(t, after)
			diffs, err := Compare(before, after)
			require.NoError(t, err)

			expected := make(map[string]analysis.Severity)
			for _, difference := range diffs {
				switch difference.Compatibility {
				case Breaking:
					expected[difference.String()] = analysis.SeverityWarning
				case Warning:
					expected[difference.String()] = analysis.SeverityInfo
				default:
				}
			}

			got := make(map[string]analysis.Severity)
			for _, diagnostic := range diffs.Diagnostics() {
				got[diagnostic.Message] = diagnostic.Severity

				require.NotEmptyf(t, diagnostic.Location, "no location: %s", diagnostic)
				pointer, err := jsonpointer.New(diagnostic.Location)
				require.NoError(t, err)
				_, _, errAfter := pointer.Get(jsonAfter)
				_, _, errBefore := pointer.Get(jsonBefore)
				assert.Truef(t, errAfter == nil || errBefore == nil, "no such location: %s", diagnostic)
			}
			assert.Equal(t, expected, got)
		})
	}
}

// document returns the JSON document of a spec: the go types do not resolve all pointers, e.g. to the extensions of a contact.
func document(t *testing.T, sp *spec.Swagger) any {
	t.Helper()

	var doc any
	require.NoError(t, json.Unmarshal([]byte(antest.AsJSON(t, sp)), &doc))

	return doc
}

func TestDiagnostics(t *testing.T) {
	t.Parallel()

	diffs := SpecDifferences{
		{DifferenceLocation: DifferenceLocation{URL: "/pets/{id}", Method: "get", Response: 200}, Code: DeletedResponse, Compatibility: Breaking},
		{DifferenceLocation: DifferenceLocation{Node: &Node{Field: "Spec Metadata"}}, Code: ChangedHostURL, Compatibility: Breaking, DiffInfo: "a -> b"},
		{DifferenceLocation: DifferenceLocation{URL: "/pets/{id}", Method: "get", Response: DefaultResponse}, Code: DeletedResponse, Compatibility: Breaking},
		{DifferenceLocation: DifferenceLocation{URL: "/pets/{id}", Method: "get"}, Code: AddedTag, Compatibility: NonBreaking},
		{
			DifferenceLocation: DifferenceLocation{Node: &Node{Field: "Spec", ChildNode: &Node{Field: "x-a"}}},
			Code:               AddedExtension, Compatibility: Warning,
		},
		{DifferenceLocation: DifferenceLocation{URL: "/pets/{id}", Method: "get", Response: 200}, Code: DeletedResponse, Compatibility: Breaking}, // repeated
	}

	diagnostics := diffs.Diagnostics()
	got := make([]string, 0, len(diagnostics))
	for _, diagnostic := range diagnostics {
		got = append(got, diagnostic.String())
	}

	assert.Equal(t, []string{
		"/host: warning: Spec Metadata - Changed host URL - a -> b [diff.breaking]",
		"/paths/~1pets~1{id}/get/responses/200: warning: /pets/{id}:get -> 200 - Response - Deleted response [diff.breaking]",
		"/paths/~1pets~1{id}/get/responses/default: warning: /pets/{id}:get -> default - Response - Deleted response [diff.breaking]",
		"/x-a: info: Spec.x-a - Added Extension [diff.compatibility-warning]",
	}, got)

	assert.Empty(t, diffs.FilterIgnores(diffs).Diagnostics())
	assert.Empty(t, SpecDifferences(nil).Diagnostics())
}
