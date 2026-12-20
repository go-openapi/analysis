// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package analysis

import (
	"maps"
	"path/filepath"
	"slices"
	"testing"

	"github.com/go-openapi/analysis/internal/antest"
	"github.com/go-openapi/spec"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

func TestFlatten_RemoveUnused(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		fixture               string
		minimal, full, expand []string // names of the definitions left
	}{
		{
			fixture: "cycles.yaml",
			minimal: []string{"used", "usedTree"},
			full:    []string{"used", "usedTree"},
			expand:  []string{"usedTree"},
		},
		{
			fixture: "base-used.yaml",
			minimal: []string{"cat", "dog", "lion", "pet", "petAlias", "toy"},
			full:    []string{"cat", "catAllOf1", "dog", "dogAllOf1", "lion", "lionAllOf1", "pet", "petAlias", "toy"},
		},
		{
			fixture: "base-described.yaml",
			minimal: []string{"cat", "dog", "lion", "pet", "petAlias", "toy"},
			full: []string{
				"cat", "catAllOf1", "dog", "dogAllOf1", "getPetsOKBody", "lion", "lionAllOf1", "pet", "petAlias", "toy",
			},
		},
		{
			// dog is a sibling of cat, and lion is a subtype of cat
			fixture: "subtype-used.yaml",
			minimal: []string{"cat", "lion", "pet", "toy"},
			full:    []string{"cat", "catAllOf1", "lion", "lionAllOf1", "pet", "toy"},
		},
		{
			fixture: "subtype-refers-to-base.yaml",
			minimal: []string{"cat", "dog", "pet"},
			full:    []string{"cat", "catAllOf1", "dog", "dogAllOf1", "pet", "petAllOf0"},
		},
		{
			fixture: "no-discriminator.yaml",
			minimal: []string{"base"},
			full:    []string{"base"},
		},
		{
			// the remote pet is renamed, because of the local Pet
			fixture: "remote-base.yaml",
			minimal: []string{"cat", "catAllOf0"},
			full:    []string{"cat", "catAllOf0", "catAllOf1"},
		},
		{
			fixture: "pointer-into-definition.yaml",
			minimal: []string{"names"},
			full:    []string{"names"},
			expand:  []string{"names"},
		},
		{
			fixture: "pointers-into-shared.yaml",
			minimal: []string{"leaf"},
			full:    []string{"getPetsOKBody", "leaf", "parametersBodySchema", "responsesErrorSchema"},
		},
	} {
		for _, mode := range []struct {
			name     string
			opts     FlattenOpts
			expected []string
		}{
			{name: "minimal", opts: FlattenOpts{Minimal: true}, expected: tt.minimal},
			{name: "full", expected: tt.full},
			{name: "expand", opts: FlattenOpts{Expand: true}, expected: tt.expand},
		} {
			t.Run(tt.fixture+" "+mode.name, func(t *testing.T) {
				t.Parallel()

				bp := filepath.Join("testdata", "prune", tt.fixture)
				sp := antest.LoadOrFail(t, bp)
				opts := mode.opts
				opts.BasePath, opts.RemoveUnused = bp, true

				for range 2 { // flattening again removes nothing more
					opts.Spec = New(sp)
					require.NoError(t, Flatten(opts))

					assert.Equal(t, mode.expected, slices.Sorted(maps.Keys(sp.Definitions)))
					assert.Empty(t, sp.Parameters)
					assert.Empty(t, sp.Responses)
					assertRefsResolve(t, opts.Spec)
				}
			})
		}
	}
}

// Flatten keeps a shared parameter when it cannot rewrite a pointer into it.
func TestFlatten_RemoveUnusedKeepsSharedInUse(t *testing.T) {
	t.Parallel()

	bp := filepath.Join("testdata", "prune", "shared-kept.yaml")
	sp := antest.LoadOrFail(t, bp)
	an := New(sp)
	require.NoError(t, Flatten(FlattenOpts{Spec: an, BasePath: bp, Minimal: true, RemoveUnused: true}))

	assert.Equal(t, []string{"leaf"}, slices.Sorted(maps.Keys(sp.Definitions)))
	assert.Equal(t, []string{"body"}, slices.Sorted(maps.Keys(sp.Parameters)))
	assertRefsResolve(t, an)
}

func assertRefsResolve(t *testing.T, an *Spec) {
	t.Helper()

	refs := slices.AppendSeq(an.AllRefs(), maps.Values(an.references.unmappedRefs))
	for _, ref := range refs {
		_, err := spec.ResolveRef(an.spec, &ref)
		assert.NoErrorf(t, err, "unresolved $ref: %s", ref.String())
	}
}
