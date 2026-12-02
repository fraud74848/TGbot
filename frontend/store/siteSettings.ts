import { defineStore } from "pinia";
import { computed, ref } from "vue";
import request from "../api/request";
import { canOpenPage } from "./user";
import { safeToolIcon } from "./toolLinks";
import {
  Odometer, Position, Tickets, Calendar, Wallet, Checked, AlarmClock, User, Lock, List, Monitor,
  Brush, Delete, Suitcase, Setting, Document, Picture, Operation,
} from "@element-plus/icons-vue";

// 站点设置（工具 → 设置）。读取接口是公开的（登录页也要用），保存需要 site:edit。
export type SiteSettings = {
  siteTitle: string;
  sidebarTitle: string;
  sidebarSubtitle: string;
  faviconUrl: string;
  logoUrl: string;
  tabTitleFormat: string;
  loginLogoUrl: string;
  loginHeadline: string;
  loginDescription: string;
  loginCardTitle: string;
  loginCardSubtitle: string;
  loginFooter: string;
  hiddenTools: string[];
  themeId: string;
  defaultPage: string;
  // 自定义菜单图标：菜单 key（见 MENU_ICON_GROUPS）→ 图片；没有的 key 使用内置图标
  menuIcons: Record<string, string>;
};

export const DEFAULT_ICON = "https://raw.githubusercontent.com/dh1888/dh18/main/ico/DHPG.png";

export const DEFAULT_SETTINGS: SiteSettings = {
  siteTitle: "TG打卡考勤",
  sidebarTitle: "TG打卡考勤",
  sidebarSubtitle: "考勤管理工作台",
  faviconUrl: "",
  logoUrl: "",
  tabTitleFormat: "{page} - {site}",
  loginLogoUrl: "",
  loginHeadline: "让每一次打卡，\n都有清晰的记录。",
  loginDescription: "Telegram 打卡、多班次、活动管理、审批与报表，集中在一个后台里。",
  loginCardTitle: "登录考勤工作台",
  loginCardSubtitle: "使用管理员账号或分配给你的子账号。",
  loginFooter: "独立部署，数据自持，保留原有打卡体验。",
  hiddenTools: [],
  themeId: "forest",
  defaultPage: "/",
  menuIcons: {},
};

export type ThemePreset = {
  id: string;
  name: string;
  primary: string;
  hover: string;
  sideBg: string;
  sideHover: string;
  sideActive: string;
  sideAccent: string;
  sideMuted: string;
};

// 第一个就是现在的默认配色（墨绿）。
export const THEME_PRESETS: ThemePreset[] = [
  { id: "forest", name: "极光墨绿（默认）", primary: "#205c50", hover: "#347567", sideBg: "radial-gradient(130% 55% at 0% 0%, rgba(34,211,184,.30), transparent 62%), radial-gradient(110% 50% at 100% 100%, rgba(34,158,217,.26), transparent 60%), linear-gradient(165deg, #0f3d3a 0%, #102b2d 50%, #0b2340 100%)", sideHover: "rgba(255,255,255,.08)", sideActive: "linear-gradient(90deg, rgba(34,211,184,.42), rgba(34,158,217,.14))", sideAccent: "#d6f4cb", sideMuted: "#8fb5b2" },
  { id: "ocean", name: "深海蓝", primary: "#1d6fa5", hover: "#3987bd", sideBg: "radial-gradient(130% 55% at 0% 0%, rgba(56,189,248,.32), transparent 62%), radial-gradient(110% 50% at 100% 100%, rgba(99,102,241,.30), transparent 60%), linear-gradient(165deg, #0e4d78 0%, #0f2a3f 50%, #1b1a4f 100%)", sideHover: "rgba(255,255,255,.08)", sideActive: "linear-gradient(90deg, rgba(56,189,248,.42), rgba(99,102,241,.16))", sideAccent: "#d8efff", sideMuted: "#94b6d0" },
  { id: "indigo", name: "星云靛紫", primary: "#5b4bc4", hover: "#7566d6", sideBg: "radial-gradient(130% 55% at 0% 0%, rgba(167,139,250,.34), transparent 62%), radial-gradient(110% 50% at 100% 100%, rgba(34,158,217,.26), transparent 60%), linear-gradient(165deg, #3a2a9a 0%, #1c1840 50%, #0f2a4a 100%)", sideHover: "rgba(255,255,255,.08)", sideActive: "linear-gradient(90deg, rgba(167,139,250,.46), rgba(34,158,217,.16))", sideAccent: "#e8e4ff", sideMuted: "#a9a6d6" },
  { id: "graphite", name: "暗夜石墨", primary: "#3f4a5a", hover: "#5a6678", sideBg: "radial-gradient(130% 55% at 0% 0%, rgba(148,163,184,.26), transparent 62%), radial-gradient(110% 50% at 100% 100%, rgba(34,211,184,.16), transparent 60%), linear-gradient(165deg, #2a3340 0%, #171b22 55%, #0d2230 100%)", sideHover: "rgba(255,255,255,.08)", sideActive: "linear-gradient(90deg, rgba(148,163,184,.38), rgba(34,211,184,.12))", sideAccent: "#e8edf4", sideMuted: "#94a0b2" },
];

export const themeOf = (id: string) => THEME_PRESETS.find((x) => x.id === id) || THEME_PRESETS[0];

// 「工具」菜单里可以开关的内置项（id 与后端一致）
export const BUILTIN_TOOLS = [
  { id: "read", label: "读取文件", desc: "打开外部的「读取文件」网页" },
  { id: "image", label: "图片编辑", desc: "打开外部的「图片编辑」网页" },
];

// 左侧菜单里每一项都可以换图标。key 与后端 siteMenuLabels 一致："/xxx" 是页面，
// "group:*" 是两个分组按钮，"tool:*" 是「工具」分组里的条目。icon 是内置默认图标，
// 与 App.vue 里菜单用的图标保持一致。
export type MenuIconItem = { key: string; label: string; icon: any };
export const MENU_ICON_GROUPS: Array<{ title: string; desc: string; icon: any; items: MenuIconItem[] }> = [
  {
    title: "主菜单",
    desc: "左侧菜单最上面的业务页面",
    icon: Odometer,
    items: [
      { key: "/", label: "首页概览", icon: Odometer },
      { key: "/telegram-punch", label: "后台打卡", icon: Position },
      { key: "/telegram-records", label: "打卡记录", icon: Tickets },
      { key: "/attendance", label: "考勤明细", icon: Calendar },
      { key: "/penalty-details", label: "罚款详情", icon: Wallet },
      { key: "/attendance-review", label: "待确认审批", icon: Checked },
    ],
  },
  {
    title: "「工具」菜单",
    desc: "「工具」分组按钮，以及它下面的内置工具和「配置链接」入口；在「配置链接」里添加的链接单独设置图标",
    icon: Suitcase,
    items: [
      { key: "group:tools", label: "「工具」分组按钮", icon: Suitcase },
      { key: "tool:read", label: "读取文件", icon: Document },
      { key: "tool:image", label: "图片编辑", icon: Picture },
      { key: "tool:config", label: "配置链接", icon: Operation },
    ],
  },
  {
    title: "「设置」菜单",
    desc: "「设置」分组按钮，以及它下面的各个页面",
    icon: Setting,
    items: [
      { key: "group:settings", label: "「设置」分组按钮", icon: Setting },
      { key: "/telegram", label: "打卡规则", icon: AlarmClock },
      { key: "/accounts", label: "子账号管理", icon: User },
      { key: "/roles", label: "角色管理", icon: Lock },
      { key: "/operation-logs", label: "操作日志", icon: List },
      { key: "/system-monitor", label: "系统监控", icon: Monitor },
      { key: "/site-settings", label: "站点设置", icon: Brush },
      { key: "/password", label: "个人资料", icon: User },
      { key: "/memory", label: "清理内存", icon: Delete },
    ],
  },
];
export const MENU_ICON_ITEMS: MenuIconItem[] = MENU_ICON_GROUPS.flatMap((g) => g.items);

// 登录后可选的默认页面（路径与后端白名单一致）
export const LANDING_PAGES = {
  main: [
    { path: "/", label: "首页概览" },
    { path: "/telegram-punch", label: "后台打卡" },
    { path: "/telegram-records", label: "打卡记录" },
    { path: "/attendance", label: "考勤明细" },
    { path: "/penalty-details", label: "罚款详情" },
    { path: "/attendance-review", label: "待确认审批" },
  ],
  settings: [
    { path: "/telegram", label: "打卡规则" },
    { path: "/accounts", label: "子账号管理" },
    { path: "/roles", label: "角色管理" },
    { path: "/operation-logs", label: "操作日志" },
    { path: "/password", label: "个人资料" },
    { path: "/memory", label: "清理内存" },
  ],
};

// 标签页标题：{page} 换成页面名，{site} 换成网站标题
export function formatTitle(format: string, page: string, site: string) {
  const text = (format || DEFAULT_SETTINGS.tabTitleFormat).split("{page}").join(page).split("{site}").join(site).trim();
  return text || site || DEFAULT_SETTINGS.siteTitle;
}

const CACHE_KEY = "tg-site-settings";

function clean(data: any): SiteSettings {
  const out: SiteSettings = { ...DEFAULT_SETTINGS, hiddenTools: [], menuIcons: {} };
  if (!data || typeof data !== "object") return out;
  for (const key of Object.keys(DEFAULT_SETTINGS) as Array<keyof SiteSettings>) {
    if (key === "hiddenTools" || key === "menuIcons") continue;
    if (typeof data[key] === "string") (out as any)[key] = data[key];
  }
  if (Array.isArray(data.hiddenTools)) out.hiddenTools = data.hiddenTools.filter((x: unknown) => typeof x === "string");
  if (data.menuIcons && typeof data.menuIcons === "object" && !Array.isArray(data.menuIcons)) {
    for (const item of MENU_ICON_ITEMS) {
      const v = data.menuIcons[item.key];
      if (typeof v === "string" && safeToolIcon(v)) out.menuIcons[item.key] = v;
    }
  }
  if (!THEME_PRESETS.some((x) => x.id === out.themeId)) out.themeId = DEFAULT_SETTINGS.themeId;
  return out;
}

// 上次的设置缓存在本机，刷新页面时先用它，避免先闪一下默认的名称和颜色。
function readCache(): SiteSettings {
  try {
    const raw = localStorage.getItem(CACHE_KEY);
    if (raw) return clean(JSON.parse(raw));
  } catch {
    /* 没有缓存就用默认值 */
  }
  return clean(null);
}

function mix(a: string, b: string, weight: number) {
  const parse = (h: string) => {
    const n = parseInt(h.slice(1), 16);
    return [(n >> 16) & 255, (n >> 8) & 255, n & 255];
  };
  const x = parse(a);
  const y = parse(b);
  return "#" + x.map((v, i) => Math.round(v * weight + y[i] * (1 - weight)).toString(16).padStart(2, "0")).join("");
}

export const useSiteSettingsStore = defineStore("siteSettings", () => {
  const settings = ref<SiteSettings>(readCache());
  const loaded = ref(false);
  const logo = computed(() => settings.value.logoUrl || DEFAULT_ICON);
  const favicon = computed(() => settings.value.faviconUrl || DEFAULT_ICON);
  const toolHidden = (id: string) => settings.value.hiddenTools.includes(id);
  // 菜单自定义图标；没设置（或地址不安全）返回空字符串，调用方就用内置图标
  const menuIcon = (key: string) => {
    const v = settings.value.menuIcons[key];
    return v && safeToolIcon(v) ? v : "";
  };

  function apply(data: any) {
    settings.value = clean(data);
    loaded.value = true;
    try {
      localStorage.setItem(CACHE_KEY, JSON.stringify(settings.value));
    } catch {
      /* 缓存失败不影响使用 */
    }
  }
  async function load() {
    try {
      const r: any = await request.get("/site-settings");
      apply(r.data);
    } catch {
      /* 保持上一次的设置 */
    }
  }
  async function save(next: SiteSettings) {
    const r: any = await request.put("/standalone/site-settings", next);
    apply(r.data);
  }

  // 主题色：写到 <html> 的 CSS 变量上。默认墨绿不动 Element Plus 的颜色，保持原样。
  function applyTheme(id: string) {
    const root = document.documentElement;
    const t = themeOf(id);
    const set = (k: string, v: string) => root.style.setProperty(k, v);
    set("--app-primary", t.primary);
    set("--app-primary-hover", t.hover);
    set("--app-side-bg", t.sideBg);
    set("--app-side-hover", t.sideHover);
    set("--app-side-active", t.sideActive);
    set("--app-side-accent", t.sideAccent);
    set("--app-side-muted", t.sideMuted);
    const elVars: Record<string, string> = {
      "--el-color-primary": t.primary,
      "--el-color-primary-dark-2": mix("#000000", t.primary, 0.2),
      "--el-color-primary-light-3": mix("#ffffff", t.primary, 0.3),
      "--el-color-primary-light-5": mix("#ffffff", t.primary, 0.5),
      "--el-color-primary-light-7": mix("#ffffff", t.primary, 0.7),
      "--el-color-primary-light-8": mix("#ffffff", t.primary, 0.8),
      "--el-color-primary-light-9": mix("#ffffff", t.primary, 0.9),
    };
    for (const [k, v] of Object.entries(elVars)) {
      if (t.id === "forest") root.style.removeProperty(k);
      else set(k, v);
    }
  }

  function applyFavicon() {
    const href = favicon.value;
    const old = document.querySelector<HTMLLinkElement>('link[rel~="icon"]');
    if (old && old.getAttribute("href") === href) return;
    const link = document.createElement("link");
    link.rel = "icon";
    link.href = href;
    if (old) old.remove();
    document.head.appendChild(link);
  }

  // 登录后进入的页面；该账号没有权限时回到首页，由路由守卫按原规则处理。
  function landingPath() {
    const p = settings.value.defaultPage;
    return p && canOpenPage(p) ? p : "/";
  }

  return { settings, loaded, logo, favicon, toolHidden, menuIcon, apply, load, save, applyTheme, applyFavicon, landingPath };
});
