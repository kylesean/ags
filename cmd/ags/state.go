package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/kylesean/ags/internal/i18n"
)

// cacheDir 是 ags 的本机缓存根（AGS_CACHE_DIR 可覆盖，测试靠它隔离）。
func cacheDir() string {
	if base := os.Getenv("AGS_CACHE_DIR"); base != "" {
		return base
	}
	dir, err := os.UserCacheDir()
	if err != nil {
		dir = os.TempDir()
	}
	return dir
}

// selectionState 是 ags 最近一次成功写入 keyring 的身份快照，供 status 与
// 实时 keyring 身份对照。写入方是 syncKeyringAccount（use / tui / daemon
// 共用），因此它代表「ags 上次把 keyring 写成了谁」，而不是「daemon 现在想选谁」。
type selectionState struct {
	Name  string    `json:"name"`
	Email string    `json:"email"`
	At    time.Time `json:"at"`
}

func defaultSelectionStatePath() string {
	return filepath.Join(cacheDir(), "ags", "state.json")
}

func writeSelectionState(path, name, email string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.Marshal(selectionState{Name: name, Email: email, At: time.Now().UTC()})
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

func readSelectionState(path string) (*selectionState, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var st selectionState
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
func pendingRestartHint(curEmail string, st *selectionState) string {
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
	_ = writeSelectionState(defaultSelectionStatePath(), name, email)
}

// cmdDaemon 前台常驻的轻量本体：定期轮询额度 → keyring 写健康号。
