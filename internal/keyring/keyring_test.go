package keyring

import (
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	kr "github.com/zalando/go-keyring"

	"github.com/kylesean/ags/internal/i18n"
)

// stubKeyring 替换 keyring 读写 seam，测试结束自动还原。传 nil 表示不替换该项。
func stubKeyring(t *testing.T, get func(string, string) (string, error), set func(string, string, string) error) {
	t.Helper()
	oldGet, oldSet := getSecret, setSecret
	t.Cleanup(func() { getSecret, setSecret = oldGet, oldSet })
	if get != nil {
		getSecret = get
	}
	if set != nil {
		setSecret = set
	}
}

// tempTokenFile 把降级路径指向临时文件，隔离真实的 ~/.gemini 凭据。
func tempTokenFile(t *testing.T) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "antigravity-oauth-token")
	t.Setenv("AGY_TOKEN_FILE", p)
	return p
}

func TestRawFallsBackToTokenFileWhenBackendUnavailable(t *testing.T) {
	p := tempTokenFile(t)
	const raw = `{"token":{"access_token":"at","refresh_token":"rt"}}`
	if err := os.WriteFile(p, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	stubKeyring(t, func(string, string) (string, error) { return "", errors.New("dbus 不可达") }, nil)

	got, err := Raw()
	if err != nil {
		t.Fatalf("Raw: %v", err)
	}
	if got != raw {
		t.Errorf("Raw = %q, want %q", got, raw)
	}
}

// 后端可达但无条目：不得降级读文件（避免读到与 keyring 不一致的陈旧凭据）。
func TestRawDoesNotFallBackOnErrNotFound(t *testing.T) {
	p := tempTokenFile(t)
	if err := os.WriteFile(p, []byte(`{"token":{"access_token":"from-file"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	stubKeyring(t, func(string, string) (string, error) { return "", kr.ErrNotFound }, nil)

	got, err := Raw()
	if err == nil {
		t.Fatal("ErrNotFound 时应当报错")
	}
	// 断言「提到了 keyring 且指向缺少条目」，不绑定具体语言。
	if !strings.Contains(strings.ToLower(err.Error()), "keyring") {
		t.Fatalf("err = %v，应说明 keyring 里没有条目", err)
	}
	if got != "" {
		t.Errorf("Raw = %q, want 空（不应回落到文件）", got)
	}
}

// 后端可达但条目为空：同样不降级。
func TestRawDoesNotFallBackOnEmptyEntry(t *testing.T) {
	p := tempTokenFile(t)
	if err := os.WriteFile(p, []byte(`{"token":{"access_token":"from-file"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	stubKeyring(t, func(string, string) (string, error) { return "   ", nil }, nil)

	_, err := Raw()
	if want := i18n.Tr("keyring.emptyEntry"); err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("err = %v, want 提及 %q", err, want)
	}
}

func TestKeyringReachable(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"命中条目", nil, true},
		{"条目不存在", kr.ErrNotFound, true},
		{"后端不可达", errors.New("dial unix: no such file"), false},
	}
	for _, c := range cases {
		stubKeyring(t, func(string, string) (string, error) { return "", c.err }, nil)
		if got := keyringReachable(); got != c.want {
			t.Errorf("%s: keyringReachable() = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestRawPrefersKeyringOverTokenFile(t *testing.T) {
	p := tempTokenFile(t)
	if err := os.WriteFile(p, []byte(`{"token":{"access_token":"from-file"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	stubKeyring(t, func(string, string) (string, error) {
		return `{"token":{"access_token":"from-keyring"}}`, nil
	}, nil)

	got, err := Raw()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "from-keyring") {
		t.Errorf("Raw = %q，keyring 可用时应以 keyring 为准", got)
	}
}

func TestRawErrorsWhenBothSourcesMissing(t *testing.T) {
	tempTokenFile(t) // 文件不存在
	stubKeyring(t, func(string, string) (string, error) { return "", kr.ErrNotFound }, nil)

	_, err := Raw()
	if err == nil {
		t.Fatal("两个来源都缺失时应当报错")
	}
	if !strings.Contains(strings.ToLower(err.Error()), "keyring") {
		t.Fatalf("err = %v，应说明 keyring 里没有条目", err)
	}
}

func TestStoreFallsBackToTokenFileWhenBackendUnavailable(t *testing.T) {
	p := tempTokenFile(t)
	unavailable := func() error { return errors.New("dbus 不可达") }
	stubKeyring(t,
		func(string, string) (string, error) { return "", unavailable() },
		func(string, string, string) error { return unavailable() })

	sec := &Secret{
		Token:      Token{AccessToken: "at", RefreshToken: "rt", TokenType: "Bearer"},
		AuthMethod: "consumer", IDToken: "h.p.s",
	}
	if err := Store(sec); err != nil {
		t.Fatalf("Store: %v", err)
	}
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("token 文件未写入: %v", err)
	}
	got, err := Parse(string(data))
	if err != nil {
		t.Fatalf("落盘 JSON 非法: %v", err)
	}
	if got.Token.AccessToken != "at" || got.Token.RefreshToken != "rt" || got.IDToken != "h.p.s" {
		t.Errorf("落盘凭据 = %+v", got)
	}
	// Windows 不支持 POSIX 权限位。
	if runtime.GOOS != "windows" {
		fi, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		if perm := fi.Mode().Perm(); perm != 0o600 {
			t.Errorf("token 文件权限 = %o, want 600", perm)
		}
	}
}

// 后端可达却写失败：必须如实报错，不得降级写文件，
// 否则 agy 仍读 keyring，切换会静默失效。
func TestStoreDoesNotFallBackWhenBackendReachable(t *testing.T) {
	p := tempTokenFile(t)
	stubKeyring(t,
		func(string, string) (string, error) { return "", kr.ErrNotFound }, // 后端可达
		func(string, string, string) error { return errors.New("collection locked") })

	err := Store(&Secret{Token: Token{AccessToken: "at"}})
	if err == nil {
		t.Fatal("后端可达时写失败应报错")
	}
	if _, statErr := os.Stat(p); !os.IsNotExist(statErr) {
		t.Errorf("后端可达时不应写文件, stat err = %v", statErr)
	}
}

func TestStorePrefersKeyringOverTokenFile(t *testing.T) {
	p := tempTokenFile(t)
	called := false
	stubKeyring(t,
		func(string, string) (string, error) { return "", kr.ErrNotFound },
		func(string, string, string) error { called = true; return nil })

	if err := Store(&Secret{Token: Token{AccessToken: "at"}}); err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Error("keyring 可用时应写 keyring")
	}
	if _, err := os.Stat(p); !os.IsNotExist(err) {
		t.Errorf("keyring 成功时不应写文件, stat err = %v", err)
	}
}

func TestStoreRawRoundTripViaTokenFile(t *testing.T) {
	tempTokenFile(t)
	unavailable := func() error { return errors.New("dbus 不可达") }
	stubKeyring(t,
		func(string, string) (string, error) { return "", unavailable() },
		func(string, string, string) error { return unavailable() })

	sec := &Secret{
		Token:      Token{AccessToken: "at", RefreshToken: "rt", TokenType: "Bearer"},
		AuthMethod: "consumer", IDToken: "h.p.s",
	}
	if err := Store(sec); err != nil {
		t.Fatal(err)
	}
	raw, err := Raw()
	if err != nil {
		t.Fatal(err)
	}
	got, err := Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if got.Token.AccessToken != "at" || got.IDToken != "h.p.s" {
		t.Errorf("往返 = %+v", got)
	}
}

func TestFallbackPathHonorsEnvAndHome(t *testing.T) {
	t.Setenv("AGY_TOKEN_FILE", "/custom/token")
	if got := fallbackPath(); got != "/custom/token" {
		t.Errorf("fallbackPath = %q, want /custom/token", got)
	}

	t.Setenv("AGY_TOKEN_FILE", "")
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home) // Windows 的 os.UserHomeDir 读 USERPROFILE
	want := filepath.Join(home, ".gemini", "antigravity-cli", "antigravity-oauth-token-unified")
	if got := fallbackPath(); got != want {
		t.Errorf("fallbackPath = %q, want %q", got, want)
	}
	paths := fallbackPaths()
	if len(paths) != 2 || paths[0] != want {
		t.Errorf("fallbackPaths = %v, want unified then legacy", paths)
	}
	if legacy := filepath.Join(home, ".gemini", "antigravity-cli", "antigravity-oauth-token"); paths[1] != legacy {
		t.Errorf("legacy fallback = %q, want %q", paths[1], legacy)
	}
}

func TestWriteFallbackPathSelectsByFormatAndExistingFile(t *testing.T) {
	t.Setenv("AGY_TOKEN_FILE", "")
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	base := filepath.Join(home, ".gemini", "antigravity-cli")
	unified := filepath.Join(base, unifiedTokenFile)
	legacy := filepath.Join(base, legacyTokenFile)

	if got := writeFallbackPath(true); got != unified {
		t.Errorf("unified write path = %q, want %q", got, unified)
	}
	if got := writeFallbackPath(false); got != legacy {
		t.Errorf("legacy write path = %q, want %q", got, legacy)
	}
	if err := os.MkdirAll(base, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacy, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := writeFallbackPath(false); got != legacy {
		t.Errorf("existing legacy write path = %q, want %q", got, legacy)
	}
	if got := writeFallbackPath(true); got != unified {
		t.Errorf("unified must not write to legacy file: got %q", got)
	}
	// unified 文件已存在时，legacy 写入也不得误覆盖 unified 文件。
	if err := os.WriteFile(unified, []byte(`{"unified":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := writeFallbackPath(false); got != legacy {
		t.Errorf("legacy must not overwrite unified file: got %q, want %q", got, legacy)
	}
	t.Setenv("AGY_TOKEN_FILE", "/custom/token")
	if got := writeFallbackPath(true); got != "/custom/token" {
		t.Errorf("AGY_TOKEN_FILE override = %q", got)
	}
}

func TestReadFallbackPrefersUnifiedAndFallsBackToLegacy(t *testing.T) {
	t.Setenv("AGY_TOKEN_FILE", "")
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	base := filepath.Join(home, ".gemini", "antigravity-cli")
	if err := os.MkdirAll(base, 0o700); err != nil {
		t.Fatal(err)
	}
	unified := filepath.Join(base, unifiedTokenFile)
	legacy := filepath.Join(base, legacyTokenFile)

	stubKeyring(t, func(string, string) (string, error) { return "", errors.New("dbus 不可达") }, nil)

	const legacyRaw = `{"token":{"access_token":"old","refresh_token":"rt"}}`
	if err := os.WriteFile(legacy, []byte(legacyRaw), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := Raw()
	if err != nil {
		t.Fatalf("Raw(legacy only): %v", err)
	}
	if got != legacyRaw {
		t.Errorf("Raw(legacy only) = %q, want %q", got, legacyRaw)
	}

	// unified 文件为空白时应继续回落 legacy。
	if err := os.WriteFile(unified, []byte("   \n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err = Raw()
	if err != nil {
		t.Fatalf("Raw(blank unified): %v", err)
	}
	if got != legacyRaw {
		t.Errorf("Raw(blank unified) = %q, want %q", got, legacyRaw)
	}

	// 两者均非空时优先 unified。
	const unifiedRaw = `{"token":{"access_token":"new","refresh_token":"rt"},"unified":true}`
	if err := os.WriteFile(unified, []byte(unifiedRaw), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err = Raw()
	if err != nil {
		t.Fatalf("Raw(both): %v", err)
	}
	if got != unifiedRaw {
		t.Errorf("Raw(both) = %q, want %q", got, unifiedRaw)
	}
}

// makeJWT 造一个只有 header+payload+假签名的 JWT，payload 是合法 claims。
func makeJWT(payload string) string {
	enc := func(s string) string {
		return base64.RawURLEncoding.EncodeToString([]byte(s))
	}
	return strings.Join([]string{
		enc(`{"alg":"RS256","typ":"JWT"}`),
		enc(payload),
		"signature",
	}, ".")
}

func TestDecodeJWTEmailAndAudience(t *testing.T) {
	payload := `{"email":"me@example.com","sub":"123","aud":"999.apps.googleusercontent.com"}`
	c, err := decodeJWT(makeJWT(payload))
	if err != nil {
		t.Fatalf("decodeJWT: %v", err)
	}
	if c.Email != "me@example.com" {
		t.Errorf("Email = %q", c.Email)
	}
	if got := c.Audience(); got != "999.apps.googleusercontent.com" {
		t.Errorf("Audience = %q", got)
	}
}

func TestAudienceAcceptsArrayForm(t *testing.T) {
	// Google 有时把 aud 下发成数组。
	c := &Claims{Aud: []byte(`["first.apps.googleusercontent.com","second"]`)}
	if got := c.Audience(); got != "first.apps.googleusercontent.com" {
		t.Errorf("Audience = %q", got)
	}
}

func TestDecodeJWTRejectsGarbage(t *testing.T) {
	bad := []string{
		"",
		"onlyonesegment",
		"a.b",                 // payload 不是 base64
		"a.!!!notbase64!!!.c", // 非法字符
		"a." + base64.RawURLEncoding.EncodeToString([]byte("{bad json")) + ".c",
	}
	for _, tok := range bad {
		if _, err := decodeJWT(tok); err == nil {
			t.Errorf("decodeJWT(%q) 应当报错", tok)
		}
	}
}

func TestParseRejectsEmptyTokens(t *testing.T) {
	if _, err := Parse(`{"token":{},"id_token":"x"}`); err == nil {
		t.Error("access_token 与 refresh_token 均为空时应当报错")
	}
	if _, err := Parse(`not json`); err == nil {
		t.Error("非法 JSON 应当报错")
	}
}

func TestParseAcceptsFullSecret(t *testing.T) {
	raw := `{
		"token": {
			"access_token": "at",
			"token_type": "Bearer",
			"refresh_token": "rt",
			"expiry": "2026-09-24T12:00:00Z"
		},
		"auth_method": "consumer",
		"id_token": "h.p.s"
	}`
	sec, err := Parse(raw)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if sec.Token.RefreshToken != "rt" {
		t.Errorf("RefreshToken = %q", sec.Token.RefreshToken)
	}
	if sec.AuthMethod != "consumer" {
		t.Errorf("AuthMethod = %q", sec.AuthMethod)
	}
	want := time.Date(2026, 9, 24, 12, 0, 0, 0, time.UTC)
	if !sec.Token.Expiry.Equal(want) {
		t.Errorf("Expiry = %v, want %v", sec.Token.Expiry, want)
	}
}

func TestExpiryTimeAcceptsUnixSeconds(t *testing.T) {
	// 有些实现把 expiry 下发成数字。
	sec, err := Parse(`{"token":{"access_token":"at","refresh_token":"rt","expiry":1790000000}}`)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	got := sec.Token.Expiry.Unix()
	if got != 1790000000 {
		t.Errorf("Expiry.Unix() = %d, want 1790000000", got)
	}
}

func TestExpiryTimeToleratesNullAndMissing(t *testing.T) {
	for _, raw := range []string{
		`{"token":{"access_token":"a","refresh_token":"r","expiry":null}}`,
		`{"token":{"access_token":"a","refresh_token":"r"}}`,
		`{"token":{"access_token":"a","refresh_token":"r","expiry":""}}`,
	} {
		sec, err := Parse(raw)
		if err != nil {
			t.Fatalf("Parse(%s): %v", raw, err)
		}
		if !sec.Token.Expiry.IsZero() {
			t.Errorf("expiry 应当为零值, 得到 %v", sec.Token.Expiry)
		}
	}
}

func TestExpiryTimeRoundTrip(t *testing.T) {
	in := ExpiryTime{Time: time.Date(2026, 9, 24, 12, 0, 0, 0, time.UTC)}
	b, err := in.MarshalJSON()
	if err != nil {
		t.Fatalf("MarshalJSON: %v", err)
	}
	var out ExpiryTime
	if err := out.UnmarshalJSON(b); err != nil {
		t.Fatalf("UnmarshalJSON: %v", err)
	}
	if !out.Equal(in.Time) {
		t.Errorf("往返不一致: %v vs %v", out, in)
	}
}

func TestClaimsEmailMissingIsAnError(t *testing.T) {
	sec := &Secret{IDToken: makeJWT(`{"sub":"123"}`)}
	if _, err := sec.Email(); err == nil {
		t.Error("缺 email 时应当报错")
	}
}

// Claims 仍然要求 id_token（身份、aud 只能从它解）；但 Email 有回落来源，
// 「没有 id_token」本身不再等于「读不出身份」—— 见 TestParseAcceptsAgySchema。
func TestClaimsRequiresIDToken(t *testing.T) {
	sec := &Secret{IDTokenEmail: "agy@example.com"}
	if _, err := sec.Claims(); err == nil {
		t.Error("缺 id_token 时 Claims 应当报错")
	}
	email, err := sec.Email()
	if err != nil {
		t.Fatalf("有 id_token_email 时 Email 不该报错: %v", err)
	}
	if email != "agy@example.com" {
		t.Errorf("Email = %q", email)
	}
	if got := sec.ClientID(); got != "" {
		t.Errorf("ClientID = %q，应为空", got)
	}

	if _, err := (&Secret{}).Email(); err == nil {
		t.Error("两个来源都没有时 Email 应当报错")
	}
}

// TestServiceConstantsDocumentsTheContract 把逆向出来的定位键钉死。
// agy 升级若改动这些值，本测试会在 status/add 上先炸，而不是静默读错条目。
func TestServiceConstantsDocumentsTheContract(t *testing.T) {
	if Service != "gemini" {
		t.Errorf("Service = %q, 想要 gemini", Service)
	}
	if Username != "antigravity" {
		t.Errorf("Username = %q, 想要 antigravity", Username)
	}
	if UsernameUnified != "antigravity-unified" {
		t.Errorf("UsernameUnified = %q, 想要 antigravity-unified", UsernameUnified)
	}
}

// agy 1.6+ 把凭据存到 antigravity-unified（go-keyring 会在 macOS 上透明编解码）。
func TestRawReadsUnifiedKeyringAccount(t *testing.T) {
	secret := `{"token":{"access_token":"at","refresh_token":"rt"},"auth_method":"consumer","unified":true,"id_token_email":"agy@example.com"}`
	stubKeyring(t, func(service, user string) (string, error) {
		if service == Service && user == UsernameUnified {
			return secret, nil
		}
		return "", kr.ErrNotFound
	}, nil)

	got, err := Raw()
	if err != nil {
		t.Fatalf("Raw: %v", err)
	}
	if got != secret {
		t.Errorf("Raw = %q, want JSON", got)
	}
	sec, err := Parse(got)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if !sec.Unified || sec.IDTokenEmail != "agy@example.com" {
		t.Errorf("Unified=%v IDTokenEmail=%q", sec.Unified, sec.IDTokenEmail)
	}
	if email, err := sec.Email(); err != nil || email != "agy@example.com" {
		t.Errorf("Email = %q, %v", email, err)
	}
}

// 旧版 agy 仍写 antigravity 明文条目；unified 不存在时应回落读取它。
func TestRawFallsBackToLegacyKeyringAccount(t *testing.T) {
	const legacy = `{"token":{"access_token":"old","refresh_token":"rt"},"id_token_email":"old@example.com"}`
	stubKeyring(t, func(service, user string) (string, error) {
		if service == Service && user == Username {
			return legacy, nil
		}
		return "", kr.ErrNotFound
	}, nil)

	got, err := Raw()
	if err != nil {
		t.Fatalf("Raw: %v", err)
	}
	if got != legacy {
		t.Errorf("Raw = %q, want %q", got, legacy)
	}
}

func TestStoreUnifiedUsesUnifiedAccount(t *testing.T) {
	oldSet := setSecret
	t.Cleanup(func() { setSecret = oldSet })
	var gotService, gotUser, gotRaw string
	setSecret = func(service, user, raw string) error {
		gotService, gotUser, gotRaw = service, user, raw
		return nil
	}

	sec := &Secret{
		Token:        Token{AccessToken: "at", RefreshToken: "rt", TokenType: "Bearer"},
		AuthMethod:   "consumer",
		IDTokenEmail: "agy@example.com",
		Unified:      true,
	}
	if err := Store(sec); err != nil {
		t.Fatalf("Store: %v", err)
	}
	if gotService != Service || gotUser != UsernameUnified {
		t.Fatalf("keyring location = %q/%q, want %q/%q", gotService, gotUser, Service, UsernameUnified)
	}
	// 传给 go-keyring 的必须是明文 JSON：库自己会在 macOS 上做 base64 编码，
	// 这里再编码一次会导致双重编码、agy 读不出来。
	if strings.HasPrefix(gotRaw, "go-keyring-base64:") {
		t.Fatalf("不应手动编码，传给 go-keyring 的值带了前缀: %q", gotRaw)
	}
	if strings.Contains(gotRaw, `"id_token":`) {
		t.Fatalf("空的 id_token 不应写入 JSON: %s", gotRaw)
	}
	got, err := Parse(gotRaw)
	if err != nil {
		t.Fatalf("stored JSON invalid: %v\n%s", err, gotRaw)
	}
	if !got.Unified || got.IDTokenEmail != "agy@example.com" {
		t.Errorf("roundtrip lost fields: %+v", got)
	}
}

func TestStoreLegacyRefusesWhenUnifiedKeyringExists(t *testing.T) {
	called := false
	stubKeyring(t,
		func(service, user string) (string, error) {
			if service == Service && user == UsernameUnified {
				return `{"token":{"access_token":"u","refresh_token":"rt"},"unified":true}`, nil
			}
			return "", kr.ErrNotFound
		},
		func(string, string, string) error {
			called = true
			return nil
		})

	err := Store(&Secret{
		Token: Token{AccessToken: "old", RefreshToken: "rt"},
	})
	if err == nil {
		t.Fatal("存在 antigravity-unified 时写入旧格式应报错，避免切号被新槽位遮蔽")
	}
	if !strings.Contains(err.Error(), UsernameUnified) {
		t.Errorf("错误信息应提及 %s，got: %v", UsernameUnified, err)
	}
	if called {
		t.Error("被 unified 槽位遮蔽时不应继续写入旧槽位")
	}
}

func TestStoreLegacyFallbackRefusesWhenUnifiedFileExists(t *testing.T) {
	t.Setenv("AGY_TOKEN_FILE", "")
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	base := filepath.Join(home, ".gemini", "antigravity-cli")
	if err := os.MkdirAll(base, 0o700); err != nil {
		t.Fatal(err)
	}
	unified := filepath.Join(base, unifiedTokenFile)
	legacy := filepath.Join(base, legacyTokenFile)
	const unifiedRaw = `{"token":{"access_token":"u","refresh_token":"rt"},"unified":true}`
	if err := os.WriteFile(unified, []byte(unifiedRaw), 0o600); err != nil {
		t.Fatal(err)
	}

	unavailable := errors.New("dbus 不可达")
	stubKeyring(t,
		func(string, string) (string, error) { return "", unavailable },
		func(string, string, string) error { return unavailable })

	err := Store(&Secret{
		Token: Token{AccessToken: "old", RefreshToken: "rt"},
	})
	if err == nil {
		t.Fatal("降级模式下 unified 文件已存在时写入旧格式应报错")
	}
	if !strings.Contains(err.Error(), unifiedTokenFile) {
		t.Errorf("错误信息应提及 %s，got: %v", unifiedTokenFile, err)
	}
	// unified 文件不得被覆盖，legacy 文件也不得被创建。
	gotUnified, rerr := os.ReadFile(unified)
	if rerr != nil || string(gotUnified) != unifiedRaw {
		t.Errorf("unified 文件被意外改动: %q, err=%v", string(gotUnified), rerr)
	}
	if _, statErr := os.Stat(legacy); !os.IsNotExist(statErr) {
		t.Errorf("不应创建被遮蔽的 legacy 文件, statErr=%v", statErr)
	}
}

func TestStoreSerializesSecretForAgyKeyring(t *testing.T) {
	var gotService, gotUser, gotRaw string
	stubKeyring(t,
		func(string, string) (string, error) { return "", kr.ErrNotFound },
		func(service, user, raw string) error {
			gotService, gotUser, gotRaw = service, user, raw
			return nil
		})

	sec := &Secret{
		Token: Token{
			AccessToken: "at", RefreshToken: "rt", TokenType: "Bearer",
			Expiry: ExpiryTime{Time: time.Date(2026, 9, 24, 12, 0, 0, 0, time.UTC)},
		},
		AuthMethod: "consumer", IDToken: "h.p.s",
	}
	if err := Store(sec); err != nil {
		t.Fatalf("Store: %v", err)
	}
	if gotService != Service || gotUser != Username {
		t.Fatalf("keyring location = %q/%q", gotService, gotUser)
	}
	got, err := Parse(gotRaw)
	if err != nil {
		t.Fatalf("stored JSON invalid: %v\n%s", err, gotRaw)
	}
	if got.Token.AccessToken != "at" || got.Token.RefreshToken != "rt" || got.IDToken != "h.p.s" {
		t.Errorf("stored credentials = %+v", got)
	}
}

// agy 未来若往 StoredToken 新增未知字段（如 user_tier / writer_id / future_flag），
// Current → Store 往返必须无损保留，不能因 Secret 结构体未定义该字段而被丢弃。
func TestCurrentAndStorePreserveUnknownFieldsVerbatim(t *testing.T) {
	const rawWithExtras = `{"token":{"access_token":"at","token_type":"Bearer","refresh_token":"rt","expiry":"2026-12-25T12:00:00Z","expires_in":3599},"auth_method":"consumer","id_token_email":"agy@example.com","unified":true,"user_tier":"pro","writer_id":"cli-1.6.1","future_flag":{"nested":true}}`
	var writtenUser, writtenRaw string
	stubKeyring(t,
		func(service, user string) (string, error) {
			if service == Service && user == UsernameUnified {
				return rawWithExtras, nil
			}
			return "", kr.ErrNotFound
		},
		func(service, user, raw string) error {
			writtenUser, writtenRaw = user, raw
			return nil
		})

	sec, email, err := Current()
	if err != nil {
		t.Fatalf("Current: %v", err)
	}
	if email != "agy@example.com" {
		t.Fatalf("email = %q", email)
	}
	if sec.SourceAccount != UsernameUnified {
		t.Errorf("SourceAccount = %q, want %q", sec.SourceAccount, UsernameUnified)
	}
	if sec.RawJSON == "" {
		t.Fatal("RawJSON 不应为空")
	}

	if err := Store(sec); err != nil {
		t.Fatalf("Store: %v", err)
	}
	if writtenUser != UsernameUnified {
		t.Errorf("writtenUser = %q, want %q", writtenUser, UsernameUnified)
	}
	for _, want := range []string{`"user_tier":"pro"`, `"writer_id":"cli-1.6.1"`, `"future_flag":{"nested":true}`, `"expires_in":3599`} {
		if !strings.Contains(writtenRaw, want) {
			t.Errorf("写回丢失未知字段 %s，got: %s", want, writtenRaw)
		}
	}
	if strings.Contains(writtenRaw, "\n") {
		t.Errorf("写回 JSON 应保持紧凑单行，got: %q", writtenRaw)
	}
}

// AGY_KEYRING_USER 允许在 agy 再次更改 keyring 账号名时由用户临时指定槽位。
func TestCustomKeyringUserEnvOverride(t *testing.T) {
	t.Setenv("AGY_KEYRING_USER", "antigravity-v2")
	const raw = `{"token":{"access_token":"at2","refresh_token":"rt2"},"id_token_email":"v2@example.com"}`

	var readUsers []string
	var writtenUser, writtenRaw string
	stubKeyring(t,
		func(service, user string) (string, error) {
			readUsers = append(readUsers, user)
			if service == Service && user == "antigravity-v2" {
				return raw, nil
			}
			return "", kr.ErrNotFound
		},
		func(service, user, val string) error {
			writtenUser, writtenRaw = user, val
			return nil
		})

	sec, email, err := Current()
	if err != nil {
		t.Fatalf("Current with AGY_KEYRING_USER: %v", err)
	}
	if email != "v2@example.com" || sec.SourceAccount != "antigravity-v2" {
		t.Fatalf("got email=%q source=%q", email, sec.SourceAccount)
	}
	if len(readUsers) != 1 || readUsers[0] != "antigravity-v2" {
		t.Errorf("指定 AGY_KEYRING_USER 时应只查该账号，实际查询: %v", readUsers)
	}

	if err := Store(sec); err != nil {
		t.Fatalf("Store with AGY_KEYRING_USER: %v", err)
	}
	if writtenUser != "antigravity-v2" || writtenRaw != raw {
		t.Errorf("written = (%q, %q), want (%q, %q)", writtenUser, writtenRaw, "antigravity-v2", raw)
	}
}

// agy 1.5.5 自己写 keyring 时用的是它自己的 schema：不存 id_token，
// 只存 id_token_email，token 里还多一个 expires_in。
//
//	{"token":{...},"id_token_email":"a@b","auth_method":"consumer"}
//
// 这条格式必须能读：agy 登录会覆盖 keyring 里那唯一一条条目，而
// status / list / add / 空池回落全都靠它识别身份。
const agySchemaRaw = `{
	"token": {
		"access_token": "at",
		"token_type": "Bearer",
		"refresh_token": "rt",
		"expiry": "2026-11-11T20:42:18.909574983+08:00",
		"expires_in": 3599
	},
	"id_token_email": "agy@example.com",
	"auth_method": "consumer"
}`

func TestParseAcceptsAgySchema(t *testing.T) {
	sec, err := Parse(agySchemaRaw)
	if err != nil {
		t.Fatalf("Parse(agy schema): %v", err)
	}
	if sec.Token.AccessToken != "at" || sec.Token.RefreshToken != "rt" {
		t.Errorf("token = %+v", sec.Token)
	}
	if sec.IDToken != "" {
		t.Errorf("这份凭据本就没有 id_token，got %q", sec.IDToken)
	}
	if sec.Token.Expiry.IsZero() {
		t.Error("expiry 没被解析出来")
	}
	email, err := sec.Email()
	if err != nil {
		t.Fatalf("Email: %v", err)
	}
	if email != "agy@example.com" {
		t.Errorf("Email = %q，want agy@example.com", email)
	}
	// 没有 id_token 就解不出 aud；client_id 留空，刷新时回落到内置客户端。
	if got := sec.ClientID(); got != "" {
		t.Errorf("ClientID = %q，没有 id_token 时应当为空", got)
	}
}

// 两条来源都在时，id_token 是更权威的那个（它是 Google 签发的）。
func TestEmailPrefersIDTokenOverAgyEmail(t *testing.T) {
	sec := &Secret{
		IDToken:      makeJWT(`{"email":"jwt@example.com"}`),
		IDTokenEmail: "agy@example.com",
	}
	email, err := sec.Email()
	if err != nil {
		t.Fatalf("Email: %v", err)
	}
	if email != "jwt@example.com" {
		t.Errorf("Email = %q，want jwt@example.com", email)
	}
}

// id_token 损坏时不能把整条读取路径判死 —— agy 那份 id_token_email 仍然可用。
func TestEmailFallsBackWhenIDTokenUnusable(t *testing.T) {
	for name, idt := range map[string]string{
		"不是 JWT":    "garbage",
		"payload 坏": "h.!!!.s",
		"没有 email":  makeJWT(`{"sub":"123"}`),
	} {
		t.Run(name, func(t *testing.T) {
			sec := &Secret{IDToken: idt, IDTokenEmail: "agy@example.com"}
			email, err := sec.Email()
			if err != nil {
				t.Fatalf("Email: %v", err)
			}
			if email != "agy@example.com" {
				t.Errorf("Email = %q，want agy@example.com", email)
			}
		})
	}
}

// 两个来源都没有时仍然要报错，不能返回空串冒充成功。
func TestEmailErrorsWhenNoIdentitySource(t *testing.T) {
	sec := &Secret{Token: Token{AccessToken: "at", RefreshToken: "rt"}}
	if _, err := sec.Email(); err == nil {
		t.Fatal("既没有 id_token 也没有 id_token_email 时应报错")
	}
}
