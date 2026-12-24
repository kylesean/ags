// Package keyring 读取、解析并受控写入 agy 保存在 Secret Service 中的 OAuth 凭据。
//
// 读取路径供 status/add 使用；写入由 use/daemon/tui 在切换账号时调用。
// 本包使用 agy 同款库 zalando/go-keyring，保证与其字节级兼容。
package keyring

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/kylesean/ags/internal/i18n"
	"os"
	"path/filepath"
	"strings"
	"time"

	kr "github.com/zalando/go-keyring"
)

// Secret Service 中唯一条目的定位键。agy 升级可能改动，改这里即可。
const (
	Service = "gemini"

	// Username 是旧版 agy 使用的 keyring 账号名。
	Username = "antigravity"

	// UsernameUnified 是 agy 1.6+ 统一认证使用的 keyring 账号名。
	UsernameUnified = "antigravity-unified"

	unifiedTokenFile = "antigravity-oauth-token-unified"
	legacyTokenFile  = "antigravity-oauth-token"
)

// setSecret 可注入，测试不得写真实系统 Keyring。
var setSecret = kr.Set

// getSecret 可注入，测试不得读真实系统 Keyring。
var getSecret = kr.Get

// customKeyringUser 返回环境变量 AGY_KEYRING_USER 指定的自定义 keyring 账号名。
// agy 未来若再次改动 keyring username，用户无需等待 ags 发版即可临时覆盖。
func customKeyringUser() string {
	return strings.TrimSpace(os.Getenv("AGY_KEYRING_USER"))
}

// keyringReachable 报告 Secret Service 后端是否可达。
// 取到值（nil）或条目不存在（ErrNotFound）都说明后端可达；其余错误视为
// 后端不可达（Termux / 无头服务器无 DBus Secret Service）。
// 只有后端不可达时才允许降级到本地 token 文件。
func keyringReachable() bool {
	probeUser := UsernameUnified
	if cu := customKeyringUser(); cu != "" {
		probeUser = cu
	}
	_, err := getSecret(Service, probeUser)
	return err == nil || errors.Is(err, kr.ErrNotFound)
}

// fallbackPaths 返回 agy 在无 Secret Service 环境下的本地凭据文件路径。
// agy 自身在没有 DBus Secret Service 时会退化为读写该文件（Termux / 无头服务器）。
// 新版本优先使用 unified 文件，旧版本使用 legacy 文件。
// AGY_TOKEN_FILE 可覆盖，便于测试隔离或自定义存放。
func fallbackPaths() []string {
	if p := os.Getenv("AGY_TOKEN_FILE"); p != "" {
		return []string{p}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	base := filepath.Join(home, ".gemini", "antigravity-cli")
	return []string{
		filepath.Join(base, unifiedTokenFile),
		filepath.Join(base, legacyTokenFile),
	}
}

// fallbackPath 返回首选降级文件路径。
func fallbackPath() string {
	paths := fallbackPaths()
	if len(paths) == 0 {
		return ""
	}
	return paths[0]
}

// readFallbackWithSource 按优先级读取本地降级凭据文件，并推断对应的槽位名。
func readFallbackWithSource() (raw string, sourceAccount string, ok bool) {
	explicit := os.Getenv("AGY_TOKEN_FILE") != ""
	for i, p := range fallbackPaths() {
		data, err := os.ReadFile(p)
		if err != nil || strings.TrimSpace(string(data)) == "" {
			continue
		}
		if !explicit {
			if i == 0 {
				sourceAccount = UsernameUnified
			} else {
				sourceAccount = Username
			}
		}
		return strings.TrimSpace(string(data)), sourceAccount, true
	}
	return "", "", false
}

// readFallback 按优先级读取本地降级凭据文件。
func readFallback() (string, bool) {
	raw, _, ok := readFallbackWithSource()
	return raw, ok
}

// writeFallbackPath 按凭据格式选择降级写入路径，与 Keyring 槽位策略保持一致。
func writeFallbackPath(unified bool) string {
	if p := os.Getenv("AGY_TOKEN_FILE"); p != "" {
		return p
	}
	paths := fallbackPaths()
	if len(paths) == 0 {
		return ""
	}
	if unified || len(paths) == 1 {
		return paths[0]
	}
	return paths[1]
}

// unifiedFallbackExists 报告降级目录下是否已存在非空的 unified 凭据文件。
// 当用户显式通过 AGY_TOKEN_FILE 指定单文件时返回 false（由单文件模式自己托管）。
func unifiedFallbackExists() bool {
	if os.Getenv("AGY_TOKEN_FILE") != "" {
		return false
	}
	paths := fallbackPaths()
	if len(paths) == 0 {
		return false
	}
	data, err := os.ReadFile(paths[0])
	return err == nil && strings.TrimSpace(string(data)) != ""
}

// writeFallback 原子性不足但足以满足「agy 启动时读取」的场景：
// 建目录 0700、写文件 0600，并强制纠正受 umask 影响的权限。
func writeFallback(path string, raw []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		return err
	}
	return os.Chmod(path, 0o600)
}

// marshalSecret 准备要写入 Keyring / 降级文件的紧凑 JSON。
// 若凭据携带有效的 RawJSON，优先原样压缩写回，保留 agy 未来新增的任何未知字段；
// 否则按结构体序列化（兼容旧池文件或直接构造 Secret 的调用方）。
func marshalSecret(sec *Secret) ([]byte, error) {
	if trimmed := strings.TrimSpace(sec.RawJSON); trimmed != "" {
		var buf bytes.Buffer
		if err := json.Compact(&buf, []byte(trimmed)); err == nil {
			return buf.Bytes(), nil
		}
	}
	return json.Marshal(sec)
}

// targetKeyringUser 决定本次写入使用的 Keyring 账号槽位。
func targetKeyringUser(sec *Secret) string {
	if cu := customKeyringUser(); cu != "" {
		return cu
	}
	if src := strings.TrimSpace(sec.SourceAccount); src != "" {
		return src
	}
	if sec.Unified {
		return UsernameUnified
	}
	return Username
}

// Store 将完整凭据写回 agy 使用的存储：优先 Keyring；仅当 Secret Service
// 后端不可达时才降级写本地 token 文件。后端可达却写失败属于真实错误，如实上报。
// 调用方负责在写入后重启 agy，使进程重新读取凭据。
func Store(sec *Secret) error {
	if sec == nil {
		return i18n.Errorf("keyring.nilSecret")
	}
	raw, err := marshalSecret(sec)
	if err != nil {
		return i18n.Errorf("keyring.marshalFail", err)
	}
	user := targetKeyringUser(sec)
	writingLegacy := customKeyringUser() == "" && user == Username
	if writingLegacy {
		if s, gerr := getSecret(Service, UsernameUnified); gerr == nil && strings.TrimSpace(s) != "" {
			// agy 1.6+ 优先读取 antigravity-unified；若该槽位已存在却把旧凭据写进
			// antigravity，切号会被新槽位遮蔽导致静默失效。
			return i18n.Errorf("keyring.unifiedShadowed", UsernameUnified)
		}
	}
	if err := setSecret(Service, user, string(raw)); err == nil {
		return nil
	} else if keyringReachable() {
		// 后端可达却写失败：不降级——否则 agy 仍读 keyring，切换会静默失效。
		return i18n.Errorf("keyring.writeFail", err)
	}
	// 后端不可达：降级写 agy 本地 token 文件。
	if writingLegacy && unifiedFallbackExists() {
		return i18n.Errorf("keyring.unifiedShadowed", unifiedTokenFile)
	}
	if fb := writeFallbackPath(user == UsernameUnified || sec.Unified); fb != "" {
		if werr := writeFallback(fb, raw); werr == nil {
			return nil
		}
	}
	return i18n.Errorf("keyring.writeFail", err)
}

// ExpiryTime 兼容 RFC3339 字符串、Unix 秒数字面量、null 与缺失。
type ExpiryTime struct{ time.Time }

func (t *ExpiryTime) UnmarshalJSON(b []byte) error {
	s := strings.TrimSpace(string(b))
	switch {
	case s == "" || s == "null":
		return nil
	case s[0] == '"':
		var str string
		if err := json.Unmarshal(b, &str); err != nil {
			return err
		}
		if str == "" {
			return nil
		}
		tt, err := time.Parse(time.RFC3339, str)
		if err != nil {
			return fmt.Errorf("解析 expiry %q: %w", str, err)
		}
		t.Time = tt
		return nil
	default:
		var f float64
		if err := json.Unmarshal(b, &f); err != nil {
			return err
		}
		t.Time = time.Unix(int64(f), 0).UTC()
		return nil
	}
}

func (t ExpiryTime) MarshalJSON() ([]byte, error) {
	if t.Time.IsZero() {
		return []byte("null"), nil
	}
	return json.Marshal(t.Time.UTC().Format(time.RFC3339))
}

// Token 是凭据里的 token 子对象。
type Token struct {
	AccessToken  string     `json:"access_token"`
	TokenType    string     `json:"token_type"`
	RefreshToken string     `json:"refresh_token"`
	Expiry       ExpiryTime `json:"expiry"`
}

// Secret 是 keyring 中存放的完整 JSON。
//
// ags 写的格式带 id_token（Google 签发的 JWT，里面有 email 与 aud）；agy
// 自己登录时写的是另一套：**没有 id_token**，只把邮箱放在 id_token_email。
// 两种都要能读 —— agy 一登录就会覆盖 keyring 里那唯一一条条目。
type Secret struct {
	Token      Token  `json:"token"`
	AuthMethod string `json:"auth_method"`
	IDToken    string `json:"id_token,omitempty"`

	// IDTokenEmail 是 agy schema 里的邮箱字段（对应 ags 的 id_token.email）。
	IDTokenEmail string `json:"id_token_email,omitempty"`

	// Unified 标记 agy 1.6+ 统一认证凭据；写回时需写入 antigravity-unified 槽位。
	Unified bool `json:"unified,omitempty"`

	// RawJSON 保留从 Keyring / 降级文件读出的原始凭据 JSON（不参与 Secret 序列化），
	// 供账号池原样存档并在切号时无损写回，避免 agy 新增未知字段被静默丢弃。
	RawJSON string `json:"-"`

	// SourceAccount 记录凭据来源的 Keyring 账号名（如 antigravity-unified / antigravity），
	// 仅内存携带，不参与 Secret 序列化。
	SourceAccount string `json:"-"`
}

// Claims 是 id_token JWT payload 的最小可解子集。
// 只做 base64 解码，不做签名校验（读取的是本机自家凭据）。
type Claims struct {
	Email string          `json:"email"`
	Sub   string          `json:"sub"`
	Aud   json.RawMessage `json:"aud"`
}

// Audience 返回 aud 字段的首个值（可能是单字符串或数组）。
// 对已安装应用而言，这就是 Google OAuth client_id。
func (c Claims) Audience() string {
	var s string
	if err := json.Unmarshal(c.Aud, &s); err == nil && s != "" {
		return s
	}
	var list []string
	if err := json.Unmarshal(c.Aud, &list); err == nil && len(list) > 0 {
		return list[0]
	}
	return ""
}

// rawWithSource 取出原始凭据 JSON 与其来源槽位名：优先 Secret Service；
// 仅当后端不可达时回落 agy 本地 token 文件。后端可达但无条目/条目为空一律如实报错。
func rawWithSource() (string, string, error) {
	if cu := customKeyringUser(); cu != "" {
		s, err := getSecret(Service, cu)
		if err == nil {
			if strings.TrimSpace(s) == "" {
				return "", "", i18n.Errorf("keyring.emptyEntry")
			}
			return s, cu, nil
		}
		if errors.Is(err, kr.ErrNotFound) {
			return "", "", i18n.Errorf("keyring.noEntry", Service, cu)
		}
		if raw, _, ok := readFallbackWithSource(); ok {
			return raw, cu, nil
		}
		return "", "", i18n.Errorf("keyring.readFail", err)
	}

	s, err := getSecret(Service, UsernameUnified)
	if err == nil {
		if strings.TrimSpace(s) == "" {
			return "", "", i18n.Errorf("keyring.emptyEntry")
		}
		return s, UsernameUnified, nil
	}
	if errors.Is(err, kr.ErrNotFound) {
		// 兼容旧版 agy：unified 条目不存在时再查 legacy 账号。
		s, err = getSecret(Service, Username)
		if err == nil {
			if strings.TrimSpace(s) == "" {
				return "", "", i18n.Errorf("keyring.emptyEntry")
			}
			return s, Username, nil
		}
		if errors.Is(err, kr.ErrNotFound) {
			return "", "", i18n.Errorf("keyring.noEntry", Service, UsernameUnified)
		}
	}
	// 后端不可达：降级读 agy 本地 token 文件。
	if raw, src, ok := readFallbackWithSource(); ok {
		return raw, src, nil
	}
	return "", "", i18n.Errorf("keyring.readFail", err)
}

// Raw 取出原始凭据 JSON：优先 Secret Service；仅当后端不可达时回落
// agy 本地 token 文件。后端可达但无条目/条目为空一律如实报错，不回落到文件。
func Raw() (string, error) {
	raw, _, err := rawWithSource()
	return raw, err
}

// Parse 解析凭据 JSON。
func Parse(raw string) (*Secret, error) {
	var sec Secret
	if err := json.Unmarshal([]byte(raw), &sec); err != nil {
		return nil, i18n.Errorf("keyring.badJSON", err)
	}
	if sec.Token.AccessToken == "" && sec.Token.RefreshToken == "" {
		return nil, i18n.Errorf("keyring.tokensEmpty")
	}
	sec.RawJSON = strings.TrimSpace(raw)
	return &sec, nil
}

// Claims 解出 id_token 里的身份。
func (s *Secret) Claims() (*Claims, error) {
	if s.IDToken == "" {
		return nil, i18n.Errorf("keyring.noIDToken")
	}
	return decodeJWT(s.IDToken)
}

// ClientID 返回凭据对应的 OAuth client_id（id_token 的 aud）。
//
// 没有 id_token（agy 自己写的格式）时返回空串而不是错误：刷新时
// token.Refresh 会回落到内置客户端，把整条链路判死没有意义。
func (s *Secret) ClientID() string {
	c, err := s.Claims()
	if err != nil {
		return ""
	}
	return c.Audience()
}

// Email 返回当前登录账号的邮箱。
//
// 优先 id_token（Google 签发，最权威），解不出来时回落到 agy 写的
// id_token_email —— 否则 agy 一登录，status / list / add 就全都读不到身份。
func (s *Secret) Email() (string, error) {
	c, claimsErr := s.Claims()
	if claimsErr == nil && c.Email != "" {
		return c.Email, nil
	}
	if e := strings.TrimSpace(s.IDTokenEmail); e != "" {
		return e, nil
	}
	if claimsErr != nil {
		return "", claimsErr
	}
	return "", i18n.Errorf("keyring.noEmail")
}

// Current 一步拿到「解析后的凭据 + 邮箱」。
// 任一环节失败都会返回 err，但不会写任何东西。
func Current() (*Secret, string, error) {
	raw, src, err := rawWithSource()
	if err != nil {
		return nil, "", err
	}
	sec, err := Parse(raw)
	if err != nil {
		return nil, "", err
	}
	if src == "" && sec.Unified {
		src = UsernameUnified
	}
	sec.SourceAccount = src
	email, err := sec.Email()
	if err != nil {
		return nil, "", err
	}
	return sec, email, nil
}

// decodeJWT 解出 JWT 第二段 payload。缺 padding 也容忍。
func decodeJWT(tok string) (*Claims, error) {
	parts := strings.Split(tok, ".")
	if len(parts) < 2 {
		return nil, i18n.Errorf("keyring.idTokenSegments", len(parts))
	}
	payload, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(parts[1], "="))
	if err != nil {
		return nil, i18n.Errorf("keyring.decodeFail", err)
	}
	var c Claims
	if err := json.Unmarshal(payload, &c); err != nil {
		return nil, i18n.Errorf("keyring.claimsFail", err)
	}
	return &c, nil
}
