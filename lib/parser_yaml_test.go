package ccode

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/dop251/goja"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParser_ParseYAMLFromBytes(t *testing.T) {
	ctx := newRunnerJSONTestContext(t)
	value, err := ctx.ParseYAMLFromBytes([]byte("name: Carlos\ncount: 2\nactive: true\nempty: null\n"))
	require.NoError(t, err)

	object := value.ToObject(ctx.runtime)
	assert.Equal(t, []string{"name", "count", "active", "empty"}, object.Keys())
	assert.Equal(t, "Carlos", object.Get("name").String())
	assert.EqualValues(t, 2, object.Get("count").ToInteger())
	assert.True(t, object.Get("active").ToBoolean())
	assert.True(t, goja.IsNull(object.Get("empty")))
}

func TestParser_ParseYAMLFromStringPreservesNestedOrder(t *testing.T) {
	ctx := newRunnerJSONTestContext(t)
	value, err := ctx.ParseYAMLFromString("z: 1\na:\n  beta: 1\n  alpha: 2\nm:\n  - second: 2\n    first: 1\n")
	require.NoError(t, err)

	object := value.ToObject(ctx.runtime)
	assert.Equal(t, []string{"z", "a", "m"}, object.Keys())
	assert.Equal(t, []string{"beta", "alpha"}, object.Get("a").ToObject(ctx.runtime).Keys())
	items := object.Get("m").ToObject(ctx.runtime)
	assert.Equal(t, "Array", items.ClassName())
	assert.Equal(t, []string{"second", "first"}, items.Get("0").ToObject(ctx.runtime).Keys())
}

func TestParser_ParseYAMLFromFileUsesConfigCCodePath(t *testing.T) {
	ctx := newRunnerJSONTestContext(t)
	dataDir := filepath.Join(ctx.ccodeContext.config.CCodePath, "data")
	require.NoError(t, os.MkdirAll(dataDir, 0755))
	require.NoError(t, os.WriteFile(filepath.Join(dataDir, "input.yaml"), []byte("source: file\nenabled: true\n"), 0644))

	value, err := ctx.ParseYAMLFromFile("data/input.yaml")
	require.NoError(t, err)
	object := value.ToObject(ctx.runtime)
	assert.Equal(t, []string{"source", "enabled"}, object.Keys())
	assert.Equal(t, "file", object.Get("source").String())
	assert.True(t, object.Get("enabled").ToBoolean())

	value, err = ctx.ParseYAMLFromFile("missing.yaml")
	require.ErrorContains(t, err, "file not found: missing.yaml")
	assert.Nil(t, value)
}

func TestParser_ParseYAMLAnchorsAndMerges(t *testing.T) {
	ctx := newRunnerJSONTestContext(t)
	value, err := ctx.ParseYAMLFromString(`
defaults: &defaults
  beta: 1
  alpha: 2
alias: *defaults
settings:
  <<: [*defaults, {beta: 99, extra: 3}]
  alpha: 10
`)
	require.NoError(t, err)
	object := value.ToObject(ctx.runtime)
	assert.Equal(t, []string{"beta", "alpha"}, object.Get("alias").ToObject(ctx.runtime).Keys())
	settings := object.Get("settings").ToObject(ctx.runtime)
	assert.Equal(t, []string{"alpha", "beta", "extra"}, settings.Keys())
	assert.EqualValues(t, 10, settings.Get("alpha").ToInteger())
	assert.EqualValues(t, 1, settings.Get("beta").ToInteger())
	assert.EqualValues(t, 3, settings.Get("extra").ToInteger())
}

func TestParser_ParseYAMLReturnsPlainJavaScriptValues(t *testing.T) {
	ctx := newRunnerJSONTestContext(t)
	value, err := ctx.ParseYAMLFromString(`
__proto__: {safe: true}
constructor: data
date: 2026-11-21
quoted: "true"
items: [a, 2, false, null]
emptyObject: {}
emptyArray: []
`)
	require.NoError(t, err)
	require.NoError(t, ctx.runtime.Set("model", value))
	result, err := ctx.runtime.RunString(`JSON.stringify({
  plain: Object.getPrototypeOf(model) === Object.prototype,
  ownProto: Object.prototype.hasOwnProperty.call(model, "__proto__"),
  model,
})`)
	require.NoError(t, err)
	assert.JSONEq(t, `{"plain":true,"ownProto":true,"model":{"__proto__":{"safe":true},"constructor":"data","date":"2026-11-21T00:00:00Z","quoted":"true","items":["a",2,false,null],"emptyObject":{},"emptyArray":[]}}`, result.String())
}

func TestParser_ParseYAMLRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name, input, error string
	}{
		{"syntax", "name: [", "parse YAML:"},
		{"empty", "", "YAML root must be an object"},
		{"null", "null", "YAML root must be an object"},
		{"scalar", "hello", "YAML root must be an object"},
		{"array", "[a, b]", "YAML root must be an object"},
		{"duplicate", "name: a\nname: b", "already defined"},
		{"nested duplicate", "nested: {name: a, name: b}", "already defined"},
		{"non-string key", "nested: {1: value}", "must be a string"},
		{"complex key", "? [a, b]\n: value", "parse YAML:"},
		{"alias cycle", "root: &root {self: *root}", "parse YAML:"},
		{"shadowed alias cycle", "root: &root {<<: {a: *root}, a: 1}", "parse YAML:"},
		{"invalid merge", "root: {<<: 1}", "parse YAML:"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctx := newRunnerJSONTestContext(t)
			value, err := ctx.ParseYAMLFromString(test.input)
			require.ErrorContains(t, err, test.error)
			assert.Nil(t, value)
		})
	}
}

func TestParser_ParseYAMLRequiresInitializedContext(t *testing.T) {
	for _, ctx := range []*RunnerContext{nil, {}, {runtime: goja.New()}} {
		for _, parse := range []func() (goja.Value, error){
			func() (goja.Value, error) { return ctx.ParseYAMLFromBytes([]byte("a: 1")) },
			func() (goja.Value, error) { return ctx.ParseYAMLFromString("a: 1") },
			func() (goja.Value, error) { return ctx.ParseYAMLFromFile("input.yaml") },
		} {
			value, err := parse()
			require.ErrorContains(t, err, "runner context is not initialized")
			assert.Nil(t, value)
		}
	}
}
