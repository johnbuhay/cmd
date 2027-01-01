# agent-plugin-marketplace: design

Why the CLI that authors and validates plugin marketplaces works the way it does.

See also: [how-to](agent-plugin-marketplace-howto.md) | [review](agent-plugin-marketplace-review.md) | [source](../../agent-plugin-marketplace/)

Draft, not yet reviewed by a person. Keep it on internal versions until the content is reviewed and verified.

Written 2026-12-31 against version 0.2.0 in a working tree where the source and CI workflow were not yet committed.

## The central idea

The tool is an **offline editor and linter for JSON manifests**. It reads and writes files under a directory, never fetches a plugin source and never runs plugin content. A passing `validate` means the metadata follows this tool's conventions. It does not mean a plugin can be fetched, installed or loaded.

## What it answers for its caller

| Question | Command |
|---|---|
| Can I start a marketplace? | `init` |
| Can I scaffold a plugin? | `plugin-init` |
| Can I list or unlist it? | `plugin-add`, `plugin-remove` |
| Is this plugin or catalog well formed? | `plugin-validate`, `validate` |

## Strategies

1. **One code path, two layouts.** `--claude` only switches the manifest directory from `.agent-plugin` to `.claude-plugin`. The flag is not stored or detected, so every command needs it.
2. **Scaffold and register are separate.** `plugin-init` creates files. `plugin-add` publishes them in the catalog, after checking the plugin. `validate` warns about plugins under `plugins/` that are not registered.
3. **Check before writing.** `plugin-add` and `plugin-remove` refuse to edit a catalog that fails the catalog checks. `plugin-add` checks the result again with the new entry in it.
4. **Replace whole files.** Updates write a temporary file and rename it over the original. New manifests are hard-linked into place, so creation does not overwrite an existing file. There is no lock: concurrent writers lose updates ([review M1](agent-plugin-marketplace-review.md#m1-concurrent-writers-lose-entries-and-all-report-success)).
5. **Keep unknown fields.** Manifests are held as generic JSON with numbers kept at full precision, so extension fields survive an edit. Formatting does not ([review M3](agent-plugin-marketplace-review.md#m3-a-catalog-update-rewrites-more-than-the-entry)).
6. **Stay inside the directory.** File access goes through Go's `os.Root`. Local sources must be explicit `./` paths, and plugin directories must be real directories, not symlinks.
7. **Warnings are optional failures.** Missing descriptions, unregistered plugins, version or description drift and `command` sources warn. `--strict` turns any warning into exit 1.
8. **Delete is opt-in and narrow.** `plugin-remove` keeps files. `--delete` requires all of: source exactly `./plugins/NAME`, a matching manifest name, and no other local entry sharing the directory. The catalog is saved first, then the directory is removed.
9. **Remote identity ignores revisions.** Two remote entries collide when type, location, `path` and `registry` match. `ref`, `sha`, `version` and `sha256` are pins, so one catalog cannot list two revisions of the same location.

## Order of operations

`plugin-add`:

```mermaid
flowchart TD
    A[plugin-add LOCATION] --> B{catalog readable and valid?}
    B -- no --> F[exit 1, nothing written]
    B -- yes --> C{--source}
    C -- local --> D{inside root, real directories, plugin checks pass?}
    C -- remote --> E{kebab-case --name given?}
    D -- no --> F
    E -- no --> F
    D -- yes --> G[append entry]
    E -- yes --> G
    G --> H{catalog still valid?}
    H -- no --> F
    H -- yes --> I{--dry-run?}
    I -- yes --> J[exit 0, nothing written]
    I -- no --> K[temporary file, then rename]
```

`validate`:

```mermaid
flowchart TD
    A[validate directory] --> B{catalog parses and passes catalog checks?}
    B -- no --> F[exit 1, first error only]
    B -- yes --> C{plugins/ is a real directory?}
    C -- no --> F
    C -- yes --> D[check each local entry]
    D --> E[check unregistered folders in plugins/]
    E --> G{errors?}
    G -- yes --> H[exit 1]
    G -- no --> I{--strict and warnings?}
    I -- yes --> H
    I -- no --> J[exit 0]
```

### What the checks cover

| Object | Checked |
|---|---|
| Catalog | Kebab-case and non-reserved `name`; `owner.name`; `plugins` array; unique names and sources; `strict` is boolean; no `metadata.pluginRoot` |
| Remote source | Known type, allowed fields for that type, syntax of location and pins |
| Plugin manifest | Kebab-case `name`; optional strings nonempty; `author.name` if `author` is present; `keywords` are strings |
| Component paths named in the manifest | `./` relative, inside the plugin, and existing. Contents are not read |
| `skills/*/SKILL.md` | YAML frontmatter with a kebab-case `name` and a `description` |
| `hooks/hooks.json`, `.mcp.json`, `.lsp.json` | If present, one JSON object. No schema check |
| Agent, command and output-style files | Not read |

## Interface

| Command | Argument | Flags |
|---|---|---|
| `init` | `[directory]`, default `.` | `--owner` (required), `--name` (default: directory basename), `--email`, `--description`, `--version` |
| `plugin-init` | `NAME` (required) | `--with` (any of `skills,agents,commands,hooks,mcp,lsp,output-styles`), `--description`, `--version` |
| `plugin-add` | `LOCATION` (required) | `--source` (`local` default, `github`, `url`, `git-subdir`, `npm`, `archive`), `--name` (required for remote), `--description`, `--ref`, `--sha`, `--path`, `--version`, `--registry`, `--sha256` |
| `plugin-remove` | `NAME` (required) | `--delete` |
| `plugin-validate` | `[directory]`, default `.` | `--strict` |
| `validate` | `[directory]`, default `.` | `--strict` |

Global flags are `--claude`, `--dry-run` and `--json`. `--help`, the root `--version`, and the `help` and `completion` subcommands come from Cobra.

The CLI's own code reads no environment variables. `TEST_CLAUDE=1` affects only the tests.

| Exit | Meaning |
|---|---|
| 0 | Success, including help and version |
| 1 | A command ran and failed: validation or file operation |
| 2 | Usage error: unknown command or flag, wrong arguments, missing `--owner` |

Results and warnings go to **stderr**. With `--json`, one object goes to stdout with `ok`, `command`, `target`, `dryRun`, `warnings` and, on failure, `error`.

## Assumptions worth knowing

- `plugin-init`, `plugin-add` and `plugin-remove` work on the current directory. `plugin-init` does not require a catalog to exist there.
- `validate` requires a `plugins/` directory, even for a catalog with only remote entries.
- Every local plugin needs its own `plugin.json`, including entries with `strict: false`.
- A local `plugin-add` copies `name` and `description` into the entry, not `version`.
- `init` puts `--description` and `--version` under `metadata`.
- Creating manifests uses hard links. A filesystem without them should fail there (unverified).

## Compared with `claude plugin`

Based on the `claude plugin --help` command list in Claude Code 2.1.358. Only `validate` was run.

| | This CLI | `claude plugin` |
|---|---|---|
| Create a catalog, add and remove entries | Yes | No such command in that list |
| Scaffold a plugin | Under `plugins/` in the marketplace | `init`, under `~/.claude/skills/` |
| `.agent-plugin` layout | Yes | Not tested |
| Validation depth | Metadata conventions | Also parses hooks files and agent and command frontmatter |
| Tag a release, install, evaluate | No | Yes |

Use this CLI to edit the catalog, and `claude plugin validate` as a second check for Claude marketplaces.

## Build and CI

`make build` writes `bin/agent-plugin-marketplace`. `make test` runs `go test ./...` and `go vet ./...`. The [workflow](../../.github/workflows/agent-plugin-marketplace.yaml) runs both on pull requests to `main`, pushes to `main` and manual dispatch, on `ubuntu-latest`, with the Go version from `go.mod`.

## Verified and not covered

Verified on macOS arm64 with Go 1.27.5: build, tests, vet, and the behaviours above by running the binary in temporary directories, except where marked. Internals such as the write method were read from the source.

Not covered: Linux, Windows, Go 1.25.0, a run of the CI workflow, and any remote source (nothing was fetched).

_Created using Anthropic Claude._
