// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package analysis

import (
	"path/filepath"
	"testing"

	"github.com/go-openapi/analysis/internal/antest"
	"github.com/go-openapi/jsonpointer"
	"github.com/go-openapi/spec"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestMixin_Diagnostics(t *testing.T) {
	t.Parallel()

	load := func(t *testing.T) (*spec.Swagger, []*spec.Swagger) {
		t.Helper()

		return antest.LoadOrFail(t, filepath.Join("testdata", "mixin", "primary.yaml")), []*spec.Swagger{
			antest.LoadOrFail(t, filepath.Join("testdata", "mixin", "first.yaml")),
			antest.LoadOrFail(t, filepath.Join("testdata", "mixin", "second.yaml")),
		}
	}

	// iterate, since the order must not depend on the iteration order of maps
	for range 10 {
		var got []string
		var diagnostics []Diagnostic
		primary, mixins := load(t)
		collisions := MixinWithOptions(primary, mixins,
			WithMixinNames("first.yaml"),
			WithMixinDiagnostics(func(d Diagnostic) {
				got = append(got, d.String())
				diagnostics = append(diagnostics, d)
			}),
		)

		require.Equal(t, []string{
			"/x-owner: warning: dropped the entry from first.yaml: kept the different entry from the primary spec [mixin.conflict]",
			`/host: warning: dropped the value "b.example.com" from first.yaml: kept the different value "a.example.com" from the primary spec [mixin.conflict]`,
			`/info/title: hint: dropped the value "first" from first.yaml: kept the different value "primary" from the primary spec [mixin.conflict]`,
			"/definitions/Pet: warning: dropped the entry from first.yaml: kept the different entry from the primary spec [mixin.conflict]",
			"/definitions/Same: hint: dropped the entry from first.yaml: it is the same as in the primary spec [mixin.duplicate]",
			`/paths/~1cats/get: warning: renamed operationId "getPets" from first.yaml to "getPetsMixin0": another operation has this id [mixin.operation-renamed]`,
			"/paths/~1pets: warning: dropped the path (the only one with POST) from first.yaml: kept the different path from the primary spec [mixin.conflict]",
			`/basePath: warning: dropped the value "/second" from mixin 1: kept the different value "/first" from first.yaml [mixin.conflict]`,
			`/info/version: hint: dropped the value "2.0" from mixin 1: kept the different value "1.0" from the primary spec [mixin.conflict]`,
			`/info/contact/name: hint: dropped the value "second" from mixin 1: kept the different value "first" from first.yaml [mixin.conflict]`,
			"/tags/0: warning: dropped the entry from mixin 1: kept the different entry from first.yaml [mixin.conflict]",
			"/security/0: hint: dropped the entry from mixin 1: it is the same as in first.yaml [mixin.duplicate]",
			"/definitions/Cat: warning: dropped the entry from mixin 1: kept the different entry from first.yaml [mixin.conflict]",
			"/paths/~1cats: warning: dropped the entry from mixin 1: kept the different entry from first.yaml [mixin.conflict]",
		}, got)

		for _, diagnostic := range diagnostics {
			pointer, err := jsonpointer.New(diagnostic.Location)
			require.NoError(t, err)
			_, _, err = pointer.Get(primary)
			require.NoErrorf(t, err, "no such location: %s", diagnostic)
		}

		// diagnostics change neither the warnings nor the merged spec
		plain, others := load(t)
		assert.Equal(t, Mixin(plain, others...), collisions)
		assert.Len(t, collisions, 8)
		assert.JSONEqT(t, antest.AsJSON(t, plain), antest.AsJSON(t, primary))
	}
}
