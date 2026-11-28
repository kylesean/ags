package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/kylesean/ags/internal/i18n"
	"github.com/kylesean/ags/internal/pool"
)

// cmdTUI 是默认子命令：不带参数时是账号选择器，带参数时原样透传给 agy。
//
//	v0.10 之前这里是「托管模式」——起本地 Gateway、反代 agy 流量、额度耗尽
//	自动换号。那套东西要读写 Antigravity 的内部端点，属于 ToS 第 6 条禁止的
//	「第三方软件借 OAuth 访问 Service」，已整块删除。现在这里只做本地的事：
//	选一个账号，把凭据写进 Keyring，完。
func cmdTUI(ctx context.Context, args []string) error {
	if len(args) > 0 {
		return execAgy(ctx, args)
	}
	return pickAccount()
}

// execAgy 把参数原样交给 agy（`ags --print 'hi'`、`ags -c` 都走这里）。
func execAgy(ctx context.Context, args []string) error {
	path, err := exec.LookPath("agy")
	if err != nil {
		return i18n.Errorf("tui.agyNotFound", err)
	}
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// pickAccount 列出池里的账号，读一个编号或名字，写进 Keyring。
func pickAccount() error {
	accounts, err := pool.List()
	if err != nil {
		return err
	}
	if len(accounts) == 0 {
		return i18n.Errorf("tui.empty")
	}

	current := ""
	if _, email, err := keyringCurrent(); err == nil {
		current = email
	}

	fmt.Println(i18n.Tr("tui.pickHdr"))
	for i, a := range accounts {
		mark := " "
		if strings.EqualFold(strings.TrimSpace(a.Email), strings.TrimSpace(current)) {
			mark = "●"
		}
		fmt.Printf("  %s %d) %-12s %s\n", mark, i+1, a.Name, a.Email)
	}
	fmt.Print("\n" + i18n.Tr("tui.pickPrompt"))

	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && strings.TrimSpace(line) == "" {
		// 非交互（管道 EOF）且没给选择：不猜，静默退出。
		// 用户主动取消不是错误：退出码必须为 0，否则脚本里会误判失败。
		return nil
	}
	choice := strings.TrimSpace(line)
	if choice == "" {
		return nil
	}

	name := choice
	if n, err := strconv.Atoi(choice); err == nil {
		if n < 1 || n > len(accounts) {
			return i18n.Errorf("tui.badChoice", choice)
		}
		name = accounts[n-1].Name
	}

	a, err := pool.Load(name)
	if err != nil {
		return err
	}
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
