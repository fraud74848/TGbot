<template>
  <section class="ss-page" :class="{ 'ss-readonly': !canEdit }" :style="{ '--ss-sticky-top': stickyTop + 'px' }">
    <!-- 内置默认 Logo 的渐变色，下面几处图标会引用它 -->
    <svg class="ss-defs" width="0" height="0" aria-hidden="true" focusable="false">
      <defs>
        <linearGradient id="ss-lg" x1="0" y1="0" x2="1" y2="1">
          <stop offset="0" stop-color="#22d3b8" />
          <stop offset="0.55" stop-color="#229ed9" />
          <stop offset="1" stop-color="#7c6cf0" />
        </linearGradient>
      </defs>
    </svg>

    <section v-if="loading" class="ss-card"><el-skeleton :rows="6" animated /></section>

    <template v-else>
      <div class="ss-tabs" role="tablist" aria-label="站点设置分类">
        <button
          v-for="t in tabs"
          :key="t.key"
          type="button"
          role="tab"
          class="ss-tab"
          :class="{ on: activeTab === t.key }"
          :aria-selected="activeTab === t.key"
          @click="activeTab = t.key"
        >
          <el-icon><component :is="t.icon" /></el-icon>{{ t.label }}
        </button>
        <div class="ss-tabs-actions">
          <span v-if="!canEdit" class="ss-dirty">只读：没有编辑权限</span>
          <span v-else-if="dirty" class="ss-dirty">有未保存的修改</span>
          <el-button round :disabled="saving || !canEdit" @click="resetDefaults">恢复默认</el-button>
          <el-button round :disabled="saving || !dirty || !canEdit" @click="revert">撤销修改</el-button>
          <el-button type="primary" round :loading="saving" :disabled="!dirty || !canEdit" @click="save">保存设置</el-button>
        </div>
      </div>

      <!-- 品牌标识 -->
      <div v-show="activeTab === 'brand'" class="ss-pane" :inert="!canEdit">
      <!-- 1. 图标与 Logo -->
      <section class="ss-card">
        <header class="ss-card-head">
          <span class="ss-ico"><el-icon><Picture /></el-icon></span>
          <div>
            <b>图标与 Logo</b>
            <small>上传图片，或粘贴图片网址；不设置就使用默认图标</small>
          </div>
        </header>
        <div class="ss-imgs">
          <div v-for="f in imageFields" :key="f.key" class="ss-img">
            <div class="ss-img-box">
              <img v-if="previewSrc(f.key)" :src="previewSrc(f.key)" alt="" />
              <svg v-else viewBox="0 0 40 40" width="46" height="46" aria-hidden="true">
                <rect width="40" height="40" rx="12" fill="url(#ss-lg)" />
                <path d="M29 11 11 18.5l6 2.3 2.2 7 3-4.2 4.6 3.4z" fill="#04131c" />
                <path d="M17 20.8 29 11" stroke="#8ff3e2" stroke-width="1.4" fill="none" />
              </svg>
            </div>
            <div class="ss-img-main">
              <b>{{ f.label }}</b>
              <small>{{ f.hint }}</small>
              <div class="ss-img-actions">
                <el-button size="small" round :icon="Upload" @click="pick(f.key)">上传图片</el-button>
                <el-button size="small" round text :icon="RefreshLeft" :disabled="!form[f.key]" @click="form[f.key] = ''">恢复默认</el-button>
              </div>
              <el-input
                size="small"
                clearable
                :model-value="urlText(f.key)"
                :placeholder="isData(form[f.key]) ? '正在使用上传的图片，可粘贴网址替换' : '或粘贴图片网址 https://…'"
                @update:model-value="setUrl(f.key, $event)"
              />
            </div>
          </div>
        </div>
        <input ref="fileRef" class="ss-file" type="file" accept="image/png,image/jpeg,image/webp,image/gif,image/svg+xml,.ico" @change="onFile" />
      </section>

      <!-- 2. 名称与标题 -->
      <section class="ss-card">
        <header class="ss-card-head">
          <span class="ss-ico"><el-icon><EditPen /></el-icon></span>
          <div>
            <b>名称与标题</b>
            <small>网站标题、左侧菜单标题和副标题</small>
          </div>
        </header>
        <div class="ss-split">
          <el-form label-position="top" class="ss-form" @submit.prevent>
            <el-form-item label="网站标题">
              <el-input v-model="form.siteTitle" maxlength="30" show-word-limit clearable placeholder="例如：TG打卡考勤" />
              <small class="ss-hint">用在标签页标题（{site}）和登录页左上角的名称。</small>
            </el-form-item>
            <el-form-item label="左侧菜单标题">
              <el-input v-model="form.sidebarTitle" maxlength="20" show-word-limit clearable placeholder="例如：TG打卡考勤" />
            </el-form-item>
            <el-form-item label="菜单副标题">
              <el-input v-model="form.sidebarSubtitle" maxlength="24" show-word-limit clearable placeholder="例如：考勤管理工作台" />
              <small class="ss-hint">留空则不显示副标题。</small>
            </el-form-item>
          </el-form>
          <div class="ss-preview">
            <small class="ss-preview-label">左侧菜单预览</small>
            <div class="ss-side" :style="themeVars(form.themeId)">
              <div class="ss-side-brand">
                <img :src="previewSrc('logoUrl')" alt="" />
                <div>
                  {{ form.sidebarTitle.trim() || DEFAULT_SETTINGS.sidebarTitle }}
                  <small v-if="form.sidebarSubtitle.trim()">{{ form.sidebarSubtitle.trim() }}</small>
                </div>
              </div>
              <div class="ss-side-list">
                <div class="ss-side-item on"><el-icon><Odometer /></el-icon>首页概览</div>
                <div class="ss-side-item"><el-icon><Position /></el-icon>后台打卡</div>
                <div class="ss-side-item"><el-icon><Calendar /></el-icon>考勤明细</div>
              </div>
            </div>
          </div>
        </div>
      </section>

      </div>

      <!-- 登录页 -->
      <div v-show="activeTab === 'login'" class="ss-pane" :inert="!canEdit">
      <!-- 3. 登录页 -->
      <section class="ss-card">
        <header class="ss-card-head">
          <span class="ss-ico"><el-icon><Lock /></el-icon></span>
          <div>
            <b>登录页</b>
            <small>登录页的文案；Logo 在上面的「图标与 Logo」里设置</small>
          </div>
        </header>
        <div class="ss-split">
          <el-form label-position="top" class="ss-form" @submit.prevent>
            <el-form-item label="登录页大标题">
              <el-input v-model="form.loginHeadline" type="textarea" :rows="2" resize="none" maxlength="60" show-word-limit placeholder="按回车可换行" />
            </el-form-item>
            <el-form-item label="登录页说明">
              <el-input v-model="form.loginDescription" type="textarea" :rows="3" resize="none" maxlength="160" show-word-limit placeholder="留空则不显示" />
            </el-form-item>
            <el-form-item label="登录卡片标题">
              <el-input v-model="form.loginCardTitle" maxlength="30" show-word-limit clearable placeholder="例如：登录考勤工作台" />
            </el-form-item>
            <el-form-item label="登录卡片副标题">
              <el-input v-model="form.loginCardSubtitle" maxlength="60" show-word-limit clearable placeholder="留空则不显示" />
            </el-form-item>
            <el-form-item label="登录页底部文字">
              <el-input v-model="form.loginFooter" maxlength="80" show-word-limit clearable placeholder="留空则不显示" />
            </el-form-item>
          </el-form>
          <div class="ss-preview">
            <small class="ss-preview-label">登录页预览</small>
            <div class="ss-login">
              <div class="ss-login-left">
                <div class="ss-login-brand">
                  <img v-if="form.loginLogoUrl" :src="form.loginLogoUrl" alt="" />
                  <svg v-else viewBox="0 0 40 40" width="20" height="20" aria-hidden="true">
                    <rect width="40" height="40" rx="12" fill="url(#ss-lg)" />
                    <path d="M29 11 11 18.5l6 2.3 2.2 7 3-4.2 4.6 3.4z" fill="#04131c" />
                  </svg>
                  <span>{{ form.siteTitle.trim() || DEFAULT_SETTINGS.siteTitle }}</span>
                </div>
                <h4>{{ form.loginHeadline.trim() || DEFAULT_SETTINGS.loginHeadline }}</h4>
                <p v-if="form.loginDescription.trim()">{{ form.loginDescription.trim() }}</p>
                <em v-if="form.loginFooter.trim()">{{ form.loginFooter.trim() }}</em>
              </div>
              <div class="ss-login-card">
                <img v-if="form.loginLogoUrl" :src="form.loginLogoUrl" alt="" />
                <svg v-else viewBox="0 0 40 40" width="26" height="26" aria-hidden="true">
                  <rect width="40" height="40" rx="12" fill="url(#ss-lg)" />
                  <path d="M29 11 11 18.5l6 2.3 2.2 7 3-4.2 4.6 3.4z" fill="#04131c" />
                </svg>
                <b>{{ form.loginCardTitle.trim() || DEFAULT_SETTINGS.loginCardTitle }}</b>
                <small v-if="form.loginCardSubtitle.trim()">{{ form.loginCardSubtitle.trim() }}</small>
                <i></i><i></i>
                <span :style="{ background: `linear-gradient(120deg, ${themeOf(form.themeId).primary}, #229ed9)` }"></span>
              </div>
            </div>
          </div>
        </div>
      </section>

      </div>

      <!-- 主题外观 -->
      <div v-show="activeTab === 'theme'" class="ss-pane" :inert="!canEdit">
      <!-- 5. 主题色预设 -->
      <section class="ss-card">
        <header class="ss-card-head">
          <span class="ss-ico"><el-icon><Brush /></el-icon></span>
          <div>
            <b>主题色预设</b>
            <small>点选后立即预览，保存后对所有账号生效</small>
          </div>
        </header>
        <div class="ss-themes" role="radiogroup" aria-label="主题色预设">
          <button
            v-for="t in THEME_PRESETS"
            :key="t.id"
            type="button"
            class="ss-theme"
            :class="{ on: form.themeId === t.id }"
            role="radio"
            :aria-checked="form.themeId === t.id"
            @click="form.themeId = t.id"
          >
            <span class="ss-theme-prev" :style="themeVars(t.id)">
              <i class="ss-tp-side"><b></b><b></b><b></b></i>
              <i class="ss-tp-main"><em></em><u></u></i>
            </span>
            <span class="ss-theme-name">{{ t.name }}</span>
            <span class="ss-theme-check"><el-icon :size="13"><Check /></el-icon></span>
          </button>
        </div>
        <p class="ss-foot">主题色作用于左侧菜单、按钮、开关和页面标签等；个别页面里单独设计的装饰色保持不变。</p>
      </section>
      </div>

      <!-- 页面与工具 -->
      <div v-show="activeTab === 'page'" class="ss-pane" :inert="!canEdit">
      <!-- 4. 标签页标题格式 / 默认页面 -->
      <div class="ss-two">
        <section class="ss-card">
          <header class="ss-card-head">
            <span class="ss-ico"><el-icon><Document /></el-icon></span>
            <div>
              <b>标签页标题格式</b>
              <small>浏览器标签页上显示的文字</small>
            </div>
          </header>
          <el-form label-position="top" class="ss-form" @submit.prevent>
            <el-form-item label="标题格式">
              <el-input v-model="form.tabTitleFormat" maxlength="60" show-word-limit clearable placeholder="{page} - {site}" />
              <small class="ss-hint">{page} 会换成当前页面名称，{site} 会换成网站标题。</small>
            </el-form-item>
          </el-form>
          <div class="ss-chips">
            <button v-for="c in formatChips" :key="c.v" type="button" class="ss-chip" @click="insertFormat(c.v)">{{ c.v }}<small>{{ c.t }}</small></button>
          </div>
          <div class="ss-presets">
            <span>常用格式</span>
            <button v-for="p in formatPresets" :key="p" type="button" class="ss-preset" :class="{ on: form.tabTitleFormat === p }" @click="form.tabTitleFormat = p">{{ p }}</button>
          </div>
          <div class="ss-tabprev" aria-label="标签页预览">
            <img :src="previewSrc('faviconUrl')" alt="" />
            <span>{{ tabPreview }}</span>
            <i>×</i>
          </div>
        </section>

        <section class="ss-card">
          <header class="ss-card-head">
            <span class="ss-ico"><el-icon><Compass /></el-icon></span>
            <div>
              <b>登录后默认页面</b>
              <small>登录成功后先进入哪个页面</small>
            </div>
          </header>
          <el-form label-position="top" class="ss-form" @submit.prevent>
            <el-form-item label="默认页面">
              <el-select v-model="form.defaultPage" style="width: 100%">
                <el-option-group label="主菜单">
                  <el-option v-for="p in LANDING_PAGES.main" :key="p.path" :label="p.label" :value="p.path" />
                </el-option-group>
                <el-option-group label="设置">
                  <el-option v-for="p in LANDING_PAGES.settings" :key="p.path" :label="p.label" :value="p.path" />
                </el-option-group>
              </el-select>
              <small class="ss-hint">某个账号没有该页面的权限时，会按原有规则进入首页或个人资料。</small>
            </el-form-item>
          </el-form>
        </section>
      </div>

      <!-- 6. 内置工具显示 -->
      <section class="ss-card">
        <header class="ss-card-head">
          <span class="ss-ico"><el-icon><Switch /></el-icon></span>
          <div>
            <b>内置工具显示</b>
            <small>控制左侧「工具」菜单里内置项是否显示</small>
          </div>
        </header>
        <ul class="ss-tools">
          <li v-for="t in BUILTIN_TOOLS" :key="t.id" class="ss-tool">
            <span class="ss-tool-ico"><el-icon :size="18"><component :is="toolIcons[t.id]" /></el-icon></span>
            <div class="ss-tool-info">
              <b>{{ t.label }}</b>
              <small>{{ t.desc }}</small>
            </div>
            <el-switch :model-value="toolVisible(t.id)" inline-prompt active-text="显示" inactive-text="隐藏" @update:model-value="setToolVisible(t.id, !!$event)" />
          </li>
        </ul>
        <p class="ss-foot">在「配置链接」里添加的自定义链接不受这里影响。</p>
      </section>
      </div>

      <!-- 菜单图标 -->
      <div v-show="activeTab === 'menus'" class="ss-pane" :inert="!canEdit">
        <section v-for="g in MENU_ICON_GROUPS" :key="g.title" class="ss-card">
          <header class="ss-card-head">
            <span class="ss-ico"><el-icon><component :is="g.icon" /></el-icon></span>
            <div>
              <b>{{ g.title }}</b>
              <small>{{ g.desc }}</small>
            </div>
          </header>
          <ul class="ss-menus">
            <li v-for="m in g.items" :key="m.key" class="ss-menu-row">
              <span class="ss-menu-tile" aria-hidden="true"><MenuIcon :custom="form.menuIcons[m.key]" :icon="m.icon" :size="22" /></span>
              <div class="ss-menu-info">
                <b>{{ m.label }}</b>
                <small>{{ form.menuIcons[m.key] ? "使用自定义图标" : "默认图标" }}</small>
              </div>
              <el-input
                class="ss-menu-url"
                size="small"
                clearable
                :model-value="menuUrlText(m.key)"
                :placeholder="isData(form.menuIcons[m.key] || '') ? '正在使用上传的图片，可粘贴网址替换' : '图片网址 https://…'"
                @update:model-value="setMenuIcon(m.key, $event)"
              />
              <div class="ss-menu-ops">
                <el-button size="small" round :icon="Upload" @click="pickMenu(m.key)">上传图片</el-button>
                <el-button size="small" round text :icon="RefreshLeft" :disabled="!form.menuIcons[m.key]" @click="setMenuIcon(m.key, '')">恢复默认</el-button>
              </div>
            </li>
          </ul>
        </section>
        <div class="ss-menus-foot">
          <p class="ss-foot">支持 PNG / JPG / WebP / GIF / SVG / ICO，上传后会自动缩小到 64 像素；没有设置的菜单使用内置图标。修改后点击上方「保存设置」，左侧菜单和已打开的页面标签会立即更新。</p>
          <el-button round :disabled="!hasMenuIcons" @click="clearMenuIcons">全部恢复默认图标</el-button>
        </div>
        <input ref="menuFileRef" class="ss-file" type="file" accept="image/png,image/jpeg,image/webp,image/gif,image/svg+xml,.ico" @change="onMenuFile" />
      </div>

    </template>
  </section>
</template>

<script setup lang="ts">
import { computed, onActivated, onBeforeUnmount, onDeactivated, onMounted, reactive, ref, watch } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
import {
  Brush, Picture, Upload, RefreshLeft, EditPen, Lock, Document, Compass, Check, Switch,
  Odometer, Position, Calendar, Menu,
} from "@element-plus/icons-vue";
import MenuIcon from "../../components/MenuIcon.vue";
import { safeToolIcon } from "../../store/toolLinks";
import { useUserStore } from "../../store/user";
import {
  useSiteSettingsStore, DEFAULT_ICON, DEFAULT_SETTINGS, THEME_PRESETS, BUILTIN_TOOLS, LANDING_PAGES, MENU_ICON_GROUPS, MENU_ICON_ITEMS,
  formatTitle, themeOf, type SiteSettings,
} from "../../store/siteSettings";

type ImgKey = "faviconUrl" | "logoUrl" | "loginLogoUrl";

const tabs = [
  { key: "brand", label: "品牌标识", icon: Picture },
  { key: "login", label: "登录页", icon: Lock },
  { key: "theme", label: "主题外观", icon: Brush },
  { key: "page", label: "页面与工具", icon: Switch },
  { key: "menus", label: "菜单图标", icon: Menu },
] as const;
const activeTab = ref<(typeof tabs)[number]["key"]>("brand");

// 吸顶偏移量：按页面上实际存在的固定栏（站点顶栏、已打开页面标签栏）动态计算，没有就是 0
const stickyTop = ref(0);
function updateStickyTop() {
  let top = 0;
  for (const sel of [".workspace > header", ".page-tabs"]) {
    const el = document.querySelector(sel) as HTMLElement | null;
    if (!el || !el.offsetHeight) continue;
    const cs = getComputedStyle(el);
    if (cs.position !== "sticky" && cs.position !== "fixed") continue;
    top = Math.max(top, (parseFloat(cs.top) || 0) + el.offsetHeight);
  }
  stickyTop.value = top;
}
onMounted(() => {
  updateStickyTop();
  window.addEventListener("resize", updateStickyTop);
});
onActivated(updateStickyTop);
onBeforeUnmount(() => window.removeEventListener("resize", updateStickyTop));

const store = useSiteSettingsStore();
const userStore = useUserStore();
// 查看权限可以打开页面；只有「站点设置 → 编辑」才能修改和保存
const canEdit = computed(() => userStore.hasPermission("site:edit"));
const form = reactive<SiteSettings>({ ...DEFAULT_SETTINGS, hiddenTools: [], menuIcons: {} });
const snapshot = ref("");
const loading = ref(true);
const saving = ref(false);
const fileRef = ref<HTMLInputElement | null>(null);
let pendingKey: ImgKey | null = null;

// menuIcons 按 key 排序后再比较，避免「改了又改回去」被误判为有修改
const serialize = () =>
  JSON.stringify({ ...form, menuIcons: Object.fromEntries(Object.entries(form.menuIcons).sort(([a], [b]) => (a < b ? -1 : a > b ? 1 : 0))) });
const dirty = computed(() => serialize() !== snapshot.value);

function fill(s: SiteSettings) {
  Object.assign(form, { ...s, hiddenTools: [...s.hiddenTools], menuIcons: { ...s.menuIcons } });
  snapshot.value = serialize();
}

onMounted(async () => {
  await store.load();
  fill(store.settings);
  loading.value = false;
});

// ---------- 图片 ----------
// limit 与后端一致（data URL 的长度上限）
const imageFields: Array<{ key: ImgKey; label: string; hint: string; side: number; limit: number }> = [
  { key: "faviconUrl", label: "标签页图标", hint: "浏览器标签页左侧的小图标，建议正方形；上传后会自动缩小到 64 像素。", side: 64, limit: 100 * 1024 },
  { key: "logoUrl", label: "左侧菜单 Logo", hint: "显示在左侧菜单左上角，建议正方形；上传后会自动缩小到 256 像素。", side: 256, limit: 200 * 1024 },
  { key: "loginLogoUrl", label: "登录页 Logo", hint: "显示在登录页左上角和登录卡片上；不设置则使用内置图标。", side: 256, limit: 200 * 1024 },
];

function previewSrc(key: ImgKey) {
  if (key === "loginLogoUrl") return form.loginLogoUrl;
  return form[key] || DEFAULT_ICON;
}
const isData = (v: string) => v.startsWith("data:");
const urlText = (key: ImgKey) => (isData(form[key]) ? "" : form[key]);
function setUrl(key: ImgKey, v: string | number) {
  form[key] = String(v ?? "").trim();
}

function pick(key: ImgKey) {
  pendingKey = key;
  fileRef.value?.click();
}

function readAsDataUrl(file: Blob): Promise<string> {
  return new Promise((resolve, reject) => {
    const r = new FileReader();
    r.onload = () => resolve(String(r.result));
    r.onerror = () => reject(new Error("读取图片失败"));
    r.readAsDataURL(file);
  });
}
function loadImage(src: string): Promise<HTMLImageElement> {
  return new Promise((resolve, reject) => {
    const img = new Image();
    img.onload = () => resolve(img);
    img.onerror = () => reject(new Error("无法识别这张图片"));
    img.src = src;
  });
}

// PNG / JPG / WebP / GIF 会缩小后转成 PNG（保留透明）；ICO、SVG 原样使用，只检查大小。
async function fileToDataUrl(file: File, side: number, limit: number) {
  if (file.size > 5 * 1024 * 1024) throw new Error("图片不能超过 5MB");
  const type = file.type || "";
  const raw = await readAsDataUrl(file);
  const body = raw.slice(raw.indexOf(",") + 1);
  const isIco = /icon/.test(type) || /\.ico$/i.test(file.name);
  const isSvg = type === "image/svg+xml" || /\.svg$/i.test(file.name);
  if (isIco || isSvg) {
    const url = (isSvg ? "data:image/svg+xml;base64," : "data:image/x-icon;base64,") + body;
    if (url.length > limit) throw new Error("这个文件太大了，请换一张更小的图片");
    return url;
  }
  if (!/^image\/(png|jpeg|webp|gif)$/.test(type)) throw new Error("仅支持 PNG / JPG / WebP / GIF / ICO / SVG 图片");
  const img = await loadImage(raw);
  const w = img.naturalWidth;
  const h = img.naturalHeight;
  if (!w || !h) throw new Error("无法识别这张图片");
  const k = Math.min(1, side / Math.max(w, h));
  const canvas = document.createElement("canvas");
  canvas.width = Math.max(1, Math.round(w * k));
  canvas.height = Math.max(1, Math.round(h * k));
  const ctx = canvas.getContext("2d");
  if (!ctx) throw new Error("当前浏览器无法处理图片");
  ctx.drawImage(img, 0, 0, canvas.width, canvas.height);
  let out = canvas.toDataURL("image/png");
  if (out.length > limit) out = canvas.toDataURL("image/webp", 0.9);
  if (out.length > limit) throw new Error("图片太大了，请换一张更小的图片");
  return out;
}

async function onFile(e: Event) {
  const input = e.target as HTMLInputElement;
  const file = input.files?.[0];
  input.value = "";
  const key = pendingKey;
  if (!file || !key) return;
  const f = imageFields.find((x) => x.key === key);
  if (!f) return;
  try {
    form[key] = await fileToDataUrl(file, f.side, f.limit);
  } catch (err: any) {
    ElMessage.error(err?.message || "图片处理失败");
  }
}

// ---------- 标签页标题 ----------
const formatChips = [
  { v: "{page}", t: "页面名称" },
  { v: "{site}", t: "网站标题" },
];
const formatPresets = ["{page} - {site}", "{site} - {page}", "{page} | {site}", "{site}", "{page}"];
function insertFormat(v: string) {
  form.tabTitleFormat = (form.tabTitleFormat + v).slice(0, 60);
}
const tabPreview = computed(() => formatTitle(form.tabTitleFormat.trim() || DEFAULT_SETTINGS.tabTitleFormat, "首页概览", form.siteTitle.trim() || DEFAULT_SETTINGS.siteTitle));

// ---------- 主题 ----------
const themeVars = (id: string) => {
  const t = themeOf(id);
  return { "--sp": t.primary, "--sb": t.sideBg, "--sh": t.sideHover, "--sa": t.sideActive, "--sx": t.sideAccent, "--sm": t.sideMuted };
};
// 选择主题时整个后台立即预览；没保存就离开，恢复成已保存的主题。
watch(
  () => form.themeId,
  (id) => {
    if (!loading.value) store.applyTheme(id);
  },
);
function restoreSavedTheme() {
  store.applyTheme(store.settings.themeId);
}
onDeactivated(restoreSavedTheme);
onBeforeUnmount(restoreSavedTheme);
onActivated(() => {
  if (!loading.value) store.applyTheme(form.themeId);
});

// ---------- 菜单图标 ----------
// 每个菜单一张图；与后端 siteMenuIconMax 一致（data URL 的长度上限）
const MENU_ICON_SIDE = 64;
const MENU_ICON_LIMIT = 24 * 1024;
const menuFileRef = ref<HTMLInputElement | null>(null);
let pendingMenuKey = "";
const hasMenuIcons = computed(() => Object.keys(form.menuIcons).length > 0);
const menuUrlText = (key: string) => {
  const v = form.menuIcons[key] || "";
  return isData(v) ? "" : v;
};
function setMenuIcon(key: string, v: string | number | null | undefined) {
  const value = String(v ?? "").trim();
  const next = { ...form.menuIcons };
  if (value) next[key] = value;
  else delete next[key];
  form.menuIcons = next;
}
function pickMenu(key: string) {
  pendingMenuKey = key;
  menuFileRef.value?.click();
}
async function onMenuFile(e: Event) {
  const input = e.target as HTMLInputElement;
  const file = input.files?.[0];
  input.value = "";
  const key = pendingMenuKey;
  if (!file || !key) return;
  try {
    setMenuIcon(key, await fileToDataUrl(file, MENU_ICON_SIDE, MENU_ICON_LIMIT));
  } catch (err: any) {
    ElMessage.error(err?.message || "图片处理失败");
  }
}
function clearMenuIcons() {
  form.menuIcons = {};
}

// ---------- 内置工具 ----------
const toolIcons: Record<string, any> = { read: Document, image: Picture };
const toolVisible = (id: string) => !form.hiddenTools.includes(id);
function setToolVisible(id: string, visible: boolean) {
  const rest = form.hiddenTools.filter((x) => x !== id);
  form.hiddenTools = visible ? rest : [...rest, id];
}

// ---------- 保存 ----------
async function save() {
  if (!canEdit.value || saving.value || !dirty.value) return;
  for (const item of MENU_ICON_ITEMS) {
    const v = form.menuIcons[item.key];
    if (v && !safeToolIcon(v)) {
      activeTab.value = "menus";
      return void ElMessage.warning(`「${item.label}」的图标无效：请填写以 http:// 或 https:// 开头的图片网址，或直接上传图片`);
    }
  }
  saving.value = true;
  try {
    await store.save({ ...form, hiddenTools: [...form.hiddenTools], menuIcons: { ...form.menuIcons } });
    fill(store.settings);
    ElMessage.success("已保存，所有页面立即生效");
  } catch (e: any) {
    ElMessage.error(e?.message || "保存失败，请稍后重试");
  } finally {
    saving.value = false;
  }
}
function revert() {
  fill(store.settings);
  restoreSavedTheme();
}
async function resetDefaults() {
  try {
    await ElMessageBox.confirm("把所有设置恢复为系统默认值？恢复后还需要点击「保存设置」才会生效。", "恢复默认", {
      type: "warning",
      confirmButtonText: "恢复默认",
      cancelButtonText: "取消",
    });
  } catch {
    return;
  }
  Object.assign(form, { ...DEFAULT_SETTINGS, hiddenTools: [], menuIcons: {} });
  ElMessage.info("已恢复默认值，点击「保存设置」后生效");
}
</script>

<style scoped>
.ss-page {
  --ss-ink: #14302b;
  --ss-text: #2b4a43;
  --ss-muted: #6a827c;
  --ss-line: #e0eae6;
  --ss-accent: var(--app-primary, #205c50);
  --ss-focus: var(--app-primary-hover, #279c8a);
  --ss-cyan: #229ed9;
  --ss-tint: #e6f1ed;
  --ss-tint-2: #f4f8f6;
  --ss-grad: linear-gradient(120deg, var(--ss-accent), var(--ss-cyan));
  display: flex;
  flex-direction: column;
  gap: 20px;
  padding-bottom: 24px;
}
@supports (color: color-mix(in srgb, red, blue)) {
  .ss-page {
    --ss-tint: color-mix(in srgb, var(--app-primary, #205c50) 12%, #fff);
    --ss-tint-2: color-mix(in srgb, var(--app-primary, #205c50) 5%, #fff);
    --ss-grad: linear-gradient(120deg, var(--app-primary, #205c50), color-mix(in srgb, var(--app-primary, #205c50) 40%, #229ed9));
  }
}
.ss-defs { position: absolute; width: 0; height: 0; overflow: hidden; }

@keyframes ss-pulse { 0%, 100% { box-shadow: 0 0 0 0 #ffb34766; } 50% { box-shadow: 0 0 0 6px #ffb34700; } }

/* ---- 分类标签栏 ---- */
.ss-tabs { align-items: center; position: sticky; top: var(--ss-sticky-top, 0px); z-index: 30; display: flex; gap: 4px; padding: 7px; overflow-x: auto; border: 1px solid #ffffff2e; border-radius: 18px; background: var(--app-side-bg, linear-gradient(165deg, #0f3d3a 0%, #102b2d 50%, #0b2340 100%)); box-shadow: 0 1px 2px #102b2d14, 0 18px 34px -18px #0b2340cc, inset 0 1px 0 #ffffff2e; transition: background .4s; }
.ss-tab { display: inline-flex; align-items: center; gap: 7px; flex: 0 0 auto; justify-content: center; padding: 10px 20px; border: 0; border-radius: 13px; background: transparent; color: #ffffffbf; font-size: 14px; font-weight: 600; white-space: nowrap; cursor: pointer; transition: background .25s, color .25s, box-shadow .25s, transform .2s; }
.ss-tab:hover { background: #ffffff1f; color: #fff; }
.ss-tab.on { background: #fff; color: var(--ss-accent); box-shadow: 0 8px 18px -8px #00000073; }
.ss-tab:active { transform: scale(.97); }
.ss-readonly .ss-pane { pointer-events: none; user-select: none; opacity: .72; }
.ss-pane { display: grid; gap: 20px; animation: ss-in .38s cubic-bezier(.2, .8, .2, 1); }
@keyframes ss-in { from { opacity: 0; transform: translateY(10px); } to { opacity: 1; transform: none; } }

/* ---- 卡片 ---- */
.ss-card {
  position: relative;
  background: #fff;
  border: 1px solid var(--ss-line);
  border-radius: 20px;
  padding: 26px 28px 28px;
  box-shadow: 0 1px 2px #102b2d0a, 0 18px 40px -24px #102b2d40;
  min-width: 0;
  overflow: hidden;
  transition: box-shadow .3s, border-color .3s, transform .3s;
}
.ss-card::before { content: ""; position: absolute; left: 0; right: 0; top: 0; height: 3px; background: var(--ss-grad); opacity: .85; }
.ss-card::after { content: ""; position: absolute; right: -60px; top: -60px; width: 180px; height: 180px; border-radius: 50%; background: radial-gradient(circle, var(--ss-tint) 0%, transparent 70%); pointer-events: none; }
.ss-card:hover { border-color: #cfe0d8; box-shadow: 0 1px 2px #102b2d0a, 0 26px 50px -26px #102b2d59; }
.ss-card > * { position: relative; z-index: 1; }
.ss-card-head { display: flex; align-items: center; gap: 14px; padding-bottom: 18px; margin-bottom: 20px; border-bottom: 1px dashed #dbe7e2; }
.ss-card-head b { display: block; font-size: 16px; font-weight: 700; color: var(--ss-ink); letter-spacing: .3px; }
.ss-card-head small { display: block; margin-top: 4px; font-size: 12px; line-height: 1.5; color: var(--ss-muted); }
.ss-ico { display: grid; place-items: center; flex: none; width: 42px; height: 42px; border-radius: 13px; background: var(--ss-grad); color: #fff; font-size: 20px; box-shadow: 0 8px 18px -8px var(--ss-accent); }

.ss-two { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1fr); gap: 20px; align-items: start; }
.ss-split { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 360px); gap: 28px; align-items: start; }

/* ---- 表单 ---- */
.ss-form :deep(.el-form-item) { margin-bottom: 18px; }
.ss-form :deep(.el-form-item__label) { padding-bottom: 6px; font-weight: 600; color: var(--ss-text); }
.ss-form :deep(.el-input__wrapper),
.ss-form :deep(.el-select__wrapper),
.ss-form :deep(.el-textarea__inner) { border-radius: 12px; background: var(--ss-tint-2); box-shadow: 0 0 0 1px #d6e3dd inset; transition: box-shadow .2s, background .2s; }
.ss-form :deep(.el-input__wrapper) { padding: 4px 14px; }
.ss-form :deep(.el-input__wrapper:hover),
.ss-form :deep(.el-select__wrapper:hover),
.ss-form :deep(.el-textarea__inner:hover) { box-shadow: 0 0 0 1px #b4cfc4 inset; }
.ss-form :deep(.el-input__wrapper.is-focus),
.ss-form :deep(.el-select__wrapper.is-focused),
.ss-form :deep(.el-textarea__inner:focus) { background: #fff; box-shadow: 0 0 0 1.5px var(--ss-focus) inset, 0 6px 16px -6px var(--ss-focus); }
.ss-hint { display: block; width: 100%; margin-top: 6px; font-size: 12px; line-height: 1.5; color: var(--ss-muted); }

/* ---- 图片 ---- */
.ss-file { display: none; }

/* ---- 菜单图标 ---- */
.ss-menus { list-style: none; margin: 0; padding: 0; display: grid; grid-template-columns: minmax(0, 1fr); gap: 10px; }
.ss-menu-row { display: grid; grid-template-columns: 48px minmax(110px, 1fr) minmax(170px, 300px) auto; align-items: center; gap: 14px; min-width: 0; padding: 12px 14px; border: 1px solid var(--ss-line); border-radius: 14px; background: var(--ss-tint-2); }
.ss-menu-tile { display: grid; place-items: center; width: 44px; height: 44px; border-radius: 12px; background: var(--app-side-bg, #102b2d); color: var(--app-side-accent, #d6f4cb); transition: background .4s; }
.ss-menu-info { min-width: 0; }
.ss-menu-info b { display: block; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-size: 14px; color: var(--ss-ink); }
.ss-menu-info small { display: block; margin-top: 3px; font-size: 12px; color: var(--ss-muted); }
.ss-menu-ops { display: flex; align-items: center; gap: 6px; flex-wrap: wrap; justify-content: flex-end; }
.ss-menus-foot { display: flex; align-items: center; justify-content: space-between; gap: 16px; flex-wrap: wrap; padding: 4px 4px 0; }
.ss-menus-foot .ss-foot { flex: 1 1 320px; margin: 0; }
@media (max-width: 900px) {
  .ss-menu-row { grid-template-columns: 48px minmax(0, 1fr); }
  .ss-menu-url, .ss-menu-ops { grid-column: 1 / -1; }
  .ss-menu-ops { justify-content: flex-start; }
}
.ss-imgs { display: grid; grid-template-columns: repeat(auto-fit, minmax(300px, 1fr)); gap: 16px; }
.ss-img { display: flex; gap: 16px; padding: 18px; border: 1px solid transparent; border-radius: 16px; background: linear-gradient(var(--ss-tint-2), var(--ss-tint-2)) padding-box, linear-gradient(135deg, #cfe0d8, var(--ss-tint) 60%, #cfe0d8) border-box; min-width: 0; transition: transform .25s, box-shadow .25s; }
.ss-img:hover { transform: translateY(-3px); box-shadow: 0 18px 30px -20px #102b2d66; }
.ss-img-box {
  display: grid;
  place-items: center;
  flex: none;
  width: 80px;
  height: 80px;
  border-radius: 18px;
  border: 1px solid #e1ebe6;
  overflow: hidden;
  background: conic-gradient(#eef2f0 25%, #fff 0 50%, #eef2f0 0 75%, #fff 0) 0 0 / 14px 14px;
  box-shadow: 0 10px 22px -12px #102b2d66, 0 0 0 4px #fff;
}
.ss-img-box img { width: 100%; height: 100%; object-fit: contain; }
.ss-img-main { display: grid; gap: 8px; flex: 1; min-width: 0; align-content: start; }
.ss-img-main b { font-size: 14px; color: var(--ss-ink); }
.ss-img-main small { font-size: 12px; line-height: 1.6; color: var(--ss-muted); }
.ss-img-actions { display: flex; gap: 6px; flex-wrap: wrap; }
.ss-img-main :deep(.el-input__wrapper) { border-radius: 999px; background: #fff; box-shadow: 0 0 0 1px #d6e3dd inset; }

/* ---- 预览 ---- */
.ss-preview { display: grid; gap: 10px; padding: 14px; border-radius: 16px; background: var(--ss-tint-2); border: 1px dashed #cfe0d8; }
.ss-preview-label { font-size: 12px; font-weight: 600; letter-spacing: .5px; color: var(--ss-muted); }
.ss-side { width: 100%; max-width: 300px; padding: 18px 14px 16px; border-radius: 16px; background: var(--sb); color: #b8cbca; box-shadow: 0 18px 34px -18px #102b2dcc, inset 0 0 0 1px #ffffff14; transition: background .4s; }
.ss-side-brand { display: flex; align-items: center; gap: 10px; color: #fff; font-size: 15px; font-weight: 650; line-height: 1.25; }
.ss-side-brand img { flex: none; width: 36px; height: 36px; border-radius: 10px; object-fit: contain; background: #fff; }
.ss-side-brand small { display: block; margin-top: 4px; font-size: 11px; font-weight: 400; color: var(--sm); }
.ss-side-list { display: grid; gap: 4px; margin-top: 18px; }
.ss-side-item { display: flex; align-items: center; gap: 9px; padding: 9px 11px; border-radius: 9px; font-size: 13px; transition: background .2s; }
.ss-side-item.on { background: var(--sa); color: var(--sx); }

.ss-login { display: grid; grid-template-columns: 1.15fr 1fr; min-height: 232px; border-radius: 16px; overflow: hidden; color: #e8f0ff; background: radial-gradient(120% 90% at 0% 0%, #0f3a4a 0%, transparent 55%), radial-gradient(90% 80% at 100% 100%, #2a2670 0%, transparent 60%), #060b1a; box-shadow: 0 18px 34px -18px #060b1acc; }
.ss-login-left { display: flex; flex-direction: column; gap: 8px; padding: 14px 12px; min-width: 0; }
.ss-login-brand { display: flex; align-items: center; gap: 6px; font-size: 11px; font-weight: 600; }
.ss-login-brand img { width: 20px; height: 20px; border-radius: 6px; object-fit: contain; }
.ss-login-left h4 { margin: 8px 0 0; font-size: 14px; line-height: 1.4; white-space: pre-line; color: #f4f8ff; }
.ss-login-left p { margin: 0; font-size: 9px; line-height: 1.6; color: #8fa3c4; }
.ss-login-left em { margin-top: auto; font-size: 8px; font-style: normal; color: #6f84a6; }
.ss-login-card { display: grid; align-content: center; justify-items: start; gap: 7px; margin: 14px 12px 14px 0; padding: 12px; border-radius: 12px; background: #ffffff0f; border: 1px solid #ffffff1f; min-width: 0; backdrop-filter: blur(4px); }
.ss-login-card img { width: 26px; height: 26px; border-radius: 8px; object-fit: contain; }
.ss-login-card b { font-size: 11px; color: #f4f8ff; }
.ss-login-card small { font-size: 8px; line-height: 1.5; color: #8fa3c4; }
.ss-login-card i { display: block; width: 100%; height: 14px; border-radius: 7px; background: #ffffff14; }
.ss-login-card span { display: block; width: 100%; height: 16px; border-radius: 8px; box-shadow: 0 6px 14px -6px #229ed9; }

/* ---- 标签页标题 ---- */
.ss-chips { display: flex; gap: 8px; flex-wrap: wrap; margin: -4px 0 14px; }
.ss-chip { display: inline-flex; align-items: center; gap: 6px; padding: 5px 13px; border: 1px solid #cfe0d8; border-radius: 999px; background: var(--ss-tint-2); color: var(--ss-accent); font-size: 12px; font-family: ui-monospace, Menlo, Consolas, monospace; cursor: pointer; transition: all .2s; }
.ss-chip small { font-family: inherit; color: var(--ss-muted); }
.ss-chip:hover { background: var(--ss-grad); border-color: transparent; color: #fff; transform: translateY(-1px); }
.ss-chip:hover small { color: #ffffffd9; }
.ss-presets { display: flex; align-items: center; gap: 8px; flex-wrap: wrap; margin-bottom: 16px; }
.ss-presets > span { font-size: 12px; color: var(--ss-muted); }
.ss-preset { padding: 5px 12px; border: 1px solid #e1ebe6; border-radius: 9px; background: #fff; color: var(--ss-text); font-size: 12px; cursor: pointer; transition: all .2s; }
.ss-preset:hover { border-color: var(--ss-focus); transform: translateY(-1px); }
.ss-preset.on { border-color: transparent; background: var(--ss-grad); color: #fff; font-weight: 600; box-shadow: 0 6px 14px -6px var(--ss-accent); }
.ss-tabprev { display: flex; align-items: center; gap: 8px; max-width: 340px; padding: 10px 14px; border-radius: 12px 12px 0 0; background: linear-gradient(#fff, #eef3f1); border: 1px solid #e0e8e5; border-bottom: 3px solid var(--ss-accent); font-size: 12px; color: var(--ss-text); box-shadow: 0 -4px 14px -10px #102b2d66; }
.ss-tabprev img { width: 16px; height: 16px; border-radius: 3px; object-fit: contain; flex: none; }
.ss-tabprev span { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.ss-tabprev i { font-style: normal; color: #9aaaa5; }

/* ---- 主题色 ---- */
.ss-themes { display: grid; grid-template-columns: repeat(auto-fill, minmax(200px, 1fr)); gap: 16px; }
.ss-theme { position: relative; display: grid; gap: 12px; padding: 12px 12px 14px; border: 1.5px solid #e1ebe6; border-radius: 18px; background: #fff; text-align: left; cursor: pointer; transition: border-color .25s, box-shadow .25s, transform .25s; }
.ss-theme:hover { transform: translateY(-4px); box-shadow: 0 20px 32px -20px #102b2d80; }
.ss-theme.on { border-color: var(--ss-accent); background: var(--ss-tint-2); box-shadow: 0 0 0 4px var(--ss-tint), 0 20px 34px -20px var(--ss-accent); }
.ss-theme-prev { display: flex; height: 84px; border-radius: 12px; overflow: hidden; background: linear-gradient(135deg, #f6f9fa, #e9eff1); border: 1px solid #e4ebed; }
.ss-tp-side { display: grid; align-content: start; gap: 6px; width: 34%; padding: 10px 8px; background: var(--sb); }
.ss-tp-side b { display: block; height: 7px; border-radius: 4px; background: var(--sh); }
.ss-tp-side b:first-child { background: var(--sa); box-shadow: inset 0 0 0 1px var(--sx); }
.ss-tp-main { display: grid; align-content: start; gap: 7px; flex: 1; padding: 12px 11px; }
.ss-tp-main em { display: block; width: 58%; height: 7px; border-radius: 4px; background: #d3dde0; }
.ss-tp-main u { display: block; width: 44px; height: 14px; border-radius: 7px; background: var(--sp); box-shadow: 0 5px 10px -4px var(--sp); }
.ss-theme-name { font-size: 13px; font-weight: 650; color: var(--ss-ink); }
.ss-theme-check { position: absolute; top: 10px; right: 10px; display: grid; place-items: center; width: 22px; height: 22px; border-radius: 50%; background: var(--ss-grad); color: #fff; opacity: 0; transform: scale(.5) rotate(-30deg); transition: all .25s cubic-bezier(.3, 1.6, .5, 1); box-shadow: 0 6px 14px -4px var(--ss-accent); }
.ss-theme.on .ss-theme-check { opacity: 1; transform: none; }

/* ---- 内置工具 ---- */
.ss-tools { list-style: none; margin: 0; padding: 0; display: grid; gap: 12px; }
.ss-tool { display: flex; align-items: center; gap: 14px; padding: 14px 16px; border: 1px solid #e6eeea; border-radius: 16px; background: #fff; transition: border-color .2s, background .2s, transform .2s, box-shadow .2s; }
.ss-tool:hover { border-color: #cfe3da; background: var(--ss-tint-2); transform: translateX(3px); box-shadow: 0 12px 24px -18px #102b2d80; }
.ss-tool-ico { display: grid; place-items: center; flex: none; width: 44px; height: 44px; border-radius: 14px; background: var(--ss-grad); color: #fff; box-shadow: 0 8px 18px -8px var(--ss-accent); }
.ss-tool-info { flex: 1; min-width: 0; }
.ss-tool-info b { display: block; font-size: 14px; color: var(--ss-ink); }
.ss-tool-info small { display: block; margin-top: 3px; font-size: 12px; color: var(--ss-muted); }
.ss-foot { margin: 16px 2px 0; font-size: 12px; line-height: 1.7; color: var(--ss-muted); }

/* ---- 分类栏右侧操作按钮 ---- */
.ss-dirty { padding: 4px 12px; border-radius: 999px; background: #fff1dc; color: #a8620f; font-size: 12px; font-weight: 600; white-space: nowrap; animation: ss-pulse 2s ease-in-out infinite; }
.ss-tabs-actions { display: flex; align-items: center; gap: 8px; flex: none; margin-left: auto; padding-left: 12px; }
.ss-tabs-actions :deep(.el-button) { height: 36px; padding: 0 18px; font-weight: 600; }
.ss-tabs-actions :deep(.el-button:not(.el-button--primary)) { border-color: #ffffff47; background: #ffffff1f; color: #fff; }
.ss-tabs-actions :deep(.el-button:not(.el-button--primary):hover:not(.is-disabled)) { border-color: #ffffff80; background: #ffffff38; color: #fff; }
.ss-tabs-actions :deep(.el-button:not(.el-button--primary).is-disabled) { border-color: #ffffff2e; background: #ffffff12; color: #ffffff80; }
.ss-tabs-actions :deep(.el-button--primary) { border: 0; background: #fff; color: var(--ss-accent); box-shadow: 0 8px 18px -8px #00000073; }
.ss-tabs-actions :deep(.el-button--primary:hover:not(.is-disabled)) { background: #fff; color: var(--ss-accent); filter: brightness(.96); }
.ss-tabs-actions :deep(.el-button--primary.is-disabled) { background: #ffffff59; color: #ffffffb3; opacity: 1; box-shadow: none; }

@media (max-width: 980px) {
  .ss-two,
  .ss-split { grid-template-columns: minmax(0, 1fr); }
}
@media (max-width: 640px) {
  .ss-card { padding: 20px 16px 22px; border-radius: 16px; }
  .ss-img { flex-direction: column; }
}
@media (prefers-reduced-motion: reduce) {
  .ss-dirty, .ss-pane { animation: none; }
  .ss-card, .ss-img, .ss-theme, .ss-tool, .ss-tab { transition: none; }
}
</style>
