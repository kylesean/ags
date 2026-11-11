package main

import (
	"context"
	"encoding/json"
	"flag"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/kylesean/ags/internal/i18n"
	"github.com/kylesean/ags/internal/pool"
)

// daemonState 是 ags 最近一次成功写入 keyring 的身份快照，供 status 与
// 实时 keyring 身份对照。写入方是 syncKeyringAccount（use / tui / daemon
// 共用），因此它代表「ags 上次把 keyring 写成了谁」，而不是「daemon 现在想选谁」。
type daemonState struct {
	Name  string    `json:"name"`
	Email string    `json:"email"`
	At    time.Time `json:"at"`
}

func defaultDaemonStatePath() string {
	return filepath.Join(cacheDir(), "ags", "state.json")
}

func writeDaemonState(path, name, email string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.Marshal(daemonState{Name: name, Email: email, At: time.Now().UTC()})
	if err != nil {
		return err
	}
	data = append(data, '\n')
	tmp, err := os.CreateTemp(filepath.Dir(path), ".state-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		return err
	}
	return os.Chmod(path, 0o600)
}

func readDaemonState(path string) (*daemonState, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var st daemonState
	if err := json.Unmarshal(data, &st); err != nil {
		return nil, err
	}
	return &st, nil
}

// pendingRestartHint 比对 keyring 当前身份与 ags 最近一次写入的身份：
// 不一致返回提示行，一致、无状态或读不到 keyring 时返回空串（纯函数，供 status 与单测）。
//
// 这里刻意只陈述事实（谁、何时、当前是谁），不假设哪一侧「更新」。
// 快照只代表「ags 上次把 keyring 写成了谁」，而 keyring 之后还可能被
// agy 重新登录、ags use、ags tui 改走 —— 单向假设「keyring 落后」会把
// 已经换过的身份误报成旧身份，给出反向的重启建议。
func pendingRestartHint(curEmail string, st *daemonState) string {
	if st == nil || st.Email == "" || curEmail == "" {
		return ""
	}
	if strings.EqualFold(strings.TrimSpace(curEmail), strings.TrimSpace(st.Email)) {
		return ""
	}
	return i18n.Trf("status.selectionMismatch",
		formatSelectionTime(st.At), st.Name, st.Email, curEmail, st.Name, st.Name)
}

// formatSelectionTime 把快照时间打成用户本地时间。
// 零值用破折号占位，避免把 0001-01-01 这种明显错误的时间印到终端上。
func formatSelectionTime(at time.Time) string {
	if at.IsZero() {
		return "—"
	}
	return at.Local().Format("2006-01-02 15:04")
}

// recordSelection 在成功改写 keyring 后刷新「ags 上次写入的身份」快照。
// 所有写 keyring 的路径（use / tui / daemon）都必须调用它，否则 status
// 会拿过期快照去比对实时 keyring，输出自相矛盾的提示。
//
// 尽力而为：快照坏了顶多让提示失真，不该让一次已经成功的切换失败，
// 也不该让 tui / daemon 因缓存目录不可写而退出。
func recordSelection(name, email string) {
	_ = writeDaemonState(defaultDaemonStatePath(), name, email)
}

// cmdDaemon 前台常驻的轻量本体：定期轮询额度 → keyring 写健康号。
// 不碰流量、不托管 agy；切换后提醒重启（交互式 /resume 恢复）。
func cmdDaemon(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("daemon", flag.ContinueOnError)
	interval := fs.Duration("quota-interval", DefaultQuotaInterval, i18n.Tr("flag.quotaIntervalD"))
	threshold := fs.Float64("quota-threshold", 0, i18n.Tr("flag.quotaThreshold"))
	account := fs.String("account", "", i18n.Tr("flag.daemonAccount"))
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return i18n.Errorf("serve.noPositional")
	}
	if *interval < 0 {
		return i18n.Errorf("serve.intervalNegative", *interval)
	}
	lg := log.New(os.Stderr, "[daemon] ", log.LstdFlags|log.Lmsgprefix)

	var cands []*pool.Account
	if *account != "" {
		a, err := pool.Load(*account)
		if err != nil {
			return err
		}
		cands = []*pool.Account{a}
	} else {
		accounts, err := pool.List()
		if err != nil {
			return err
		}
		cands = pool.Unique(accounts)
		if len(cands) == 0 {
			return i18n.Errorf("serve.daoPoolEmpty")
		}
	}

	sel := pool.NewSelector(cands, refreshAccount)
	qw := newQuotaWatcher(sel, DefaultUpstream, upstreamUserAgent(ctx), *threshold, lg)

	qw.check(ctx, true)
	if _, err := daemonSyncOnce(ctx, sel, lg); err != nil {
		lg.Printf("%s", i18n.Trf("serve.daoFirstFail", err))
	}
	if *interval <= 0 {
		return nil
	}
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(jitteredInterval(*interval)):
			qw.check(ctx, false)
			if _, err := daemonSyncOnce(ctx, sel, lg); err != nil {
				lg.Printf("%s", i18n.Trf("serve.daoNone", err))
			}
		}
	}
}

// daemonSyncOnce 单轮同步：Pick 最优健康号，与 keyring 当前身份比对，
// 不一致则写 keyring 并返回 true；一致返回 false；无可用号返回 error 且不写。
func daemonSyncOnce(ctx context.Context, sel *pool.Selector, lg *log.Logger) (bool, error) {
	best, err := sel.Pick(ctx)
	if err != nil {
		return false, err
	}
	_, curEmail, curErr := keyringCurrentAdapter()
	if curErr == nil && strings.EqualFold(strings.TrimSpace(curEmail), strings.TrimSpace(best.Email)) && curEmail != "" {
		return false, nil
	}
	if err := syncKeyringAccount(accountSwitch{name: best.Name, email: best.Email}); err != nil {
		return false, err
	}
	lg.Printf("%s", i18n.Trf("serve.switched", best.Name, best.Email))
	return true, nil
}
