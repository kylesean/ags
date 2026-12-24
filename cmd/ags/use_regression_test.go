package main

import (
	"testing"
	"time"

	"github.com/kylesean/ags/internal/keyring"
	"github.com/kylesean/ags/internal/pool"
)

func seedUseAccount(t *testing.T, name string) {
	t.Helper()
	a := &pool.Account{
		Name: name, Email: name + "@x", AccessToken: "AT",
		RefreshToken: "rt", Expiry: time.Now().Add(time.Hour),
	}
	if err := pool.Save(a); err != nil {
		t.Fatal(err)
	}
}

func stubStore(t *testing.T) (*keyring.Secret, *bool) {
	t.Helper()
	old := storeKeyring
	t.Cleanup(func() { storeKeyring = old })
	var got *keyring.Secret
	called := false
	storeKeyring = func(sec *keyring.Secret) error { got = sec; called = true; return nil }
	return got, &called
}

// 切号写 Keyring 是唯一职责：凭据原样搬过去。
func TestUseWritesKeyring(t *testing.T) {
	t.Setenv("AGS_DATA_DIR", t.TempDir())
	a := &pool.Account{
		Name: "B", Email: "b@x", AccessToken: "AT", RefreshToken: "rt",
		Expiry: time.Now().Add(time.Hour), IDTokenEmail: "b@x", Unified: true,
	}
	if err := pool.Save(a); err != nil {
		t.Fatal(err)
	}

	var got *keyring.Secret
	old := storeKeyring
	t.Cleanup(func() { storeKeyring = old })
	storeKeyring = func(sec *keyring.Secret) error { got = sec; return nil }

	if err := cmdUse([]string{"B"}); err != nil {
		t.Fatalf("cmdUse: %v", err)
	}
	if got == nil || got.Token.AccessToken != "AT" {
		t.Fatalf("未写入 keyring: %+v", got)
	}
	if !got.Unified || got.IDTokenEmail != "b@x" {
		t.Errorf("切号丢失 unified/id_token_email: %+v", got)
	}
}

// 过期 token 照写，不续期：v0.10 起没有任何刷新代码路径，
// 续期由官方 agy 自己完成。这条断言把「不该出现的网络行为」钉在结果上。
func TestUseWritesExpiredTokenVerbatim(t *testing.T) {
	t.Setenv("AGS_DATA_DIR", t.TempDir())
	a := &pool.Account{
		Name: "B", Email: "b@x", AccessToken: "STALE",
		RefreshToken: "rt", Expiry: time.Now().Add(-24 * time.Hour),
	}
	if err := pool.Save(a); err != nil {
		t.Fatal(err)
	}

	var got *keyring.Secret
	old := storeKeyring
	t.Cleanup(func() { storeKeyring = old })
	storeKeyring = func(sec *keyring.Secret) error { got = sec; return nil }

	if err := cmdUse([]string{"B"}); err != nil {
		t.Fatalf("cmdUse: %v", err)
	}
	if got == nil || got.Token.AccessToken != "STALE" {
		t.Fatalf("应原样写入过期 token，got %+v", got)
	}
}

// 参数错误必须拒绝，且不许碰 Keyring。
func TestUseRejectsBadArgs(t *testing.T) {
	t.Setenv("AGS_DATA_DIR", t.TempDir())
	seedUseAccount(t, "B")

	called := false
	old := storeKeyring
	t.Cleanup(func() { storeKeyring = old })
	storeKeyring = func(sec *keyring.Secret) error { called = true; return nil }

	for _, args := range [][]string{{}, {"A", "B"}, {"-force", "B"}} {
		if err := cmdUse(args); err == nil {
			t.Errorf("args=%v 应报错", args)
		}
	}
	if called {
		t.Fatal("参数错误时不应写 keyring")
	}
}

// 池里没有这个账号要报错，不能静默成功。
func TestUseUnknownAccountFails(t *testing.T) {
	t.Setenv("AGS_DATA_DIR", t.TempDir())
	if err := cmdUse([]string{"nope"}); err == nil {
		t.Fatal("未知账号应报错")
	}
}
