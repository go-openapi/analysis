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

// New used to panic on a name or a path with a "%" that does not start a URL escape.
func TestPercentInNames(t *testing.T) {
	t.Parallel()

	bp := filepath.Join("testdata", "definitions", "percent-names.yaml")

	an := New(antest.LoadOrFail(t, bp))
	assert.Len(t, an.Operations()["GET"], 3)
	assert.SliceContainsT(t, an.AllDefinitionReferences(), "#/definitions/100%25")

	for _, opts := range []FlattenOpts{
		{Minimal: true},
		{Minimal: true, KeepNames: true, RemoveUnused: true},
		{},
		{KeepNames: true, RemoveUnused: true},
		{Expand: true},
	} {
		sp := antest.LoadOrFail(t, bp)
		opts.Spec, opts.BasePath = New(sp), bp
		require.NoError(t, Flatten(opts))

		for _, ref := range opts.Spec.AllRefs() {
			_, err := spec.ResolveRef(sp, &ref)
			require.NoErrorf(t, err, "unresolved $ref: %s", ref.String())
		}

		assert.MapContainsT(t, sp.Definitions, "100%")
		_, hasUnused := sp.Definitions["unused%"]
		assert.EqualT(t, opts.RemoveUnused, !hasUnused)

		assert.MapContainsT(t, deref(t, sp, *responseSchema(t, sp, "/other")).Properties, "local")
		remote := deref(t, sp, *responseSchema(t, sp, "/remote"))
		assert.MapContainsT(t, deref(t, sp, remote.Properties["other"]).Properties, "remote")
	}
}
