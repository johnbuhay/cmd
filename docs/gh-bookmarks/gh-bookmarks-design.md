# gh-bookmarks design

Why `gh-bookmarks` behaves as it does, for someone changing it.
See also: [how-to](gh-bookmarks-howto.md), [review](gh-bookmarks-review.md), [source](../../gh-bookmarks/).

Keep this on internal versions until a human has reviewed and verified it.

_Created using Anthropic Claude._

Written 2026-12-31 against commit `83aafd5`. Updated the same day for the rewrite that fixes the
[review findings](gh-bookmarks-review.md), which was not yet committed at the time of writing. See
[Evidence](#evidence) for what was run.

## Central idea

The tool is a one-shot export. It takes a fresh snapshot of repository lists from GitHub and turns it
into a bookmark file that a browser can import, so the address bar can complete repository names. It
keeps no state between runs except the access token.

The snapshot is two lists, merged, with each repository kept once:

| List | Selected by | Request |
|---|---|---|
| Your repositories | No owner, or your own username (any case) | `GET /user/repos?affiliation=owner` |
| An organization's repositories | An owner that GitHub reports as `Organization` | `GET /orgs/{org}/repos` |
| Another user's repositories | Any other owner | `GET /users/{name}/repos` (public only) |
| Starred repositories | Always the token's user; the owner does not change it | `GET /user/starred` |

For an owner other than you, `GET /users/{name}` comes first, to find the kind of account.

## Choices

1. **Two dependencies.** `golang.org/x/term` reads the token without echo, and `golang.org/x/sys`
   reaches the Linux keyring. The GitHub calls use `net/http`. This replaced a module list of 17
   (`go-github` v38, `99designs/keyring`, `oauth2`, `x/crypto` and indirect modules). The cost is that
   the tool owns its pagination, error decoding and platform token storage.
2. **One token store per platform, no fallback.** macOS runs `/usr/bin/security`, so this code needs
   no cgo. Linux uses the kernel session keyring, which needs no desktop secret service but does not
   outlive the session. Other platforms get an explicit error.
3. **Check the token before storing it.** A typed token is saved only after `GET /user` accepts it. A
   stored token that gets a 401 leads to a new prompt, and `-reset-token` forces one.
4. **Prompt only when there is no token.** A store that cannot be read ends the run, so that a stored
   token is not overwritten by mistake.
5. **Never put the token in arguments.** On macOS it goes to `security -i` on standard input, and is
   read back, because `security -i` can exit 0 when its command fails. Characters outside
   `A-Za-z0-9_.=-` are rejected first, so a token cannot change that command.
6. **Do not send the token elsewhere.** A next-page link outside the API base URL ends the run.
7. **All or nothing.** Any listing failure ends the run before writing. The file is written to a
   temporary file in the same directory and renamed into place, with mode 0600 because it can name
   private repositories.
8. **Browser import format, grouped by owner.** Each owner becomes a folder named
   `github.com/<owner>`.
9. **`html/template`, not string concatenation.** Repository names and URLs are escaped.

### The macOS trade-off

The tool stores the token with `security`, so other programs running as the same user can read it with
that command without a prompt. That is the price of using no Keychain library and no cgo.

## Order of operations

Any failure not drawn ends the run with exit 1.

```mermaid
flowchart TD
    args{"Arguments valid?"} -->|"no"| usage["Exit 2"]
    args -->|"--help"| help["Exit 0"]
    args -->|"yes"| open{"Platform supported?"}
    open -->|"no"| dead["Exit 1"]
    open -->|"yes"| reset{"-reset-token?"}
    reset -->|"yes"| prompt["Prompt for a token"]
    reset -->|"no"| load{"Load stored token"}
    load -->|"none stored"| prompt
    load -->|"store unreadable"| dead
    load -->|"found"| check{"GET /user"}
    check -->|"401"| prompt
    check -->|"other error"| dead
    check -->|"ok"| owner{"Owner empty or your login?"}
    prompt -->|"no terminal or bad format"| dead
    prompt -->|"ok"| verify{"GET /user"}
    verify -->|"error"| dead
    verify -->|"ok"| save["Store the token"]
    save -->|"fails"| dead
    save --> owner
    owner -->|"yes"| mine["GET /user/repos"]
    owner -->|"no"| kind["GET /users/owner"]
    kind -->|"Organization"| org["GET /orgs/owner/repos"]
    kind -->|"otherwise"| user["GET /users/owner/repos"]
    mine --> stars["GET /user/starred"]
    org --> stars
    user --> stars
    stars --> render["Remove duplicates and render"]
    render --> write["Write temporary file, then rename"]
    write -->|"ok"| done["Exit 0"]
    write -->|"fails"| dead
```

Listings request 100 items per page and follow the `rel="next"` link until there is none.

## Interface

| Input | Required | Default | Notes |
|---|---|---|---|
| `owner` | No | You | One only, after any flags. Letters, digits, `_` and `-`, not starting with `-` |
| `-o <file>` | No | `bookmarks.html` | Replaced if it exists. The directory must exist |
| `-reset-token` | No | Off | Prompts and replaces the stored token, only if GitHub accepts the new one |
| `-timeout <duration>` | No | `30s` | Limit for each request, not for the whole run. Must be positive |
| Token | Yes | Stored token | Typed at a terminal prompt. No flag or environment variable supplies it |

| Token storage | macOS | Linux |
|---|---|---|
| Where | Default Keychain | Session keyring, key type `user` |
| Name | Service `github.com`, account `token` | Description `gh-bookmarks:token` |

| Exit | Cause |
|---|---|
| 0 | File written, or help printed |
| 1 | Unsupported platform, token problem, GitHub request failure or write failure |
| 2 | Bad flag or argument |

## Assumptions

- **Go 1.26 or later builds it** (`go.mod`). Built here with Go 1.27.5.
- **macOS has `/usr/bin/security`.** The path is fixed.
- **`security` exits 44 for a missing item.** Any other failure is treated as an unreadable store.
- **Only `github.com` is supported.** No flag or setting changes the API base URL.
- **The first run needs a terminal.** The prompt cannot read a pipe.
- **No retry.** One failed request ends the run.
- **Upgrading from the old version.** On Linux the key description changed, so an old token may not
  be found, and one new prompt is expected. On macOS the old item uses the same service and account,
  so it should be readable, though macOS may ask for permission. Both are unverified.
- **The module path ends in `/v2`.** A remote `go install` would depend on matching tags, which were
  not checked.

## Continuous integration

`.github/workflows/gh-bookmarks.yaml` checks formatting, runs `make test` and `make build` on Linux.
It runs only when `gh-bookmarks/` or the workflow changes, or by hand. Do not make it a required
check, because a pull request that skips it would wait for it. It has not run yet.

## Evidence

All local runs were on 2026-12-31, on macOS with Go 1.27.5.

| Claim | How it was established |
|---|---|
| Builds, including with `CGO_ENABLED=0` | `make build` and `go build` |
| Owner endpoints, pagination, duplicates, file mode, token flow, timeout, escaping | `make test`, against a fake GitHub server |
| macOS token store | Tests with a stand-in for `security`, not the real command |
| Linux and Windows code compiles | `go vet` for `linux` and `windows/amd64` |
| `security` exit 44 for a missing item | `security find-generic-password` for a nonexistent item |
| Two dependencies | `go list -m all` |
| `/users/{name}/repos` returns public repositories | [GitHub REST documentation](https://docs.github.com/en/rest/repos/repos#list-repositories-for-a-user), not a live call |
| `security -i` exit behaviour, who can read the item | Source comments and how the item is created; not tested |

**Not covered:** any real GitHub request, real Keychain read or write, the Linux keyring test, CI,
browser import and `govulncheck`.
