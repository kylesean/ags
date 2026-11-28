package main

import (
	"encoding/json"

	"github.com/kylesean/ags/internal/i18n"
)

// agyBucket 是一个额度窗口。
//
// 两套字段名都要认：agy 的 print 模式输出 snake_case（`remaining_fraction`、
// `reset_time`，实测 2026-11-28），而上游 v1internal 用 camelCase。
// 只认一种的后果不是报错，而是全体显示「Quota unknown」——这种静默失败
// 最难发现，所以两种都收，蛇形优先（那是官方 CLI 的自报格式）。
type agyBucket struct {
	ID                string   `json:"id"`
	Name              string   `json:"name"`
	Window            string   `json:"window"`
	RemainingFraction *float64 `json:"remaining_fraction"`
	RemainingCamel    *float64 `json:"remainingFraction"`
	ResetTime         string   `json:"reset_time"`
	ResetCamel        string   `json:"resetTime"`
	Description       string   `json:"description"`
}

// remaining 返回剩余比例；两种写法都没有时返回 nil（未知，不是 0）。
func (b agyBucket) remaining() *float64 {
	if b.RemainingFraction != nil {
		return b.RemainingFraction
	}
	return b.RemainingCamel
}

// reset 返回重置时刻的原始字符串。
func (b agyBucket) reset() string {
	if b.ResetTime != "" {
		return b.ResetTime
	}
	return b.ResetCamel
}

// agyUsageEnvelope 是 `agy -p "/usage" --output-format json` 的响应外形。
//
// 只取用得到的部分：print 模式把结果包在 command.data 里，
// 额度组在 data.groups，窗口在 groups[].buckets。字段名与 quota.Summary
// 不同名（id/name 对 bucketId/displayName），所以必须显式映射。
type agyUsageEnvelope struct {
	Command struct {
		Data struct {
			Groups []struct {
				Name    string      `json:"name"`
				Buckets []agyBucket `json:"buckets"`
			} `json:"groups"`
		} `json:"data"`
	} `json:"command"`
}

// parseAgyUsageOutput 把 agy 的 /usage JSON 映射成 quota.Summary。
//
// 为什么要这条路径：直接查额度要走内部端点 retrieveUserQuotaSummary，
// 而 Antigravity ToS 第 6 条禁止第三方软件借 OAuth 访问 Service。
// 解析官方 CLI 自己打印的文本不碰凭据、不联网，是唯一没有合规问题的读法。
func parseAgyUsageOutput(raw []byte) (*usageSummary, error) {
	var env agyUsageEnvelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, i18n.Errorf("usage.parseFail", err)
	}

	groups := env.Command.Data.Groups
	if len(groups) == 0 {
		return nil, i18n.Errorf("usage.parseEmpty")
	}

	sum := &usageSummary{}
	for _, g := range groups {
		grp := usageGroup{DisplayName: g.Name}
		for _, b := range g.Buckets {
			grp.Buckets = append(grp.Buckets, usageBucket{
				BucketID:          b.ID,
				DisplayName:       b.Name,
				Window:            b.Window,
				RemainingFraction: b.remaining(),
				ResetTime:         b.reset(),
				Description:       b.Description,
			})
		}
		sum.Groups = append(sum.Groups, grp)
	}
	return sum, nil
}
