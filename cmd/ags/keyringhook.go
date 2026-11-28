package main

import (
	"github.com/kylesean/ags/internal/keyring"
)

// keyringCurrent 可注入，测试不得读真实系统 Keyring。
var keyringCurrent = keyring.Current
