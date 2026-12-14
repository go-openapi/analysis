// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package analysis

import "fmt"

// Severity of a [Diagnostic], lowest first: hint < info < warning < error.
type Severity int

const (
	// SeverityHint marks a harmless decision that a spec author may not expect, such as a renamed definition.
	SeverityHint Severity = iota
	// SeverityInfo marks a fact about the result.
	SeverityInfo
	// SeverityWarning marks a result that a spec author probably does not want.
	SeverityWarning
	// SeverityError marks a part of the spec that could not be handled. No function of this package uses it yet.
	SeverityError
)

// String returns the name of the severity: hint, info, warning or error.
func (s Severity) String() string {
	switch s {
	case SeverityHint:
		return "hint"
	case SeverityInfo:
		return "info"
	case SeverityWarning:
		return "warning"
	case SeverityError:
		return "error"
	default:
		return fmt.Sprintf("severity(%d)", int(s))
	}
}

// Code identifies the kind of a [Diagnostic].
type Code string

// Codes of the diagnostics of [Flatten].
const (
	// CodeFlattenGeneratedName marks a definition left with a generated "OAIGen" name, because the other names are taken.
	//
	// This is a warning, or a hint when the schema has an x-go-name extension: go-swagger uses this name instead.
	CodeFlattenGeneratedName Code = "flatten.generated-name"
	// CodeFlattenNameConflict marks a schema that lost its name to another definition, at the hint level: [Flatten] inlined
	// this schema, or named it after the place that uses it.
	CodeFlattenNameConflict Code = "flatten.name-conflict"
	// CodeFlattenRefNotSchema marks a $ref to something else than a schema, such as a response, used as a schema.
	CodeFlattenRefNotSchema Code = "flatten.ref-not-schema"
	// CodeFlattenUnusedRemoved marks a definition removed by the RemoveUnused option (warning).
	CodeFlattenUnusedRemoved Code = "flatten.unused-removed"
)

// Diagnostic is an observation about a valid spec, or about the changes made to it.
//
// Errors are returned, not reported as diagnostics.
type Diagnostic struct {
	Severity Severity
	Code     Code
	Message  string

	// Location is a JSON pointer such as "/definitions/Pet/properties/name", or empty when there is no such place.
	//
	// For [Flatten], it points into the flattened spec, save for [CodeFlattenUnusedRemoved]: the definition is gone.
	Location string
}

// String formats the diagnostic as "location: severity: message [code]".
func (d Diagnostic) String() string {
	location := d.Location
	if location == "" {
		location = "-"
	}

	return fmt.Sprintf("%s: %s: %s [%s]", location, d.Severity, d.Message, d.Code)
}
