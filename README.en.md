# ags

[中文](README.md) | **English**

Multi-account switcher for `agy`: keep several Google accounts in a local pool and point the system Keyring at the one you want. Stock `agy`, used as usual.

> ## ⚠️ v0.10 scope change (read this first)
>
> This release **removes all quota-query capabilities**, along with the reverse proxy, managed (`daemon`) mode, `serve`, the `probe` interceptor and the built-in `login` OAuth flow that depended on them.
>
> Why: all of those had to reach Antigravity's internal endpoints and reuse its OAuth client. The official Additional Terms of Service, section 6, says that plainly (see [Compliance](#compliance)).
>
> **`ags` now makes zero Google API requests.** It only moves credentials around locally.
>
> After upgrading, `ags serve` / `ags daemon` / `ags login` / `ags probe` / `ags usage` will report "unknown command" — that is not a bug. If you need the old features, stay on `v0.9.7`.

## Install

```sh
# One-liner (Linux / macOS)
curl -fsSL https://raw.githubusercontent.com/kylesean/ags/main/install.sh | sh

# Go toolchain
go install github.com/kylesean/ags/cmd/ags@latest

# Prebuilt archives: grab the one for your OS/arch from GitHub Releases (Windows: zip)
```

**Termux (Android)**: the installer detects Termux. Without a desktop Secret Service, `ags` falls back to agy's local credential file `~/.gemini/antigravity-cli/antigravity-oauth-token-unified` (also compatible with legacy `antigravity-oauth-token`; override with `AGY_TOKEN_FILE`).

## Languages

```sh
ags                 # follow LANG / LC_ALL
ags -lang en        # force English
AGS_LANG=ja ags     # force Japanese
```

Anything else falls back to Chinese.

## Quickstart

### 1. Fill the pool (once per account)

Credentials must be issued by the **official client** — `ags` no longer performs logins:

```sh
agy                 # sign in to account A with stock agy (browser consent, as usual)
ags add A           # capture the credentials agy just wrote into the Keyring

agy                 # sign out / sign in to account B inside agy
ags add B
```

Both accounts now live in the local pool; no repeated logins needed.

### 2. Switch accounts day to day

```sh
ags list            # what is in the pool, and which one is current
ags use B           # write B's credentials into the system Keyring
ags                 # or open the picker and press enter on one
```

Restart `agy` afterwards (`/resume` restores an interactive session). To check quota, run `/usage` inside `agy` or `agy -p "/usage"` directly.

## Commands

| Command | Description |
| --- | --- |
| `ags` | Account picker: list the pool → pick one → write the Keyring |
| `ags <agy flags>` | Pass straight through to agy (e.g. `ags --print 'hi'`, `ags -c`) |
| `ags add <name>` | Capture current Keyring credentials into the pool (sign in with stock agy first) |
| `ags list` | List pool accounts |
| `ags status` | Current Keyring identity and pool state |
| `ags use <name>` | Write a pool account into the Keyring (offline) |
| `ags drop <name>` | Remove an account from the pool |

## Common options

```sh
ags -lang en                       # switch language (en / zh / ja)
ags --print 'hi'                   # agy flags pass straight through (also after --)
```

## Compliance

Google Antigravity Additional Terms of Service, section 6:

> Using third party software, tools, or services to access the Service (e.g. using OpenClaw with Antigravity OAuth) is a breach of this Agreement. Such actions may be grounds for suspension or termination of your Antigravity and/or Gemini CLI accounts.

`v0.10` is designed to stay inside that line: **it never uses Antigravity's OAuth to reach any Google endpoint.**

| Action | Network? |
| --- | --- |
| `ags` (picker) / `add` / `list` / `status` / `drop` / `use` | **No** — local pool and system Keyring only |
| `ags <agy flags>` | agy itself goes online (it is the official client) |

The only remaining argument is about multi-account rotation itself; that is no longer something the tool does technically — but at least this tool no longer touches any Google API.

## Notes

- Restart `agy` after every switch (it reads the Keyring once at startup and caches it); resume interactive sessions with `/resume`.
- Expired tokens are written to the Keyring as-is: `agy` is the official client and refreshes them itself. If the refresh token is dead too, sign in again with `agy`, then `ags drop <name>` and `ags add <name>`.
- Pool dir `0700`, credential files `0600`.
- Without a desktop Secret Service, `ags` falls back to agy's local credential file; if a future `agy` release renames its Keyring account again, set `AGY_KEYRING_USER` to override it temporarily.

## Development

```sh
go build ./...
go vet ./...
go test ./...
```

## Credits

The quota-query, reverse-proxy and managed modes came from the earlier design; `v0.10` removes them wholesale because of the terms risk. The historical implementation remains available under the `v0.9.7` tag.
