# gh-bookmarks review

Functional defects in `gh-bookmarks`, with evidence and a fix order.
See also: [design](gh-bookmarks-design.md), [how-to](gh-bookmarks-howto.md), [source](../../gh-bookmarks/).

> **Status (updated 2026-12-31): all ten findings are addressed** by a rewrite. They were checked with local tests and stand-ins, not against real
> GitHub, Keychain or Linux keyring. See [Verified after the fix](#verified-after-the-fix). The
> findings below describe commit `83aafd5`, not the current code.

Written 2026-12-31 against commit `83aafd5`. The tool was not run and not built. This is not a
security review.

## Findings

| ID | Severity | Finding | Evidence | Fix |
|---|---|---|---|---|
| H1 | High | Only public repositories are listed for the owner | Source and GitHub documentation | `/user/repos` for you, `/orgs/{org}/repos` for organizations. Other users stay public only |
| H2 | High | A bad token is stored and cannot be replaced from the tool | Source | Token checked before it is stored; new prompt on 401; `-reset-token` |
| M1 | Medium | Any token read error leads to a prompt and an overwrite | Source | Prompts only when no token is stored; other read errors end the run |
| M2 | Medium | A failed username lookup silently changes what is exported | Source | A failed username lookup ends the run |
| M3 | Medium | A failed write exits 0 | Stubbed run | Exit 1; the file is replaced in one step, so an older one survives |
| M4 | Medium | Owned and starred repositories are duplicated | Source and stubbed run | Each full name kept once |
| L1 | Low | Flags are treated as owner names | Source | Parsed with `flag` first; extra arguments are an error |
| L2 | Low | Unsupported builds fail without a useful message | Source | Explicit unsupported-platform error; store errors are shown; no cgo needed |
| L3 | Low | No request timeout or retry | Source | `-timeout` per request, default 30s. No retry |
| L4 | Low | No tests, CI or usage instructions | Repository listing | Tests, `Makefile`, usage in the README, new CI workflow (not yet run) |

"Stubbed run" means a copy of `bookmarks.go` compiled with a stand-in repository type. It shows how
the generator behaves and nothing about GitHub or the keyring.

### H1 Only public repositories are listed for the owner

`GetOrgRepositories` always has a username or the argument, so `go-github` requests
`/users/{name}/repos`. GitHub documents that endpoint as listing
[public repositories](https://docs.github.com/en/rest/repos/repos#list-repositories-for-a-user).
Your own private repositories are left out with no warning. Organization repositories are documented
under a different endpoint, `/orgs/{org}/repos`. Not observed live.

Fix: use `/user/repos` with an owner affiliation for yourself, and `ListByOrg` for organizations.

### H2 A bad token is stored and cannot be replaced from the tool

The token is written to the keyring before any request uses it. An empty value is not rejected. Later
runs read it successfully, so they never prompt again, and each listing fails. `deleteToken` exists
in `token.go` but nothing calls it.

Fix: validate with `GET /user` before storing, and on 401 delete and prompt again, or add a reset flag.

### M1 Any token read error leads to a prompt and an overwrite

`main` treats every error from `readGitHubToken` as "no token", then stores what is typed. The prompt
says "not found" whatever happened. On macOS the keyring library also returns "not found" when a query
fails with no results, so a locked keychain or a denied prompt may look like a first run (unverified).

Fix: prompt only for `keyring.ErrKeyNotFound`; report other errors and exit.

### M2 A failed username lookup silently changes what is exported

`GetGitHubOrg` discards the error from `GetGitHubUsername`. The empty name makes `go-github` request
`/user/repos`, which covers every repository you have explicit access to, including private and
organization ones. A transient error therefore produces a different file and still exits 0.

Fix: return the error.

### M3 A failed write exits 0

`createBookmarksHTML` prints the error and returns nothing. In the stubbed run, from a read-only
directory, it printed `Error writing HTML file: ... permission denied` and exited 0. A script cannot
detect the failure, and an older file may be taken for the new one. A template error is handled the
same way.

Fix: return the error to `main` and exit non-zero.

### M4 Owned and starred repositories are duplicated

`main` appends the two lists and the generator does not remove repeats. In the stubbed run, a
repository passed twice appeared twice.

Fix: keep the first entry for each `FullName`.

### L1 Flags are treated as owner names

`os.Args[1]` is used unchecked, so `--help` becomes a request for an owner called `--help`, after any
token prompt.

Fix: parse arguments with `flag` before touching the keyring.

### L2 Unsupported builds fail without a useful message

The keyring is set up only in `token_darwin.go` and `token_linux.go`. Elsewhere it stays `nil` and the
first read should panic. A macOS build without cgo, or a Linux host that blocks `keyctl`, gets
`Opening keyring failed` with the underlying error discarded. Not observed.

Fix: log the error, and fail with an explicit "unsupported platform" message.

### L3 No request timeout or retry

A stalled connection can hang the run, and one failed page discards all the work.

Fix: add a context deadline. Retry can wait.

### L4 No tests, CI or usage instructions

The directory has no `_test.go` file, the only workflow covers another tool, and the tool's README
does not say how to build or run it, although the root README says it should.

## Fix order

The order proposed for commit `83aafd5`, kept as the record.

1. **H1**, because a successful run currently gives an incomplete result for the tool's main use.
2. **H2 and M1** together. Both are in the token path, and M1 done alone leaves no way to re-prompt.
3. **M2 and M3**, small changes that stop failures looking like success.
4. **M4**, then L1 to L3.
5. **L4** alongside H1, so that the fixes have tests.

## Not covered

No build, `go vet`, `go test`, live GitHub request, keyring operation, Linux run or browser import.
Security and dependency advisories are outside this review.

That describes the original review. What was checked later is below.

## Verified after the fix

Run on 2026-12-31, on macOS with Go 1.27.5.

| Check | Result | Covers |
|---|---|---|
| `make build` | Passed | Build |
| `CGO_ENABLED=0 go build` | Passed | L2 |
| `make test`: `go test` on macOS, `go vet` for `darwin` and `linux` | Passed | All tests below |
| `go vet` for `windows/amd64` | Passed | L2, compile only |
| `TestOwnerEndpoint`, `TestRunWritesOwnAndStarred` (fake GitHub) | Passed | H1, M4, pagination, file mode 0600 |
| `TestTokens` (fake GitHub, in-memory store) | Passed | H2, M1 |
| `TestKeychainStore`, `TestKeychainErrors` (stand-in for `security`) | Passed | M1, token not in arguments |
| `TestWriteError`, `TestFailureLeavesOldFile` | Passed | M3 |
| `TestUserLookupFailure` (fake GitHub) | Passed | M2, no file written |
| `TestTimeout` | Passed | L3 |
| `TestParseArgs`, `TestEscaping` | Passed | L1, escaping |
| `gh-bookmarks --help`; two arguments, unknown flag, bad owner, zero timeout | Exit 0; exit 2 each | L1 |
| `security find-generic-password` for a nonexistent item | Exit 44 | The "no token" case on macOS |
| `actionlint` on the workflows | Passed | L4 |

M2 is covered by `TestUserLookupFailure`.

**Not covered:** any real GitHub request, including the token permissions; real Keychain read or
write, including `security -i`; the Linux keyring test, which was only vetted; CI itself; upgrading
with a token stored by the old version; browser import; and `govulncheck`.

### Trade-off introduced by the fix

On macOS the token is now stored with `/usr/bin/security`, so other programs running as the same user
can read it with that command without a prompt. See the
[design](gh-bookmarks-design.md#the-macos-trade-off).

Keep this on internal versions until a human has reviewed and verified it.

_Created using Anthropic Claude._
