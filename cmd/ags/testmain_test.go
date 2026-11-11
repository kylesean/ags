package main

import (
	"os"
	"testing"
)

// TestMain 给整个包钉住缓存根，避免测试写进真实用户的 ~/.cache/ags。
//
// 为什么不能只靠各测试自己 t.Setenv：写 keyring 会顺带刷新 state.json
// （见 recordSelection），于是任何走 use / tui / daemon 的测试只要漏了隔离，
// 就会把假账号写进真实的 state.json，让 `ags status` 显示假的重启提示。
// 这个坑已经踩过两次 —— 一次是 daemonSyncOnce，一次是 cmdUse。
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "ags-test-cache-*")
	if err != nil {
		panic(err)
	}
	if err := os.Setenv("AGS_CACHE_DIR", dir); err != nil {
		panic(err)
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}
