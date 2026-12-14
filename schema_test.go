// SPDX-FileCopyrightText: Copyright 2015-2025 go-swagger maintainers
// SPDX-License-Identifier: Apache-2.0

package analysis

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path"
	"path/filepath"
	"testing"

	"github.com/go-openapi/analysis/internal/antest"
	"github.com/go-openapi/spec"
	"github.com/go-openapi/swag/loading"
	"github.com/go-openapi/testify/v2/assert"
	"github.com/go-openapi/testify/v2/require"
)

// TestSchema_PathLoaderWithOptions verifies that a document loader injected through
// SchemaOpts is the one used to resolve a remote $ref during schema analysis — the hook a caller
// uses to confine loading when the schema may come from an untrusted source.
func TestSchema_PathLoaderWithOptions(t *testing.T) {
	serv := refServer()
	defer serv.Close()

	var calls int
	loader := func(pth string, opts ...loading.Option) (json.RawMessage, error) {
		calls++
		return loading.LoadFromFileOrHTTP(pth, opts...)
	}

	refs := knownRefs(serv.URL)
	sch, err := Schema(SchemaOpts{
		Schema:                refSchema(refs[0]),
		PathLoaderWithOptions: loader,
	})
	require.NoError(t, err)
	assert.TrueT(t, sch.IsKnownType)
	assert.TrueT(t, calls > 0, "expected the injected loader to resolve the remote $ref")
}

func TestSchemaAnalysis_KnownTypes(t *testing.T) {
	for i, v := range knownSchemas() {
		sch, err := Schema(SchemaOpts{Schema: v})
		require.NoErrorf(t, err, "failed to analyze schema at %d: %v", i, err)
		assert.TrueTf(t, sch.IsKnownType, "item at %d should be a known type", i)
	}

	for i, v := range complexSchemas() {
		sch, err := Schema(SchemaOpts{Schema: v})
		require.NoErrorf(t, err, "failed to analyze schema at %d: %v", i, err)
		assert.FalseTf(t, sch.IsKnownType, "item at %d should not be a known type", i)
	}

	serv := refServer()
	defer serv.Close()

	for i, ref := range knownRefs(serv.URL) {
		sch, err := Schema(SchemaOpts{Schema: refSchema(ref)})
		require.NoErrorf(t, err, "failed to analyze schema at %d: %v", i, err)
		assert.TrueTf(t, sch.IsKnownType, "item at %d should be a known type", i)
	}

	for i, ref := range complexRefs(serv.URL) {
		sch, err := Schema(SchemaOpts{Schema: refSchema(ref)})
		require.NoErrorf(t, err, "failed to analyze schema at %d: %v", i, err)
		assert.FalseTf(t, sch.IsKnownType, "item at %d should not be a known type", i)
	}
}

func TestSchemaAnalysis_Array(t *testing.T) {
	for i, v := range append(knownSchemas(), (&spec.Schema{}).Typed("array", "")) {
		sch, err := Schema(SchemaOpts{Schema: spec.ArrayProperty(v)})
		require.NoErrorf(t, err, "failed to analyze schema at %d: %v", i, err)
		assert.TrueTf(t, sch.IsArray, "item at %d should be an array type", i)
		assert.TrueTf(t, sch.IsSimpleArray, "item at %d should be a simple array type", i)
	}

	for i, v := range complexSchemas() {
		sch, err := Schema(SchemaOpts{Schema: spec.ArrayProperty(v)})
		require.NoErrorf(t, err, "failed to analyze schema at %d: %v", i, err)
		assert.TrueTf(t, sch.IsArray, "item at %d should be an array type", i)
		assert.FalseTf(t, sch.IsSimpleArray, "item at %d should not be a simple array type", i)
	}

	serv := refServer()
	defer serv.Close()

	for i, ref := range knownRefs(serv.URL) {
		sch, err := Schema(SchemaOpts{Schema: spec.ArrayProperty(refSchema(ref))})
		require.NoErrorf(t, err, "failed to analyze schema at %d: %v", i, err)
		assert.TrueTf(t, sch.IsArray, "item at %d should be an array type", i)
		assert.TrueTf(t, sch.IsSimpleArray, "item at %d should be a simple array type", i)
	}

	for i, ref := range complexRefs(serv.URL) {
		sch, err := Schema(SchemaOpts{Schema: spec.ArrayProperty(refSchema(ref))})
		require.NoErrorf(t, err, "failed to analyze schema at %d: %v", i, err)
		assert.FalseTf(t, sch.IsKnownType, "item at %d should not be a known type", i)
		assert.TrueTf(t, sch.IsArray, "item at %d should be an array type", i)
		assert.FalseTf(t, sch.IsSimpleArray, "item at %d should not be a simple array type", i)
	}

	// edge case: unrestricted array (beyond Swagger)
	at := spec.ArrayProperty(nil)
	at.Items = nil
	sch, err := Schema(SchemaOpts{Schema: at})
	require.NoError(t, err)
	assert.TrueT(t, sch.IsArray)
	assert.FalseT(t, sch.IsTuple)
	assert.FalseT(t, sch.IsKnownType)
	assert.TrueT(t, sch.IsSimpleSchema)

	// unrestricted array with explicit empty schema
	at = spec.ArrayProperty(nil)
	at.Items = &spec.SchemaOrArray{}
	sch, err = Schema(SchemaOpts{Schema: at})
	require.NoError(t, err)
	assert.TrueT(t, sch.IsArray)
	assert.FalseT(t, sch.IsTuple)
	assert.FalseT(t, sch.IsKnownType)
	assert.TrueT(t, sch.IsSimpleSchema)
}

func TestSchemaAnalysis_Map(t *testing.T) {
	for i, v := range append(knownSchemas(), spec.MapProperty(nil)) {
		sch, err := Schema(SchemaOpts{Schema: spec.MapProperty(v)})
		require.NoErrorf(t, err, "failed to analyze schema at %d: %v", i, err)
		assert.TrueTf(t, sch.IsMap, "item at %d should be a map type", i)
		assert.TrueTf(t, sch.IsSimpleMap, "item at %d should be a simple map type", i)
	}

	for i, v := range complexSchemas() {
		sch, err := Schema(SchemaOpts{Schema: spec.MapProperty(v)})
		require.NoErrorf(t, err, "failed to analyze schema at %d: %v", i, err)
		assert.TrueTf(t, sch.IsMap, "item at %d should be a map type", i)
		assert.FalseTf(t, sch.IsSimpleMap, "item at %d should not be a simple map type", i)
	}
}

func TestSchemaAnalysis_ExtendedObject(t *testing.T) {
	for i, v := range knownSchemas() {
		wex := spec.MapProperty(v).SetProperty("name", *spec.StringProperty())
		sch, err := Schema(SchemaOpts{Schema: wex})
		require.NoErrorf(t, err, "failed to analyze schema at %d: %v", i, err)
		assert.TrueTf(t, sch.IsExtendedObject, "item at %d should be an extended map object type", i)
		assert.FalseTf(t, sch.IsMap, "item at %d should not be a map type", i)
		assert.FalseTf(t, sch.IsSimpleMap, "item at %d should not be a simple map type", i)
	}
}

func TestSchemaAnalysis_Tuple(t *testing.T) {
	at := spec.ArrayProperty(nil)
	at.Items = &spec.SchemaOrArray{}
	at.Items.Schemas = append(at.Items.Schemas, *spec.StringProperty(), *spec.Int64Property())

	sch, err := Schema(SchemaOpts{Schema: at})
	require.NoError(t, err)
	assert.TrueT(t, sch.IsTuple)
	assert.FalseT(t, sch.IsTupleWithExtra)
	assert.FalseT(t, sch.IsKnownType)
	assert.FalseT(t, sch.IsSimpleSchema)

	// edge case: tuple with a single element
	at.Items = &spec.SchemaOrArray{}
	at.Items.Schemas = append(at.Items.Schemas, *spec.StringProperty())
	sch, err = Schema(SchemaOpts{Schema: at})
	require.NoError(t, err)
	assert.TrueT(t, sch.IsTuple)
	assert.FalseT(t, sch.IsTupleWithExtra)
	assert.FalseT(t, sch.IsKnownType)
	assert.FalseT(t, sch.IsSimpleSchema)
}

func TestSchemaAnalysis_TupleWithExtra(t *testing.T) {
	at := spec.ArrayProperty(nil)
	at.Items = &spec.SchemaOrArray{}
	at.Items.Schemas = append(at.Items.Schemas, *spec.StringProperty(), *spec.Int64Property())
	at.AdditionalItems = &spec.SchemaOrBool{Allows: true}
	at.AdditionalItems.Schema = spec.Int32Property()

	sch, err := Schema(SchemaOpts{Schema: at})
	require.NoError(t, err)
	assert.FalseT(t, sch.IsTuple)
	assert.TrueT(t, sch.IsTupleWithExtra)
	assert.FalseT(t, sch.IsKnownType)
	assert.FalseT(t, sch.IsSimpleSchema)
}

func TestSchemaAnalysis_BaseType(t *testing.T) {
	cl := (&spec.Schema{}).Typed("object", "").SetProperty("type", *spec.StringProperty()).WithDiscriminator("type")

	sch, err := Schema(SchemaOpts{Schema: cl})
	require.NoError(t, err)
	assert.TrueT(t, sch.IsBaseType)
	assert.FalseT(t, sch.IsKnownType)
	assert.FalseT(t, sch.IsSimpleSchema)
}

func TestSchemaAnalysis_SimpleSchema(t *testing.T) {
	for i, v := range append(knownSchemas(), spec.ArrayProperty(nil), spec.MapProperty(nil)) {
		sch, err := Schema(SchemaOpts{Schema: v})
		require.NoErrorf(t, err, "failed to analyze schema at %d: %v", i, err)
		assert.TrueTf(t, sch.IsSimpleSchema, "item at %d should be a simple schema", i)

		asch, err := Schema(SchemaOpts{Schema: spec.ArrayProperty(v)})
		require.NoErrorf(t, err, "failed to analyze array schema at %d: %v", i, err)
		assert.TrueTf(t, asch.IsSimpleSchema, "array item at %d should be a simple schema", i)

		msch, err := Schema(SchemaOpts{Schema: spec.MapProperty(v)})
		require.NoErrorf(t, err, "failed to analyze map schema at %d: %v", i, err)
		assert.TrueTf(t, msch.IsSimpleSchema, "map item at %d should be a simple schema", i)
	}

	for i, v := range complexSchemas() {
		sch, err := Schema(SchemaOpts{Schema: v})
		require.NoErrorf(t, err, "failed to analyze schema at %d: %v", i, err)
		assert.FalseTf(t, sch.IsSimpleSchema, "item at %d should not be a simple schema", i)
	}
}

func TestSchemaAnalys_InvalidSchema(t *testing.T) {
	// explore error cases in schema analysis:
	// the only cause for failure is a wrong $ref at some place
	bp := filepath.Join("testdata", "bugs", "1602", "other-invalid-pointers.yaml")
	sp := antest.LoadOrFail(t, bp)

	// invalid ref not detected (no digging further)
	def := sp.Definitions["invalidRefInObject"]
	_, err := Schema(SchemaOpts{Schema: &def, Root: sp, BasePath: bp})
	require.NoError(t, err, "did not expect an error here, in spite of the underlying invalid $ref")

	def = sp.Definitions["invalidRefInTuple"]
	_, err = Schema(SchemaOpts{Schema: &def, Root: sp, BasePath: bp})
	require.NoError(t, err, "did not expect an error here, in spite of the underlying invalid $ref")

	// invalid ref detected (digging)
	schema := refSchema(spec.MustCreateRef("#/definitions/noWhere"))
	_, err = Schema(SchemaOpts{Schema: schema, Root: sp, BasePath: bp})
	require.Error(t, err, "expected an error here")

	def = sp.Definitions["invalidRefInMap"]
	_, err = Schema(SchemaOpts{Schema: &def, Root: sp, BasePath: bp})
	require.Error(t, err, "expected an error here")

	def = sp.Definitions["invalidRefInArray"]
	_, err = Schema(SchemaOpts{Schema: &def, Root: sp, BasePath: bp})
	require.Error(t, err, "expected an error here")

	def = sp.Definitions["indirectToInvalidRef"]
	_, err = Schema(SchemaOpts{Schema: &def, Root: sp, BasePath: bp})
	require.Error(t, err, "expected an error here")
}

func TestSchemaAnalysis_EdgeCases(t *testing.T) {
	t.Parallel()

	_, err := Schema(SchemaOpts{Schema: nil})
	require.Error(t, err)
}

/* helpers for the Schema test suite */

func newCObj() *spec.Schema {
	return (&spec.Schema{}).Typed("object", "").SetProperty("id", *spec.Int64Property())
}

func complexObject() *spec.Schema {
	return newCObj()
}

func complexSchemas() []*spec.Schema {
	return []*spec.Schema{
		complexObject(),
		spec.ArrayProperty(complexObject()),
		spec.MapProperty(complexObject()),
	}
}

func knownSchemas() []*spec.Schema {
	return []*spec.Schema{
		spec.BoolProperty(),                  // 0
		spec.StringProperty(),                // 1
		spec.Int8Property(),                  // 2
		spec.Int16Property(),                 // 3
		spec.Int32Property(),                 // 4
		spec.Int64Property(),                 // 5
		spec.Float32Property(),               // 6
		spec.Float64Property(),               // 7
		spec.DateProperty(),                  // 8
		spec.DateTimeProperty(),              // 9
		(&spec.Schema{}),                     // 10
		(&spec.Schema{}).Typed("object", ""), // 11
		(&spec.Schema{}).Typed("", ""),       // 12
		(&spec.Schema{}).Typed("", "uuid"),   // 13
	}
}

func knownRefs(base string) []spec.Ref {
	urls := []string{"bool", "string", "integer", "float", "date", "object", "format"}

	result := make([]spec.Ref, 0, len(urls))
	for _, u := range urls {
		result = append(result, spec.MustCreateRef(fmt.Sprintf("%s/%s", base, path.Join("known", u))))
	}

	return result
}

func complexRefs(base string) []spec.Ref {
	urls := []string{"object", "array", "map"}

	result := make([]spec.Ref, 0, len(urls))
	for _, u := range urls {
		result = append(result, spec.MustCreateRef(fmt.Sprintf("%s/%s", base, path.Join("complex", u))))
	}

	return result
}

func refServer() *httptest.Server {
	mux := http.NewServeMux()
	mux.Handle("/known/bool", schemaHandler(knownSchemas()[0]))
	mux.Handle("/known/string", schemaHandler(knownSchemas()[1]))
	mux.Handle("/known/integer", schemaHandler(knownSchemas()[5]))
	mux.Handle("/known/float", schemaHandler(knownSchemas()[6]))
	mux.Handle("/known/date", schemaHandler(knownSchemas()[8]))
	mux.Handle("/known/object", schemaHandler(knownSchemas()[11]))
	mux.Handle("/known/format", schemaHandler(knownSchemas()[13]))

	mux.Handle("/complex/object", schemaHandler(complexSchemas()[0]))
	mux.Handle("/complex/array", schemaHandler(complexSchemas()[1]))
	mux.Handle("/complex/map", schemaHandler(complexSchemas()[2]))

	return httptest.NewServer(mux)
}

func refSchema(ref spec.Ref) *spec.Schema {
	return &spec.Schema{SchemaProps: spec.SchemaProps{Ref: ref}}
}

func schemaHandler(schema *spec.Schema) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, schema)
	})
}

func writeJSON(w http.ResponseWriter, data any) {
	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	enc := json.NewEncoder(w)

	if err := enc.Encode(data); err != nil {
		panic(err)
	}
}

func TestSchemaAnalysis_Recursive(t *testing.T) {
	t.Parallel()

	list := spec.ArrayProperty(spec.RefSchema("#/definitions/dict"))
	dict := spec.MapProperty(spec.RefSchema("#/definitions/list"))
	self := spec.ArrayProperty(spec.RefSchema("#/definitions/self"))
	root := &spec.Swagger{SwaggerProps: spec.SwaggerProps{
		Definitions: spec.Definitions{"list": *list, "dict": *dict, "self": *self},
	}}

	for name, isArray := range map[string]bool{"list": true, "dict": false, "self": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			for _, sch := range []*spec.Schema{new(root.Definitions[name]), spec.RefSchema("#/definitions/" + name)} {
				analyzed, err := Schema(SchemaOpts{Schema: sch, Root: root})
				require.NoError(t, err)

				assert.EqualT(t, isArray, analyzed.IsArray)
				assert.EqualT(t, !isArray, analyzed.IsMap)
				assert.False(t, analyzed.IsSimpleArray)
				assert.False(t, analyzed.IsSimpleMap)
				assert.False(t, analyzed.IsSimpleSchema)
			}
		})
	}
}
