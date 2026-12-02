package standalone

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
	"tg-attendance/backend/internal/tgbot"
	"tg-attendance/backend/services"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

type webhookTestTransport func(*http.Request) (*http.Response, error)

func TestQuickBackClearsOnlySuccessfulReminder(t *testing.T) {
	previous := http.DefaultClient
	t.Cleanup(func() { http.DefaultClient = previous })
	for idx, tc := range []struct {
		code         int
		data         string
		cleanupFails bool
	}{
		{0, `{"groupReplySent":true}`, false},
		{0, `{"groupReplyHtml":"returned"}`, false},
		{0, `{}`, false},
		{400, `{}`, false},
		{0, `{"groupReplySent":true}`, true},
	} {
		cleared := 0
		http.DefaultClient = &http.Client{Transport: webhookTestTransport(func(r *http.Request) (*http.Response, error) {
			body := `{"code":0,"data":{}}`
			if strings.HasSuffix(r.URL.Path, "/callback-back") {
				body = fmt.Sprintf(`{"code":%d,"data":%s}`, tc.code, tc.data)
			}
			if r.URL.Host == "api.telegram.org" {
				body = `{"ok":true,"result":{"message_id":1}}`
			}
			if strings.HasSuffix(r.URL.Path, "/editMessageReplyMarkup") {
				cleared++
				var payload struct {
					ChatID    int64 `json:"chat_id"`
					MessageID int64 `json:"message_id"`
					Markup    struct {
						Keyboard [][]interface{} `json:"inline_keyboard"`
					} `json:"reply_markup"`
				}
				if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
					t.Fatal(err)
				}
				if payload.ChatID != -123 || payload.MessageID != 42 || payload.Markup.Keyboard == nil || len(payload.Markup.Keyboard) != 0 {
					t.Fatalf("wrong keyboard cleanup: %+v", payload)
				}
				if tc.cleanupFails {
					return nil, fmt.Errorf("simulated network failure")
				}
			}
			return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}, nil
		})}
		body := []byte(fmt.Sprintf(`{"update_id":%d,"callback_query":{"id":"callback","from":{"id":123},"data":"qb:session","message":{"message_id":42,"chat":{"id":-123,"type":"supergroup"}}}}`, 990000+idx))
		err := tgbot.ProcessDurableUpdate(tgbot.Options{BotToken: "test", BackendURL: "https://backend.test", WorkerSecret: "test"}, body, time.Now())
		if err != nil {
			t.Fatalf("case %d: cleanup changed business result: %v", idx, err)
		}
		want := 1
		if tc.code != 0 {
			want = 0
		}
		if cleared != want {
			t.Fatalf("case %d: cleanup calls=%d want=%d", idx, cleared, want)
		}
	}
}

func TestOverviewMonitorPermissionsIndependent(t *testing.T) {
	for _, tc := range []struct {
		name                  string
		grants                []string
		home, monitor, action int
	}{
		{"home", []string{"overview:view"}, 204, 403, 403},
		{"monitor", []string{"monitor:view"}, 403, 204, 403},
		{"monitor operator", []string{"monitor:view", "monitor:approve"}, 403, 204, 204},
		{"both", []string{"overview:view", "monitor:view"}, 204, 204, 403},
		{"action without view", []string{"monitor:approve"}, 403, 403, 403},
		{"retired action", []string{"overview:view", "overview:approve"}, 204, 403, 403},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := gin.New()
			r.Use(func(c *gin.Context) { c.Set("standaloneRole", "member"); c.Set("permissions", tc.grants) }, (Auth{}).Access())
			for _, route := range []struct {
				method, path string
				want         int
			}{
				{"GET", "/api/v1/standalone/overview", tc.home},
				{"GET", "/api/v1/standalone/status", tc.monitor},
				{"GET", "/api/v1/standalone/notifications", tc.monitor},
				{"GET", "/api/v1/standalone/business-outbox/dead-letters", tc.monitor},
				{"POST", "/api/v1/standalone/inbox/:id/wake", tc.action},
				{"POST", "/api/v1/standalone/inbox/:id/resolve", tc.action},
				{"POST", "/api/v1/standalone/notifications/:id/retry", tc.action},
				{"POST", "/api/v1/standalone/business-outbox/dead-letters/:id/retry", tc.action},
			} {
				r.Handle(route.method, route.path, func(c *gin.Context) { c.Status(204) })
				w := httptest.NewRecorder()
				r.ServeHTTP(w, httptest.NewRequest(route.method, strings.ReplaceAll(route.path, ":id", "1"), nil))
				if w.Code != route.want {
					t.Errorf("%s: got %d want %d", route.path, w.Code, route.want)
				}
			}
		})
	}
	if got := normalizeGrants([]string{"overview:view", "overview:approve", "monitor:view", "monitor:approve"}); strings.Join(got, ",") != "overview:view,monitor:view,monitor:approve" {
		t.Fatalf("permission catalog did not separate modules: %v", got)
	}
}

func TestMonitorPermissionMigration(t *testing.T) {
	dsn := os.Getenv("WEBHOOK_TEST_DSN")
	if dsn == "" {
		t.Skip("WEBHOOK_TEST_DSN not set")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	schema := fmt.Sprintf("monitor_test_%d", time.Now().UnixNano())
	if _, err = db.ExecContext(ctx, "CREATE SCHEMA "+schema+"; SET search_path TO "+schema); err != nil {
		t.Fatal(err)
	}
	defer db.Exec("DROP SCHEMA " + schema + " CASCADE")
	if _, err = db.ExecContext(ctx, `CREATE TABLE standalone_schema(version integer PRIMARY KEY);
CREATE TABLE roles(name text, permissions jsonb, updated_at timestamptz);
INSERT INTO roles VALUES ('viewer','["overview:view"]',NOW()),('operator','["overview:view","overview:approve"]',NOW()),('unrelated','["attendance:view"]',NOW());`); err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile("../../services/deployment.go")
	if err != nil {
		t.Fatal(err)
	}
	match := regexp.MustCompile("(?s)if version < 18 \\{.*?ExecContext\\(ctx, `(.+?)`\\)").FindSubmatch(source)
	if len(match) != 2 {
		t.Fatal("migration 18 missing")
	}
	if _, err = db.ExecContext(ctx, string(match[1])); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"viewer": "overview:view,monitor:view", "operator": "overview:view,monitor:view,monitor:approve", "unrelated": "attendance:view"} {
		var raw []byte
		if err = db.QueryRowContext(ctx, "SELECT permissions FROM roles WHERE name=$1", name).Scan(&raw); err != nil {
			t.Fatal(err)
		}
		var grants []string
		if err = json.Unmarshal(raw, &grants); err != nil || strings.Join(grants, ",") != want {
			t.Fatalf("%s permissions: %s, %v", name, raw, err)
		}
	}
	var version int
	if err = db.QueryRowContext(ctx, "SELECT MAX(version) FROM standalone_schema").Scan(&version); err != nil || version != 18 {
		t.Fatalf("migration marker: %d, %v", version, err)
	}
}

func (f webhookTestTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestInboxOperationAndReplyTracking(t *testing.T) {
	previous := http.DefaultClient
	t.Cleanup(func() { http.DefaultClient = previous })
	for idx, tc := range []struct {
		text, operation                      string
		rejected, replyFailure, backendReply bool
	}{
		{"/checkin_day", "白班上班打卡", false, false, false},
		{"/checkout", "下班打卡", true, false, false},
		{"/back", "回座打卡", false, true, false},
		{"/ci 小厕", "活动打卡（小厕）", false, false, true},
		{"/start", "启动机器人", false, false, false},
		{"/chatid", "群组 ID 查询", false, true, false},
	} {
		t.Run(tc.operation, func(t *testing.T) {
			http.DefaultClient = &http.Client{Transport: webhookTestTransport(func(r *http.Request) (*http.Response, error) {
				body := `{"code":0,"data":{}}`
				if strings.HasSuffix(r.URL.Path, "/config") {
					body = `{"code":0,"data":{"activities":[{"name":"小厕"}]}}`
				}
				if strings.HasSuffix(r.URL.Path, "/resolve-ci") {
					body = `{"code":0,"data":{"activityName":"小厕"}}`
				}
				if strings.HasSuffix(r.URL.Path, "/checkin") || strings.HasSuffix(r.URL.Path, "/checkout") || strings.Contains(r.URL.Path, "/activity/") {
					body = fmt.Sprintf(`{"code":0,"data":{"groupReplySent":%t,"groupReplyHtml":"ok"}}`, tc.backendReply)
					if tc.rejected {
						body = `{"code":400,"message":"rejected","data":{}}`
					}
				}
				if r.URL.Host == "api.telegram.org" {
					body = `{"ok":true,"result":{"message_id":1}}`
					if tc.replyFailure {
						body = `{"ok":false,"description":"simulated rejection"}`
					}
				}
				return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}, nil
			})}
			body, _ := json.Marshal(map[string]interface{}{"update_id": 900000 + idx, "message": map[string]interface{}{"message_id": 1, "from": map[string]interface{}{"id": 900000 + idx}, "chat": map[string]interface{}{"id": 900000 + idx, "type": "private"}, "text": tc.text}})
			outcome := &tgbot.UpdateOutcome{}
			err := tgbot.ProcessDurableUpdate(tgbot.Options{Outcome: outcome, BotToken: "test", BackendURL: "https://backend.test", WorkerSecret: "test"}, body, time.Now())
			got := outcome.Description(err != nil)
			if !strings.Contains(got, tc.operation) {
				t.Fatalf("operation missing: %s", got)
			}
			if tc.replyFailure {
				if err == nil || !strings.Contains(got, "回复发送异常") {
					t.Fatalf("reply rejection hidden: %s, %v", got, err)
				}
			} else if err != nil || !strings.Contains(got, "回复已发送") {
				t.Fatalf("reply success missing: %s, %v", got, err)
			}
			if tc.rejected && !strings.Contains(got, "业务请求被拒绝") {
				t.Fatalf("business rejection hidden: %s", got)
			}
			if idx == 0 || idx == 2 || idx == 3 {
				if !strings.Contains(got, "打卡业务成功") {
					t.Fatalf("business success missing: %s", got)
				}
			}
		})
	}
}

func TestWebhookRateLimitCancellation(t *testing.T) {
	previous := http.DefaultClient
	t.Cleanup(func() { http.DefaultClient = previous })
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	calls := 0
	http.DefaultClient = &http.Client{Transport: webhookTestTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		cancel()
		return &http.Response{StatusCode: 429, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(`{"ok":false,"error_code":429,"parameters":{"retry_after":10}}`))}, nil
	})}
	started := time.Now()
	err := tgbot.RegisterDurableWebhook(tgbot.Options{Context: ctx, BotToken: "test", WebhookSecret: "secret", WebhookURL: "https://example.test/webhook"})
	if err != context.Canceled || calls != 1 || time.Since(started) > time.Second {
		t.Fatalf("cancellation did not stop rate-limit retry: calls=%d err=%v", calls, err)
	}
}

func TestWebhookCrossConnectionLock(t *testing.T) {
	dsn := os.Getenv("WEBHOOK_TEST_DSN")
	if dsn == "" {
		t.Skip("WEBHOOK_TEST_DSN not set")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	owner, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	if _, err = owner.ExecContext(ctx, "SELECT pg_advisory_lock(84392704)"); err != nil {
		t.Fatal(err)
	}
	defer owner.ExecContext(context.Background(), "SELECT pg_advisory_unlock(84392704)")
	svc := services.NewWorkforceTelegramService(db, nil)
	for _, update := range []bool{false, true} {
		attempt, stop := context.WithTimeout(ctx, 100*time.Millisecond)
		if update {
			_, err = svc.UpdateSettings(attempt, map[string]interface{}{})
		} else {
			_, err = svc.RegisterConfiguredWebhook(attempt, "8080")
		}
		stop()
		if err == nil || !strings.Contains(err.Error(), "配置操作繁忙") {
			t.Fatalf("operation bypassed another session's configuration lock: %v", err)
		}
	}
	if _, err = owner.ExecContext(ctx, "SELECT pg_advisory_unlock(84392704)"); err != nil {
		t.Fatal(err)
	}
	other, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	var acquired bool
	if err = other.QueryRowContext(ctx, "SELECT pg_try_advisory_lock(84392704)").Scan(&acquired); err != nil || !acquired {
		t.Fatalf("cancelled waiter leaked a lock: %v", err)
	}
	_, _ = other.ExecContext(ctx, "SELECT pg_advisory_unlock(84392704)")
}

func TestWebhookRegistrationFailureThenRetry(t *testing.T) {
	previous := http.DefaultClient
	t.Cleanup(func() { http.DefaultClient = previous })
	calls := 0
	http.DefaultClient = &http.Client{Transport: webhookTestTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.Host != "api.telegram.org" || !strings.HasSuffix(r.URL.Path, "/setWebhook") {
			return nil, fmt.Errorf("unexpected test request")
		}
		var payload map[string]interface{}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			return nil, err
		}
		if payload["drop_pending_updates"] != false || payload["secret_token"] != "test-secret" || payload["url"] != "https://example.test/telegram/webhook" {
			return nil, fmt.Errorf("unsafe registration payload: %v", payload)
		}
		body := `{"ok":false,"description":"simulated registration failure"}`
		if calls > 1 {
			body = `{"ok":true,"result":true}`
		}
		return &http.Response{StatusCode: 200, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	opts := tgbot.Options{BotToken: "test-token", WebhookSecret: "test-secret", WebhookURL: "https://example.test/telegram/webhook"}
	if err := tgbot.RegisterDurableWebhook(opts); err == nil {
		t.Fatal("registration failure was hidden")
	}
	if err := tgbot.RegisterDurableWebhook(opts); err != nil {
		t.Fatalf("retry failed: %v", err)
	}
	if calls != 2 {
		t.Fatalf("unexpected registration count %d", calls)
	}
	opts.WebhookURL = "http://example.test/telegram/webhook"
	if err := tgbot.RegisterDurableWebhook(opts); err == nil || calls != 2 {
		t.Fatal("invalid URL must fail before network call")
	}
}

// Run only against a disposable database: the fixture creates its own schema.
func TestWebhookInboxIntegration(t *testing.T) {
	dsn := os.Getenv("WEBHOOK_TEST_DSN")
	if dsn == "" {
		t.Skip("WEBHOOK_TEST_DSN not set")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	// A session-local search path keeps production table names isolated.
	schema := fmt.Sprintf("webhook_test_%d", time.Now().UnixNano())
	if _, err = db.ExecContext(ctx, "CREATE SCHEMA "+schema+"; SET search_path TO "+schema); err != nil {
		t.Fatal(err)
	}
	defer db.Exec("DROP SCHEMA " + schema + " CASCADE")
	_, err = db.ExecContext(ctx, `CREATE TABLE standalone_schema(version integer PRIMARY KEY);
CREATE TABLE wf_telegram_settings(bot_id bigint,webhook_secret text,updated_at timestamptz DEFAULT NOW());
INSERT INTO wf_telegram_settings(bot_id,webhook_secret) VALUES(101,'old-secret');
CREATE TABLE standalone_inbox(update_id bigint PRIMARY KEY,body jsonb NOT NULL,status text DEFAULT 'pending',received_at timestamptz DEFAULT NOW(),started_at timestamptz,finished_at timestamptz,note text DEFAULT '');
INSERT INTO standalone_inbox(update_id,body,status) VALUES(55,'{"update_id":55}','done');`)
	if err != nil {
		t.Fatal(err)
	}
	// Execute the actual shipped migration, not a rewritten copy of its SQL.
	source, err := os.ReadFile("../../services/deployment.go")
	if err != nil {
		t.Fatal(err)
	}
	match := regexp.MustCompile("(?s)if version < 17 \\{.*?ExecContext\\(ctx, `(.+?)`\\)").FindSubmatch(source)
	if len(match) != 2 {
		t.Fatal("migration 17 not found")
	}
	if _, err = db.ExecContext(ctx, string(match[1])); err != nil {
		t.Fatal(err)
	}
	var bot, update int64
	if err = db.QueryRowContext(ctx, "SELECT bot_id,telegram_update_id FROM standalone_inbox WHERE update_id=55").Scan(&bot, &update); err != nil || bot != 101 || update != 55 {
		t.Fatalf("history migration: bot=%d update=%d err=%v", bot, update, err)
	}
	inbox := &Inbox{DB: db, Wake: make(chan struct{}, 1)}
	r := gin.New()
	r.POST("/webhook", inbox.Accept)
	send := func(secret, body string, want int) {
		t.Helper()
		req := httptest.NewRequest("POST", "/webhook", strings.NewReader(body))
		req.Header.Set("X-Telegram-Bot-Api-Secret-Token", secret)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("webhook status=%d want=%d", w.Code, want)
		}
	}
	send("old-secret", `{"update_id":56}`, 200)
	send("old-secret", `{"update_id":56}`, 200)
	send("wrong", `{"update_id":57}`, 403)
	send("old-secret", `{}`, 400)
	var count int
	if err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM standalone_inbox").Scan(&count); err != nil || count != 2 {
		t.Fatalf("dedup count=%d err=%v", count, err)
	}
	if _, err = db.ExecContext(ctx, "UPDATE standalone_inbox SET status='done'; UPDATE wf_telegram_settings SET bot_id=202,webhook_secret='new-secret'"); err != nil {
		t.Fatal(err)
	}
	send("old-secret", `{"update_id":57}`, 403)
	send("new-secret", `{"update_id":56}`, 200)
	send("new-secret", `{"update_id":56}`, 200)
	if _, _, found, err := inbox.claimHeadJob(ctx, 101); err != nil || found {
		t.Fatalf("stale bot claimed new update: %v %v", found, err)
	}
	job, _, found, err := inbox.claimHeadJob(ctx, 202)
	if err != nil || !found || job.id <= 55 {
		t.Fatalf("new bot claim: %+v %v %v", job, found, err)
	}
	if err = db.QueryRowContext(ctx, "SELECT COUNT(*) FROM standalone_inbox WHERE telegram_update_id=56").Scan(&count); err != nil || count != 2 {
		t.Fatalf("cross-bot isolation count=%d err=%v", count, err)
	}
}

func TestNormalizeToolLinks(t *testing.T) {
	ok := []toolLink{
		{Name: "  工单系统  ", URL: " https://example.com/path?q=1#top "},
		{ID: "keep-1", Name: "Docs", URL: "http://docs.example.org:8080/a"},
	}
	got, err := normalizeToolLinks(ok)
	if err != nil {
		t.Fatalf("valid links rejected: %v", err)
	}
	if got[0].Name != "工单系统" || got[0].URL != "https://example.com/path?q=1#top" || got[0].ID == "" {
		t.Fatalf("unexpected normalization: %+v", got[0])
	}
	if got[1].ID != "keep-1" {
		t.Fatalf("valid id must be kept, got %q", got[1].ID)
	}

	dup, err := normalizeToolLinks([]toolLink{
		{ID: "same", Name: "a", URL: "https://a.example"},
		{ID: "same", Name: "b", URL: "https://b.example"},
	})
	if err != nil || dup[0].ID == dup[1].ID {
		t.Fatalf("duplicate ids must be regenerated: %+v err=%v", dup, err)
	}

	bad := map[string]toolLink{
		"javascript scheme":  {Name: "x", URL: "javascript:alert(1)"},
		"data scheme":        {Name: "x", URL: "data:text/html,<script>alert(1)</script>"},
		"file scheme":        {Name: "x", URL: "file:///etc/passwd"},
		"ftp scheme":         {Name: "x", URL: "ftp://example.com/a"},
		"no scheme":          {Name: "x", URL: "example.com/a"},
		"scheme only":        {Name: "x", URL: "https://"},
		"relative":           {Name: "x", URL: "/admin"},
		"protocol relative":  {Name: "x", URL: "//example.com"},
		"space in url":       {Name: "x", URL: "https://exa mple.com"},
		"newline in url":     {Name: "x", URL: "https://example.com/\nfoo"},
		"credentials":        {Name: "x", URL: "https://user:pass@example.com"},
		"empty url":          {Name: "x", URL: "  "},
		"empty name":         {Name: "   ", URL: "https://example.com"},
		"name control char":  {Name: "a\x07b", URL: "https://example.com"},
		"name too long":      {Name: strings.Repeat("字", toolLinkNameMax+1), URL: "https://example.com"},
		"url too long":       {Name: "x", URL: "https://example.com/" + strings.Repeat("a", toolLinkURLMax)},
		"upper JAVASCRIPT":   {Name: "x", URL: "JAVASCRIPT:alert(1)"},
		"vbscript":           {Name: "x", URL: "vbscript:msgbox(1)"},
		"encoded js in http": {Name: "x", URL: "javascript://example.com/%0Aalert(1)"},
	}
	for label, item := range bad {
		if _, err := normalizeToolLinks([]toolLink{item}); err == nil {
			t.Errorf("%s: expected rejection for %+v", label, item)
		}
	}

	if _, err := normalizeToolLinks([]toolLink{{Name: strings.Repeat("字", toolLinkNameMax), URL: "https://example.com"}}); err != nil {
		t.Errorf("a name of exactly %d characters must be accepted: %v", toolLinkNameMax, err)
	}
	many := make([]toolLink, toolLinksMax+1)
	for i := range many {
		many[i] = toolLink{Name: "n", URL: "https://example.com"}
	}
	if _, err := normalizeToolLinks(many); err == nil {
		t.Errorf("more than %d links must be rejected", toolLinksMax)
	}
	if empty, err := normalizeToolLinks(nil); err != nil || len(empty) != 0 {
		t.Errorf("nil list must clear the links: %v %v", empty, err)
	}
}

func TestNormalizeToolLinkIcons(t *testing.T) {
	const png = "data:image/png;base64,iVBORw0KGgo="
	good, err := normalizeToolLinks([]toolLink{
		{Name: "a", URL: "https://a.example"},
		{Name: "b", URL: "https://b.example", Icon: "  " + png + "  "},
		{Name: "c", URL: "https://c.example", Icon: "https://c.example/logo.png"},
		{Name: "d", URL: "https://d.example", Icon: "data:image/svg+xml;base64,PHN2Zy8+"},
	})
	if err != nil {
		t.Fatalf("valid icons rejected: %v", err)
	}
	if good[0].Icon != "" || good[1].Icon != png || good[2].Icon != "https://c.example/logo.png" || good[3].Icon == "" {
		t.Fatalf("unexpected icons: %+v", good)
	}

	bad := map[string]string{
		"javascript":     "javascript:alert(1)",
		"html data url":  "data:text/html;base64,PHNjcmlwdD4=",
		"bad base64":     "data:image/png;base64,@@@",
		"ftp":            "ftp://example.com/a.png",
		"relative":       "/a.png",
		"space":          "https://example.com/a b.png",
		"credentials":    "https://u:p@example.com/a.png",
		"too large":      "data:image/png;base64," + strings.Repeat("A", toolLinkIconMax),
		"address length": "https://example.com/" + strings.Repeat("a", siteImageURLMax),
	}
	for label, icon := range bad {
		if _, err := normalizeToolLinks([]toolLink{{Name: "x", URL: "https://example.com", Icon: icon}}); err == nil {
			t.Errorf("%s: icon %.40q must be rejected", label, icon)
		}
	}

	// 30 links with the largest allowed icon must still fit the request body limit.
	const prefix = "data:image/png;base64,"
	big := prefix + strings.Repeat("A", (toolLinkIconMax-len(prefix))/4*4) // valid base64 length
	items := make([]toolLink, toolLinksMax)
	for i := range items {
		items[i] = toolLink{Name: "n", URL: "https://example.com", Icon: big}
	}
	if _, err := normalizeToolLinks(items); err != nil {
		t.Fatalf("30 full-size icons must be accepted: %v", err)
	}
	raw, _ := json.Marshal(map[string]any{"items": items})
	if len(raw) >= toolLinksBodyMax {
		t.Fatalf("worst-case body %d bytes exceeds the %d limit", len(raw), toolLinksBodyMax)
	}
}

// Needs a real PostgreSQL: TOOLLINKS_TEST_DSN="host=... dbname=... sslmode=disable go test -run ToolLinksHandler
func TestToolLinksHandlerDB(t *testing.T) {
	dsn := os.Getenv("TOOLLINKS_TEST_DSN")
	if dsn == "" {
		t.Skip("TOOLLINKS_TEST_DSN not set")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec(`CREATE TABLE IF NOT EXISTS system_settings (key VARCHAR(128) PRIMARY KEY, value TEXT NOT NULL DEFAULT '', updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW())`); err != nil {
		t.Fatal(err)
	}
	_, _ = db.Exec(`DELETE FROM system_settings WHERE key='tool_links'`)

	gin.SetMode(gin.TestMode)
	r := gin.New()
	a := Auth{DB: db}
	r.GET("/tool-links", a.ToolLinks)
	r.PUT("/tool-links", a.ToolLinks)

	call := func(method, body string) (int, []toolLink, string) {
		req := httptest.NewRequest(method, "/tool-links", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		var resp struct {
			Message string `json:"message"`
			Data    struct {
				Items []toolLink `json:"items"`
			} `json:"data"`
		}
		_ = json.Unmarshal(w.Body.Bytes(), &resp)
		return w.Code, resp.Data.Items, resp.Message
	}

	if code, items, _ := call(http.MethodGet, ""); code != 200 || items == nil || len(items) != 0 {
		t.Fatalf("empty GET: code=%d items=%v", code, items)
	}
	code, items, _ := call(http.MethodPut, `{"items":[{"name":"工单","url":"https://example.com/a"},{"name":"文档","url":"http://docs.example.org"}]}`)
	if code != 200 || len(items) != 2 || items[0].ID == "" {
		t.Fatalf("PUT: code=%d items=%v", code, items)
	}
	code, got, _ := call(http.MethodGet, "")
	if code != 200 || len(got) != 2 || got[0].Name != "工单" || got[1].URL != "http://docs.example.org" || got[0].ID != items[0].ID {
		t.Fatalf("GET after PUT: code=%d items=%v", code, got)
	}
	if code, _, msg := call(http.MethodPut, `{"items":[{"name":"evil","url":"javascript:alert(1)"}]}`); code != 400 || msg == "" {
		t.Fatalf("javascript: must be rejected with 400, got %d %q", code, msg)
	}
	if code, _, _ := call(http.MethodPut, `not json`); code != 400 {
		t.Fatalf("malformed body must be 400, got %d", code)
	}
	if _, after, _ := call(http.MethodGet, ""); len(after) != 2 {
		t.Fatalf("rejected writes must not change the stored list: %v", after)
	}
	if _, err = db.Exec(`UPDATE system_settings SET value='[{"id":"x","name":"evil","url":"javascript:alert(1)"}]' WHERE key='tool_links'`); err != nil {
		t.Fatal(err)
	}
	if code, tampered, _ := call(http.MethodGet, ""); code != 200 || len(tampered) != 0 {
		t.Fatalf("a hand-edited unsafe row must never be served: %v", tampered)
	}
	if _, err = db.Exec(`UPDATE system_settings SET value='{broken' WHERE key='tool_links'`); err != nil {
		t.Fatal(err)
	}
	if code, broken, _ := call(http.MethodGet, ""); code != 200 || len(broken) != 0 {
		t.Fatalf("corrupt JSON must degrade to an empty list: %v", broken)
	}
	if code, cleared, _ := call(http.MethodPut, `{"items":[]}`); code != 200 || len(cleared) != 0 {
		t.Fatalf("clearing the list: code=%d items=%v", code, cleared)
	}
}

// The route policy: everyone with tools:view reads, only tools:edit may change.
func TestToolLinksRoutePolicy(t *testing.T) {
	dsn := os.Getenv("TOOLLINKS_TEST_DSN")
	if dsn == "" {
		t.Skip("TOOLLINKS_TEST_DSN not set")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec(`CREATE TABLE IF NOT EXISTS system_settings (key VARCHAR(128) PRIMARY KEY, value TEXT NOT NULL DEFAULT '', updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW())`); err != nil {
		t.Fatal(err)
	}
	gin.SetMode(gin.TestMode)
	a := Auth{DB: db}
	build := func(role string, perms []string) *gin.Engine {
		r := gin.New()
		g := r.Group("/api/v1", func(c *gin.Context) {
			c.Set("standaloneRole", role)
			c.Set("permissions", perms)
			c.Next()
		}, a.Access())
		g.GET("/standalone/tool-links", a.ToolLinks)
		g.PUT("/standalone/tool-links", a.ToolLinks)
		return r
	}
	do := func(r *gin.Engine, method string) int {
		body := ""
		if method == http.MethodPut {
			body = `{"items":[{"name":"x","url":"https://example.com"}]}`
		}
		req := httptest.NewRequest(method, "/api/v1/standalone/tool-links", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		return w.Code
	}
	cases := []struct {
		name     string
		role     string
		perms    []string
		get, put int
	}{
		{"admin", "admin", nil, 200, 200},
		{"view only", "member", []string{"tools:view"}, 200, 403},
		{"view+edit", "member", []string{"tools:view", "tools:edit"}, 200, 200},
		{"edit without view", "member", []string{"tools:edit"}, 403, 403},
		{"no tools permission", "member", []string{"overview:view"}, 403, 403},
		{"nothing", "member", nil, 403, 403},
	}
	for _, tc := range cases {
		r := build(tc.role, tc.perms)
		if got := do(r, http.MethodGet); got != tc.get {
			t.Errorf("%s: GET = %d, want %d", tc.name, got, tc.get)
		}
		if got := do(r, http.MethodPut); got != tc.put {
			t.Errorf("%s: PUT = %d, want %d", tc.name, got, tc.put)
		}
	}
}
