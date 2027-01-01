# gh-bookmarks design

Why `gh-bookmarks` behaves as it does, for someone changing it.
See also: [how-to](gh-bookmarks-howto.md), [review](gh-bookmarks-review.md), [source](../../gh-bookmarks/).

Written 2026-12-31 against commit `83aafd5`. Established by reading the source; see [Evidence](#evidence).

## Central idea

The tool is a one-shot export. It takes a fresh snapshot of repository lists from GitHub and turns it
into a bookmark file that a browser can import, so the address bar can complete repository names. It
keeps no state between runs except the access token.

The snapshot is the union of two lists:

| List | Selected by | Request |
|---|---|---|
| Owner's repositories | The first argument, or the token's username if there is none | `GET /users/{name}/repos` |
| Starred repositories | Always the token's user; the argument does not change it | `GET /user/starred` |

## Choices

1. **Token in the OS keyring, prompted once.** No token in flags, environment or config files. The
   cost is a separate backend per operating system, and only macOS and Linux have one.
2. **One backend per platform, no fallback.** macOS uses the `login` keychain. Linux uses the kernel
   session keyring (`keyctl`), which needs no desktop secret service but does not outlive the session.
3. **The owner is the only input.** It defaults to you.
4. **Fail on any listing error.** A failed page ends the run before the file is written, so a partial
   list is never written. A file from an earlier run stays in place.
5. **Browser import format, grouped by owner.** Each owner becomes a folder named
   `github.com/<owner>`, so imported bookmarks stay grouped.
6. **`html/template`, not string concatenation.** Repository names and URLs are escaped.

## Order of operations

```mermaid
flowchart TD
    open["Open the keyring"] -->|"fails"| dead["Exit 1"]
    open -->|"ok"| read{"Token read succeeds?"}
    read -->|"yes"| arg{"First argument non-empty?"}
    read -->|"any error"| prompt["Prompt for a token"]
    prompt -->|"stdin is not a terminal"| dead
    prompt -->|"ok"| store["Store it, unchecked"]
    store -->|"fails"| dead2["Exit 2"]
    store --> arg
    arg -->|"yes"| owner["List that owner"]
    arg -->|"no"| who["GET /user for the username"]
    who -->|"ok"| owner
    who -->|"error, ignored"| mine["List GET /user/repos instead"]
    owner -->|"error"| dead
    mine -->|"error"| dead
    owner --> stars["List starred"]
    mine --> stars
    stars -->|"error"| dead
    stars --> write["Write ./bookmarks.html"]
    write -->|"ok or failed"| done["Exit 0"]
```

Both listings request 100 items per page and follow `NextPage` until it is zero.

## Interface

| Input | Required | Read by | Notes |
|---|---|---|---|
| `$1` owner | No | `GetGitHubOrg` | Further arguments are ignored with a warning. There are no flags |
| Token | Yes | Keyring, else a terminal prompt | No environment variable or flag supplies it |
| Working directory | Yes | `createBookmarksHTML` | Receives `bookmarks.html`, replacing any existing file |

| Keyring setting | macOS | Linux |
|---|---|---|
| Backend | Keychain, `login` | `keyctl`, session scope |
| Service or keyring name | `github.com` | `github-token` |
| Item key | `token` | `token` |

| Exit | Cause |
|---|---|
| 0 | Finished, **including** a failure to write or render the file |
| 1 | Keyring would not open, prompt failed, or a listing failed |
| 2 | Token could not be stored, or a Go panic (unsupported OS) |

## Assumptions

- **macOS builds need cgo.** The keychain backend is compiled only with `darwin && cgo`. With
  `CGO_ENABLED=0` no backend is registered and the run should end with `Opening keyring failed`.
- **Only `github.com` is supported.** The client has no setting for another API host.
- **The first run needs a terminal.** The prompt cannot read a pipe.
- **Requests have no deadline.** The context is `context.Background()` and no client timeout is set.
- **The module path ends in `/v2`.** A remote `go install` would depend on matching tags, which were
  not checked.

## Evidence

| Claim | How it was established |
|---|---|
| Control flow, messages, exit paths | Read `gh-bookmarks/*.go` |
| Request paths | Read `go-github` v38.1.0 source |
| Keyring behaviour | Read `99designs/keyring` v1.2.2 source |
| `/users/{name}/repos` returns public repositories | [GitHub REST documentation](https://docs.github.com/en/rest/repos/repos#list-repositories-for-a-user), not a live call |
| Escaping, folder order, duplicates, exit 0 on write failure | Ran a copy of `bookmarks.go` with a stubbed repository type, on macOS with Go 1.27.5 |
