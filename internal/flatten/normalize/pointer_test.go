// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package normalize

import (
	"testing"

	"github.com/go-openapi/testify/v2/assert"
)

func TestPointerRef(t *testing.T) {
	t.Parallel()

	for pointer, expected := range map[string]string{
		"#/definitions/Pet":     "#/definitions/Pet",
		"#/definitions/100%":    "#/definitions/100%25",
		"#/definitions/100%25":  "#/definitions/100%25",
		"#/definitions/50% off": "#/definitions/50%25%20off",
		"#/definitions/%a":      "#/definitions/%25a",
		"#/definitions/%%41":    "#/definitions/%25A",
		"#/definitions/a{b}":    "#/definitions/a%7Bb%7D",
	} {
		ref := PointerRef(pointer)
		assert.EqualT(t, expected, ref.String())
	}
}

func TestUnescapePointer(t *testing.T) {
	t.Parallel()

	for pointer, expected := range map[string]string{
		"#/definitions/Pet":        "#/definitions/Pet",
		"#/definitions/100%":       "#/definitions/100%",
		"#/definitions/100%25":     "#/definitions/100%",
		"#/paths/~1a%/~1%7Bid%7D":  "#/paths/~1a%/~1{id}",
		"#/definitions/50%25%20of": "#/definitions/50% of",
	} {
		assert.EqualT(t, expected, UnescapePointer(pointer))
	}
}
