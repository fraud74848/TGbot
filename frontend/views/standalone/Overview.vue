<template>
  <div class="overview-page">
    <section class="panel attendance-summary" v-loading="busy">
      <div class="summary-head">
        <div>
          <h2>今日出勤概览 <span>{{data.attendance?.date || ''}}</span></h2>
        </div>
        <el-button class="refresh-btn" :icon="Refresh" round :loading="busy" @click="refreshAll">刷新数据</el-button>
      </div>
      <el-alert v-if="error" class="summary-error" :title="error" type="error" :closable="false" />
      <div class="metrics">
        <article class="metric-card metric-present">
          <div class="metric-top"><span class="metric-icon"><el-icon><UserFilled /></el-icon></span><span class="metric-line"><span class="metric-label">出勤人数</span><strong>{{data.attendance?.present ?? '—'}}<em>人</em></strong></span></div>
        </article>
        <article v-for="g in peopleGroups" :key="g.key" class="metric-card" :class="`metric-${g.key}`">
          <div class="metric-top"><span class="metric-icon"><el-icon><component :is="g.icon" /></el-icon></span><span class="metric-line"><span class="metric-label">{{g.label}}人数</span><strong>{{data.attendance?.[g.key] ?? '—'}}<em>人</em></strong></span></div>
          <div class="people-list"><el-tag v-for="person in data.attendance?.people?.[g.key]||[]" :key="person.id" round :type="g.type">{{person.name}}{{person.employeeCode?' · '+person.employeeCode:''}}<b v-if="person.leaveLabel" class="leave-kind" :class="person.leaveType">（{{person.leaveLabel}}）</b></el-tag><span v-if="!data.attendance?.people?.[g.key]?.length" class="empty-people">暂无人员</span></div>
        </article>
      </div>
      <p class="summary-note"><el-icon><InfoFilled /></el-icon><span>{{data.attendance?.selfOnly?'仅统计本人 · ':''}}按今日考勤记录统计，未打卡不自动计为旷工。</span></p>
    </section>
    <section v-if="canMonitor" class="panel ops-strip" :class="{'is-alert': alertTotal > 0}" aria-label="系统运行提示">
      <div class="ops-main">
        <span class="ops-icon"><el-icon><WarningFilled v-if="alertTotal > 0" /><CircleCheckFilled v-else /></el-icon></span>
        <div class="ops-text"><strong>{{ alertTotal > 0 ? `有 ${alertTotal} 项需要处理` : '系统运行正常' }}</strong><small>消息处理 · 通知发送 · 业务事件</small></div>
      </div>
      <div class="ops-chips">
        <button type="button" class="ops-chip" :class="{warn: messageAlerts > 0}" title="最近 10 条消息中，待核对或等待超过 2 分钟的数量" @click="goMonitor('messages')">待核对消息<b>{{ messageAlerts }}</b></button>
        <button type="button" class="ops-chip" :class="{warn: failedNotifications > 0}" title="未完成的通知（含失败与死信）" @click="goMonitor('notifications')">未完成通知<b>{{ alertsReady ? notifications.length : '—' }}</b></button>
        <button type="button" class="ops-chip" :class="{warn: deadLetters.length > 0}" @click="goMonitor('deadletters')">业务死信<b>{{ alertsReady ? deadLetters.length : '—' }}</b></button>
        <button v-if="canResources" type="button" class="ops-chip" :class="{warn: resourceWarnings.length > 0}" title="服务器磁盘、数据库容量、服务内存" @click="goMonitor('resources')">资源监控<b>{{ resourceReady ? (resourceWarnings.length || '正常') : '—' }}</b></button>
        <button v-if="user.hasPermission('records:export')" type="button" class="ops-chip" title="下载最近的日重置报表备份（Excel）" @click="goMonitor('exports')">报表备份<b>下载</b></button>
        <button v-if="workerAbnormal" type="button" class="ops-chip warn" @click="goMonitor('messages')">消息处理器<b>{{ workerLabels[data.worker?.state] || data.worker?.state }}</b></button>
      </div>
      <el-button class="ops-link" round @click="goMonitor()">系统监控<el-icon class="el-icon--right"><ArrowRight /></el-icon></el-button>
    </section>
  </div>
</template>
<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted, onActivated, onDeactivated } from "vue";
import { useRouter } from "vue-router";
import { ArrowRight, Calendar, CircleCheckFilled, InfoFilled, Refresh, Timer, UserFilled, WarningFilled } from "@element-plus/icons-vue";
import request from "../../api/request";
import { useUserStore } from "../../store/user";
const router = useRouter();
const peopleGroups=[{key:'late',label:'迟到',type:'warning',icon:Timer},{key:'leave',label:'休假',type:'success',icon:Calendar},{key:'absent',label:'旷工',type:'info',icon:WarningFilled}] as const;
const data = ref<any>({}),
  items = ref<any[]>([]),
  busy = ref(false),
  error = ref("");
const workerLabels: Record<string, string> = { starting: '启动中', connecting: '连接数据库', running: '运行中', reconnecting: '正在重连', waiting_lock: '等待其他实例释放锁', blocked: '配置或数据库读取异常，请检查日志', stopped: '已停止' };
const refreshedAt = ref(Date.now());
function isOverdue(row: any) { return row.status === 'pending' && refreshedAt.value - new Date(row.receivedAt).getTime() >= 120000; }
let lastStatusSnap = "";
function applyStatus(d: any) {
  const snap = JSON.stringify(d);
  if (snap !== lastStatusSnap) {
    lastStatusSnap = snap;
    data.value = d;
    items.value = d.items || [];
  }
  refreshedAt.value = Date.now();
}
async function loadMessages() {
  if (busy.value) return;
  busy.value = true;
  error.value = "";
  try {
    const r = await loadOverviewStatus();
    applyStatus(r.data);
  } catch (e: any) {
    error.value = e.message;
  } finally {
    busy.value = false;
  }
}
// 运行提示条：通知队列与业务死信只取数量，失败时静默（详情与处理在「系统监控」页）
const notifications = ref<any[]>([]), deadLetters = ref<any[]>([]), alertsReady = ref(false);
async function loadAlerts() {
  if (!canMonitor.value) { notifications.value = []; deadLetters.value = []; alertsReady.value = false; return; }
  try {
    const [n, d]: any[] = await Promise.all([request.get('/standalone/notifications'), request.get('/standalone/business-outbox/dead-letters')]);
    notifications.value = n.data.items || [];
    deadLetters.value = d.data.items || [];
    alertsReady.value = true;
  } catch { /* 静默：提示条保持上一次的数据 */ }
  void loadResources();
}
// 资源告警：复用 /standalone/memory（需 maintenance:view，没有权限则不请求、不显示）
const user = useUserStore();
const canMonitor = computed(() => user.hasPermission('monitor:view'));
async function loadOverviewStatus() {
  const [overview, monitor]: any[] = await Promise.all([
    request.get('/standalone/overview'),
    canMonitor.value ? request.get('/standalone/status', { params: { page: 1, pageSize: 10 } }) : Promise.resolve(null),
  ]);
  return { data: { ...monitor?.data, ...overview.data } };
}
const resourceWarnings = ref<string[]>([]), resourceReady = ref(false);
const canResources = computed(() => canMonitor.value && user.hasPermission('maintenance:view'));
async function loadResources() {
  if (!canResources.value) { resourceWarnings.value = []; resourceReady.value = false; return; }
  try {
    const r: any = await request.get('/standalone/memory', { params: { page: 1, pageSize: 1 } });
    resourceWarnings.value = (r.data?.snapshot?.alerts || []).filter((a: string) => !a.startsWith('未设置外部数据库配额'));
    resourceReady.value = true;
  } catch { /* 静默 */ }
}
const messageAlerts = computed(() => items.value.filter((r: any) => r.status === 'uncertain' || isOverdue(r)).length);
const failedNotifications = computed(() => notifications.value.filter((n: any) => n.status === 'failed' || n.status === 'dead_letter').length);
const workerAbnormal = computed(() => ['blocked', 'stopped'].includes(data.value.worker?.state));
const alertTotal = computed(() => messageAlerts.value + failedNotifications.value + deadLetters.value.length + (workerAbnormal.value ? 1 : 0) + resourceWarnings.value.length);
function goMonitor(tab?: string) { if (!canMonitor.value) return; void router.push(tab ? { path: '/system-monitor', query: { tab } } : { path: '/system-monitor' }); }
async function refreshAll() { await Promise.all([loadMessages(), loadAlerts()]); }
// 静默刷新：不显示加载遮罩/按钮转圈；失败时保留当前数据，连续失败 3 次才提示
let silentInflight = false;
let silentFails = 0;
async function refreshSilently() {
  if (busy.value || silentInflight) return;
  silentInflight = true;
  try {
    const r = await loadOverviewStatus();
    applyStatus(r.data);
    silentFails = 0;
    error.value = "";
  } catch (e: any) {
    if (++silentFails >= 3) error.value = e.message;
  } finally {
    silentInflight = false;
  }
}
let refreshTimer: ReturnType<typeof setInterval> | undefined;
let tick = 0;
function stopRefresh() { if (refreshTimer) clearInterval(refreshTimer); refreshTimer = undefined; }
function startRefresh() {
  stopRefresh();
  refreshTimer = setInterval(() => { if (document.hidden) return; void refreshSilently(); if (++tick % 4 === 0) void loadAlerts(); }, 15000);
}
onMounted(() => { void refreshAll(); startRefresh(); });
let firstActivation = true;
onActivated(() => { startRefresh(); if (firstActivation) { firstActivation = false; return; } void refreshSilently(); void loadAlerts(); });
onDeactivated(stopRefresh);
onUnmounted(stopRefresh);
</script>
<style scoped>
.overview-page{padding-bottom:8px}
.attendance-summary{position:relative;margin-top:0;padding:30px;overflow:hidden;border:1px solid #dce9e5;border-radius:22px;background:radial-gradient(circle at 88% 8%,rgba(93,111,213,.12),transparent 31%),linear-gradient(135deg,#f1faf6 0%,#f8fbff 52%,#f7f4ff 100%);box-shadow:0 12px 32px rgba(36,76,65,.07)}
.attendance-summary::after{content:"";position:absolute;right:-55px;top:-75px;width:190px;height:190px;border:32px solid rgba(32,92,80,.035);border-radius:50%;pointer-events:none}
.summary-head{position:relative;z-index:1;display:flex;align-items:center;justify-content:space-between;gap:24px}
.summary-head h2{margin:0;color:#193e37;font-size:26px;line-height:1.25;letter-spacing:-.4px}
.summary-head h2 span{margin-left:10px;color:#718680;font-size:15px;font-weight:550;letter-spacing:0;white-space:nowrap}
.refresh-btn{min-width:108px;border-color:#cfe0da;background:rgba(255,255,255,.78);color:#205c50;font-weight:650;box-shadow:0 5px 14px rgba(32,92,80,.08)}
.metrics{position:relative;z-index:1;display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:16px;margin-top:26px}
.metric-card{--accent:#205c50;--tint:#e8f5f0;min-width:0;min-height:205px;padding:20px;border:1px solid rgba(218,228,225,.9);border-radius:16px;background:rgba(255,255,255,.9);box-shadow:0 6px 20px rgba(36,55,49,.055);transition:transform .2s ease,box-shadow .2s ease,border-color .2s ease}
.metric-card:hover{transform:translateY(-2px);border-color:color-mix(in srgb,var(--accent) 24%,#dce5e2);box-shadow:0 10px 25px rgba(36,55,49,.09)}
.metric-late{--accent:#d6812f;--tint:#fff3e4}
.metric-leave{--accent:#397bb8;--tint:#eaf4fd}
.metric-absent{--accent:#bb5966;--tint:#fcecef}
.metric-top{display:flex;align-items:center;gap:10px;margin-bottom:17px}
.metric-line{display:flex;align-items:baseline;gap:8px;min-width:0;white-space:nowrap}
.metric-icon{display:grid;place-items:center;width:36px;height:36px;flex:0 0 36px;border-radius:11px;background:var(--tint);color:var(--accent);font-size:18px}
.metric-label{min-width:0;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;color:#62766f;font-size:14px;font-weight:650}
.metric-card strong{display:inline-block;flex:none;white-space:nowrap;margin:0;color:var(--accent);font-size:38px;font-weight:720;line-height:1;font-variant-numeric:tabular-nums}
.metric-card strong em{margin-left:6px;color:#8da09a;font-size:15px;font-style:normal;font-weight:500}
.metric-present{min-height:0}
.people-list{display:flex;align-content:flex-start;flex-wrap:wrap;gap:7px;min-height:54px;max-height:76px;overflow:auto;padding-top:13px;border-top:1px dashed #e2e9e7;scrollbar-width:thin}
.people-list :deep(.el-tag){max-width:100%;overflow:hidden;text-overflow:ellipsis}
.empty-people{color:#9aa9a4;font-size:13px;line-height:28px}
.leave-kind{margin-left:2px;font-weight:650}.leave-kind.rest_full{color:#c45656}
.summary-note{position:relative;z-index:1;display:flex;align-items:flex-start;gap:8px;margin:20px 0 0;padding:11px 14px;border-radius:10px;background:rgba(255,255,255,.55);color:#718680;font-size:13px;line-height:1.65}
.summary-note .el-icon{flex:0 0 auto;margin-top:3px;color:#5b8076}
.refresh-btn{border:0;border-radius:999px;color:#fff;background:linear-gradient(120deg,#246e65,#3b8977);box-shadow:0 4px 12px rgba(36,110,101,.16)}
.refresh-btn:hover,.refresh-btn:focus{color:#fff;background:linear-gradient(120deg,#2c7a70,#469a85)}
@media(max-width:1150px){.metrics{grid-template-columns:repeat(2,minmax(0,1fr))}}
@media(max-width:700px){.attendance-summary{padding:22px 18px;border-radius:17px}.summary-head{align-items:flex-start;flex-direction:column}.summary-head h2{font-size:23px}.refresh-btn{align-self:stretch}.metrics{grid-template-columns:1fr;gap:12px;margin-top:20px}.metric-card{min-height:0}}
.summary-error{position:relative;z-index:1;margin-top:18px}
.ops-strip{display:flex;align-items:center;flex-wrap:wrap;gap:16px 20px;margin-top:20px;padding:16px 22px;border:1px solid #dce9e5;border-radius:18px;background:linear-gradient(110deg,#f2faf6,#fbfdff 60%,#f4f8fd);box-shadow:0 5px 20px rgba(31,62,54,.04)}
.ops-strip.is-alert{border-color:#f1d9b8;background:linear-gradient(110deg,#fff7ea,#fffdf9 60%,#fff6ee)}
.ops-main{display:flex;align-items:center;gap:12px;min-width:0}
.ops-icon{display:grid;place-items:center;width:38px;height:38px;flex:0 0 38px;border-radius:12px;background:#e8f5f0;color:#277562;font-size:19px}
.is-alert .ops-icon{background:#fff2e5;color:#d1782a}
.ops-text{display:flex;flex-direction:column;gap:2px;min-width:0}
.ops-text strong{color:#263c37;font-size:15px;line-height:1.3}
.ops-text small{color:#7a8c87;font-size:12px}
.ops-chips{display:flex;flex-wrap:wrap;gap:8px;flex:1;min-width:0}
.ops-chip{display:inline-flex;align-items:center;gap:8px;padding:5px 6px 5px 13px;border:1px solid #dbe6e2;border-radius:999px;background:rgba(255,255,255,.85);color:#48617a;font-size:13px;font-weight:600;cursor:pointer;transition:border-color .18s ease,box-shadow .18s ease}
.ops-chip b{min-width:22px;padding:1px 8px;border-radius:999px;background:#edf3fa;color:#48617a;font-size:12px;line-height:18px;text-align:center;font-variant-numeric:tabular-nums}
.ops-chip.warn{border-color:#f0d2a8;color:#a85f17}
.ops-chip.warn b{background:#ffe9cc;color:#b4620f}
.ops-chip:hover{border-color:#9cc3b8;box-shadow:0 3px 10px rgba(36,110,101,.12)}
.ops-chip:focus-visible{outline:3px solid #81a9dc;outline-offset:2px}
.ops-link{height:35px;padding:0 18px;border:0;color:#fff;font-weight:600;background:linear-gradient(120deg,#246e65,#3b8977);box-shadow:0 4px 12px rgba(36,110,101,.16)}
.ops-link:hover,.ops-link:focus{color:#fff;background:linear-gradient(120deg,#2c7a70,#469a85)}
@media(prefers-reduced-motion:reduce){.ops-chip{transition:none}}
@media(max-width:700px){.ops-strip{padding:14px 16px;border-radius:17px}.ops-link{width:100%}}
</style>
