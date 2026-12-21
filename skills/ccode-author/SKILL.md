---
name: ccode-author
description: Initialize Cohesive Code (ccode) projects and author or modify their configuration, TypeScript processes, Gonja templates, input models, and accelerator guides. Use for creating or maintaining generation inputs; use ccode-produce to run existing processes and ccode-resolve for existing pending accelerated artifacts.
---

# Author Cohesive Code

Use the bundled Python 3 helper for inspection, initialization, process scaffolding,
and creating template and guide files. Use the agent for the actual generation
logic and prose. The helper uses only the standard library, invokes `ccode` without
a shell, and refuses to overwrite authored files. On Windows use `python` or
`py -3` if `python3` is unavailable; `ccode` must be installed and runnable.

## Establish the project

Work from the intended project's working directory. Read its config, applicable
repository instructions, existing source, target conventions, and Git changes.
Honor an explicit config path; otherwise use `ccode.yaml` in that directory.

Resolve the effective paths and pass them as absolute paths to the helper:

- `ccode_path`: defaults to `ccode`, relative to the config's directory.
- `output_path`: defaults to `.`, relative to the working directory.
- `hidden_path`: defaults to `.ccode`, relative to the effective `ccode_path`.
- Runtime environment overrides (`CCODE_CCODE_PATH`, `CCODE_OUTPUT_PATH`, and
  `CCODE_HIDDEN_PATH`) take precedence over config, followed by explicit user path
  overrides. Relative source overrides resolve from the working directory.

The agent reads YAML; the dependency-free helper does not implement a partial YAML
parser. Replace `SKILL_DIR` with this skill's actual directory:

```bash
python3 "SKILL_DIR/scripts/author.py" \
  --config "/project/ccode.yaml" \
  --ccode-path "/project/ccode" \
  --output-path "/project" \
  --hidden-path "/project/ccode/.ccode" inspect
```

Reuse these path options before each subcommand below. stdout is a JSON report;
command logs go to stderr. Exit code 1 means failure. Exit code 0 still requires
checking `status`, including `initialization_required`. Inspection calls
`ccode proc list` only after finding config, source directory, `tsconfig.json`, and
`<hidden_path>/lib/context.ts`.

## Initialize when needed

For a new project or incomplete support files, use the helper's `init --version`
subcommand. Keep an existing config's version unless the user requested a change.
For a new project, use the user's chosen version; if none is established, ask
which version to use before initialization. Do not adopt an example version or a
moving `latest` default.

```bash
python3 "SKILL_DIR/scripts/author.py" \
  --config "/project/ccode.yaml" \
  --ccode-path "/project/ccode" \
  --output-path "/project" \
  --hidden-path "/project/ccode/.ccode" init --version "vX.Y.Z"
```

For a new config the helper writes the selected paths as quoted YAML scalars,
then invokes `ccode init`. It preserves existing config text; the CLI updates its
version and refreshes support files, preserves authored files and accelerator
state, and clears the build cache. A failed initialization may leave config or
support files in place: report the error and inspect before attempting a fix.

**Existing config:** native `ccode init` takes source and hidden paths from the
config, ignoring runtime path overrides. For this subcommand pass the paths
resolved from that config. Change config paths only when requested, before init,
and then inspect using the intended runtime overrides. Never claim an override
directory was initialized simply because the CLI succeeded.

If `hidden_path` is customized, inspect the `@ccode/*` mapping in `tsconfig.json`;
the CLI's starter points to `./.ccode/lib/*`. Update the workspace alias to the
actual support directory when necessary, preserving unrelated compiler settings.
Do not hand-edit generated API files under `<hidden_path>/lib/` or build files.

## Author processes, templates, and guides

Read [references/authoring.md](references/authoring.md) before writing generation
logic. The inspection report lists source files, processes, and support modules.
Read the installed `<hidden_path>/lib/context.ts` and relevant public declarations
for the project's version instead of guessing signatures or importing `internal/`.

Use the helper to create only the files needed by the request:

```text
add-process api/generate
add-template templates/handlers.tpl --content-file /temporary/handlers.tpl
add-guide guides/handlers.md --content-file /temporary/handlers.md
```

These are subcommands appended after the shared path options. `add-process` calls
`ccode proc add` for a default-exported `Context` function; edit that scaffold to
implement the requested logic. For templates and guides, first author the complete
UTF-8 content in a temporary file, then pass it with `--content-file`. The helper
copies its bytes unchanged, rejects empty content, path escapes and generated
support destinations, and refuses existing destinations. For existing files,
inspect and edit them directly rather than trying to recreate or overwrite them.

Keep generation inputs under `ccode_path`. Use stable relative output paths and
workspace-unique accelerator IDs. Write a guide whenever downstream adaptation is
required, describing the changes, preserved behavior, and validation. Do not add
empty guides or placeholder templates merely to satisfy a scaffold.

## Mark custom regions in accelerated artifacts

Use paired comments with matching, stable, descriptive names that are unique within
the artifact. Follow the project's existing marker convention when available.
Otherwise use `BEGIN_CUSTOM <name>` and `END_CUSTOM <name>` with the target
format's comment syntax. The comments mark boundaries, and the code between
them remains active.

Place regions where the guide calls for customization, and document what belongs
in each region. Use a region inside a generated function for a specific extension
such as additional validation, and a file-level region for custom functions,
types, or other declarations. Keep generated signatures, control flow, and
default behavior outside the regions. An artifact can have both kinds.

```ts
export function validate(record: { name?: string }): string[] {
  const errors: string[] = [];
  if (!record.name) errors.push("Name is required.");

  // BEGIN_CUSTOM additional-validation
  // END_CUSTOM additional-validation

  return errors;
}

// BEGIN_CUSTOM validation-helpers
// END_CUSTOM validation-helpers
```

In HTML and other markup, place regions where the format permits comments and
custom content is expected. This region accepts additional `<li>` elements.

```html
<ul class="navigation">
  <li><a href="/">Home</a></li>
  <!-- BEGIN_CUSTOM additional-navigation-items -->
  <!-- END_CUSTOM additional-navigation-items -->
</ul>
```

For formats without comment syntax, document an extension mechanism supported by
the format or project. If none exists, expose customization through the template
or its inputs.

## Validate and hand off

Inspect the completed source and relevant `tsconfig.json` settings, then rerun
`inspect` to verify process discovery. Run applicable existing authoring checks.
The helper's inventory does not type-check TypeScript or render templates.

When execution is needed to verify the requested authoring work, use
`ccode-produce` with the **exact changed process**. It runs generation and then
hands off guide-driven output changes, validation, and artifact resolution to
`ccode-resolve`. If the producer is unavailable, run `ccode run <process>` with
the same path options/environment and inspect the resulting outputs. After a
successful run, use `ccode-resolve` with those same settings if installed; otherwise
report pending artifacts from `ccode acc list --json` for resolution follow-up.
Do not resolve artifacts as part of authoring alone.

When inspecting individual accelerator metadata, explicitly use
`ccode acc show <artifactId> --json` so the response is JSON rather than the
default YAML. Use `ccode acc list --json` for structured artifact lists.
Read guides separately with `ccode acc guide <artifactId>`; it returns only the
guide's Markdown, without a path or JSON wrapper.

Report initialized or changed inputs, checks performed, and whether the process
was executed. Preserve unrelated work and accelerator state. Do not include live
database credentials in source, templates, guides, or reports.
