package service

import (
	"testing"
)

func TestValidateWebhookURL(t *testing.T) {
	bad := []string{
		"",
		"http://open.feishu.cn/open-apis/bot/v2/hook/abc",
		"https://127.0.0.1/hook",
		"https://localhost/hook",
		"https://169.254.169.254/latest/meta-data",
		"https://10.0.0.1/webhook",
		"https://192.168.1.5/webhook",
		"https://internal.local/hook",
		"ftp://example.com/hook",
	}
	for _, u := range bad {
		if _, err := validateWebhookURL(u); err == nil {
			t.Errorf("expected validateWebhookURL(%q) to fail", u)
		}
	}

	good := []string{
		"https://sctapi.ftqq.com/SCT123456.send",
		"https://open.feishu.cn/open-apis/bot/v2/hook/xyz",
		"https://api.telegram.org/bot123:abc/sendMessage?chat_id=999",
	}
	for _, u := range good {
		if _, err := validateWebhookURL(u); err != nil {
			t.Errorf("expected validateWebhookURL(%q) to pass, got %v", u, err)
		}
	}
}

func TestBuildWebhookPayload(t *testing.T) {
	types := []string{"feishu", "dingtalk", "wecom", "serverchan", "pushplus", "telegram", "generic"}
	for _, wt := range types {
		p := buildWebhookPayload(wt, "Title", "Body", 2.5, 5.0, "光之帝国", "https://proxy.thpvip.com/payment")
		if len(p) == 0 {
			t.Fatalf("empty payload for %s", wt)
		}
	}
	if p := buildWebhookPayload("serverchan", "T", "B", 1, 5, "Site", ""); p["desp"] != "B" {
		t.Errorf("expected serverchan desp=B, got %v", p["desp"])
	}
	if p := buildWebhookPayload("feishu", "T", "B", 1, 5, "Site", ""); p["msg_type"] != "text" {
		t.Errorf("expected feishu msg_type=text, got %v", p["msg_type"])
	}
}

func TestComputeCheckinStreak(t *testing.T) {
	// Empty -> streak 0, next 1
	checked, cur, next, _ := computeCheckinStreak(nil, "2026-12-29", "2026-12-28")
	if checked || cur != 0 || next != 1 {
		t.Fatalf("unexpected empty streak: %v %d %d", checked, cur, next)
	}

	// Yesterday streak 6 -> today next 7 (triggers 7-day bonus!)
	checked, cur, next, _ = computeCheckinStreak([]DailyCheckinRecord{{Date: "2026-12-28", StreakDays: 6}}, "2026-12-29", "2026-12-28")
	if checked || cur != 6 || next != 7 {
		t.Fatalf("unexpected yesterday streak: %v %d %d", checked, cur, next)
	}

	// Already checked in today
	checked, cur, next, rec := computeCheckinStreak([]DailyCheckinRecord{{Date: "2026-12-29", StreakDays: 7}}, "2026-12-29", "2026-12-28")
	if !checked || cur != 7 || next != 7 || rec == nil {
		t.Fatalf("unexpected today streak: %v %d %d %v", checked, cur, next, rec)
	}

	// Gap > 1 day -> resets to 0 / next 1
	checked, cur, next, _ = computeCheckinStreak([]DailyCheckinRecord{{Date: "2026-12-26", StreakDays: 5}}, "2026-12-29", "2026-12-28")
	if checked || cur != 0 || next != 1 {
		t.Fatalf("unexpected broken streak: %v %d %d", checked, cur, next)
	}
}

func TestComputeRandomCheckinReward(t *testing.T) {
	for i := 0; i < 50; i++ {
		v := computeRandomCheckinReward(0.05, 0.20)
		if v < 0.05 || v > 0.20 {
			t.Fatalf("reward out of bounds: %v", v)
		}
	}
}
