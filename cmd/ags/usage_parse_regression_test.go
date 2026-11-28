package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// agyUsageSample 是 `agy -p "/usage" --output-format json` 的真实响应外形
// （2026-11-28 实测，删掉无关字段）。parse 模式必须能直接吃这个形状。
const agyUsageSample = `{"conversation_id":"","status":"SUCCESS","response":"ignored","usage":{"input_tokens":0,"total_tokens":0},"command":{"name":"usage","data":{"groups":[
{"name":"Gemini Models","buckets":[
{"id":"gemini-weekly","name":"Weekly Limit Remaining","window":"weekly","remainingFraction":0.00834525,"resetTime":"2026-12-03T08:10:35Z"},
{"id":"gemini-5h","name":"Five Hour Limit Remaining","window":"5h","remainingFraction":0.6073,"resetTime":"2026-11-28T04:48:46Z"}]},
{"name":"Claude and GPT models","buckets":[
{"id":"3p-weekly","name":"Weekly Limit Remaining","window":"weekly","remainingFraction":0.5,"resetTime":"2026-12-05T01:40:40Z"}]}]}}}`

func TestParseAgyUsageMapsGroupsAndBuckets(t *testing.T) {
	sum, err := parseAgyUsageOutput([]byte(agyUsageSample))
	if err != nil {
		t.Fatalf("parseAgyUsageOutput: %v", err)
	}
	if len(sum.Groups) != 2 {
		t.Fatalf("组数 = %d，想要 2", len(sum.Groups))
	}
	g := sum.Groups[0]
	if g.DisplayName != "Gemini Models" || len(g.Buckets) != 2 {
		t.Fatalf("首组解析错误: %+v", g)
	}
	// bucketId 必须原样带过来：下游认组靠它，不靠 displayName。
	if g.Buckets[0].BucketID != "gemini-weekly" {
		t.Errorf("bucketId = %q", g.Buckets[0].BucketID)
	}
	if f, ok := g.Buckets[0].Remaining(); !ok || f > 0.01 {
		t.Errorf("weekly remaining = %v, ok=%v", f, ok)
	}
	if got := g.Buckets[1].Reset(); got.IsZero() {
		t.Errorf("resetTime 未解析: %q", g.Buckets[1].ResetTime)
	}
}

// 合法 JSON 但没有额度组：必须报错，而不是渲染一个空表让用户以为「额度没了」。
func TestParseAgyUsageRejectsJSONWithoutGroups(t *testing.T) {
	if _, err := parseAgyUsageOutput([]byte(`{"status":"SUCCESS"}`)); err == nil {
		t.Fatal("没有 groups 应报错")
	}
	if _, err := parseAgyUsageOutput([]byte(`not json`)); err == nil {
		t.Fatal("非 JSON 应报错")
	}
}

// `ags usage -file x.json` 是合规路径：不读凭据、不联网。
// 因此账号池是空的也必须照样跑通 —— 它根本不看池。
func TestUsageParseFileWorksWithEmptyPool(t *testing.T) {
	t.Setenv("AGS_DATA_DIR", t.TempDir())
	path := filepath.Join(t.TempDir(), "agy-usage.json")
	if err := os.WriteFile(path, []byte(agyUsageSample), 0o600); err != nil {
		t.Fatal(err)
	}

	out := captureStdout(t, func() {
		if err := cmdUsage([]string{"-file", path}); err != nil {
			t.Fatalf("cmdUsage -parse: %v", err)
		}
	})
	// 分组标题由 renderAccountUsage 统一转大写（groupTitle 的渲染约定）。
	for _, want := range []string{strings.ToUpper("Gemini Models"), strings.ToUpper("Claude and GPT models")} {
		if !strings.Contains(out, want) {
			t.Errorf("输出缺少 %q:\n%s", want, out)
		}
	}
}

// 文件不存在要给出可读错误，不能静默成功。
func TestUsageParseMissingFileFails(t *testing.T) {
	t.Setenv("AGS_DATA_DIR", t.TempDir())
	if err := cmdUsage([]string{"-file", filepath.Join(t.TempDir(), "nope.json")}); err == nil {
		t.Fatal("文件不存在应报错")
	}
}

// agy 的 JSON 用 snake_case（remaining_fraction / reset_time），
// 而上游 v1internal 用 camelCase。两种都得认，否则真实输出会全部解析成
// 「Quota unknown」——这正是一次真机 E2E 抓到的 bug。
const agyUsageSampleSnake = `{"status":"SUCCESS","command":{"name":"usage","data":{"groups":[
{"name":"Gemini Models","buckets":[
{"id":"gemini-weekly","name":"Weekly Limit Remaining","window":"weekly","remaining_fraction":0.6676035523414612,"reset_time":"2026-12-03T08:31:38Z"}]}]}}}`

func TestParseAgyUsageAcceptsSnakeCase(t *testing.T) {
	sum, err := parseAgyUsageOutput([]byte(agyUsageSampleSnake))
	if err != nil {
		t.Fatalf("parseAgyUsageOutput: %v", err)
	}
	b := sum.Groups[0].Buckets[0]
	rem, ok := b.Remaining()
	if !ok {
		t.Fatal("remaining_fraction 未被识别（Quota unknown 即此因）")
	}
	if rem < 0.66 || rem > 0.68 {
		t.Errorf("remaining = %v，想要 ≈0.6676", rem)
	}
	if b.Reset().IsZero() {
		t.Errorf("reset_time 未解析: %q", b.ResetTime)
	}
}
