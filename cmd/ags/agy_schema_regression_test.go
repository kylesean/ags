package main

import (
	"testing"
	"time"

	"github.com/kylesean/ags/internal/keyring"
	"github.com/kylesean/ags/internal/pool"
)

// agy 自己写 keyring 时用它的 schema（没有 id_token，只有 id_token_email）。
// 下面这些用例把「ags 必须能吃这种凭据」钉住 —— 否则用户按文档说的
// 「先在 agy 登录，再 ags add <name>」会在 add 上直接失败。
func stubAgyKeyring(t *testing.T) {
	t.Helper()
	old := keyringCurrent
	keyringCurrent = func() (*keyring.Secret, string, error) {
		return &keyring.Secret{
			Token: keyring.Token{
				AccessToken:  "at-agy",
				TokenType:    "Bearer",
				RefreshToken: "rt-agy",
				Expiry:       keyring.ExpiryTime{Time: time.Now().Add(50 * time.Minute)},
			},
			AuthMethod:   "consumer",
			IDTokenEmail: "agy@example.com",
		}, "agy@example.com", nil
	}
	t.Cleanup(func() { keyringCurrent = old })
}

// RED: 池空时 serve 用 keyring 那份凭据回落，agy 格式也必须能起来。
func TestResolveCandidatesAcceptsAgyKeyringCredential(t *testing.T) {
	t.Setenv("AGS_DATA_DIR", t.TempDir())
	stubAgyKeyring(t)

	cands, err := resolveCandidates("")
	if err != nil {
		t.Fatalf("resolveCandidates: %v", err)
	}
	if len(cands) != 1 {
		t.Fatalf("候选数 = %d，want 1", len(cands))
	}
	a := cands[0]
	if a.Email != "agy@example.com" {
		t.Errorf("Email = %q", a.Email)
	}
	if a.RefreshToken != "rt-agy" || a.AccessToken != "at-agy" {
		t.Errorf("token 没取到: %+v", a)
	}
	// 没有 id_token 就没有 aud；留空让 token.Refresh 回落到内置 client_id。
	if a.ClientID != "" {
		t.Errorf("ClientID = %q，应为空", a.ClientID)
	}
	if !a.KeyringFallback {
		t.Error("应标记为 keyring 回落，避免被落盘成真实账号")
	}
}

// RED: add 是「agy 登录 → ags add」那条回退路的落点，必须吃得下同一份凭据。
func TestCmdAddAcceptsAgyCredential(t *testing.T) {
	t.Setenv("AGS_DATA_DIR", t.TempDir())
	stubAgyKeyring(t)

	if err := cmdAdd([]string{"D"}); err != nil {
		t.Fatalf("cmdAdd: %v", err)
	}
	a, err := pool.Load("D")
	if err != nil {
		t.Fatalf("pool.Load(D): %v", err)
	}
	if a.Email != "agy@example.com" {
		t.Errorf("Email = %q", a.Email)
	}
	if a.RefreshToken != "rt-agy" || a.AccessToken != "at-agy" {
		t.Errorf("token 没落到池里: %+v", a)
	}
	if a.ClientID != "" {
		t.Errorf("ClientID = %q，应为空", a.ClientID)
	}
	if a.IDToken != "" {
		t.Errorf("IDToken = %q，本就没有", a.IDToken)
	}
}
