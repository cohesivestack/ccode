package ccode

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRunner_RunParsesYAMLThroughRunnerContext(t *testing.T) {
	ctx, projectDir := setupRunnerTestProject(t, "TestRunner_RunParsesYAMLThroughRunnerContext")
	dataDir := filepath.Join(projectDir, "data")
	require.NoError(t, os.MkdirAll(dataDir, 0755))
	require.NoError(t, os.WriteFile(filepath.Join(dataDir, "input.yaml"), []byte("z: 1\na:\n  beta: 1\n  alpha: 2\nm: 3\n"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(projectDir, "generate.proc.ts"), []byte(`
import type { Context } from "@ccode/context";

export default function main(ctx: Context) {
  const bytes = 'source: bytes\ncount: 2\n'.split('').map(char => char.charCodeAt(0));
  const fromBytes = ctx.parseYAMLFromBytes(bytes);
  const fromString = ctx.parseYAMLFromString('source: string\nitems: [a, b]\n');
  const fromFile = ctx.parseYAMLFromFile('data/input.yaml');
  ctx.println(JSON.stringify({
    fromBytes, fromString, fromFile,
    rootKeys: Object.keys(fromFile),
    nestedKeys: Object.keys(fromFile.a),
    plain: Object.getPrototypeOf(fromFile) === Object.prototype,
    arrays: Array.isArray(fromString.items),
  }));
}
`), 0644))
	var output bytes.Buffer
	ctx.stdout = &output
	require.NoError(t, ctx.Run("generate"))
	assert.JSONEq(t, `{"fromBytes":{"source":"bytes","count":2},"fromString":{"source":"string","items":["a","b"]},"fromFile":{"z":1,"a":{"beta":1,"alpha":2},"m":3},"rootKeys":["z","a","m"],"nestedKeys":["beta","alpha"],"plain":true,"arrays":true}`, output.String())
}

func TestRunner_RunParseYAMLErrorsCanBeCaughtInTypescript(t *testing.T) {
	ctx, projectDir := setupRunnerTestProject(t, "TestRunner_RunParseYAMLErrorsCanBeCaughtInTypescript")
	require.NoError(t, os.WriteFile(filepath.Join(projectDir, "generate.proc.ts"), []byte(`
import type { Context } from "@ccode/context";

export default function main(ctx: Context) {
  for (const run of [
    () => ctx.parseYAMLFromBytes([97, 58, 32, 91]), // a: [
    () => ctx.parseYAMLFromString('a: ['),
    () => ctx.parseYAMLFromString('[a, b]'),
    () => ctx.parseYAMLFromFile('missing.yaml'),
  ]) {
    try {
      run();
      throw new Error('expected parsing to fail');
    } catch (error: any) {
      if (!(error instanceof GoError)) throw error;
      ctx.println(error.value.Error());
    }
  }
}
`), 0644))
	var output bytes.Buffer
	ctx.stdout = &output
	require.NoError(t, ctx.Run("generate"))
	assert.Equal(t, 2, bytes.Count(output.Bytes(), []byte("parse YAML:")))
	assert.Contains(t, output.String(), "YAML root must be an object")
	assert.Contains(t, output.String(), "file not found: missing.yaml")
}
