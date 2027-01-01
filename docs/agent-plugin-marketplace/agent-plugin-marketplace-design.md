# agent-plugin-marketplace: design

Why the CLI that authors and validates plugin marketplaces works the way it does.

See also: [how-to](agent-plugin-marketplace-howto.md) | [review](agent-plugin-marketplace-review.md) | [source](../../agent-plugin-marketplace/)

## The central idea

The tool is an **offline editor and linter for JSON manifests**. It reads and writes files under a directory, never fetches a plugin source and never runs plugin content. A passing `validate` means the metadata follows this tool's conventions and the pinned schemas. It does not mean a plugin can be fetched, installed or loaded.

## What it answers for its caller

| Question | Command |
|---|---|
| Can I start a marketplace? | `init` |
| Can I scaffold a plugin? | `plugin-init` |
| Can I list or unlist it? | `plugin-add`, `plugin-remove` |
| Is this plugin or catalog well formed? | `plugin-validate`, `validate` |

## Strategies

1. **One layout.** Manifests live in `.claude-plugin/`, the directory Claude Code reads.
2. **Scaffold and register are separate.** `plugin-init` creates files. `plugin-add` publishes them in the catalog, after checking the plugin. `validate` warns about plugins under `plugins/` that are not registered.
3. **Check before writing.** `plugin-add` and `plugin-remove` refuse to edit a catalog that fails the catalog checks. `plugin-add` checks the result again with the new entry in it.
4. **Replace whole files.** Updates write a temporary file and rename it over the original. New manifests are hard-linked into place, so creation does not overwrite an existing file. `plugin-add` and `plugin-remove` hold `marketplace.json.lock` from read to rename, and give up after 5 seconds.
5. **Keep unknown fields.** Manifests are held as generic JSON with numbers kept at full precision, so extension fields survive an edit, as do key order, literal `<>&` and the file mode. Layout is rewritten with two-space indents. Duplicate keys are rejected.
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
    B -- yes --> C{plugins/ a real directory or absent?}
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
| `marketplace.json`, `plugin.json`, hooks, MCP and LSP configuration | Embedded [schemas](../../agent-plugin-marketplace/internal/cli/schemas/README.md); `archive` and `command` sources are left to the checks below |
| Catalog | Kebab-case and non-reserved `name`; `owner.name`; `plugins` array; unique names and sources; `strict` is boolean; no `metadata.pluginRoot` |
| Remote source | Known type, allowed fields for that type, syntax of location and pins |
| Plugin manifest | Kebab-case `name`; optional strings nonempty; `author.name` if `author` is present; `keywords` are strings |
| Component paths named in the manifest | `./` relative, inside the plugin, and existing. Referenced `.json` files must parse; skills, commands and agents there are read |
| `SKILL.md` | YAML frontmatter with a kebab-case `name` and a `description`; warns if the name differs from its directory |
| `hooks/hooks.json`, `.mcp.json`, `.lsp.json` | If present, one JSON object that matches its part of the plugin schema |
| Agent and command `.md` files | Frontmatter must parse; an agent without any warns |
| Output-style files | Not read |

## Interface

| Command | Argument | Flags |
|---|---|---|
| `init` | `[directory]`, default `.` | `--owner` (required), `--name` (default: directory basename), `--email`, `--description`, `--version` |
| `plugin-init` | `NAME` (required) | `--with` (any of `skills,agents,commands,hooks,mcp,lsp,output-styles`), `--description`, `--version` |
| `plugin-add` | `LOCATION` (required) | `--source` (`local` default, `github`, `url`, `git-subdir`, `npm`, `archive`), `--name` (required for remote), `--description`, `--ref`, `--sha`, `--path`, `--version`, `--registry`, `--sha256` |
| `plugin-remove` | `NAME` (required) | `--delete` |
| `plugin-validate` | `[directory]`, default `.` | `--strict` |
| `validate` | `[directory]`, default `.` | `--strict` |

Global flags are `--dry-run` and `--json`. `--help`, the root `--version`, and the `help` and `completion` subcommands come from Cobra.

The CLI's own code reads no environment variables. `TEST_CLAUDE=1` affects only the tests.

| Exit | Meaning |
|---|---|
| 0 | Success, including help and version |
| 1 | A command ran and failed: validation or file operation |
| 2 | Usage error: unknown command or flag, wrong arguments, missing `--owner` |

Results and warnings go to **stderr**. With `--json`, one object goes to stdout with `ok`, `command`, `target`, `dryRun`, `warnings` and, on failure, `error`.

## Assumptions worth knowing

- `plugin-init`, `plugin-add` and `plugin-remove` work on the current directory. `plugin-init` does not require a catalog to exist there.
- `plugins/` is optional when no entry uses it.
- A local plugin needs its own `plugin.json` unless its entry sets `strict: false`.
- A local `plugin-add` copies `name` and `description` into the entry, not `version`.
- `init` puts `--description` and `--version` under `metadata`.
- Creating manifests uses hard links. A filesystem without them should fail there (unverified).

## Compared with `claude plugin`

Based on the `claude plugin --help` command list in Claude Code 2.1.358. Only `validate` was run.

| | This CLI | `claude plugin` |
|---|---|---|
| Create a catalog, add and remove entries | Yes | No such command in that list |
| Scaffold a plugin | Under `plugins/` in the marketplace | `init`, under `~/.claude/skills/` |
| Validation depth | Metadata, pinned schemas, and that frontmatter parses | Its own, newer rules |
| Tag a release, install, evaluate | No | Yes |

Use this CLI to edit the catalog, and `claude plugin validate` as a second check for Claude marketplaces.

## Build and CI

`make build` writes `bin/agent-plugin-marketplace`. `make test` runs `go test ./...` and `go vet ./...`. The [workflow](../../.github/workflows/agent-plugin-marketplace.yaml) runs a format check, the tests and the build, on changes to this tool and on manual dispatch, on `ubuntu-latest`, with the Go version from `go.mod`. CI does not run Claude Code: run `make test-claude` locally.
