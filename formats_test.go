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

func TestAnalyzer_AllFormats(t *testing.T) {
	t.Parallel()

	expected := map[string]TypedFormat{
		"#/parameters/since":                    {Type: spec.StringOrArray{"string"}, Format: "date"},
		"#/parameters/payload/schema":           {Type: spec.StringOrArray{"string"}, Format: "byte"},
		"#/responses/limited/headers/X-Reset":   {Type: spec.StringOrArray{"string"}, Format: "date-time"},
		"#/responses/limited/schema":            {Type: spec.StringOrArray{"string"}, Format: "uuid"},
		"#/paths/~1some~1{id}/parameters/1":     {Type: spec.StringOrArray{"integer"}, Format: "int64"},
		"#/paths/~1some~1{id}/get/parameters/1": {Format: "custom"},
		"#/paths/~1some~1{id}/get/parameters/0/items/items": {
			Type: spec.StringOrArray{"string"}, Format: "uuid4",
		},
		"#/paths/~1some~1{id}/get/responses/default/headers/X-Default": {
			Type: spec.StringOrArray{"number"}, Format: "double",
		},
		"#/paths/~1some~1{id}/get/responses/200/headers/X-Tilde~0Name/items": {
			Type: spec.StringOrArray{"integer"}, Format: "int32",
		},
		"#/definitions/pet/properties/born":       {Type: spec.StringOrArray{"string"}, Format: "date"},
		"#/definitions/pet/properties/a~1b":       {Type: spec.StringOrArray{"string", "null"}, Format: "email"},
		"#/definitions/pet/properties/tags/items": {Type: spec.StringOrArray{"string"}, Format: "hostname"},
		"#/definitions/pet/additionalProperties":  {Type: spec.StringOrArray{"integer"}, Format: "int-duration"},
		"#/definitions/composed/allOf/1":          {Format: "untyped"},
	}

	doc := antest.LoadOrFail(t, filepath.Join("testdata", "formats.yml"))
	an := New(doc)

	t.Run("should index every format with its type", func(t *testing.T) {
		assert.Equal(t, expected, an.AllFormats())
	})

	t.Run("should use keys that resolve in the document", func(t *testing.T) {
		for key := range an.AllFormats() {
			pointer, err := jsonpointer.New(key[1:])
			require.NoError(t, err)

			_, _, err = pointer.Get(doc)
			require.NoErrorf(t, err, "key %q", key)
		}
	})

	t.Run("should return a copy", func(t *testing.T) {
		formats := an.AllFormats()
		formats["#/definitions/pet/properties/a~1b"].Type[0] = "changed"
		delete(formats, "#/parameters/since")

		assert.Equal(t, expected, an.AllFormats())
	})

	t.Run("should not keep stale formats after a reload", func(t *testing.T) {
		reloaded := New(antest.LoadOrFail(t, filepath.Join("testdata", "formats.yml")))
		delete(reloaded.spec.Definitions, "composed")
		reloaded.reload()

		formats := reloaded.AllFormats()
		assert.Len(t, formats, len(expected)-1)
		assert.MapNotContainsT(t, formats, "#/definitions/composed/allOf/1")
	})
}
