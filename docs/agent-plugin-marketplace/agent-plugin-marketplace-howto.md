# agent-plugin-marketplace: how-to

Create a plugin marketplace, add plugins to it and fix a failing check.

See also: [design](agent-plugin-marketplace-design.md) | [review](agent-plugin-marketplace-review.md) | [source](../../agent-plugin-marketplace/)

Draft, not yet reviewed by a person. Keep it on internal versions until the content is reviewed and verified. Written 2026-12-31 for version 0.2.0.

## The one thing to understand

The CLI only edits and checks local files. **Run it from the marketplace root, and if your catalog is in `.claude-plugin/`, put `--claude` on every command.**

## Create a Claude marketplace

You need Go 1.25 or newer (tested with 1.27.5). For the `.agent-plugin` layout, leave out `--claude`.

Build, from the `agent-plugin-marketplace/` directory.

```sh
make build
cli="$PWD/bin/agent-plugin-marketplace"
```

Create the marketplace, here in a temporary directory.

```sh
cd "$(mktemp -d)"
"$cli" --claude init team-tools --owner "Platform Engineering" --description "Team plugins"
cd team-tools
```

Scaffold a plugin and give it a skill.

```sh
"$cli" --claude plugin-init example --description "Example plugin" --with skills,agents
mkdir plugins/example/skills/hello
printf -- '---\nname: hello\ndescription: Say hello\n---\nSay hello.\n' > plugins/example/skills/hello/SKILL.md
```

Check, register and check again.

```sh
"$cli" --claude plugin-validate plugins/example
"$cli" --claude plugin-add ./plugins/example
"$cli" --claude validate --strict
```

Expected output, one line per command:

```text
OK plugin-validate plugins/example
OK plugin-add ./plugins/example
OK validate .
```

Then, if you have Claude Code, run its validator too. This CLI [misses errors that Claude Code reports](agent-plugin-marketplace-review.md#h1-validation-passes-plugins-that-claude-code-rejects).

```sh
claude plugin validate .
claude plugin validate plugins/example
```

With 2.1.358, both passed with warnings about the missing `version` and `author`. The second also listed `README` and `LICENSE` problems that apply to plugin directory submissions.

## Add a remote plugin

`--name` is required. Nothing is downloaded, so a typo in a repository name passes.

```sh
"$cli" --claude plugin-add org/tool --source github --name tool --ref main
"$cli" --claude plugin-add https://git.example.org/team/ops.git --source url --name ops
"$cli" --claude plugin-add org/mono --source git-subdir --path plugins/docs --name docs
"$cli" --claude plugin-add @org/checks --source npm --name checks --version 1.2.3
"$cli" --claude plugin-add https://example.org/lint.zip --source archive --name lint
```

Supply URLs without embedded credentials, queries or fragments.

## Remove a plugin

Unlist it and keep the files:

```sh
"$cli" --claude plugin-remove example
```

To delete `plugins/NAME` as well, **commit or copy it first**. `--delete` removes uncommitted files and the CLI cannot restore them.

```sh
"$cli" --claude plugin-remove example --delete --dry-run
"$cli" --claude plugin-remove example --delete
```

Run one of these forms: once an entry is removed, a second `plugin-remove` says it is not registered. A dry run does not prove the deletion will succeed.

## Edit safely

- Run one writing command at a time. Parallel `plugin-add` calls all report `OK` and can lose entries.
- Review `git diff` after an edit. The catalog is rewritten with sorted keys, and `<`, `>` and `&` become `\u` escapes.
- In scripts, check the exit code. Put `--json` straight after the program name to get JSON for usage errors too.

## Messages

Success and warnings are on stderr.

| Message | What it means and what to do |
|---|---|
| `OK <command> <target>` | Success. Any `warning:` lines above it did not fail the run |
| `Dry run <command> <target>` | Checks passed, nothing written |
| `warning: <dir>: unregistered plugin` | A folder in `plugins/` has no entry. Register it, or ignore |
| `warning: <name>: missing description` | Add `description` to `plugin.json` |
| `warning: <dir>: description differs from marketplace entry` (or `version`) | Edit one of the two so they match |
| `warning: <name>: command source not inspected` | An existing `command` source was kept and not run |
| `strict validation failed on warnings` | Fix the warnings above it, or drop `--strict` |
| `openat .claude-plugin/marketplace.json: no such file or directory` | Wrong directory, or `--claude` used on a `.agent-plugin` marketplace (and the reverse for `openat .agent-plugin/...`) |
| `openat .claude-plugin/plugin.json: no such file or directory` | The plugin has no manifest in this layout |
| `statat plugins: no such file or directory` | Create `plugins/` |
| `statat <path>: no such file or directory` | The local path does not exist, or a remote shorthand was given without `--source` |
| `LOCATION looks like a remote address (not shown): select --source` | A URL or `user@host` address was given as a local path. Add `--source` |
| `<name>: a local source looks like a remote address (not shown)` | The catalog holds a URL as a string. Re-add it as a remote source |
| `expected skill directory skills/<file>` | Move loose files out of `skills/` |
| `openat skills/<x>/SKILL.md: no such file or directory` | Add `SKILL.md` or remove the folder |
| `skills/<x>/SKILL.md: missing YAML frontmatter` | The file must start with `---` and close it with `---`. A byte-order mark also triggers this |
| `skills/<x>/SKILL.md: expected frontmatter name and description` | `name` must be kebab-case, `description` nonempty |
| `<key>: expected a plugin-relative ./ path` | Write the manifest path as `./...`, inside the plugin |
| `<key>: statat <path>: no such file or directory` | The manifest points at a missing path |
| `invalid marketplace name "X" (use lowercase kebab-case)` | Pass `--name`. `init` defaults to the directory name |
| `reserved marketplace name "X"` | Choose another name, for example not `agent-skills` |
| `invalid plugin name "X"` | Use lowercase kebab-case |
| `<name>: unsafe or invalid local source "X"` | Use `./path` below the root. `./` alone is rejected |
| `plugin must be inside the marketplace` | The path resolves to the root or outside it |
| `<path> must be a directory, not a symlink or file` | Replace the symlink with a real directory |
| `<dir>: symlink` | A symlink in `plugins/` |
| `<file> must be a regular file` | The catalog is a symlink or not a file |
| `<dir>: name differs from marketplace entry` | Make the entry and `plugin.json` names match |
| `duplicate plugin name "X"`, `duplicate plugin source "X"` | Already listed |
| `<name>: duplicate remote plugin source` | Same location under another name or revision |
| `remote plugins require a kebab-case --name` | Add `--name` |
| `local plugins use manifest metadata, select --source for remote options` | Drop `--name` or `--description`, or set `--source` |
| `<name>: <field> is not valid for <source>` | For example `--version` with `github`. Use `--ref` or `--sha` |
| `unsupported --source (see plugin-add --help)` | Misspelled source type |
| `<name>: specify the npm version only once` | Use `pkg@ver` or `--version` |
| `plugin "X" is not registered` | Check the `name` in the catalog |
| `deletion requires source ./plugins/X` | `--delete` does not apply to remote or non-standard paths. Omit it |
| `plugin identity mismatch`, `shared plugin directory` | `--delete` refused. Fix the manifest name or the overlapping entry |
| `unregistered but deletion failed: ...` | The entry is **already gone**. Fix the cause, such as permissions, then remove the directory yourself after checking it |
| `<path> already exists` | Initializers do not overwrite |
| `use --with to select components` | Write `--with skills,agents` |
| `required flag(s) "owner" not set` | Add `--owner` |
| `metadata.pluginRoot is unsupported, use explicit ./ paths` | Remove it and write full `./` sources |

| Exit | What to do |
|---|---|
| 0 | Nothing. Read any warnings |
| 1 | Read the message and fix the files or the input |
| 2 | Fix the command line. See `<command> --help` |

## Common problems

**"`--claude validate` cannot open `plugin.json` for a plugin I just made."** The plugin was scaffolded without `--claude`. Move `plugins/NAME/.agent-plugin` to `plugins/NAME/.claude-plugin`.

**"`plugin-remove` fails with the same error as `validate`."** A catalog that fails its checks cannot be edited by the CLI. Fix `marketplace.json` by hand, then run `validate`.

**"`validate` shows one error, then another after I fix it."** Catalog errors stop at the first. Plugin errors are collected across plugins, one per plugin.

**"`claude plugin validate` accepts it and this CLI does not."** The CLI requires a `plugins/` directory and a `plugin.json` for each local plugin, even with `strict: false`.

## What it does not do

- Fetch, install, update or run plugins, or touch your Claude settings.
- Check that a remote source exists or that a digest matches.
- Validate agent, command or output-style files, or hook and server schemas.
- Lock the catalog, or commit or tag anything.

## Verified

The build, create, check and Claude validation steps were run in a temporary copy of the source on macOS. The remote, removal and failure cases were run against the binary, mostly with the `.agent-plugin` layout. No remote source was contacted. The `duplicate plugin source` message and the `version` form of the drift warning were read from the source, not triggered.

_Created using Anthropic Claude._
