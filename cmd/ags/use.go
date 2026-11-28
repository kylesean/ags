package main

import (
	"fmt"
	"strings"

	"github.com/kylesean/ags/internal/i18n"
	"github.com/kylesean/ags/internal/pool"
)

// cmdUse 把指定账号设为系统 Keyring 当前身份（agy 唯一授权槽）。
//
// 纯本地操作：读池 → 写 Keyring。不联网、不续期、不查额度。
// 过期 token 原样写入 —— agy 是官方客户端，它启动时自己续期。
//
// 这条「不出网」的边界就是本工具的全部合规依据：切号本来不需要网络，
// 需要网络的只有「替你查额度」，而那件事已经整块删掉了。
func cmdUse(args []string) error {
	if len(args) != 1 || strings.HasPrefix(args[0], "-") {
		return i18n.Errorf("use.usage")
	}
	name := args[0]

	a, err := pool.Load(name)
	if err != nil {
		return err
	}
	// 凭据齐全性口径与 syncKeyringAccount 一致（access / refresh / id_token
	// 至少有一个）。这里不校验过期：过期是 agy 自己的事。
	if a.AccessToken == "" && a.RefreshToken == "" && a.IDToken == "" {
		return i18n.Errorf("use.noToken", name)
	}
	if err := syncKeyringAccount(accountSwitch{name: a.Name, email: a.Email}); err != nil {
		return err
	}
	fmt.Println(i18n.Trf("use.switched", a.Name, a.Email))
	fmt.Println(i18n.Tr("use.restart"))
	return nil
}
