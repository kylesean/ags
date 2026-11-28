package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/kylesean/ags/internal/i18n"
	"github.com/kylesean/ags/internal/term"
)

// 本文件只做一件事：把 `agy -p "/usage" --output-format json` 打印的文本
// 渲染成人能看的表。
//
// 为什么不再自己查额度：直接查额度要调上游的内部端点
// retrieveUserQuotaSummary，而 Antigravity ToS 第 6 条禁止第三方软件借
// OAuth 访问 Service。解析官方客户端自己打印的东西不碰凭据、不联网，
// 是唯一没有条款风险的读法 —— 所以查询代码整包删掉了，只留解析与渲染。

// usageBucket 是一个额度窗口。
type usageBucket struct {
	BucketID          string   `json:"bucketId"`
	DisplayName       string   `json:"displayName"`
	Window            string   `json:"window"`
	ResetTime         string   `json:"resetTime"`
	RemainingFraction *float64 `json:"remainingFraction"`
	Description       string   `json:"description"`
}

// Remaining 返回剩余比例，以及「上游到底给没给这个字段」。
//
// 字段缺失时返回 (0, false)，调用方必须当未知处理 —— 把缺失误读成 0
// 会把一个明明还有额度的窗口显示成耗尽。
func (b *usageBucket) Remaining() (float64, bool) {
	if b == nil || b.RemainingFraction == nil {
		return 0, false
	}
	return *b.RemainingFraction, true
}

// Reset 解析 resetTime（RFC3339 UTC）。解析不出返回零值。
func (b *usageBucket) Reset() time.Time {
	if b == nil || b.ResetTime == "" {
		return time.Time{}
	}
	t, err := time.Parse(time.RFC3339, b.ResetTime)
	if err != nil {
		return time.Time{}
	}
	return t.UTC()
}

// usageGroup 是额度汇总里的一组模型。
type usageGroup struct {
	DisplayName string        `json:"displayName"`
	Description string        `json:"description"`
	Buckets     []usageBucket `json:"buckets"`
}

// usageSummary 是一次额度汇总。
type usageSummary struct {
	Description string       `json:"description"`
	Groups      []usageGroup `json:"groups"`
}

// barWidth 是进度条内部的格子数。
const barWidth = 24

// indent 是每行内容的前导空格（与标签同宽，便于阅读）。
const usageIndent = "  "

// usageBar 画一条额度条：[████████░░░░░░░░░░░░░░░░] 47.44%
func usageBar(fraction float64) string {
	if fraction < 0 {
		fraction = 0
	}
	if fraction > 1 {
		fraction = 1
	}
	filled := int(fraction*float64(barWidth) + 0.5)
	if filled < 0 {
		filled = 0
	}
	if filled > barWidth {
		filled = barWidth
	}
	return "[" + strings.Repeat("█", filled) + strings.Repeat("░", barWidth-filled) + "]"
}

// humanizeReset 把「还有多久重置」说成人话。
//
// 片段按语言拼接：中文「1天2小时」、英文「1d 2h」、日文「1日2時間」，
// 数量词与语序都不同，所以不能用一个格式串硬套。
func humanizeReset(reset, now time.Time) string {
	if reset.IsZero() {
		return ""
	}
	d := reset.Sub(now)
	if d <= 0 {
		return ""
	}
	// 向上取整到分钟：剩 30 秒说「1 分钟」，比「0 分钟」有用。
	mins := int64((d + time.Minute - 1) / time.Minute)
	days := mins / (24 * 60)
	mins -= days * 24 * 60
	hours := mins / 60
	mins -= hours * 60

	switch {
	case days > 0 && hours > 0:
		return i18n.Trf("usage.durDaysHours", days, hours)
	case days > 0:
		return i18n.Trf("usage.durDays", days)
	case hours > 0 && mins > 0:
		return i18n.Trf("usage.durHoursMins", hours, mins)
	case hours > 0:
		return i18n.Trf("usage.durHours", hours)
	default:
		return i18n.Trf("usage.durMins", mins)
	}
}

// windowLabel 把 bucket 翻成当前语言的窗口标题。
func windowLabel(b *usageBucket) string {
	if b == nil {
		return ""
	}
	switch strings.ToLower(b.Window) {
	case "5h", "five_hour", "fivehour":
		return i18n.Tr("usage.window5h")
	case "weekly", "week":
		return i18n.Tr("usage.windowWeekly")
	}
	switch {
	case strings.HasSuffix(b.BucketID, "-5h"):
		return i18n.Tr("usage.window5h")
	case strings.HasSuffix(b.BucketID, "-weekly"):
		return i18n.Tr("usage.windowWeekly")
	}
	return b.DisplayName
}

// bucketStatus 是窗口状态的一句话。
func bucketStatus(b *usageBucket, now time.Time) string {
	if b == nil {
		return ""
	}
	rem, ok := b.Remaining()
	if !ok {
		return i18n.Tr("usage.unknown")
	}
	if rem > 0 {
		return i18n.Tr("usage.available")
	}
	if in := humanizeReset(b.Reset(), now); in != "" {
		return i18n.Trf("usage.refreshesIn", in)
	}
	return i18n.Tr("usage.refreshesSoon")
}

// groupTitle 是组标题。上游给的 displayName 是英文专名（"Gemini Models"、
// "Claude and GPT models"），**不翻译** —— 它们与 agy 原生界面一致，
// 翻了反而对不上。只做大小写整形。
func groupTitle(g usageGroup) string {
	name := strings.TrimSpace(g.DisplayName)
	if name == "" {
		return "UNKNOWN GROUP"
	}
	return strings.ToUpper(name)
}

// groupRank 让输出顺序稳定：GEMINI → 3p → Argon。
func groupRank(displayName string) int {
	n := strings.ToLower(displayName)
	switch {
	case strings.Contains(n, "argon"):
		return 2
	case strings.Contains(n, "gemini"):
		return 0
	default:
		return 1
	}
}

func sortGroups(groups []usageGroup) []usageGroup {
	out := append([]usageGroup(nil), groups...)
	sort.SliceStable(out, func(i, j int) bool {
		ri, rj := groupRank(out[i].DisplayName), groupRank(out[j].DisplayName)
		if ri != rj {
			return ri < rj
		}
		return out[i].DisplayName < out[j].DisplayName
	})
	return out
}

// renderUsage 把一个额度汇总渲染成多行文本。
//
// 布局要点（多语言下最容易崩的地方）：
//   - description 实测 200+ 字符，必须按终端宽度折行，否则溢出
//   - 窗口标题与状态行长度随语言变化，一律走 Wrap
//   - 进度条用固定格数，不随语言变化，保证各组之间可纵向对比
func renderUsage(sum *usageSummary, now time.Time) string {
	var b strings.Builder

	groups := sortGroups(sum.Groups)
	if len(groups) == 0 {
		b.WriteString("\n" + i18n.Tr("usage.noGroups") + "\n")
		return b.String()
	}

	// 可用宽度要扣掉缩进，否则折行后右侧会被终端截断。
	width := term.TermWidth()
	bodyWidth := width - len(usageIndent)
	if bodyWidth < 20 {
		bodyWidth = 20
	}

	for _, g := range groups {
		b.WriteString("\n" + groupTitle(g) + "\n")
		if desc := strings.TrimSpace(g.Description); desc != "" {
			for _, line := range term.Wrap(desc, bodyWidth) {
				b.WriteString(usageIndent + line + "\n")
			}
		}
		for i := range g.Buckets {
			bk := &g.Buckets[i]
			label := windowLabel(bk)
			if label == "" {
				continue
			}
			b.WriteString("\n")
			for _, line := range term.Wrap(label, bodyWidth) {
				b.WriteString(usageIndent + line + "\n")
			}

			rem, ok := bk.Remaining()
			if !ok {
				b.WriteString(usageIndent + "[" + strings.Repeat(" ", barWidth) + "] " +
					i18n.Tr("usage.unknown") + "\n")
				continue
			}
			b.WriteString(fmt.Sprintf("%s%s %.2f%%\n", usageIndent, usageBar(rem), rem*100))
			if st := bucketStatus(bk, now); st != "" {
				for _, line := range term.Wrap(st, bodyWidth) {
					b.WriteString(usageIndent + line + "\n")
				}
			}
		}
	}
	return b.String()
}

// cmdUsage 解析 `agy -p "/usage" --output-format json` 的输出并渲染。
//
//	agy -p "/usage" --output-format json > u.json && ags usage -file u.json
//	agy -p "/usage" --output-format json | ags usage
//
// 无 -file 时读 stdin；stdin 是终端（没有管道）时直接报错，
// 否则会静默挂住等输入，用户看不出在等什么。
func cmdUsage(args []string) error {
	fs := flag.NewFlagSet("usage", flag.ContinueOnError)
	file := fs.String("file", "", i18n.Tr("flag.parseFile"))
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 0 {
		return i18n.Errorf("usage.noArgs")
	}
	return cmdUsageParse(*file)
}

func cmdUsageParse(file string) error {
	src := file
	var (
		raw []byte
		err error
	)
	if file == "" || file == "-" {
		src = i18n.Tr("usage.parseStdin")
		// stdin 是终端说明没有管道：直接报错。否则会静默阻塞等输入，
		// 用户看不出它在等什么 —— 这是 CLI 里最典型的「卡死」体感。
		if fi, statErr := os.Stdin.Stat(); statErr == nil && fi.Mode()&os.ModeCharDevice != 0 {
			return i18n.Errorf("usage.noStdin")
		}
		raw, err = io.ReadAll(os.Stdin)
	} else {
		raw, err = os.ReadFile(file)
	}
	if err != nil {
		return i18n.Errorf("usage.parseReadFail", err)
	}

	sum, err := parseAgyUsageOutput(raw)
	if err != nil {
		return err
	}

	fmt.Println(i18n.Trf("usage.parseSource", src))
	fmt.Print(renderUsage(sum, time.Now()))
	fmt.Println()
	return nil
}
