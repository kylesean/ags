package i18n

// enCatalog is the English copy.
//
// Placeholders must match the zh table exactly (TestPlaceholdersMatch).
// Line widths are free to differ — layout adapts via internal/term.
var enCatalog = map[string]string{
	// ---- top level ----
	"cli.usage": `ags — multi-account switcher for agy (local only: no Google API requests)

Usage:
  ags                  account picker: write one pool account into the Keyring
  ags <agy flags>      pass straight through to agy (e.g. ags --print 'hi')
  ags <command> [args] run a subcommand

Commands:
  add      capture the current Keyring credentials into the pool (sign in with stock agy first)
  list     list pool accounts
  status   show the current Keyring identity and pool state
  drop     remove an account from the pool
  use      write a pool account into the Keyring (offline: no quota check, no refresh)
  usage    parse agy -p "/usage" JSON output (offline)

Quota (the official client asks; ags only renders):
  agy -p "/usage" --output-format json | ags usage
  agy -p "/usage" --output-format json > u.json && ags usage -file u.json

Run "<command> -h" for per-command flags.
`,
	"cli.unknownCmd": "unknown command %q\n\n%s",
	"cli.error":      "ags: %s",

	// ---- common ----
	"common.yes":          "yes",
	"common.no":           "no",
	"common.present":      "present",
	"common.absent":       "absent",
	"common.dash":         "-",
	"common.expiredAt":    "expired (%s)",
	"common.inDurationAt": "in %s (%s)",
	"common.warning":      "warning",

	// ---- columns ----
	"col.name":    "name",
	"col.email":   "email",
	"col.expiry":  "token expires",
	"col.refresh": "refresh",
	"col.current": "current",

	// ---- add ----
	"add.usage":     "usage: ags add <name>",
	"add.exists":    "pool already has %q; run ags drop %s first to replace it",
	"add.readFail":  "failed to read current credentials: %w",
	"add.emailChk":  "failed to check whether the email is already pooled: %w",
	"add.emailDup":  "email %s already exists (account %s); use a different Google account, or run ags drop %s first",
	"add.captured":  "captured → %s",
	"add.noRefresh": "no refresh_token; automatic renewal will not work",
	"add.stored":    "stored",

	// ---- login ----

	// ---- list ----
	"list.noArgs":            "list takes no arguments",
	"list.empty":             "the pool is empty (%s)",
	"list.emptyHint":         "usage: sign in with agy first, then run ags add <name>",
	"list.keyring":           "keyring current: %s",
	"list.keyringUnreadable": "keyring current: (unreadable or not signed in)",

	// ---- status ----
	"status.noArgs":      "status takes no arguments",
	"status.keyringHdr":  "== keyring identity ==",
	"status.readFail":    "read failed: %v",
	"status.email":       "email",
	"status.auth":        "auth",
	"status.expiry":      "token expires",
	"status.refresh":     "refresh",
	"status.poolHdr":     "== account pool ==",
	"status.poolEmpty":   "(empty)",
	"status.accountLine": "  %s %s  token expires %s%s",
	"status.poolDir":     "pool directory: %s",
	"status.selectionMismatch": "note: at %s ags wrote %s (%s) into the keyring; " +
		"the keyring now holds %s. To use %s, run ags use %s and restart agy",

	// ---- drop ----
	"drop.usage":   "usage: ags drop <name>",
	"drop.deleted": "deleted %s",

	// ---- use ----
	"use.usage":    "usage: ags use [--force] <name>",
	"use.noToken":  "account %s has no usable token and no refresh_token",
	"use.switched": "switched keyring → %s (%s)",
	"use.restart":  "restart agy to apply (run /resume in an interactive session)",

	// ---- usage ----
	"usage.account":       "Account: %s",
	"usage.noGroups":      "no quota groups found (upstream may have changed the API, or the UA is stale)",
	"usage.parseSource":   "source: %s (official agy output, parsed locally)",
	"usage.parseStdin":    "stdin",
	"usage.noStdin":       "no input: pipe agy output in, or use -file.\n  e.g. agy -p \"/usage\" --output-format json | ags usage",
	"usage.parseFail":     "failed to parse agy output: %w",
	"usage.parseEmpty":    "no quota groups in input: make sure this is the output of agy -p \"/usage\" --output-format json",
	"usage.parseReadFail": "failed to read input: %w",
	"usage.window5h":      "Five Hour Limit Remaining",
	"usage.windowWeekly":  "Weekly Limit Remaining",
	"usage.available":     "Quota available",
	"usage.unknown":       "Quota unknown",
	"usage.refreshesIn":   "Refreshes in %s",
	"usage.refreshesSoon": "Refreshes soon",

	// Duration fragments. English pluralises, so keep the "s" form and let
	// the odd "1 hours" through: it is a countdown, not prose.
	"usage.durDaysHours": "%dd %dh",
	"usage.durDays":      "%dd",
	"usage.durHoursMins": "%dh %dm",
	"usage.durHours":     "%dh",
	"usage.durMins":      "%dm",

	// ---- tui ----
	"tui.pickHdr":     "pick the account to switch to:",
	"tui.pickPrompt":  "enter a number or account name (empty line cancels): ",
	"tui.empty":       "the pool is empty: sign in with stock agy first, then run ags add <name>",
	"tui.cancelled":   "cancelled",
	"tui.badChoice":   "invalid choice: %s",
	"tui.agyNotFound": "agy not found; install it and add it to PATH: %w",

	// ---- pool / keyring ----
	"pool.syncFail":        "failed to sync account %s into Keyring: %w",
	"pool.loadFail":        "failed to load account to switch to %q: %w",
	"pool.identityChanged": "account %s identity changed; refusing to write Keyring",
	"pool.noCredentials":   "account %s has no credentials that can be written",

	// ---- serve / daemon ----

	// ---- probe ----

	// ---- flag help ----
	"flag.account":      "only query the given account",
	"flag.upstream":     "CloudCode upstream base URL",
	"flag.usageTimeout": "per-account quota query timeout",
	"flag.compact":      "single-line compact output (for scripts/pipes)",
	"flag.parseFile":    "with -parse: read from a file; empty or - reads stdin",

	// ---- quota ----
	// ---- keys missed earlier (caught by TestAllUsedKeysExist) ----
	"usage.noArgs": "usage takes no positional arguments",
	// ---- low-level errors (the ones users may need to act on) ----
	"keyring.noEntry":         "no service=%s / username=%s entry in keyring (not signed in to agy yet?)",
	"keyring.readFail":        "failed to read keyring: %w",
	"keyring.badJSON":         "credentials are not valid JSON: %w",
	"keyring.idTokenSegments": "id_token has %d segments, expected 3",
	"keyring.nilSecret":       "credential is nil",
	"keyring.marshalFail":     "failed to serialize credential: %v",
	"keyring.writeFail":       "failed to write keyring: %v",
	"keyring.emptyEntry":      "keyring entry is empty",
	"keyring.tokensEmpty":     "credential has neither access_token nor refresh_token",
	"keyring.noIDToken":       "credential has no id_token (agy writes its own format without one)",
	"keyring.noEmail":         "credential has neither an id_token email claim nor id_token_email",
	"keyring.decodeFail":      "failed to decode id_token payload: %v",
	"keyring.claimsFail":      "failed to parse id_token claims: %v",
	"serve.modelsLoaded":      "model mapping loaded",
}
