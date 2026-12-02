<template>
  <section class="tl-page">
    <header class="tl-hero">
      <span class="tl-badge" aria-hidden="true"><el-icon :size="22"><Link /></el-icon></span>
      <div class="tl-hero-text">
        <h2>配置链接</h2>
        <p>常用工具，一处管理</p>
      </div>
      <span class="tl-count" :class="{full: full}"><b>{{ store.items.length }}</b> / {{ MAX }}</span>
    </header>

    <div class="tl-grid">
      <section class="tl-card tl-form-card">
        <header class="tl-card-head">
          <span class="tl-ico"><el-icon><Plus v-if="!editingId" /><EditPen v-else /></el-icon></span>
          <div>
            <b>{{ editingId ? '编辑链接' : '新增链接' }}</b>
          </div>
        </header>

        <el-form label-position="top" class="tl-form" @submit.prevent="submit">
          <el-form-item label="菜单名称">
            <el-input v-model="form.name" maxlength="20" show-word-limit clearable placeholder="例如：工单系统" :disabled="writing || (full && !editingId)" />
          </el-form-item>
          <el-form-item label="链接地址">
            <el-input v-model="form.url" clearable placeholder="https://example.com" :disabled="writing || (full && !editingId)">
              <template #prefix><el-icon><Link /></el-icon></template>
            </el-input>
          </el-form-item>

          <el-form-item label="菜单图标（可选）">
            <div class="tl-icon-field">
              <span class="tl-icon-tile" :class="{empty: !iconSrc}">
                <img v-if="iconSrc" :src="iconSrc" alt="" referrerpolicy="no-referrer" @error="onIconError(form.icon)" />
                <el-icon v-else :size="22"><Picture /></el-icon>
              </span>
              <div class="tl-icon-ops">
                <el-button size="small" round :icon="Upload" :disabled="writing || (full && !editingId)" @click="pickIcon">上传图片</el-button>
                <el-button v-if="form.icon" size="small" round text :disabled="writing" @click="form.icon = ''">移除</el-button>
              </div>
            </div>
            <el-input v-model="iconUrlText" class="tl-icon-url" clearable placeholder="或填写图片网址 https://..." :disabled="writing || (full && !editingId)" />
            <p class="tl-hint">支持 PNG / JPG / WebP / GIF / SVG / ICO，上传后会自动缩小到 64 像素；不设置则显示默认图标。</p>
            <input ref="fileRef" class="tl-file" type="file" accept="image/png,image/jpeg,image/webp,image/gif,image/svg+xml,.ico" @change="onIconFile" />
          </el-form-item>

          <div class="tl-preview" aria-label="菜单预览">
            <small>菜单预览</small>
            <div class="tl-chip">
              <img v-if="iconSrc" class="tl-chip-img" :src="iconSrc" alt="" referrerpolicy="no-referrer" @error="onIconError(form.icon)" />
              <el-icon v-else :size="17"><Link /></el-icon>
              <span>{{ form.name.trim() || '菜单名称' }}</span>
              <el-icon class="tl-chip-out" :size="13"><TopRight /></el-icon>
            </div>
          </div>

          <p v-if="full && !editingId" class="tl-warn">已达到 {{ MAX }} 个上限，请先删除不用的链接。</p>
          <div class="tl-actions">
            <el-button type="primary" :loading="saving" :disabled="writing || (full && !editingId)" native-type="submit">{{ editingId ? '保存修改' : '添加链接' }}</el-button>
            <el-button v-if="editingId" :disabled="writing" @click="cancelEdit">取消编辑</el-button>
          </div>
        </el-form>
      </section>

      <section class="tl-card tl-list-card">
        <header class="tl-card-head">
          <span class="tl-ico"><el-icon><Menu /></el-icon></span>
          <div>
            <b>我的链接</b>
          </div>
        </header>

        <div v-if="!store.loaded && loading" class="tl-skeleton"><el-skeleton :rows="3" animated /></div>
        <div v-else-if="!store.items.length" class="tl-empty">
          <span class="tl-empty-ico"><el-icon :size="30"><Link /></el-icon></span>
          <b>还没有自定义链接</b>
          <p>添加第一个常用链接</p>
        </div>
        <transition-group v-else name="tl-row" tag="ul" class="tl-rows">
          <li v-for="(item, index) in store.items" :key="item.id" class="tl-row" :class="{editing: editingId === item.id}">
            <span class="tl-avatar" :class="{'has-img': !!iconOf(item)}" :style="iconOf(item) ? undefined : avatarStyle(item.name)">
              <img v-if="iconOf(item)" :src="iconOf(item)" alt="" referrerpolicy="no-referrer" @error="onIconError(item.icon || '')" />
              <template v-else>{{ initial(item.name) }}</template>
            </span>
            <div class="tl-info">
              <b :title="item.name">{{ item.name }}</b>
              <a :href="item.url" target="_blank" rel="noopener noreferrer" :title="item.url">{{ item.url }}</a>
            </div>
            <div class="tl-ops">
              <el-button class="tl-op" text circle :disabled="writing || index === 0" title="上移" aria-label="上移" @click="move(index, -1)"><el-icon><ArrowUp /></el-icon></el-button>
              <el-button class="tl-op" text circle :disabled="writing || index === store.items.length - 1" title="下移" aria-label="下移" @click="move(index, 1)"><el-icon><ArrowDown /></el-icon></el-button>
              <a class="tl-op tl-open" :href="item.url" target="_blank" rel="noopener noreferrer" title="在新标签页打开" aria-label="在新标签页打开"><el-icon><TopRight /></el-icon></a>
              <el-button class="tl-op" text circle :disabled="writing" title="编辑" aria-label="编辑" @click="startEdit(item)"><el-icon><EditPen /></el-icon></el-button>
              <el-button class="tl-op tl-del" text circle :disabled="writing" title="删除" aria-label="删除" @click="remove(item)"><el-icon><Delete /></el-icon></el-button>
            </div>
          </li>
        </transition-group>
      </section>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from "vue";
import { ElMessage, ElMessageBox } from "element-plus";
import { Link, Plus, EditPen, Menu, TopRight, ArrowUp, ArrowDown, Delete, Picture, Upload } from "@element-plus/icons-vue";
import { useToolLinksStore, safeToolIcon, type ToolLink } from "../../store/toolLinks";

const MAX = 30;
const store = useToolLinksStore();
const form = reactive({ name: "", url: "", icon: "" });
const fileRef = ref<HTMLInputElement | null>(null);
// Icons whose address failed to load (e.g. a dead external image) fall back to the default look.
const failedIcons = reactive<Record<string, boolean>>({});
const onIconError = (src: string) => {
  if (src) failedIcons[src] = true;
};
const iconOf = (item: ToolLink) => (item.icon && safeToolIcon(item.icon) && !failedIcons[item.icon] ? item.icon : "");
const iconSrc = computed(() => {
  const v = form.icon.trim();
  return safeToolIcon(v) && !failedIcons[v] ? v : "";
});
// The address box only shows an http(s) address; an uploaded picture (data URL) is shown in the tile.
const iconUrlText = computed({
  get: () => (form.icon.startsWith("data:") ? "" : form.icon),
  set: (v: string) => {
    form.icon = v ?? "";
  },
});
const editingId = ref("");
const saving = ref(false);
const busy = ref(false);
const loading = ref(true);
const writing = computed(() => saving.value || busy.value);
const full = computed(() => store.items.length >= MAX);

onMounted(async () => {
  await store.load();
  loading.value = false;
});

// Accept "example.com" and add https://; anything that is not a plain http(s) URL is refused.
function normalizeUrl(raw: string): string {
  const value = raw.trim();
  if (!value) return "";
  const withScheme = /^[a-zA-Z][a-zA-Z0-9+.-]*:\/\//.test(value) ? value : "https://" + value;
  try {
    const u = new URL(withScheme);
    if ((u.protocol !== "http:" && u.protocol !== "https:") || !u.hostname || u.username || u.password) return "";
    if (/\s/.test(withScheme)) return "";
    return withScheme;
  } catch {
    return "";
  }
}

const palette = ["#205c50", "#279c8a", "#229ed9", "#8b5cf6", "#f59e0b", "#e0567a"];
function colorOf(name: string) {
  let h = 0;
  for (const ch of name) h = (h * 31 + ch.codePointAt(0)!) >>> 0;
  return palette[h % palette.length];
}
const initial = (name: string) => Array.from(name.trim())[0]?.toUpperCase() || "?";
const avatarStyle = (name: string) => ({ color: colorOf(name), background: colorOf(name) + "1f" });

// ---------- 图标上传：和「站点设置」同一套处理，缩小后转成 data URL ----------
const ICON_SIDE = 64;
const ICON_LIMIT = 40 * 1024; // 与后端 toolLinkIconMax 一致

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
// PNG / JPG / WebP / GIF 缩小后转成 PNG（保留透明）；ICO、SVG 原样使用，只检查大小。
async function fileToIcon(file: File) {
  if (file.size > 5 * 1024 * 1024) throw new Error("图片不能超过 5MB");
  const type = file.type || "";
  const raw = await readAsDataUrl(file);
  const body = raw.slice(raw.indexOf(",") + 1);
  const isIco = /icon/.test(type) || /\.ico$/i.test(file.name);
  const isSvg = type === "image/svg+xml" || /\.svg$/i.test(file.name);
  if (isIco || isSvg) {
    const url = (isSvg ? "data:image/svg+xml;base64," : "data:image/x-icon;base64,") + body;
    if (url.length > ICON_LIMIT) throw new Error("这个文件太大了，请换一张更小的图片");
    return url;
  }
  if (!/^image\/(png|jpeg|webp|gif)$/.test(type)) throw new Error("仅支持 PNG / JPG / WebP / GIF / ICO / SVG 图片");
  const img = await loadImage(raw);
  const w = img.naturalWidth;
  const h = img.naturalHeight;
  if (!w || !h) throw new Error("无法识别这张图片");
  const k = Math.min(1, ICON_SIDE / Math.max(w, h));
  const canvas = document.createElement("canvas");
  canvas.width = Math.max(1, Math.round(w * k));
  canvas.height = Math.max(1, Math.round(h * k));
  const ctx = canvas.getContext("2d");
  if (!ctx) throw new Error("当前浏览器无法处理图片");
  ctx.drawImage(img, 0, 0, canvas.width, canvas.height);
  let out = canvas.toDataURL("image/png");
  if (out.length > ICON_LIMIT) out = canvas.toDataURL("image/webp", 0.9);
  if (out.length > ICON_LIMIT) throw new Error("图片太大了，请换一张更小的图片");
  return out;
}
function pickIcon() {
  if (!writing.value) fileRef.value?.click();
}
async function onIconFile(e: Event) {
  const input = e.target as HTMLInputElement;
  const file = input.files?.[0];
  input.value = "";
  if (!file) return;
  try {
    form.icon = await fileToIcon(file);
  } catch (err: any) {
    ElMessage.error(err?.message || "图片处理失败");
  }
}

const payload = (list: ToolLink[]) => list.map((x) => ({ id: x.id, name: x.name, url: x.url, icon: x.icon || "" }));

async function persist(next: Array<{ id?: string; name: string; url: string; icon?: string }>, okText: string) {
  try {
    await store.save(next);
    ElMessage.success(okText);
    return true;
  } catch (e: any) {
    ElMessage.error(e?.message || "保存失败，请稍后重试");
    return false;
  }
}

async function submit() {
  if (writing.value) return;
  const name = form.name.trim();
  if (!name) return void ElMessage.warning("请输入菜单名称");
  const url = normalizeUrl(form.url);
  if (!url) return void ElMessage.warning("请输入有效的网址，例如 https://example.com");
  const icon = form.icon.trim();
  if (icon && !safeToolIcon(icon)) return void ElMessage.warning("图片网址无效，请填写以 http:// 或 https:// 开头的地址，或直接上传图片");
  if (store.items.some((x) => x.id !== editingId.value && x.name === name && x.url === url)) {
    return void ElMessage.warning("这个链接已经添加过了");
  }
  if (!editingId.value && full.value) return void ElMessage.warning(`最多添加 ${MAX} 个链接`);
  saving.value = true;
  const next = editingId.value
    ? payload(store.items).map((x) => (x.id === editingId.value ? { ...x, name, url, icon } : x))
    : [...payload(store.items), { name, url, icon }];
  const ok = await persist(next, editingId.value ? "已保存，菜单已更新" : "已保存，「工具」菜单中已生成新菜单");
  saving.value = false;
  if (ok) cancelEdit();
}

function startEdit(item: ToolLink) {
  if (writing.value) return;
  editingId.value = item.id;
  form.name = item.name;
  form.url = item.url;
  form.icon = item.icon || "";
  const scrollContainer = document.querySelector('.workspace-scroll');
  if (scrollContainer) scrollContainer.scrollTo({ top: 0, behavior: "smooth" });
  else window.scrollTo({ top: 0, behavior: "smooth" });
}
function cancelEdit() {
  if (writing.value) return;
  editingId.value = "";
  form.name = "";
  form.url = "";
  form.icon = "";
}

async function move(index: number, delta: number) {
  const target = index + delta;
  if (writing.value || target < 0 || target >= store.items.length) return;
  const next = payload(store.items);
  [next[index], next[target]] = [next[target], next[index]];
  busy.value = true;
  await persist(next, "顺序已更新");
  busy.value = false;
}

async function remove(item: ToolLink) {
  if (writing.value) return;
  busy.value = true;
  try {
    await ElMessageBox.confirm(`确定删除「${item.name}」吗？删除后「工具」菜单中的对应入口会立即消失。`, "删除链接", {
      type: "warning",
      confirmButtonText: "删除",
      cancelButtonText: "取消",
    });
  } catch {
    busy.value = false;
    return;
  }
  const ok = await persist(payload(store.items).filter((x) => x.id !== item.id), "已删除");
  busy.value = false;
  if (ok && editingId.value === item.id) cancelEdit();
}
</script>

<style scoped>
.tl-page {
  --tl-ink: #17352f;
  --tl-text: #2b4a43;
  --tl-muted: #6a827c;
  --tl-line: #dfe8e4;
  --tl-accent: #205c50;
  --tl-focus: #279c8a;
  display: grid;
  gap: 20px;
  width: 100%;
  min-width: 0;
}
.tl-hero {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 22px 26px;
  border: 1px solid var(--tl-line);
  border-radius: 22px;
  background: radial-gradient(ellipse at top right, #e7eefb 0%, transparent 55%), linear-gradient(120deg, #edf7f2 0%, #ffffff 70%);
  box-shadow: 0 1px 2px #102b2d0a, 0 18px 40px -22px #102b2d40;
}
.tl-badge {
  display: grid;
  place-items: center;
  flex: 0 0 48px;
  height: 48px;
  border-radius: 14px;
  background: #e1efe9;
  color: var(--tl-accent);
}
.tl-hero-text { flex: 1; min-width: 0; }
.tl-hero h2 { margin: 0 0 6px; font-size: 20px; line-height: 1.3; font-weight: 650; color: var(--tl-ink); }
.tl-hero p { margin: 0; font-size: 13px; line-height: 1.7; color: var(--tl-muted); }
.tl-count {
  flex: none;
  padding: 6px 14px;
  border-radius: 999px;
  background: #e6f1ed;
  color: var(--tl-accent);
  font-size: 13px;
  white-space: nowrap;
}
.tl-count b { font-size: 16px; }
.tl-count.full { background: #fff1dc; color: #a8620f; }

.tl-grid { display: grid; grid-template-columns: minmax(300px, .8fr) minmax(0, 1.6fr); gap: 24px; align-items: start; }
.tl-card {
  min-width: 0;
  background: #fff;
  border: 1px solid var(--tl-line);
  border-radius: 22px;
  padding: 24px 26px 26px;
  box-shadow: 0 1px 2px #102b2d0a, 0 18px 40px -22px #102b2d33;
}
.tl-card-head { display: flex; align-items: center; gap: 12px; padding-bottom: 16px; margin-bottom: 18px; border-bottom: 1px solid #edf2ef; }
.tl-card-head b { display: block; font-size: 15px; color: var(--tl-accent); }
.tl-card-head small { display: block; margin-top: 3px; font-size: 12px; line-height: 1.5; color: var(--tl-muted); }
.tl-ico { display: grid; place-items: center; flex: none; width: 38px; height: 38px; border-radius: 11px; background: #e6f1ed; color: var(--tl-accent); font-size: 18px; }

.tl-form :deep(.el-form-item) { margin-bottom: 18px; }
.tl-form :deep(.el-form-item__label) { padding-bottom: 6px; font-weight: 600; color: var(--tl-text); }
.tl-form :deep(.el-input__wrapper) { border-radius: 10px; padding: 3px 12px; box-shadow: 0 0 0 1px #d6e3dd inset; transition: box-shadow .2s; }
.tl-form :deep(.el-input__wrapper:hover) { box-shadow: 0 0 0 1px #b4cfc4 inset; }
.tl-form :deep(.el-input__wrapper.is-focus) { box-shadow: 0 0 0 1.5px var(--tl-focus) inset, 0 4px 12px #279c8a26; }
.tl-hint { margin-top: 6px; font-size: 12px; line-height: 1.5; color: var(--tl-muted); }

.tl-preview { margin: 4px 0 20px; padding: 14px 16px; border-radius: 12px; background: #f4f8f6; border: 1px dashed #cfe0d8; }
.tl-preview small { display: block; margin-bottom: 10px; font-size: 12px; color: var(--tl-muted); }
.tl-chip {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 11px 13px;
  border-radius: 8px;
  background: #102b2d;
  color: #d6f4cb;
  font-size: 14px;
}
.tl-chip-img { flex: none; width: 18px; height: 18px; object-fit: contain; border-radius: 4px; }
.tl-chip span { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.tl-chip-out { color: #8da9a7; }
.tl-warn { margin: 0 0 14px; font-size: 12px; color: #a8620f; }
.tl-actions { display: flex; gap: 10px; flex-wrap: wrap; }
.tl-actions :deep(.el-button) { height: 40px; padding: 0 24px; font-weight: 600; border-radius: 999px; }
.tl-actions :deep(.el-button--primary) { border:0; background:linear-gradient(120deg,#246e65,#3b8977);box-shadow: 0 4px 12px #279c8a30; }

.tl-skeleton { padding: 6px 2px; }
.tl-empty { display: grid; justify-items: center; gap: 8px; padding: 34px 10px 22px; text-align: center; }
.tl-empty-ico { display: grid; place-items: center; width: 64px; height: 64px; border-radius: 20px; background: #eaf4f0; color: var(--tl-accent); }
.tl-empty b { color: var(--tl-ink); font-size: 15px; }
.tl-empty p { margin: 0; max-width: 320px; font-size: 13px; line-height: 1.7; color: var(--tl-muted); }

.tl-rows { list-style: none; margin: 0; padding: 0; display: grid; grid-template-columns: minmax(0, 1fr); gap: 10px; position: relative; }
.tl-row {
  min-width: 0;
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 17px 18px;
  border: 1px solid #e6eeea;
  border-radius: 14px;
  background: linear-gradient(110deg,#fff,#f8fbfd);
  transition: border-color .2s, background .2s, box-shadow .2s;
}
.tl-row:hover { border-color: #cfe3da; background: #f8fbfa; box-shadow: 0 6px 16px -12px #102b2d55; }
.tl-row.editing { border-color: var(--tl-focus); background: #f1faf6; }
.tl-avatar.has-img { background: #f1f5f3; overflow: hidden; }
.tl-avatar img { width: 26px; height: 26px; object-fit: contain; border-radius: 6px; }
.tl-icon-field { display: flex; align-items: center; gap: 14px; width: 100%; margin-bottom: 10px; }
.tl-icon-tile { display: grid; place-items: center; flex: none; width: 52px; height: 52px; border-radius: 14px; background: #f1f5f3; border: 1px solid #dfe8e4; overflow: hidden; }
.tl-icon-tile.empty { border-style: dashed; color: var(--tl-muted); }
.tl-icon-tile img { width: 36px; height: 36px; object-fit: contain; }
.tl-icon-ops { display: flex; align-items: center; gap: 6px; flex-wrap: wrap; }
.tl-icon-url { width: 100%; }
.tl-icon-field ~ .tl-hint { flex: 0 0 100%; margin-top: 8px; }
.tl-file { display: none; }
.tl-avatar { display: grid; place-items: center; flex: none; width: 40px; height: 40px; border-radius: 12px; font-size: 16px; font-weight: 700; }
.tl-info { flex: 1; min-width: 0; }
.tl-info b { display: block; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-size: 14px; color: var(--tl-ink); }
.tl-info a { display: block; margin-top: 3px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-size: 12px; color: var(--tl-muted); }
.tl-info a:hover { color: var(--tl-focus); }
.tl-ops { display: flex; align-items: center; gap: 6px; flex: none; }
.tl-ops :deep(.el-button.tl-op) { width: 32px; height: 32px; margin: 0; color: #456889; background:linear-gradient(135deg,#edf4fb,#e5edf7);border-radius:999px; }
.tl-ops :deep(.el-button.tl-op:disabled){opacity:.4}
.tl-actions :deep(.el-button:focus-visible),.tl-op:focus-visible{outline:3px solid #8ab9d4;outline-offset:3px}
.tl-list-card{min-height:340px}
.tl-hero h2{font-size:24px;letter-spacing:.3px}
.tl-card-head b{font-size:16px}
.tl-ops :deep(.el-button.tl-op:hover:not(:disabled)) { background: #e6f1ed; color: var(--tl-accent); }
.tl-ops :deep(.el-button.tl-del:hover:not(:disabled)) { background: #fdecec; color: #c45656; }
.tl-open { display: grid; place-items: center; width: 32px; height: 32px; border-radius: 50%; color: #456889;background:linear-gradient(135deg,#edf4fb,#e5edf7); transition: background .2s, color .2s; }
.tl-open:hover { background: #e6f1ed; color: var(--tl-accent); }
.tl-foot { margin: 18px 2px 0; font-size: 12px; line-height: 1.7; color: var(--tl-muted); }

.tl-row-enter-active, .tl-row-leave-active, .tl-row-move { transition: all .25s ease; }
.tl-row-enter-from, .tl-row-leave-to { opacity: 0; transform: translateY(8px); }
.tl-row-leave-active { position: absolute; left: 0; right: 0; }

@media (max-width: 980px) {
  .tl-grid { grid-template-columns: minmax(0, 1fr); }
}
@media (max-width: 640px) {
  .tl-hero { flex-wrap: wrap; padding: 18px; }
  .tl-card { padding: 20px 16px 22px; border-radius: 14px; }
  .tl-row { flex-wrap: wrap; }
  .tl-ops { width: 100%; justify-content: flex-end; }
}
@media(prefers-reduced-motion:reduce){.tl-row,.tl-row-enter-active,.tl-row-leave-active,.tl-row-move{transition:none}}
</style>
