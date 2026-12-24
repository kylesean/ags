package main

import (
	"strings"

	"github.com/kylesean/ags/internal/i18n"
	"github.com/kylesean/ags/internal/keyring"
	"github.com/kylesean/ags/internal/pool"
)

// storeKeyring 可注入，测试不得写真实系统 Keyring。
var storeKeyring = keyring.Store

type accountSwitch struct {
	name  string
	email string
}

func secretFromAccount(a *pool.Account) *keyring.Secret {
	if a == nil {
		return nil
	}
	idTokenEmail := a.IDTokenEmail
	if a.IDToken == "" && idTokenEmail == "" {
		idTokenEmail = a.Email
	}
	return &keyring.Secret{
		Token: keyring.Token{
			AccessToken:  a.AccessToken,
			TokenType:    "Bearer",
			RefreshToken: a.RefreshToken,
			Expiry:       keyring.ExpiryTime{Time: a.Expiry},
		},
		AuthMethod:    a.AuthMethod,
		IDToken:       a.IDToken,
		IDTokenEmail:  idTokenEmail,
		Unified:       a.Unified,
		RawJSON:       string(a.RawSecret),
		SourceAccount: a.KeyringAccount,
	}
}

func syncKeyringAccount(sw accountSwitch) error {
	a, err := pool.Load(sw.name)
	if err != nil {
		// 池空回落的内存伪账号（Name=="keyring" 但磁盘无文件）：
		// 其凭据本就来自 keyring，无源可同步，直接跳过而非让 tui 启动失败。
		// 真名为 keyring 的磁盘账号走正常路径，不受影响。
		if sw.name == "keyring" {
			if exists, existsErr := pool.Exists(sw.name); existsErr == nil && !exists {
				return nil
			}
		}
		return i18n.Errorf("pool.loadFail", sw.name, err)
	}
	if !strings.EqualFold(strings.TrimSpace(a.Email), strings.TrimSpace(sw.email)) {
		return i18n.Errorf("pool.identityChanged", sw.name)
	}
	if a.RefreshToken == "" && a.IDToken == "" {
		return i18n.Errorf("pool.noCredentials", sw.name)
	}
	if err := storeKeyring(secretFromAccount(a)); err != nil {
		return i18n.Errorf("pool.syncFail", sw.name, err)
	}
	// 写 keyring 成功后立刻刷新「ags 上次写入的身份」快照。
	// use / tui / daemon 三条路径都汇到这里，快照才不会与 keyring 脱节。
	recordSelection(a.Name, a.Email)
	return nil
}
