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
			AuthMethod:    "consumer",
			IDTokenEmail:  "agy@example.com",
			Unified:       true,
			RawJSON:       `{"token":{"access_token":"at-agy","token_type":"Bearer","refresh_token":"rt-agy","expires_in":3599},"auth_method":"consumer","id_token_email":"agy@example.com","unified":true,"user_tier":"pro"}`,
			SourceAccount: keyring.UsernameUnified,
		}, "agy@example.com", nil
	}
	t.Cleanup(func() { keyringCurrent = old })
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
	if !a.Unified {
		t.Error("Unified 标记丢失")
	}
	if a.IDTokenEmail != "agy@example.com" {
		t.Errorf("IDTokenEmail = %q", a.IDTokenEmail)
	}
	if a.KeyringAccount != keyring.UsernameUnified {
		t.Errorf("KeyringAccount = %q, want %q", a.KeyringAccount, keyring.UsernameUnified)
	}
	if len(a.RawSecret) == 0 {
		t.Error("RawSecret 未保存")
	}
	// 切号时应把 RawSecret 与 KeyringAccount 完整传给 storeKeyring。
	var got *keyring.Secret
	oldStore := storeKeyring
	t.Cleanup(func() { storeKeyring = oldStore })
	storeKeyring = func(sec *keyring.Secret) error { got = sec; return nil }
	if err := cmdUse([]string{"D"}); err != nil {
		t.Fatalf("cmdUse(D): %v", err)
	}
	if got == nil || got.SourceAccount != keyring.UsernameUnified || got.RawJSON == "" {
		t.Fatalf("cmdUse 未透传 RawJSON/SourceAccount: %+v", got)
	}
}
