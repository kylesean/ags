package main

import (
	"strings"
	"testing"
	"time"

	"github.com/kylesean/ags/internal/i18n"
)

// RED: 只给相对时间（"in 43m"）会让人以为凭据永不过期 —— 因为每次刷新
// 都把时刻重置成"现在 + 1 小时"，相对值永远落在同一个区间。必须同时给出
// 钟点，用户才能确认「具体几点」而不用心算。
func TestFmtExpiryShowsRelativeAndClock(t *testing.T) {
	old := i18n.Current()
	i18n.SetLang(i18n.LangZH)
	defer i18n.SetLang(old)

	soon := time.Now().Add(43 * time.Minute)
	got := fmtExpiry(soon)
	if !strings.Contains(got, "43m") {
		t.Errorf("1 小时内应给出剩余分钟: %q", got)
	}
	if !strings.Contains(got, soon.Local().Format("15:04")) {
		t.Errorf("应同时给出钟点 %q，got %q", soon.Local().Format("15:04"), got)
	}
}

// RED: 已过期时只写"已过期"无法判断陈旧程度；要给出具体时刻。
func TestFmtExpiryExpiredShowsWhen(t *testing.T) {
	old := i18n.Current()
	i18n.SetLang(i18n.LangZH)
	defer i18n.SetLang(old)

	past := time.Now().Add(-72 * time.Hour)
	got := fmtExpiry(past)
	// 语言已强制为中文，直接断言文案（与 TestSetLangForces 的写法一致）。
	if !strings.Contains(got, "已过期") {
		t.Errorf("应说明已过期: %q", got)
	}
	if !strings.Contains(got, past.Local().Format("01-02 15:04")) {
		t.Errorf("应给出过期时刻 %q，got %q", past.Local().Format("01-02 15:04"), got)
	}
}

// 远期（≥1 小时）只要绝对时刻，不再叠相对值 —— token 寿命只有 1 小时，
// 走到这里通常是手工塞的异常数据。
func TestFmtExpiryFarFutureIsAbsolute(t *testing.T) {
	far := time.Now().Add(5 * time.Hour)
	if got, want := fmtExpiry(far), far.Local().Format("01-02 15:04"); got != want {
		t.Fatalf("fmtExpiry(远期) = %q，想要 %q", got, want)
	}
	if got := fmtExpiry(time.Time{}); got != i18n.Tr("common.dash") {
		t.Fatalf("零值应显示占位符，got %q", got)
	}
}

// RED: 「expires」必须点名是谁的过期时间 —— 账号不过期，access_token 才过期。
// 否则用户会把它当成「账号寿命」去理解（这正是最初的困惑）。
func TestExpiryLabelsMentionToken(t *testing.T) {
	for _, lang := range i18n.Supported() {
		for _, k := range []string{"col.expiry", "status.expiry", "status.accountLine"} {
			if v := strings.ToLower(i18n.T(lang, k)); !strings.Contains(v, "token") {
				t.Errorf("%s 的 %q = %q，没有点名 token", lang, k, i18n.T(lang, k))
			}
		}
	}
}
