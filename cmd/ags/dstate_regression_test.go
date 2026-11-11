package main

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kylesean/ags/internal/keyring"
	"github.com/kylesean/ags/internal/pool"
)

// RED: daemon 选中落盘 status 可读；不一致时提示重启。
func TestDaemonStateRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	if err := writeDaemonState(path, "B", "b@x"); err != nil {
		t.Fatalf("write: %v", err)
	}
	st, err := readDaemonState(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if st.Name != "B" || st.Email != "b@x" || st.At.IsZero() {
		t.Fatalf("got %+v", st)
	}
	if _, err := readDaemonState(filepath.Join(t.TempDir(), "missing.json")); err == nil {
		t.Fatalf("缺文件应报错")
	}
}

// RED: 缓存根可被 AGS_CACHE_DIR 覆盖，daemon 落盘与 TUI 日志都不得写到真实用户缓存。
func TestCacheDirOverridable(t *testing.T) {
	base := t.TempDir()
	t.Setenv("AGS_CACHE_DIR", base)

	if got, want := defaultDaemonStatePath(), filepath.Join(base, "ags", "state.json"); got != want {
		t.Fatalf("defaultDaemonStatePath() = %q, want %q", got, want)
	}
	if got, want := defaultTUILogPath(), filepath.Join(base, "ags", "tui.log"); got != want {
		t.Fatalf("defaultTUILogPath() = %q, want %q", got, want)
	}
}

// RED: 快照与 keyring 不一致时，提示必须只陈述事实（谁、何时、当前是谁），
// 不再单向假设「keyring 落后于 daemon」——那会给出反向建议。
func TestPendingRestartHint(t *testing.T) {
	at := time.Date(2026, 9, 29, 11, 46, 0, 0, time.Local)
	st := &daemonState{Name: "B", Email: "b@x", At: at}

	hint := pendingRestartHint("a@x", st)
	if hint == "" {
		t.Fatalf("不一致时应提示")
	}
	for _, want := range []string{"b@x", "a@x", "2026-09-29"} {
		if !strings.Contains(hint, want) {
			t.Errorf("提示应包含 %q，got %q", want, hint)
		}
	}
	// 反例守卫：keyring 里的号未必「旧」，旧的可能正是快照里的那个。
	if strings.Contains(hint, "仍是旧身份") {
		t.Errorf("提示不该断言 keyring 是旧身份，got %q", hint)
	}

	if got := pendingRestartHint("B@X", st); got != "" {
		t.Fatalf("一致时不应提示，got %q", got)
	}
	if got := pendingRestartHint("a@x", nil); got != "" {
		t.Fatalf("无状态时不应提示，got %q", got)
	}
	// 读不到 keyring 时没有可比对的另一侧，不能瞎猜。
	if got := pendingRestartHint("", st); got != "" {
		t.Fatalf("keyring 读取失败时不应提示，got %q", got)
	}
	// 零值时间不能印出 0001-01-01 这种明显错误的时间。
	zero := pendingRestartHint("a@x", &daemonState{Name: "B", Email: "b@x"})
	if zero == "" {
		t.Fatal("时间缺失时仍应提示")
	}
	if strings.Contains(zero, "0001-01-01") {
		t.Errorf("零值时间不该这样输出: %q", zero)
	}
}

// RED: 任何一条写 keyring 的路径（use / tui / daemon）都必须同步刷新快照，
// 否则 status 会拿过期快照去比对实时 keyring，报出自相矛盾的提示。
func TestSyncKeyringAccountRecordsSelection(t *testing.T) {
	t.Setenv("AGS_DATA_DIR", t.TempDir())
	t.Setenv("AGS_CACHE_DIR", t.TempDir())

	a := &pool.Account{
		Name: "A", Email: "a@example.com", AccessToken: "at", RefreshToken: "rt",
		IDToken: "id", Expiry: time.Now().Add(time.Hour),
	}
	if err := pool.Save(a); err != nil {
		t.Fatal(err)
	}
	oldStore := storeKeyring
	t.Cleanup(func() { storeKeyring = oldStore })
	storeKeyring = func(*keyring.Secret) error { return nil }

	if err := syncKeyringAccount(accountSwitch{name: "A", email: "a@example.com"}); err != nil {
		t.Fatal(err)
	}
	st, err := readDaemonState(defaultDaemonStatePath())
	if err != nil {
		t.Fatalf("写完 keyring 应落盘选中快照: %v", err)
	}
	if st.Name != "A" || st.Email != "a@example.com" {
		t.Fatalf("快照应为 A/a@example.com，got %+v", st)
	}
}

// RED: keyring 写失败时不得落盘快照——否则快照声称切过去了，实际没有。
func TestSyncKeyringAccountSkipsRecordOnFailure(t *testing.T) {
	t.Setenv("AGS_DATA_DIR", t.TempDir())
	t.Setenv("AGS_CACHE_DIR", t.TempDir())

	a := &pool.Account{
		Name: "B", Email: "b@example.com", AccessToken: "at", RefreshToken: "rt",
		IDToken: "id", Expiry: time.Now().Add(time.Hour),
	}
	if err := pool.Save(a); err != nil {
		t.Fatal(err)
	}
	oldStore := storeKeyring
	t.Cleanup(func() { storeKeyring = oldStore })
	storeKeyring = func(*keyring.Secret) error { return errors.New("boom") }

	if err := syncKeyringAccount(accountSwitch{name: "B", email: "b@example.com"}); err == nil {
		t.Fatal("keyring 写失败应报错")
	}
	if _, err := readDaemonState(defaultDaemonStatePath()); err == nil {
		t.Fatal("keyring 写失败时不应落盘快照")
	}
}
