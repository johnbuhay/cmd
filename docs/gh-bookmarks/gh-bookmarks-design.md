# gh-bookmarks design

Why `gh-bookmarks` behaves as it does, for someone changing it.
See also: [how-to](gh-bookmarks-howto.md), [review](gh-bookmarks-review.md), [source](../../gh-bookmarks/).

Keep this on internal versions until a human has reviewed and verified it.

_Created using Anthropic Claude._

Written 2026-12-31 and updated the same day, when the tool moved all its requests to `gh api`. See
[Evidence](#evidence) for what was run.

## Central idea

The tool turns repository lists into a bookmark file, and leaves everything about GitHub access to the
[GitHub CLI](https://cli.github.com). Every request is a `gh api` call, so the tool handles no token.
It keeps no state between runs.

The output is two lists, merged, with each repository kept once:

| List | Selected by | Endpoint |
|---|---|---|
| Your repositories | No owner, or your own username (any case) | `user/repos?affiliation=owner` |
| An organization's repositories | An owner that GitHub reports as `Organization` | `orgs/{org}/repos` |
| Another user's repositories | Any other owner | `users/{name}/repos` (public only) |
| Starred repositories | Always the signed-in account; the owner does not change it | `user/starred` |

Only when an owner is given, the tool first asks for `user`, to compare names, and then for
`users/{name}`, to find the kind of account.

## Choices

1. **`gh` holds the credentials.** Sign-in, storage, scopes and token refresh belong to `gh`. The cost
   is that `gh` must be installed and signed in, and the tool can see whatever those credentials see.
2. **No Go module dependencies.** An earlier version used 17 modules. There is also no
   platform-specific code.
3. **The host is fixed.** Every call passes `--hostname github.com`.
4. **`gh` does the paging.** Listings use `--paginate --slurp`, which returns all pages in one array.
5. **`gh`'s error text is shown.** It says why a request failed and how to sign in.
6. **One deadline for the run.** `-timeout` (default 5 minutes) covers every call. At the deadline the
   running `gh` process is killed.
7. **All or nothing.** Any failed call ends the run before writing. The file is written to a temporary
   file in the same directory and renamed into place, with mode 0600 because it can name private
   repositories.
8. **Browser import format, grouped by owner.** Each owner becomes a folder named
   `github.com/<owner>`.
9. **`html/template`, not string concatenation.** Repository names and URLs are escaped.

### Credentials are `gh`'s to store

`gh auth login --help` (version 2.108.0) says the token goes in the system credential store, and that
if none is found or usable, `gh` falls back to a plain text file. `gh auth status` shows where it is.

## Order of operations

Any failure not drawn ends the run with exit 1.

```mermaid
flowchart TD
    args{"Arguments valid?"} -->|"no"| usage["Exit 2"]
    args -->|"--help"| help["Exit 0"]
    args -->|"yes"| deadline["Start the run deadline"]
    deadline --> owner{"Owner given?"}
    owner -->|"no"| mine["List user/repos"]
    owner -->|"yes"| who["Get user"]
    who -->|"same name"| mine
    who -->|"different name"| kind["Get users/owner"]
    kind -->|"Organization"| org["List orgs/owner/repos"]
    kind -->|"otherwise"| user["List users/owner/repos"]
    mine --> stars["List user/starred"]
    org --> stars
    user --> stars
    stars --> render["Remove duplicates and render"]
    render --> write["Write temporary file, then rename"]
    write -->|"ok"| done["Exit 0"]
    write -->|"fails"| dead["Exit 1"]
```

Each box that gets or lists is one `gh api` run. Listings ask for 100 items per page.

## Interface

| Input | Required | Default | Notes |
|---|---|---|---|
| `owner` | No | You | One only, after any flags. Letters, digits, `_` and `-`, not starting with `-` |
| `-o <file>` | No | `bookmarks.html` | Replaced if it exists. The directory must exist |
| `-timeout <duration>` | No | `5m` | Limit for the whole run. Must be positive |
| `gh` on `PATH` | Yes | | Signed in, or given a token in the environment |
| `GH_TOKEN`, `GITHUB_TOKEN` | No | | Read by `gh`, not by the tool. Either one overrides the stored login, `GH_TOKEN` first |

| Exit | Cause |
|---|---|
| 0 | File written, or help printed |
| 1 | `gh` missing, a `gh` call failed or timed out, bad reply, or write failure |
| 2 | Bad flag or argument |

## Assumptions

- **Go 1.26 or later builds it** (`go.mod`). Built here with Go 1.27.5.
- **`gh` supports `api --paginate --slurp`.** Only the help of version 2.108.0 was read. The minimum
  version is not known.
- **Only `github.com` is supported.**
- **No retry in the tool.** What `gh` retries was not checked.
- **Killing `gh` can interrupt a token refresh.** The `gh auth login` help warns that this can lose the
  credential. Keep the deadline generous.
- **The file mode protects macOS and Linux.** Windows does not apply Unix permissions the same way
  (unverified).
- **The module path ends in `/v2`.** A remote `go install` would depend on matching tags, which were
  not checked.

## Continuous integration

`.github/workflows/gh-bookmarks.yaml` checks formatting, runs `make test` and `make build` on Linux,
with the Go cache off. It runs only when `gh-bookmarks/` or the workflow changes, or by hand. Do not
make it a required check, because a pull request that skips it would wait for it. It has not run yet.

## Evidence

All local runs were on 2026-12-31, on macOS with Go 1.27.5.

| Claim | How it was established |
|---|---|
| Builds | `make build` |
| Endpoints, page merging, duplicates, file mode, failure handling, escaping | `make test`, with a fake `gh` function |
| Missing `gh`, its error text, the deadline | `TestRunGH`, with a stand-in `gh` script |
| Linux and Windows code compiles | `go vet` for `linux` and `windows` |
| No module dependencies | `go list -m all` |
| `--slurp`, credential storage, token variables | Help text of `gh` 2.108.0 |
| `users/{name}/repos` returns public repositories | [GitHub REST documentation](https://docs.github.com/en/rest/repos/repos#list-repositories-for-a-user), not a live call |

**Not covered:** any real `gh api` call, older `gh` versions, CI, running on Linux or Windows, browser
import and `govulncheck`.
