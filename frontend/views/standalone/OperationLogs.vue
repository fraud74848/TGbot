<template>
  <section class="management-page og-page pill-bar">
    <section class="panel og-panel">
      <div class="panel-toolbar og-toolbar">
        <div class="og-title">
          <h3>操作日志</h3>
          <small>记录考勤明细、罚款详情、打卡规则、子账号、角色管理、个人资料中的修改操作</small>
        </div>
        <div class="og-actions">
          <el-input v-model="keyword" class="og-search" clearable placeholder="搜索操作人、内容、对象或 IP" @keyup.enter="search" @clear="search">
            <template #prefix><svg class="og-search-icon" viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="11" cy="11" r="7"/><path d="m20 20-3.5-3.5"/></svg></template>
          </el-input>
          <el-select v-model="type" class="og-type" clearable placeholder="操作类型" @change="search">
            <el-option v-for="t in types" :key="t" :label="t" :value="t" />
          </el-select>
          <el-date-picker v-model="range" class="og-range" type="daterange" value-format="YYYY-MM-DD" range-separator="至" start-placeholder="开始日期" end-placeholder="结束日期" unlink-panels @change="search" />
          <el-button :loading="loading" @click="reload"><el-icon><Refresh /></el-icon><span class="og-btn-text">刷新</span></el-button>
        </div>
      </div>

      <div class="og-tabs" role="tablist" aria-label="按页面筛选">
        <button v-for="t in tabs" :key="t.key || 'all'" type="button" role="tab" class="og-tab" :class="['tone-' + (t.key || 'all'), {active: scope === t.key}]" :aria-selected="scope === t.key" @click="setScope(t.key)">
          {{ t.label }}<em>{{ t.key ? (counts[t.key] || 0) : all }}</em>
        </button>
      </div>

      <el-table :data="rows" row-key="id" v-loading="loading" class="og-table" empty-text="暂无操作记录">
        <el-table-column type="expand" width="44">
          <template #default="{ row }">
            <div class="og-detail">
              <div><span>操作内容</span><b>{{ row.desc }}</b></div>
              <div v-if="row.targetName"><span>操作对象</span><b>{{ row.targetName }}</b></div>
              <div><span>来源 IP</span><b class="og-mono">{{ row.ip || '-' }}</b></div>
              <div><span>设备</span><b>{{ device(row.userAgent) }}</b></div>
              <div v-if="row.path"><span>请求</span><b class="og-mono">{{ row.method }} {{ row.path }}</b></div>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="时间" width="170">
          <template #default="{ row }">
            <div class="og-time"><b>{{ fmtDate(row.createdAt) }}</b><small>{{ fmtClock(row.createdAt) }}</small></div>
          </template>
        </el-table-column>
        <el-table-column label="操作人" min-width="150">
          <template #default="{ row }">
            <div class="og-user">
              <span class="og-avatar" aria-hidden="true">{{ initial(row.operatorName) }}</span>
              <div class="og-user-text">
                <b>{{ row.operatorName || '-' }}</b>
                <small>{{ row.operatorRole === 'admin' ? '管理员' : '子账号' }}</small>
              </div>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="页面" width="118">
          <template #default="{ row }"><span class="og-chip" :class="'tone-' + row.page">{{ pageLabel[row.page] || row.module }}</span></template>
        </el-table-column>
        <el-table-column label="类型" width="92">
          <template #default="{ row }"><span class="og-type-tag" :class="typeTone(row.type)">{{ row.type }}</span></template>
        </el-table-column>
        <el-table-column label="操作内容" min-width="320">
          <template #default="{ row }"><span class="og-desc" :title="row.desc">{{ row.desc }}</span></template>
        </el-table-column>
        <el-table-column label="来源 IP" width="150">
          <template #default="{ row }"><span class="og-mono og-ip">{{ row.ip || '-' }}</span></template>
        </el-table-column>
      </el-table>

      <el-pagination class="list-pagination" background layout="total, prev, pager, next, jumper" :total="total" :page-size="pageSize" :current-page="page" :disabled="loading" @current-change="changePage" />
    </section>
  </section>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue';
import { ElMessage } from 'element-plus';
import { Refresh } from '@element-plus/icons-vue';
import request from '../../api/request';

type LogRow = {
  id: string; operatorName: string; operatorRole: string; type: string; module: string; desc: string;
  targetName: string; ip: string; userAgent: string; method: string; path: string; page: string; createdAt: string;
};

const tabs = [
  { key: '', label: '全部' },
  { key: 'attendance', label: '考勤明细' },
  { key: 'penalty', label: '罚款详情' },
  { key: 'rules', label: '打卡规则' },
  { key: 'accounts', label: '子账号' },
  { key: 'roles', label: '角色管理' },
  { key: 'profile', label: '个人资料' },
];
const pageLabel: Record<string, string> = Object.fromEntries(tabs.filter(t => t.key).map(t => [t.key, t.label]));

const pageSize = 15;
const rows = ref<LogRow[]>([]);
const total = ref(0);
const page = ref(1);
const scope = ref('');
const keyword = ref('');
const type = ref('');
const range = ref<[string, string] | null>(null);
const counts = ref<Record<string, number>>({});
const all = ref(0);
const types = ref<string[]>([]);
const loading = ref(false);
let seq = 0;

async function load() {
  const mine = ++seq;
  loading.value = true;
  try {
    const r: any = await request.get('/standalone/operation-logs', {
      params: {
        page: page.value,
        pageSize,
        scope: scope.value || undefined,
        keyword: keyword.value.trim() || undefined,
        type: type.value || undefined,
        start: range.value?.[0] || undefined,
        end: range.value?.[1] || undefined,
      },
    });
    if (mine !== seq) return;
    const d = r.data || {};
    rows.value = d.items || [];
    total.value = d.total || 0;
    page.value = d.page || 1;
    counts.value = d.counts || {};
    all.value = d.all || 0;
    types.value = d.types || [];
  } catch (e: any) {
    if (mine === seq) ElMessage.error(e?.message || '加载操作日志失败');
  } finally {
    if (mine === seq) loading.value = false;
  }
}
function search() { page.value = 1; void load(); }
function reload() { void load(); }
function setScope(key: string) { if (scope.value === key) return; scope.value = key; page.value = 1; void load(); }
function changePage(p: number) { page.value = p; void load(); }

const pad = (n: number) => String(n).padStart(2, '0');
function fmtDate(v: string) { const d = new Date(v); return isNaN(+d) ? '-' : `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`; }
function fmtClock(v: string) { const d = new Date(v); return isNaN(+d) ? '' : `${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`; }
function initial(name: string) { return (name || '?').trim().slice(0, 1).toUpperCase(); }
function typeTone(t: string) {
  if (t === '创建') return 'is-create';
  if (t === '删除') return 'is-delete';
  if (t === '重置') return 'is-reset';
  if (t === '上传' || t === '绑定') return 'is-bind';
  return 'is-update';
}
function device(ua: string) {
  if (!ua) return '-';
  const os = /Windows/.test(ua) ? 'Windows' : /Android/.test(ua) ? 'Android' : /iPhone|iPad|iOS/.test(ua) ? 'iOS' : /Mac OS X/.test(ua) ? 'macOS' : /Linux/.test(ua) ? 'Linux' : '';
  const br = /Edg\//.test(ua) ? 'Edge' : /OPR\/|Opera/.test(ua) ? 'Opera' : /Chrome\//.test(ua) ? 'Chrome' : /Firefox\//.test(ua) ? 'Firefox' : /Safari\//.test(ua) ? 'Safari' : '';
  return [br, os].filter(Boolean).join(' · ') || ua.slice(0, 60);
}

onMounted(load);
</script>

<style scoped>
.og-page { width: 100%; margin: 0; }
.og-page .og-panel { margin-top: 0; width: 100%; padding: 24px 28px; border-radius: 24px; border: 1px solid #e1eae6; box-shadow: 0 2px 12px #1b3a3114; background: linear-gradient(135deg, #fff, #f7fbfa 60%, #f3f4ff); }
.og-toolbar { display: flex; justify-content: space-between; align-items: center; gap: 14px; flex-wrap: wrap; padding-bottom: 18px; margin-bottom: 18px; border-bottom: 1px solid #e8efec; }
.og-title h3 { margin: 0 !important; font-size: 16px; color: #1d3d36; padding-left: 12px; border-left: 3px solid #205c50; line-height: 1.1; }
.og-title small { display: block; margin: 8px 0 0 15px; font-size: 12px; line-height: 1.5; color: #71867d; }
.og-actions { display: flex; align-items: center; gap: 12px; flex-wrap: wrap; margin-left: auto; }
.og-search { width: 280px; max-width: 100%; }
.og-search-icon { color: #7a93a3; margin-right: 2px; }
.og-type { width: 130px; }
.og-range { width: 270px; }
.og-range.el-date-editor { border-radius: 999px; }
.og-btn-text { margin-left: 4px; }

/* 页面筛选标签（胶囊分段） */
.og-tabs { display: flex; flex-wrap: wrap; gap: 10px; margin-bottom: 18px; }
.og-tab { display: inline-flex; align-items: center; gap: 8px; height: 34px; padding: 0 16px; border: 1px solid #dce7ef; border-radius: 999px; background: linear-gradient(120deg, #edf7f4, #e9edff); color: #385b77; font-size: 14px; font-weight: 600; cursor: pointer; transition: transform .15s, box-shadow .15s, color .15s; }
.og-tab:hover { transform: translateY(-1px); box-shadow: 0 4px 12px #1b3a3118; }
.og-tab em { min-width: 20px; padding: 0 7px; border-radius: 999px; background: #ffffffb3; color: #4d6b83; font-style: normal; font-size: 12px; line-height: 20px; text-align: center; }
.og-tab.active { border-color: transparent; background: linear-gradient(120deg, #279c8a, #6a79d7); color: #fff; box-shadow: 0 4px 12px #279c8a40; }
.og-tab.active em { background: #ffffff33; color: #fff; }

/* 表格 */
.og-table { width: 100%; border-radius: 12px; overflow: hidden; font-size: 14px; --el-table-header-bg-color: #f2f7f4; --el-table-row-hover-bg-color: #f5faf7; }
.og-table :deep(th.el-table__cell) { color: #345c51; font-weight: 600; height: 46px; }
.og-table :deep(td.el-table__cell) { padding: 12px 0; }
.og-time b { display: block; font-size: 14px; font-weight: 600; color: #1d3d36; }
.og-time small { display: block; margin-top: 2px; font-size: 12px; color: #71867d; font-variant-numeric: tabular-nums; }
.og-user { display: flex; align-items: center; gap: 10px; }
.og-avatar { display: grid; place-items: center; flex: none; width: 32px; height: 32px; border-radius: 50%; background: linear-gradient(135deg, #279c8a, #6a79d7); color: #fff; font-size: 14px; font-weight: 700; }
.og-user-text b { display: block; font-size: 15px; font-weight: 600; color: #1d3d36; }
.og-user-text small { display: block; margin-top: 2px; font-size: 12px; color: #71867d; }
.og-desc { display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; line-height: 1.55; color: #2b4a43; }
.og-mono { font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace; }
.og-ip { font-size: 13px; color: #385b77; }

/* 页面 / 类型标签 */
.og-chip { display: inline-block; padding: 3px 12px; border-radius: 999px; font-size: 12.5px; font-weight: 600; background: #edf7f4; color: #1f7a6c; }
.og-chip.tone-penalty { background: #fff1dc; color: #a8620f; }
.og-chip.tone-rules { background: #e6efff; color: #3a5fc4; }
.og-chip.tone-accounts { background: #efe9ff; color: #6a4fc2; }
.og-chip.tone-roles { background: #ffe8ef; color: #b23a63; }
.og-chip.tone-profile { background: #eef1f4; color: #55677a; }
.og-type-tag { display: inline-block; padding: 2px 10px; border-radius: 6px; font-size: 12.5px; font-weight: 600; }
.og-type-tag.is-create { background: #e3f6ec; color: #1c8a52; }
.og-type-tag.is-update { background: #e6efff; color: #3a5fc4; }
.og-type-tag.is-delete { background: #ffe9e7; color: #c4392d; }
.og-type-tag.is-reset { background: #fff1dc; color: #a8620f; }
.og-type-tag.is-bind { background: #efe9ff; color: #6a4fc2; }

/* 展开详情 */
.og-detail { display: grid; grid-template-columns: repeat(auto-fit, minmax(240px, 1fr)); gap: 10px 28px; padding: 6px 24px 10px 60px; }
.og-detail div { display: flex; flex-direction: column; gap: 3px; min-width: 0; }
.og-detail span { font-size: 12px; color: #71867d; }
.og-detail b { font-size: 13.5px; font-weight: 500; color: #2b4a43; word-break: break-all; }

.list-pagination { margin-top: 18px; overflow-x: auto; }

@media (max-width: 760px) {
  .og-page .og-panel { padding: 18px; }
  .og-actions { width: 100%; margin-left: 0; }
  .og-search, .og-type, .og-range { width: 100%; }
}
</style>
