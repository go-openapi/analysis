// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package analysis

import (
	"path/filepath"
	"testing"

	"github.com/go-openapi/analysis/internal/antest"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

// Flatten used to delete definitions in use when their name needs URL escaping, and to loop forever on an unused
// definition with a "/" in its name.
func TestFlatten_RemoveUnusedEscapedNames(t *testing.T) {
	t.Parallel()

	bp := filepath.Join("testdata", "definitions", "escaped-names.yaml")
	sp := antest.LoadOrFail(t, bp)
	require.NoError(t, Flatten(FlattenOpts{Spec: New(sp), BasePath: bp, Minimal: true, RemoveUnused: true}))

	assert.Len(t, sp.Definitions, 3)
	for _, name := range []string{"my pet", "page{pet}", "pets/cat"} {
		assert.MapContainsT(t, sp.Definitions, name)
	}
}
