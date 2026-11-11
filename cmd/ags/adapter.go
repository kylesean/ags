package main

import (
	"github.com/kylesean/ags/internal/keyring"
)

// keyringCurrent 可注入，测试不得读真实系统 Keyring。
var keyringCurrent = keyring.Current

// keyringCurrentAdapter 把 keyring 的返回值适配给 serve 命令，
// 让 serve 不必直接感知 keyring 包的签名变化。
func keyringCurrentAdapter() (*keyring.Secret, string, error) {
	return keyringCurrent()
}
