# ags

[中文](README.md) | **English**

Local-only multi-account switcher for `agy` (Google Antigravity CLI): keep accounts issued by stock `agy` in a local pool and switch the system Keyring with one command. Stock `agy`, used as usual.

**Zero network requests**: `ags` never contacts any Google API. It only manages local credentials and the system Keyring.

## Install

```sh
# One-liner (Linux / macOS / Termux)
curl -fsSL https://raw.githubusercontent.com/kylesean/ags/main/install.sh | sh

# Go toolchain
go install github.com/kylesean/ags/cmd/ags@latest

# Prebuilt archives: download from GitHub Releases and place on PATH (Windows: zip)
```

> **Termux (Android)**: the installer detects Termux automatically. Without a desktop Secret Service, `ags` falls back to `~/.gemini/antigravity-cli/antigravity-oauth-token-unified` (also compatible with legacy `antigravity-oauth-token`).

## Quickstart

### 1. Fill the pool (once per account)

Credentials must be issued by stock `agy`. Sign in normally, then capture with `ags add`:

```sh
agy login           # sign in to account A with stock agy
ags add A           # capture the current Keyring credential into the pool

agy logout
agy login           # sign in to account B
ags add B
```

Both accounts are stored locally with `0600` permissions — no repeated browser logins needed.

### 2. Switch accounts day to day

Pick either workflow:

**Direct CLI switch**

```sh
ags list            # list pooled accounts and mark the active one (●)
ags use B           # write account B into the system Keyring
```

**Interactive numbered prompt**

```sh
ags                 # list accounts, type a number or name + Enter to switch (empty Enter cancels)
```

Restart `agy` to apply (`/resume` restores an interactive session). Check quota directly with `agy usage` or `/usage` inside `agy`.

## Commands

| Command | Description |
| --- | --- |
| `ags` | Interactive picker: enter a number or name to write into the Keyring |
| `ags add <name>` | Capture current Keyring credentials into the pool (sign in with stock `agy` first) |
| `ags list` | List pooled accounts and current Keyring identity |
| `ags status` | Show current Keyring details and pool state |
| `ags use <name>` | Write a pooled account into the Keyring (offline) |
| `ags drop <name>` | Remove an account from the pool |
| `ags <agy -flags>` / `ags -- <agy args>` | Pass arguments straight through to stock `agy` (e.g. `ags --print 'hi'`, `ags -- usage`) |

## Options & environment variables

Supports Chinese, English, and Japanese; automatically follows the system locale (unsupported locales fall back to Chinese):

```sh
ags -lang en list           # override language for one call (zh / en / ja)
AGS_LANG=ja ags status      # override language via environment variable
```

| Variable | Description |
| --- | --- |
| `AGS_LANG` | UI language (`zh` / `en` / `ja`); overridden by `-lang` |
| `AGS_DATA_DIR` | Custom pool base directory (defaults to `$XDG_DATA_HOME/ags`) |
| `AGY_KEYRING_USER` | Override the Keyring account slot (defaults to `antigravity-unified`, falling back to `antigravity`) |
| `AGY_TOKEN_FILE` | Override the fallback local token file path when no Secret Service is available |

## Notes

- **Restart `agy` after switching**: `agy` reads the Keyring once at startup and caches it.
- **Expired tokens are written verbatim**: stock `agy` refreshes them itself. If the refresh token is dead too, run `agy login`, then `ags drop <name>` and `ags add <name>`.
- **Permissions & lossless passthrough**: pool dir `0700`, credential files `0600`; `v0.10.2+` preserves the raw credential JSON and its original Keyring slot verbatim on round-trip.
- **Upgrading `agy` to `1.6.1+`**: if `antigravity-unified` already exists and you try to switch to an older non-unified pool entry, `ags` refuses rather than letting the switch be silently shadowed — sign in with the new `agy`, then `ags drop` + `ags add` to refresh it.

## Compliance

Google Antigravity Additional Terms of Service, section 6:

> Using third party software, tools, or services to access the Service (e.g. using OpenClaw with Antigravity OAuth) is a breach of this Agreement. Such actions may be grounds for suspension or termination of your Antigravity and/or Gemini CLI accounts.

| Action | Network access |
| --- | --- |
| `ags` / `add` / `list` / `status` / `use` / `drop` | **No** — local pool and system Keyring only |
| `ags <agy args>` / `ags -- <agy args>` | Handled directly by stock `agy` |

<details>
<summary>Upgrading from v0.9.x (v0.10 scope change)</summary>

Starting in `v0.10.0`, quota queries (`usage`), reverse proxy / managed mode (`daemon`, `serve`), the `probe` interceptor, and built-in OAuth (`login`) were removed due to the terms risk above. Running those old commands will report "unknown command" — this is intentional. The historical implementation remains under the `v0.9.7` tag.

</details>

## Development

```sh
go build ./...
go vet ./...
go test -race ./...
```
