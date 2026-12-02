package standalone

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	models "tg-attendance/backend/models"
)

// ---- 站点设置（工具 → 设置） ----
// One JSON document in system_settings (no schema change), like the custom tool links.
// Reading is public on purpose: the login page needs its copy, logo and theme before
// anyone is signed in, and nothing in here is secret. Writing needs site:edit.
const (
	siteSettingsKey = "site_settings"
	siteFaviconMax  = 100 * 1024 // data-URL length limit
	siteLogoMax     = 200 * 1024
	siteImageURLMax = 500
	// One custom icon per sidebar menu entry (data URL length; the page shrinks pictures to
	// 64px first). 19 menus * 24 KB plus the three branding images stays far below the body limit.
	siteMenuIconMax     = 24 * 1024
	siteSettingsBodyMax = 2 << 20
)

type siteSettings struct {
	SiteTitle         string   `json:"siteTitle"`
	SidebarTitle      string   `json:"sidebarTitle"`
	SidebarSubtitle   string   `json:"sidebarSubtitle"`
	FaviconURL        string   `json:"faviconUrl"`
	LogoURL           string   `json:"logoUrl"`
	TabTitleFormat    string   `json:"tabTitleFormat"`
	LoginLogoURL      string   `json:"loginLogoUrl"`
	LoginHeadline     string   `json:"loginHeadline"`
	LoginDescription  string   `json:"loginDescription"`
	LoginCardTitle    string   `json:"loginCardTitle"`
	LoginCardSubtitle string   `json:"loginCardSubtitle"`
	LoginFooter       string   `json:"loginFooter"`
	HiddenTools       []string `json:"hiddenTools"`
	ThemeID           string   `json:"themeId"`
	DefaultPage       string   `json:"defaultPage"`
	// MenuIcons maps a menu key (see siteMenuLabels) to a custom icon; a missing key means
	// "use the built-in icon".
	MenuIcons map[string]string `json:"menuIcons"`
}

var (
	siteThemeIDs = map[string]bool{
		"forest": true, "ocean": true, "indigo": true, "graphite": true,
	}
	// Pages that can be chosen as the landing page after login.
	siteLandingPages = map[string]bool{
		"/": true, "/telegram-punch": true, "/telegram-records": true, "/attendance": true,
		"/penalty-details": true, "/attendance-review": true, "/telegram": true, "/accounts": true,
		"/roles": true, "/operation-logs": true, "/password": true, "/memory": true,
	}
	// Every sidebar entry whose icon can be replaced. "/x" keys are pages, "group:*" are the two
	// collapsible groups and "tool:*" the entries of the 工具 group. The value is only used in
	// error messages; keep the keys in step with MENU_ICON_GROUPS in store/siteSettings.ts.
	siteMenuLabels = map[string]string{
		"/": "首页概览", "/telegram-punch": "后台打卡", "/telegram-records": "打卡记录",
		"/attendance": "考勤明细", "/penalty-details": "罚款详情", "/attendance-review": "待确认审批",
		"/telegram": "打卡规则", "/accounts": "子账号管理", "/roles": "角色管理",
		"/operation-logs": "操作日志", "/system-monitor": "系统监控", "/site-settings": "站点设置",
		"/password": "个人资料", "/memory": "清理内存",
		"group:tools": "「工具」分组", "group:settings": "「设置」分组",
		"tool:read": "读取文件", "tool:image": "图片编辑", "tool:config": "配置链接",
	}
	// Built-in entries of the 工具 group that can be switched off.
	siteBuiltinTools  = map[string]bool{"read": true, "image": true}
	siteImagePrefixes = []string{
		"data:image/png;base64,", "data:image/jpeg;base64,", "data:image/webp;base64,",
		"data:image/gif;base64,", "data:image/x-icon;base64,", "data:image/vnd.microsoft.icon;base64,",
		"data:image/svg+xml;base64,",
	}
)

func defaultSiteSettings() siteSettings {
	return siteSettings{
		SiteTitle:         "TG打卡考勤",
		SidebarTitle:      "TG打卡考勤",
		SidebarSubtitle:   "考勤管理工作台",
		TabTitleFormat:    "{page} - {site}",
		LoginHeadline:     "让每一次打卡，\n都有清晰的记录。",
		LoginDescription:  "Telegram 打卡、多班次、活动管理、审批与报表，集中在一个后台里。",
		LoginCardTitle:    "登录考勤工作台",
		LoginCardSubtitle: "使用管理员账号或分配给你的子账号。",
		LoginFooter:       "独立部署，数据自持，保留原有打卡体验。",
		HiddenTools:       []string{},
		ThemeID:           "forest",
		DefaultPage:       "/",
		MenuIcons:         map[string]string{},
	}
}

// dropUnknownMenuIcons removes keys that no longer name a menu, so that a menu removed in a
// later version cannot make the whole stored document fail validation.
func dropUnknownMenuIcons(m map[string]string) {
	for k := range m {
		if _, ok := siteMenuLabels[k]; !ok {
			delete(m, k)
		}
	}
}

// siteText trims and validates one text field. Required fields fall back to the
// default when left empty; optional fields may be empty (the element is then hidden).
func siteText(label, v string, max int, required bool, fallback string, multiline bool) (string, error) {
	v = strings.TrimSpace(strings.ReplaceAll(v, "\r\n", "\n"))
	if v == "" {
		if required {
			return fallback, nil
		}
		return "", nil
	}
	if utf8.RuneCountInString(v) > max {
		return "", fmt.Errorf("%s不能超过 %d 个字符", label, max)
	}
	for _, r := range v {
		if r == '\n' && multiline {
			continue
		}
		if r < 0x20 || r == 0x7f {
			return "", fmt.Errorf("%s包含不可见字符", label)
		}
	}
	return v, nil
}

// siteImage accepts an empty value (use the default), an inline image (data URL of a
// known raster/icon/svg type) or an absolute http(s) address. The result is only ever
// used as <img src> / <link rel=icon href>, where SVG cannot run scripts.
func siteImage(label, v string, maxData int) (string, error) {
	v = strings.TrimSpace(v)
	if v == "" {
		return "", nil
	}
	if strings.HasPrefix(v, "data:") {
		if len(v) > maxData {
			return "", fmt.Errorf("%s图片过大，请换一张更小的图片", label)
		}
		for _, p := range siteImagePrefixes {
			if strings.HasPrefix(v, p) {
				if _, err := base64.StdEncoding.DecodeString(v[len(p):]); err != nil {
					return "", fmt.Errorf("%s图片数据无效", label)
				}
				return v, nil
			}
		}
		return "", fmt.Errorf("%s仅支持 PNG / JPG / WebP / GIF / ICO / SVG 图片", label)
	}
	if len(v) > siteImageURLMax {
		return "", fmt.Errorf("%s图片地址不能超过 %d 个字符", label, siteImageURLMax)
	}
	for _, r := range v {
		if r <= 0x20 || r == 0x7f {
			return "", fmt.Errorf("%s图片地址不能包含空格或不可见字符", label)
		}
	}
	u, err := url.Parse(v)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil {
		return "", fmt.Errorf("%s图片地址必须是以 http:// 或 https:// 开头的有效网址", label)
	}
	return v, nil
}

// normalizeSiteSettings validates what an administrator submitted and returns the
// cleaned document. It is also applied on the way out of the database.
func normalizeSiteSettings(in siteSettings) (siteSettings, error) {
	d := defaultSiteSettings()
	var out siteSettings
	text := func(dst *string, label, v string, max int, required bool, fallback string, multiline bool) error {
		s, err := siteText(label, v, max, required, fallback, multiline)
		if err != nil {
			return err
		}
		*dst = s
		return nil
	}
	image := func(dst *string, label, v string, maxData int) error {
		s, err := siteImage(label, v, maxData)
		if err != nil {
			return err
		}
		*dst = s
		return nil
	}
	steps := []func() error{
		func() error { return text(&out.SiteTitle, "网站标题", in.SiteTitle, 30, true, d.SiteTitle, false) },
		func() error { return text(&out.SidebarTitle, "菜单标题", in.SidebarTitle, 20, true, d.SidebarTitle, false) },
		func() error { return text(&out.SidebarSubtitle, "菜单副标题", in.SidebarSubtitle, 24, false, "", false) },
		func() error {
			return text(&out.TabTitleFormat, "标签页标题格式", in.TabTitleFormat, 60, true, d.TabTitleFormat, false)
		},
		func() error { return text(&out.LoginHeadline, "登录页标题", in.LoginHeadline, 60, true, d.LoginHeadline, true) },
		func() error {
			return text(&out.LoginDescription, "登录页说明", in.LoginDescription, 160, false, "", true)
		},
		func() error {
			return text(&out.LoginCardTitle, "登录卡片标题", in.LoginCardTitle, 30, true, d.LoginCardTitle, false)
		},
		func() error {
			return text(&out.LoginCardSubtitle, "登录卡片副标题", in.LoginCardSubtitle, 60, false, "", false)
		},
		func() error { return text(&out.LoginFooter, "登录页底部文字", in.LoginFooter, 80, false, "", false) },
		func() error { return image(&out.FaviconURL, "标签页图标", in.FaviconURL, siteFaviconMax) },
		func() error { return image(&out.LogoURL, "菜单 Logo", in.LogoURL, siteLogoMax) },
		func() error { return image(&out.LoginLogoURL, "登录页 Logo", in.LoginLogoURL, siteLogoMax) },
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return siteSettings{}, err
		}
	}
	out.MenuIcons = map[string]string{}
	menuKeys := make([]string, 0, len(in.MenuIcons))
	for k := range in.MenuIcons {
		menuKeys = append(menuKeys, k)
	}
	sort.Strings(menuKeys) // deterministic error messages
	for _, k := range menuKeys {
		label, ok := siteMenuLabels[k]
		if !ok {
			return siteSettings{}, fmt.Errorf("未知的菜单：%s", k)
		}
		icon, err := siteImage("菜单「"+label+"」", in.MenuIcons[k], siteMenuIconMax)
		if err != nil {
			return siteSettings{}, err
		}
		if icon != "" {
			out.MenuIcons[k] = icon
		}
	}
	out.HiddenTools = []string{}
	seen := map[string]bool{}
	for _, id := range in.HiddenTools {
		id = strings.TrimSpace(id)
		if !siteBuiltinTools[id] {
			return siteSettings{}, fmt.Errorf("未知的内置工具：%s", id)
		}
		if !seen[id] {
			seen[id] = true
			out.HiddenTools = append(out.HiddenTools, id)
		}
	}
	out.ThemeID = strings.TrimSpace(in.ThemeID)
	if out.ThemeID == "" {
		out.ThemeID = d.ThemeID
	}
	if !siteThemeIDs[out.ThemeID] {
		return siteSettings{}, errors.New("未知的主题色")
	}
	out.DefaultPage = strings.TrimSpace(in.DefaultPage)
	if out.DefaultPage == "" {
		out.DefaultPage = d.DefaultPage
	}
	if !siteLandingPages[out.DefaultPage] {
		return siteSettings{}, errors.New("登录后默认页面无效")
	}
	return out, nil
}

func loadSiteSettings(ctx context.Context, db *sql.DB) (siteSettings, error) {
	var raw string
	err := db.QueryRowContext(ctx, `SELECT value FROM system_settings WHERE key=$1`, siteSettingsKey).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return defaultSiteSettings(), nil
	}
	if err != nil {
		return siteSettings{}, err
	}
	stored := defaultSiteSettings()
	if json.Unmarshal([]byte(raw), &stored) != nil {
		log.Printf("[site-settings] stored value is not valid JSON; using defaults")
		return defaultSiteSettings(), nil
	}
	if !siteThemeIDs[stored.ThemeID] {
		stored.ThemeID = "forest" // a theme that no longer exists must not discard the rest
	}
	dropUnknownMenuIcons(stored.MenuIcons)
	safe, err := normalizeSiteSettings(stored)
	if err != nil {
		log.Printf("[site-settings] stored value failed validation: %v; using defaults", err)
		return defaultSiteSettings(), nil
	}
	return safe, nil
}

// SiteSettings (GET, public) returns the branding the pages render with.
func (a Auth) SiteSettings(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
	defer cancel()
	s, err := loadSiteSettings(ctx, a.DB)
	if err != nil {
		models.SendInternalError(c, err)
		return
	}
	models.Send(c, 200, 0, "success", s)
}

// SaveSiteSettings (PUT, site:edit) replaces the whole document.
func (a Auth) SaveSiteSettings(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, siteSettingsBodyMax)
	var in siteSettings
	if c.ShouldBindJSON(&in) != nil {
		models.SendError(c, 400, 400, "设置内容格式错误或图片过大")
		return
	}
	clean, err := normalizeSiteSettings(in)
	if err != nil {
		models.SendError(c, 400, 400, err.Error())
		return
	}
	raw, err := json.Marshal(clean)
	if err != nil {
		models.SendInternalError(c, err)
		return
	}
	if _, err = a.DB.ExecContext(ctx, `INSERT INTO system_settings(key,value) VALUES($1,$2) ON CONFLICT(key) DO UPDATE SET value=EXCLUDED.value, updated_at=NOW()`, siteSettingsKey, string(raw)); err != nil {
		models.SendInternalError(c, err)
		return
	}
	models.Send(c, 200, 0, "success", clean)
}
