package main

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kylesean/ags/internal/keyring"
	"github.com/kylesean/ags/internal/pool"
)

func TestGatewayURLUsesLoopbackForWildcardListen(t *testing.T) {
	for _, listen := range []string{"127.0.0.1:7897", ":7897", "0.0.0.0:7897", "[::]:7897"} {
		if got, want := gatewayURL(listen), "http://127.0.0.1:7897"; got != want {
			t.Errorf("gatewayURL(%q) = %q, want %q", listen, got, want)
		}
	}
}

func TestEnsureNoProxyAddsGatewayHost(t *testing.T) {
	env := []string{"NO_PROXY=example.com", "no_proxy=example.com"}
	got := ensureNoProxy(env, "127.0.0.1")
	joined := strings.Join(got, "\n")
	if !strings.Contains(joined, "NO_PROXY=example.com,127.0.0.1") ||
		!strings.Contains(joined, "no_proxy=example.com,127.0.0.1") {
		t.Fatalf("NO_PROXY not updated: %v", got)
	}
	if reflect.DeepEqual(env, got) {
		t.Fatal("ensureNoProxy should return a new environment slice")
	}
}

func TestGatewayEnvInjectsGatewayVar(t *testing.T) {
	base := []string{"NO_PROXY=example.com", "no_proxy=example.com", "PATH=/usr/bin"}
	env := gatewayEnv(base, "http://127.0.0.1:7897")
	joined := strings.Join(env, "\n")
	for _, want := range []string{
		// agy ≥1.2.x 实际读取的变量。
		"AGY_LLM_GATEWAY_URL=http://127.0.0.1:7897",
		"NO_PROXY=example.com,127.0.0.1",
		"no_proxy=example.com,127.0.0.1",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("env 缺少 %q:\n%s", want, joined)
		}
	}
	// 不再注入已废弃的旧变量。
	if strings.Contains(joined, "AGY_GATEWAY_URL=") {
		t.Errorf("不应注入已废弃的 AGY_GATEWAY_URL:\n%s", joined)
	}
	if reflect.DeepEqual(base, env) {
		t.Fatal("gatewayEnv 应返回新切片，不得原地修改入参")
	}
}

func TestSecretFromAccountPreservesCredentials(t *testing.T) {
	expiry := time.Now().Add(time.Hour).UTC().Truncate(time.Second)
	sec := secretFromAccount(&pool.Account{
		AccessToken: "at", RefreshToken: "rt", IDToken: "id", AuthMethod: "consumer", Expiry: expiry,
	})
	if sec.Token.AccessToken != "at" || sec.Token.RefreshToken != "rt" ||
		sec.Token.TokenType != "Bearer" || sec.IDToken != "id" || sec.AuthMethod != "consumer" {
		t.Fatalf("secret = %+v", sec)
	}
	if !sec.Token.Expiry.Equal(expiry) {
		t.Errorf("expiry = %v, want %v", sec.Token.Expiry, expiry)
	}
}

func TestIsOneShotAgy(t *testing.T) {
	for _, args := range [][]string{{"--print", "hi"}, {"-p"}, {"--prompt"}} {
		if !isOneShotAgy(args) {
			t.Errorf("isOneShotAgy(%v) = false", args)
		}
	}
	if isOneShotAgy([]string{"--dangerously-skip-permissions"}) {
		t.Error("interactive agy should not be one-shot")
	}
}

func TestSyncKeyringAccountUsesPoolCredentials(t *testing.T) {
	t.Setenv("AGS_DATA_DIR", t.TempDir())
	t.Setenv("AGS_CACHE_DIR", t.TempDir())
	a := &pool.Account{
		Name: "B", Email: "b@example.com", AccessToken: "at", RefreshToken: "rt",
		IDToken: "id", AuthMethod: "consumer", Expiry: time.Now().Add(time.Hour),
	}
	if err := pool.Save(a); err != nil {
		t.Fatal(err)
	}
	oldStore := storeKeyring
	t.Cleanup(func() { storeKeyring = oldStore })
	var got *keyring.Secret
	storeKeyring = func(sec *keyring.Secret) error {
		got = sec
		return nil
	}
	if err := syncKeyringAccount(accountSwitch{name: "B", email: "B@Example.com"}); err != nil {
		t.Fatal(err)
	}
	if got == nil || got.Token.AccessToken != "at" || got.Token.RefreshToken != "rt" || got.IDToken != "id" {
		t.Fatalf("stored secret = %+v", got)
	}
}

func TestWaitGatewayReturnsErrorWhenServerExitsNilEarly(t *testing.T) {
	serverErr := make(chan error, 1)
	serverErr <- nil
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err := waitGateway(ctx, "127.0.0.1:0", serverErr)
	if err == nil {
		t.Fatal("serve 提前退出时应返回错误")
	}
	// 不断言具体措辞：文案随语言变化（中文「Gateway」、日文「ゲートウェイ」）。
	// 这里只验语义 —— 返回了一个非空、且不是 context 超时的错误。
	if errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("不该等到超时，应立即返回: %v", err)
	}
}
