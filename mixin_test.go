// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package analysis

import (
	"testing"

	"github.com/go-openapi/analysis/internal/antest"
	"github.com/go-openapi/spec"
	"github.com/go-openapi/testify/v2/require"
)

const (
	widgetFile     = "testdata/widget-crud.yml"
	fooFile        = "testdata/foo-crud.yml"
	barFile        = "testdata/bar-crud.yml"
	noPathsFile    = "testdata/no-paths.yml"
	emptyPathsFile = "testdata/empty-paths.json"
	securityFile   = "testdata/securitydef.yml"
	otherMixin     = "testdata/other-mixin.yml"
	emptyProps     = "testdata/empty-props.yml"
	swaggerProps   = "testdata/swagger-props.yml"
)

func TestMixin_All(t *testing.T) {
	t.Parallel()

	primary := antest.LoadOrFail(t, widgetFile)
	mixin1 := antest.LoadOrFail(t, fooFile)
	mixin2 := antest.LoadOrFail(t, barFile)
	mixin3 := antest.LoadOrFail(t, noPathsFile)
	mixin4 := antest.LoadOrFail(t, securityFile)
	mixin5 := antest.LoadOrFail(t, otherMixin)

	collisions := Mixin(primary, mixin1, mixin2, mixin3, mixin4, mixin5)

	require.Lenf(t, collisions, 19, "TestMixin: Expected 19 collisions, got %v\n%v", len(collisions), collisions)
	require.Lenf(t, primary.Paths.Paths, 7, "TestMixin: Expected 7 paths in merged, got %v\n", len(primary.Paths.Paths))
	require.Lenf(t, primary.Definitions, 8, "TestMixin: Expected 8 definitions in merged, got %v\n", len(primary.Definitions))
	require.Lenf(t, primary.Parameters, 4, "TestMixin: Expected 4 top level parameters in merged, got %v\n", len(primary.Parameters))
	require.Lenf(t, primary.Responses, 2, "TestMixin: Expected 2 top level responses in merged, got %v\n", len(primary.Responses))
	require.Lenf(t, primary.SecurityDefinitions, 5, "TestMixin: Expected 5 top level SecurityDefinitions in merged, got %v\n", len(primary.SecurityDefinitions))
	require.Lenf(t, primary.Security, 3, "TestMixin: Expected 3 top level Security requirements in merged, got %v\n", len(primary.Security))
	require.Lenf(t, primary.Tags, 3, "TestMixin: Expected 3 top level tags merged, got %v\n", len(primary.Security))
	require.Lenf(t, primary.Schemes, 2, "TestMixin: Expected 2 top level schemes merged, got %v\n", len(primary.Security))
	require.Lenf(t, primary.Consumes, 2, "TestMixin: Expected 2 top level Consumers merged, got %v\n", len(primary.Security))
	require.Lenf(t, primary.Produces, 2, "TestMixin: Expected 2 top level Producers merged, got %v\n", len(primary.Security))
}

func TestMixin_EmptyPath(t *testing.T) {
	t.Parallel()

	// test that adding paths to a primary with no paths works (was NPE)
	primary := antest.LoadOrFail(t, widgetFile)
	emptyPaths := antest.LoadOrFail(t, emptyPathsFile)

	collisions := Mixin(emptyPaths, primary)

	require.Emptyf(t, collisions, "TestMixin: Expected 0 collisions, got %v\n%v", len(collisions), collisions)
}

func TestMixin_FromNilPath(t *testing.T) {
	t.Parallel()

	primary := antest.LoadOrFail(t, otherMixin)
	mixin1 := antest.LoadOrFail(t, widgetFile)

	collisions := Mixin(primary, mixin1)

	require.Lenf(t, collisions, 1, "TestMixin: Expected 1 collisions, got %v\n%v", len(collisions), collisions)
	require.Lenf(t, primary.Paths.Paths, 3, "TestMixin: Expected 3 paths in merged, got %v\n", len(primary.Paths.Paths))
}

func TestMixin_SwaggerProps(t *testing.T) {
	t.Parallel()

	primary := antest.LoadOrFail(t, emptyProps)
	mixin := antest.LoadOrFail(t, swaggerProps)

	collisions := Mixin(primary, mixin)

	require.Lenf(t, collisions, 1, "TestMixin: Expected 1 collisions, got %v\n%v", len(collisions), collisions)
}

func TestMixin_OperationIDs(t *testing.T) {
	t.Parallel()

	t.Run("should leave operations without id unchanged", func(t *testing.T) {
		t.Parallel()

		primary := specWithOperations(map[string]string{"/a": ""})
		collisions := Mixin(primary,
			specWithOperations(map[string]string{"/b": "", "/c": ""}),
			specWithOperations(map[string]string{"/d": ""}),
		)

		require.Empty(t, collisions)
		require.Equal(t, map[string]string{"/a": "", "/b": "", "/c": "", "/d": ""}, operationIDs(primary))
	})

	t.Run("should append the mixin index on conflict", func(t *testing.T) {
		t.Parallel()

		primary := specWithOperations(map[string]string{"/a": "op"})
		_ = Mixin(primary,
			specWithOperations(map[string]string{"/b": "op"}),
			specWithOperations(map[string]string{"/c": "op"}),
		)

		require.Equal(t, map[string]string{"/a": "op", "/b": "opMixin0", "/c": "opMixin1"}, operationIDs(primary))
	})

	t.Run("should not rename to an id of the primary", func(t *testing.T) {
		t.Parallel()

		primary := specWithOperations(map[string]string{"/a": "op", "/b": "opMixin0"})
		_ = Mixin(primary, specWithOperations(map[string]string{"/c": "op"}))

		require.Equal(t, map[string]string{"/a": "op", "/b": "opMixin0", "/c": "opMixin0_1"}, operationIDs(primary))
	})

	t.Run("should not rename to an id of the mixin", func(t *testing.T) {
		t.Parallel()

		primary := specWithOperations(map[string]string{"/a": "op"})
		_ = Mixin(primary, specWithOperations(map[string]string{"/b": "op", "/c": "opMixin0"}))

		require.Equal(t, map[string]string{"/a": "op", "/b": "opMixin0_1", "/c": "opMixin0"}, operationIDs(primary))
	})
}

// specWithOperations builds a spec with one GET operation per path, from a map of path to operation id.
func specWithOperations(ids map[string]string) *spec.Swagger {
	paths := make(map[string]spec.PathItem, len(ids))
	for path, id := range ids {
		paths[path] = spec.PathItem{PathItemProps: spec.PathItemProps{Get: spec.NewOperation(id)}}
	}

	return &spec.Swagger{SwaggerProps: spec.SwaggerProps{Paths: &spec.Paths{Paths: paths}}}
}

func operationIDs(sp *spec.Swagger) map[string]string {
	ids := make(map[string]string, len(sp.Paths.Paths))
	for path, item := range sp.Paths.Paths {
		ids[path] = item.Get.ID
	}

	return ids
}
