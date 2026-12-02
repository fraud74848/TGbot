package standalone

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"tg-attendance/backend/internal/tgbot"
	"tg-attendance/backend/services"
	"time"
)

func TestFineCurrencyReplyLanguage(t *testing.T) {
	for _, tc := range []struct {
		currency string
		mode     services.TgLangMode
		amount   float64
		want     string
	}{
		{"THB", services.TgLangEn, 12, "12 Thai baht"},
		{"THB", services.TgLangVi, 12.5, "12.50 baht Thái"},
		{"THB", services.TgLangZh, 12, "12 泰铢"},
		{"USD", services.TgLangEn, 12.5, "12.50 USD"},
		{"USD", services.TgLangVi, 12, "12 đô la Mỹ"},
		{"CNY", services.TgLangEn, 12, "12 yuan"},
		{"CNY", services.TgLangVi, 12, "12 nhân dân tệ"},
		{"CNY", services.TgLangBoth, 12, "12 元"},
		{"USD", services.TgLangZh, 12, "12 美元"},
		{"baht", services.TgLangEn, 0, "0 Thai baht"},
		{"unknown", services.TgLangEn, 12, "12 Thai baht"},
	} {
		if got := services.FormatFineAmountWithUnitForLang(tc.amount, tc.currency, tc.mode); got != tc.want {
			t.Errorf("%s/%s: got %q, want %q", tc.currency, tc.mode, got, tc.want)
		}
	}
	if got := services.FormatFineAmountWithUnit(12.5, "THB"); got != "12.50 泰铢" {
		t.Errorf("Chinese formatter changed: %q", got)
	}
}

func TestGroupHandoverPreferenceSurvivesGlobalModes(t *testing.T) {
	for _, groupEnabled := range []bool{false, true} {
		stored := &services.TgHandoverConfigRow{HandoverEnabled: groupEnabled}
		for _, modes := range [][2]bool{{false, false}, {true, false}, {true, true}, {false, true}, {false, false}} {
			got := stored.ForShiftModes(modes[0], modes[1])
			if got.HandoverEnabled != (groupEnabled && (modes[0] || modes[1])) {
				t.Fatal("effective handover mode incorrect")
			}
			got.HandoverEnabled = !groupEnabled
			if stored.HandoverEnabled != groupEnabled {
				t.Fatal("stored group preference mutated")
			}
		}
	}
}

func TestGroupKeyboardReflectsLatestModes(t *testing.T) {
	settings := &services.TelegramSettings{}
	for _, step := range []struct {
		dual, triple, info bool
		buttons            int
	}{{false, false, false, 2}, {true, false, false, 3}, {true, true, false, 4}, {false, false, false, 2}, {false, false, true, 2}} {
		settings.DualShiftEnabled, settings.TripleShiftEnabled, settings.ShowKeyboardInfoButtons = step.dual, step.triple, step.info
		kb := settings.GroupReplyKeyboard(services.TgLangZh, []string{"小厕"})
		if kb["selective"] != false {
			t.Fatal("group refresh must not be selective")
		}
		raw, err := json.Marshal(kb)
		if err != nil {
			t.Fatal(err)
		}
		var decoded struct {
			Keyboard [][]map[string]interface{} `json:"keyboard"`
		}
		if err = json.Unmarshal(raw, &decoded); err != nil {
			t.Fatal(err)
		}
		if len(decoded.Keyboard) == 0 || len(decoded.Keyboard[0]) != step.buttons {
			t.Fatalf("wrong shift buttons: %s", raw)
		}
		if step.info && !strings.Contains(string(raw), "我的记录") {
			t.Fatalf("missing information buttons: %s", raw)
		}
	}
}

func TestInboxWakeCoalescesAndCancelsMaintenance(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	i := &Inbox{Wake: make(chan struct{}, 1), maintenanceCancel: cancel}
	for n := 0; n < 100; n++ {
		i.Notify()
	}
	if ctx.Err() == nil {
		t.Fatal("wake must interrupt maintenance")
	}
	if len(i.Wake) != 1 {
		t.Fatal("repeated clicks must coalesce")
	}
	<-i.Wake
	i.Notify()
	if len(i.Wake) != 1 {
		t.Fatal("subsequent wake was lost")
	}
}

func TestInboxWorkerStatusRecovery(t *testing.T) {
	i := &Inbox{}
	if i.workerSnapshot()["state"] != "starting" {
		t.Fatal("missing initial state")
	}
	i.logBlocked(context.DeadlineExceeded)
	if i.workerSnapshot()["state"] != "blocked" {
		t.Fatal("failure must be visible")
	}
	i.setWorkerState("reconnecting")
	i.clearBlocked()
	if i.workerSnapshot()["state"] != "running" {
		t.Fatal("recovery must clear blocked state")
	}
	if !i.workerSnapshot()["lastProcessedAt"].(time.Time).IsZero() {
		t.Fatal("recovery must not claim message success")
	}
	grants := routePermissions["POST /api/v1/standalone/inbox/:id/wake"]
	if len(grants) != 1 || grants[0] != "monitor:approve" {
		t.Fatal("wake must require approval permission")
	}
}

func TestInboxCanceledSupervisorStops(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	i := &Inbox{}
	i.Run(ctx)
	if i.workerSnapshot()["state"] != "stopped" {
		t.Fatal("shutdown must stop supervisor without reconnecting")
	}
}

func TestInboxSupervisorRestartsAfterOwnerFailure(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	i := &Inbox{}
	attempts := 0
	i.supervise(ctx, func(context.Context) {
		attempts++
		if attempts == 2 {
			cancel()
		}
	}, time.Millisecond)
	if attempts != 2 {
		t.Fatalf("owner failure must restart, attempts=%d", attempts)
	}
	if i.workerSnapshot()["state"] != "stopped" {
		t.Fatal("cancel must stop retries")
	}
}

func TestInboxBusinessAndDeliveryResults(t *testing.T) {
	o := &tgbot.UpdateOutcome{}
	if strings.Contains(o.Description(false), "打卡业务成功") {
		t.Fatal("unknown must not imply success")
	}
	o.PunchSucceeded.Store(true)
	o.ReplyFailed.Store(true)
	if got := o.Description(true); !strings.Contains(got, "打卡业务成功") || !strings.Contains(got, "回复发送异常") {
		t.Fatalf("lost confirmed business result: %s", got)
	}
	r := &tgbot.UpdateOutcome{}
	r.Rejected.Store(true)
	r.ReplySucceeded.Store(true)
	if got := r.Description(false); !strings.Contains(got, "业务请求被拒绝") || !strings.Contains(got, "回复已发送") {
		t.Fatalf("rejection is not success: %s", got)
	}
	q := &tgbot.UpdateOutcome{}
	q.QuerySucceeded.Store(true)
	if !strings.Contains(q.Description(false), "查询完成") {
		t.Fatal("query missing")
	}
	if strings.Contains(q.Description(true), "查询完成") {
		t.Fatal("failure must override generic query completion")
	}
}

func TestNormalizeSiteSettings(t *testing.T) {
	d := defaultSiteSettings()

	// An empty document falls back to the defaults for required fields.
	got, err := normalizeSiteSettings(siteSettings{})
	if err != nil {
		t.Fatalf("empty settings must be accepted: %v", err)
	}
	if got.SiteTitle != d.SiteTitle || got.SidebarTitle != d.SidebarTitle || got.TabTitleFormat != d.TabTitleFormat ||
		got.ThemeID != "forest" || got.DefaultPage != "/" || got.LoginHeadline != d.LoginHeadline {
		t.Errorf("required fields must fall back to defaults, got %+v", got)
	}
	if got.SidebarSubtitle != "" || got.LoginFooter != "" || got.HiddenTools == nil || len(got.HiddenTools) != 0 {
		t.Errorf("optional fields stay empty and HiddenTools is an empty list, got %+v", got)
	}

	// A fully customised document survives, with duplicates in HiddenTools collapsed.
	custom := d
	custom.SiteTitle = "  我的考勤  "
	custom.SidebarSubtitle = ""
	custom.FaviconURL = "https://example.com/favicon.png"
	custom.LogoURL = "data:image/png;base64,iVBORw0KGgo="
	custom.HiddenTools = []string{"read", "read", "image"}
	custom.ThemeID = "ocean"
	custom.DefaultPage = "/telegram-punch"
	got, err = normalizeSiteSettings(custom)
	if err != nil {
		t.Fatalf("valid settings rejected: %v", err)
	}
	if got.SiteTitle != "我的考勤" || got.ThemeID != "ocean" || got.DefaultPage != "/telegram-punch" || len(got.HiddenTools) != 2 {
		t.Errorf("unexpected result %+v", got)
	}

	bad := map[string]func(*siteSettings){
		"title too long":      func(s *siteSettings) { s.SiteTitle = strings.Repeat("字", 31) },
		"control character":   func(s *siteSettings) { s.SidebarTitle = "a\x07b" },
		"newline in title":    func(s *siteSettings) { s.SiteTitle = "a\nb" },
		"javascript favicon":  func(s *siteSettings) { s.FaviconURL = "javascript:alert(1)" },
		"relative logo":       func(s *siteSettings) { s.LogoURL = "/logo.png" },
		"credentials in url":  func(s *siteSettings) { s.LogoURL = "https://u:p@example.com/a.png" },
		"html data url":       func(s *siteSettings) { s.LoginLogoURL = "data:text/html;base64,PGI+" },
		"broken base64":       func(s *siteSettings) { s.LogoURL = "data:image/png;base64,%%%" },
		"oversized favicon":   func(s *siteSettings) { s.FaviconURL = "data:image/png;base64," + strings.Repeat("A", siteFaviconMax) },
		"unknown tool":        func(s *siteSettings) { s.HiddenTools = []string{"nope"} },
		"unknown theme":       func(s *siteSettings) { s.ThemeID = "neon" },
		"unknown landing":     func(s *siteSettings) { s.DefaultPage = "/evil" },
		"description too big": func(s *siteSettings) { s.LoginDescription = strings.Repeat("字", 161) },
	}
	for name, mutate := range bad {
		in := d
		mutate(&in)
		if _, err := normalizeSiteSettings(in); err == nil {
			t.Errorf("%s: must be rejected", name)
		}
	}

	// The headline may span several lines; other fields may not.
	multi := d
	multi.LoginHeadline = "第一行\n第二行"
	if got, err = normalizeSiteSettings(multi); err != nil || got.LoginHeadline != "第一行\n第二行" {
		t.Errorf("multi-line headline must be kept: %v %q", err, got.LoginHeadline)
	}
}

func TestNormalizeSiteMenuIcons(t *testing.T) {
	const png = "data:image/png;base64,iVBORw0KGgo="
	d := defaultSiteSettings()

	// Nothing set: an empty (never nil) map, so the JSON document always carries {}.
	got, err := normalizeSiteSettings(siteSettings{})
	if err != nil || got.MenuIcons == nil || len(got.MenuIcons) != 0 {
		t.Fatalf("empty menu icons must be an empty map: %v %+v", err, got.MenuIcons)
	}
	if raw, _ := json.Marshal(got); !strings.Contains(string(raw), `"menuIcons":{}`) {
		t.Errorf("menuIcons must serialise as {}: %s", raw)
	}

	// Valid icons are kept (trimmed), blank ones are dropped.
	in := d
	in.MenuIcons = map[string]string{
		"/":               "  " + png + "  ",
		"group:tools":     "https://example.com/tools.png",
		"tool:config":     "data:image/svg+xml;base64,PHN2Zy8+",
		"/telegram-punch": "   ",
	}
	got, err = normalizeSiteSettings(in)
	if err != nil {
		t.Fatalf("valid menu icons rejected: %v", err)
	}
	if got.MenuIcons["/"] != png || got.MenuIcons["group:tools"] != "https://example.com/tools.png" ||
		got.MenuIcons["tool:config"] == "" || len(got.MenuIcons) != 3 {
		t.Fatalf("unexpected menu icons: %+v", got.MenuIcons)
	}

	bad := map[string]map[string]string{
		"unknown key":    {"/evil": png},
		"empty key":      {"": png},
		"javascript":     {"/": "javascript:alert(1)"},
		"html data url":  {"/": "data:text/html;base64,PGI+"},
		"broken base64":  {"/": "data:image/png;base64,%%%"},
		"relative":       {"/": "/logo.png"},
		"credentials":    {"/": "https://u:p@example.com/a.png"},
		"oversized icon": {"/": "data:image/png;base64," + strings.Repeat("A", siteMenuIconMax)},
	}
	for name, icons := range bad {
		in := d
		in.MenuIcons = icons
		if _, err := normalizeSiteSettings(in); err == nil {
			t.Errorf("%s: must be rejected", name)
		}
	}

	// A menu that no longer exists is dropped on the way out of the database instead of
	// invalidating the whole stored document.
	stored := map[string]string{"/": png, "/removed-page": png}
	dropUnknownMenuIcons(stored)
	if len(stored) != 1 || stored["/"] != png {
		t.Errorf("unknown menu keys must be dropped: %+v", stored)
	}
	dropUnknownMenuIcons(nil) // must not panic

	// The worst case (every menu with a maximum-size icon plus the three branding images)
	// is accepted and still fits the request body limit.
	const prefix = "data:image/png;base64,"
	fill := func(max int) string { return prefix + strings.Repeat("A", (max-len(prefix))/4*4) }
	worst := d
	worst.FaviconURL, worst.LogoURL, worst.LoginLogoURL = fill(siteFaviconMax), fill(siteLogoMax), fill(siteLogoMax)
	worst.MenuIcons = map[string]string{}
	for k := range siteMenuLabels {
		worst.MenuIcons[k] = fill(siteMenuIconMax)
	}
	if _, err := normalizeSiteSettings(worst); err != nil {
		t.Fatalf("worst-case settings rejected: %v", err)
	}
	raw, _ := json.Marshal(worst)
	if len(raw) >= siteSettingsBodyMax {
		t.Fatalf("worst-case body %d bytes exceeds the %d limit", len(raw), siteSettingsBodyMax)
	}
}
