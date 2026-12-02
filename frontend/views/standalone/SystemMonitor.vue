<template>
  <div class="monitor-page" :style="{ '--mon-sticky-top': stickyTop + 'px' }">
    <div class="monitor-tabs" role="tablist" aria-label="系统监控">
      <button v-for="t in tabDefs" :key="t.key" type="button" role="tab" class="monitor-tab" :class="{active: tab === t.key}" :aria-selected="tab === t.key" @click="tab = t.key"><el-icon><component :is="t.icon" /></el-icon><span>{{ t.label }}</span><b v-if="t.count > 0" class="tab-badge" :class="{warn: t.warn}">{{ t.count }}</b></button>
    </div>
    <section v-show="tab==='messages'" class="panel content-panel" role="tabpanel">
      <div class="panel-heading message-heading">
        <div class="message-heading-line">
          <div class="panel-title"><span class="panel-icon icon-blue"><el-icon><DataAnalysis /></el-icon></span><h3>消息处理流水</h3></div>
          <div class="queue-meta message-meta"><span class="worker-chip"><span class="status-dot" />当前实例 · {{ workerLabels[data.worker?.state] || '读取中' }}</span><span>本次启动最近完成：{{ processedTime }}</span><el-tooltip content="页面可见时每 15 秒静默刷新（无加载提示），可能使服务保持活跃；测试休眠时请关闭此页。"><span class="auto-refresh-chip" tabindex="0">自动刷新</span></el-tooltip></div>
        </div>
        <el-button :icon="Refresh" round :loading="busy" @click="loadMessages">刷新状态</el-button>
      </div>
      <el-alert
        v-if="error"
        :title="error"
        type="error"
        :closable="false"
      /><el-table
        :data="items"
        empty-text="暂无消息记录"
        ><el-table-column
          prop="updateId"
          label="流水编号"
          width="150"
        /><el-table-column prop="botId" label="机器人 ID" min-width="140" /><el-table-column prop="telegramUpdateId" label="Telegram 消息编号" min-width="160" /><el-table-column label="接收时间" min-width="170"
          ><template #default="{ row }">{{
            new Date(row.receivedAt).toLocaleString()
          }}</template></el-table-column
        ><el-table-column label="状态" width="110"
          ><template #default="{ row }"
            ><el-tag
              :type="
                row.status === 'uncertain'
                  ? 'warning'
                  : row.status === 'done'
                    ? 'success'
                    : 'info'
              "
              >{{ labels[row.status] || row.status }}</el-tag><el-tag v-if="isOverdue(row)" type="warning">等待超过 2 分钟</el-tag
            ></template
          ></el-table-column
        ><el-table-column
          label="说明"
          min-width="220"
        ><template #default="{ row }">{{ row.note || messageNotes[row.status] || '未知状态，请联系管理员检查日志。' }}</template></el-table-column><el-table-column label="操作" width="220"
          ><template #default="{ row }"
            ><el-button v-if="row.status === 'pending'" v-permission="'monitor:approve'" link type="primary" :loading="waking" @click="wakeMessage(row)">唤醒处理</el-button><el-button
              v-if="row.status === 'uncertain'"
              link
              type="primary"
              v-permission="'monitor:approve'" @click="resolve(row)"
              >确认核对</el-button
            ><el-button link type="primary" @click="showMessageHelp(row)">{{ row.status === 'pending' || row.status === 'processing' ? '排查提示' : '查看说明' }}</el-button></template
          ></el-table-column
        ></el-table
      >
      <el-pagination class="list-pagination" background layout="total, prev, pager, next" :total="messageTotal" :page-size="10" :current-page="messagePage" :disabled="busy" @current-change="changeMessages"/>
    </section>
    <section v-show="tab==='notifications'" class="panel content-panel" role="tabpanel">
      <div class="panel-heading message-heading">
        <div class="message-heading-line">
          <div class="panel-title"><span class="panel-icon icon-purple"><el-icon><Bell /></el-icon></span><h3>通知发送队列</h3></div>
          <div class="queue-meta message-meta"><span>未完成通知</span><span class="count-chip">{{ notifications.length }} 条</span><span>最多显示 100 条</span></div>
        </div>
        <el-button :icon="Refresh" round :loading="notificationsBusy" @click="loadNotifications">刷新</el-button>
      </div>
      <el-table :data="notifications" empty-text="暂无未完成通知">
        <el-table-column prop="id" label="编号" width="100" />
        <el-table-column label="状态"><template #default="{row}">{{notificationLabels[row.status] || row.status}}</template></el-table-column>
        <el-table-column prop="attempts" label="尝试次数" />
        <el-table-column prop="note" label="说明" />
        <el-table-column label="操作"><template #default="{row}"><el-button v-if="row.status==='failed' || row.status==='dead_letter'" v-permission="'monitor:approve'" link type="primary" @click="retryNotification(row)">重试发送</el-button></template></el-table-column>
      </el-table>
    </section>
    <section v-show="tab==='deadletters'" class="panel content-panel" role="tabpanel">
      <div class="panel-heading message-heading">
        <div class="message-heading-line">
          <div class="panel-title"><span class="panel-icon icon-orange"><el-icon><WarningFilled /></el-icon></span><h3>业务 Outbox 死信</h3></div>
          <div class="queue-meta message-meta"><span>待恢复事件</span><span class="count-chip">{{ businessDeadLetters.length }} 条</span></div>
        </div>
        <el-button :icon="Refresh" round :loading="businessDeadBusy" @click="loadBusinessDeadLetters">刷新</el-button>
      </div>
      <el-table :data="businessDeadLetters" empty-text="暂无业务死信">
        <el-table-column prop="id" label="死信编号" width="100" />
        <el-table-column label="事件" min-width="150"><template #default="{row}">{{businessEventLabels[row.eventType] || row.eventType}}</template></el-table-column>
        <el-table-column prop="chatId" label="群组" min-width="140" />
        <el-table-column prop="attempts" label="尝试次数" width="90" />
        <el-table-column prop="reason" label="失败原因" min-width="180" />
        <el-table-column label="失败时间" min-width="170"><template #default="{row}">{{new Date(row.failedAt).toLocaleString()}}</template></el-table-column>
        <el-table-column label="操作" width="100"><template #default="{row}"><el-button v-permission="'monitor:approve'" link type="primary" @click="retryBusinessDeadLetter(row)">恢复</el-button></template></el-table-column>
      </el-table>
    </section>
    <section v-if="canExports" v-show="tab==='exports'" class="panel content-panel" role="tabpanel">
      <div class="panel-heading"><div class="panel-title"><span class="panel-icon icon-green"><el-icon><FolderOpened /></el-icon></span><div><h3>日重置报表备份</h3></div></div></div>
      <el-table :data="exports" empty-text="暂无报表备份"
        ><el-table-column prop="filename" label="文件" /><el-table-column
          label="生成时间"
          ><template #default="{ row }">{{
            new Date(row.createdAt).toLocaleString()
          }}</template></el-table-column
        ><el-table-column label="下载" width="140"
          ><template #default="{ row }"
            ><a class="download-pill"
              :href="
                '/api/v1/standalone/exports/' + encodeURIComponent(row.filename)
              "
              download
              >下载 Excel</a
            ></template
          ></el-table-column
        ></el-table
      >
      <el-pagination class="list-pagination" background layout="total, prev, pager, next" :total="exportTotal" :page-size="10" :current-page="exportPage" :disabled="exportsBusy" @current-change="changeExports"/>
    </section>
    <section v-if="canResources" v-show="tab === 'resources'" class="panel content-panel" role="tabpanel">
      <div class="panel-heading message-heading">
        <div class="message-heading-line">
          <div class="panel-title"><span class="panel-icon icon-green"><el-icon><Cpu /></el-icon></span><h3>资源监控</h3></div>
          <div class="queue-meta message-meta"><span>页面可见时每 15 秒刷新</span><span class="count-chip">告警 {{ resourceWarnings.length }} 项</span></div>
        </div>
        <el-button :icon="Refresh" round :loading="resourceBusy" @click="loadResources()">刷新</el-button>
      </div>
      <el-alert v-if="resourceError" :title="resourceError" type="error" :closable="false" />
      <el-alert v-for="alert in resourceWarnings" :key="alert" :title="alert" type="warning" :closable="false" show-icon />
      <div class="resource-metrics">
        <article><span>服务器磁盘</span><strong>{{ snapshot?.diskTotal ? snapshot.diskPercent.toFixed(1) + '%' : '监控不可用' }}</strong><el-progress :percentage="Math.min(100, snapshot?.diskPercent || 0)" :status="snapshot?.diskPercent > 80 && snapshot?.diskPressure !== false ? 'exception' : undefined" /><small>可用 {{ bytes(snapshot?.diskAvailable) }} / 总计 {{ bytes(snapshot?.diskTotal) }}<template v-if="snapshot?.diskPressure === false">（宿主机磁盘，仅供参考，不触发清理）</template></small></article>
        <article><span>当前外部数据库</span><strong>{{ snapshot?.databasePercent == null ? '待配置额度' : snapshot.databasePercent.toFixed(1) + '%' }}</strong><el-progress :percentage="Math.min(100, snapshot?.databasePercent || 0)" :status="snapshot?.databasePercent > 80 ? 'exception' : undefined" /><small>已用 {{ bytes(snapshot?.databaseBytes) }}，按本数据库额度统计</small></article>
        <article><span>服务内存</span><strong>{{ bytes(resource.heapBytes) }}</strong><small>运行时保留 {{ bytes(resource.systemBytes) }}</small></article>
      </div>
      <p v-if="canOpenMemory" class="muted resource-note">保留策略与手动安全清理请前往 <router-link to="/memory">设置 → 清理内存</router-link>。</p>
    </section>
  </div>
</template>
<script setup lang="ts">
import { ref, computed, watch, onMounted, onUnmounted, onActivated, onDeactivated } from "vue";
import { useRoute } from "vue-router";
import { useUserStore, canOpenPage } from "../../store/user";
import { ElMessage, ElMessageBox } from "element-plus";
import { Bell, Cpu, DataAnalysis, FolderOpened, Refresh, WarningFilled } from "@element-plus/icons-vue";
import request from "../../api/request";
const exports = ref<any[]>([]);
const messagePage=ref(1),messageTotal=ref(0),exportPage=ref(1),exportTotal=ref(0),exportsBusy=ref(false);
async function changeMessages(page:number){messagePage.value=page;await loadMessages()}
async function changeExports(page:number){exportPage.value=page;await loadExports()}
async function loadExports(){if(!canExports.value){exports.value=[];return;}exportsBusy.value=true;try{const r:any=await request.get('/standalone/exports',{params:{page:exportPage.value,pageSize:10}});exports.value=r.data.items;exportPage.value=r.data.page;exportTotal.value=r.data.total}catch(e:any){ElMessage.error(e.message)}finally{exportsBusy.value=false}}
const notifications=ref<any[]>([]),notificationsBusy=ref(false),concurrency=ref(1);
const notificationLabels:Record<string,string>={pending:'等待发送',sending:'发送中',failed:'重试已停止',dead_letter:'死信'};
async function loadNotifications(){notificationsBusy.value=true;try{const r:any=await request.get('/standalone/notifications');notifications.value=r.data.items;concurrency.value=r.data.concurrency}catch(e:any){ElMessage.error(e.message)}finally{notificationsBusy.value=false}}
async function retryNotification(row:any){try{await ElMessageBox.confirm('仅重试尚未记录发送成功的目标。若上次发送成功后进程意外退出，仍可能收到重复通知；不会重新执行打卡或罚款。','重试通知');await request.post(`/standalone/notifications/${row.id}/retry`);await loadNotifications()}catch(e:any){if(e?.message)ElMessage.error(e.message)}}
const businessDeadLetters=ref<any[]>([]),businessDeadBusy=ref(false);
const businessEventLabels:Record<string,string>={work_checkin:'上班后处理',work_checkout:'下班后处理',activity_closed:'回座后处理'};
async function loadBusinessDeadLetters(){businessDeadBusy.value=true;try{const r:any=await request.get('/standalone/business-outbox/dead-letters');businessDeadLetters.value=r.data.items}catch(e:any){ElMessage.error(e.message)}finally{businessDeadBusy.value=false}}
async function retryBusinessDeadLetter(row:any){try{await ElMessageBox.confirm('确定恢复该业务事件？系统会重新执行尚未完成的后处理；核心打卡、活动和罚款记录不会重复创建。','恢复业务死信');await request.post(`/standalone/business-outbox/dead-letters/${row.id}/retry`);ElMessage.success('业务事件已恢复并重新排队');await loadBusinessDeadLetters()}catch(e:any){if(e?.message)ElMessage.error(e.message)}}
async function load(){await Promise.all([loadMessages(),loadExports(),loadNotifications(),loadBusinessDeadLetters(),loadResources()])}

const data = ref<any>({}),
  items = ref<any[]>([]),
  busy = ref(false),
  error = ref("");
const labels: Record<string, string> = {
  pending: "待处理",
  processing: "处理中",
  done: "已处理",
  uncertain: "待核对",
  resolved: "已核对",
};
const workerLabels: Record<string, string> = { starting: '启动中', connecting: '连接数据库', running: '运行中', reconnecting: '正在重连', waiting_lock: '等待其他实例释放锁', blocked: '配置或数据库读取异常，请检查日志', stopped: '已停止' };
const refreshedAt = ref(Date.now());
const processedTime = computed(() => {
  const value = data.value.worker?.lastProcessedAt;
  return value && !value.startsWith('0001-') ? new Date(value).toLocaleString() : '暂无记录';
});
function isOverdue(row: any) { return row.status === 'pending' && refreshedAt.value - new Date(row.receivedAt).getTime() >= 120000; }
const messageNotes: Record<string, string> = {
  pending: '消息已入库，等待系统处理；尚未开始执行。',
  processing: '系统正在处理，请勿重复打卡。',
  done: '已处理，业务结果未知（历史流水）；请查看考勤记录及机器人回复。',
  uncertain: '处理曾中断或异常，结果不确定；请核对考勤及罚款后确认。',
  resolved: '已由管理员确认核对，不会重新执行消息。',
};
function showMessageHelp(row: any) {
  const help: Record<string, string> = {
    pending: '请先刷新状态。若持续待处理，请检查 Telegram 配置是否启用、Token 是否有效，并查看服务日志中的 [inbox] queue paused、等待锁或连接异常。此处不提供重复执行，避免同一消息被执行多次。',
    processing: '请稍后刷新。若长时间不变，请保留消息编号及服务日志，核对考勤记录。不要重新发送同一次打卡或手动改成待处理。',
    uncertain: '先核对该时段的考勤、活动及罚款，必要时修正业务记录，再点击“确认核对”填写结果。确认仅标记流水，不补打卡、不重发回复。没有按钮时请联系有首页概览审批权限的管理员。',
    done: '已处理不等于打卡成功：查询、无效命令或业务拒绝也可能正常结束。请以业务记录和机器人回复为准。',
    resolved: '人工核对已完成。本条消息不会重放；核对备注显示在说明列。',
  };
  void ElMessageBox.alert(`${row.note || messageNotes[row.status] || '未知状态'}\n\n${help[row.status] || '请联系管理员检查日志。'}`, `消息 ${row.updateId} · ${labels[row.status] || row.status}`, { confirmButtonText: '知道了' }).catch(() => {});
}
let lastStatusSnap = "";
function applyStatus(d: any) {
  const snap = JSON.stringify(d);
  if (snap !== lastStatusSnap) {
    lastStatusSnap = snap;
    data.value = d;
    items.value = d.items;
    messagePage.value = d.page;
    messageTotal.value = d.total;
  }
  refreshedAt.value = Date.now();
}
async function loadMessages() {
  if (busy.value) return;
  busy.value = true;
  error.value = "";
  try {
    const r: any = await request.get("/standalone/status",{params:{page:messagePage.value,pageSize:10}});
    applyStatus(r.data);
  } catch (e: any) {
    error.value = e.message;
  } finally {
    busy.value = false;
  }
}
// 静默刷新：不显示加载遮罩/按钮转圈，不禁用分页；失败时保留当前数据，连续失败 3 次才提示
let silentInflight = false;
let silentFails = 0;
async function refreshSilently() {
  if (busy.value || silentInflight) return;
  silentInflight = true;
  try {
    const r: any = await request.get("/standalone/status",{params:{page:messagePage.value,pageSize:10}});
    applyStatus(r.data);
    silentFails = 0;
    error.value = "";
  } catch (e: any) {
    if (++silentFails >= 3) error.value = e.message;
  } finally {
    silentInflight = false;
  }
}
const waking = ref(false);
async function wakeMessage(row: any) {
  if (waking.value) return;
  waking.value = true;
  try {
    await request.post(`/standalone/inbox/${row.updateId}/wake`);
    ElMessage.info('已请求处理，请刷新查看结果；队列仍按原顺序执行。');
  } catch (e: any) {
    ElMessage.error(e.message || '请求失败，请稍后重试');
  } finally {
    await loadMessages();
    waking.value = false;
  }
}
async function resolve(row: any) {
  try {
    const r = await ElMessageBox.prompt(
      "请先核对该时段考勤及罚款，必要时在后台修正，再填写结果。不会自动重放消息。",
      "确认核对",
      { inputValidator: (v) => (!!v && v.length >= 4) || "至少填写4个字" },
    );
    await request.post(`/standalone/inbox/${row.updateId}/resolve`, {
      note: r.value,
    });
    await load();
  } catch (e: any) {
    if (e?.message) ElMessage.error(e.message);
  }
}
let refreshTimer: ReturnType<typeof setInterval> | undefined;
function stopRefresh() { if (refreshTimer) clearInterval(refreshTimer); refreshTimer = undefined; }
function startRefresh() {
  stopRefresh();
  refreshTimer = setInterval(() => { if (document.hidden) return; void refreshSilently(); if (tab.value === 'resources') void loadResources(true); }, 15000);
}
onMounted(() => { void load(); startRefresh(); });
let firstActivation = true;
onActivated(() => { startRefresh(); if (firstActivation) { firstActivation = false; return; } void load(); });
onDeactivated(stopRefresh);
onUnmounted(stopRefresh);
// 资源监控：复用「清理内存」页的 /standalone/memory 数据；没有 maintenance:view 权限的账号不显示、不请求
const user = useUserStore();
const canExports = computed(() => user.hasPermission('records:export'));
const canResources = computed(() => user.hasPermission('maintenance:view'));
const canOpenMemory = computed(() => canOpenPage('/memory'));
const resource = ref<any>({}), resourceBusy = ref(false), resourceError = ref('');
const snapshot = computed(() => resource.value.snapshot);
const resourceWarnings = computed<string[]>(() => (snapshot.value?.alerts || []).filter((a: string) => !a.startsWith('未设置外部数据库配额')));
function bytes(n: number = 0) { if (!Number.isFinite(n) || n <= 0) return '0 B'; const units = ['B', 'KiB', 'MiB', 'GiB', 'TiB']; const i = Math.min(4, Math.floor(Math.log(n) / Math.log(1024))); return (n / 1024 ** i).toFixed(1) + ' ' + units[i]; }
let resourceInflight = false;
async function loadResources(silent = false) {
  if (!canResources.value || resourceInflight) return;
  resourceInflight = true;
  if (!silent) resourceBusy.value = true;
  try {
    const r: any = await request.get('/standalone/memory', { params: { page: 1, pageSize: 1 } });
    resource.value = r.data;
    resourceError.value = '';
  } catch (e: any) {
    if (!silent) resourceError.value = e.message || '读取资源状态失败';
  } finally {
    resourceInflight = false;
    resourceBusy.value = false;
  }
}
// 吸顶偏移量：与「站点设置」一致，按页面上实际存在的固定栏动态计算，没有就是 0
const stickyTop = ref(0);
function updateStickyTop() {
  let top = 0;
  for (const sel of ['.workspace > header', '.page-tabs']) {
    const el = document.querySelector(sel) as HTMLElement | null;
    if (!el || !el.offsetHeight) continue;
    const cs = getComputedStyle(el);
    if (cs.position !== 'sticky' && cs.position !== 'fixed') continue;
    top = Math.max(top, (parseFloat(cs.top) || 0) + el.offsetHeight);
  }
  stickyTop.value = top;
}
onMounted(() => { updateStickyTop(); window.addEventListener('resize', updateStickyTop); });
onActivated(updateStickyTop);
onUnmounted(() => window.removeEventListener('resize', updateStickyTop));
// 页签：可通过 /system-monitor?tab=messages|notifications|deadletters|exports 直接打开（首页提示条使用）
const route = useRoute();
type TabKey = 'messages' | 'notifications' | 'deadletters' | 'exports' | 'resources';
const tabKeys: TabKey[] = ['messages', 'notifications', 'deadletters', 'exports', 'resources'];
const tab = ref<TabKey>('messages');
function syncTabFromRoute() {
  if (route.path !== '/system-monitor') return;
  const q = String(route.query.tab || '');
  if (q === 'resources' && !canResources.value) return;
  if (q === 'exports' && !canExports.value) return;
  if ((tabKeys as string[]).includes(q)) tab.value = q as TabKey;
}
watch(() => route.fullPath, syncTabFromRoute, { immediate: true });
const messageAlerts = computed(() => items.value.filter((r: any) => r.status === 'uncertain' || isOverdue(r)).length);
const tabDefs = computed(() => [
  { key: 'messages' as TabKey, label: '消息处理流水', icon: DataAnalysis, count: messageAlerts.value, warn: true },
  { key: 'notifications' as TabKey, label: '通知发送队列', icon: Bell, count: notifications.value.length, warn: notifications.value.some((n: any) => n.status === 'failed' || n.status === 'dead_letter') },
  { key: 'deadletters' as TabKey, label: '业务 Outbox 死信', icon: WarningFilled, count: businessDeadLetters.value.length, warn: true },
  ...(canExports.value ? [{ key: 'exports' as TabKey, label: '日重置报表备份', icon: FolderOpened, count: 0, warn: false }] : []),
  ...(canResources.value ? [{ key: 'resources' as TabKey, label: '资源监控', icon: Cpu, count: resourceWarnings.value.length, warn: true }] : []),
]);
</script>
<style scoped>
.content-panel{padding:0;overflow:hidden;border-color:#e1e8e6;border-radius:18px;box-shadow:0 5px 20px rgba(31,62,54,.04)}
.panel-heading{display:flex;align-items:center;justify-content:space-between;gap:18px;padding:20px 24px;border-bottom:1px solid #edf1f0;background:linear-gradient(180deg,#fff,#fcfdfd)}
.panel-title{display:flex;align-items:center;gap:13px;min-width:0}
.panel-title h3{margin:0;color:#263c37;font-size:16px;line-height:1.35}
.panel-icon{display:grid;place-items:center;width:38px;height:38px;flex:0 0 38px;border-radius:11px;font-size:18px}
.icon-blue{color:#397bb8;background:#eaf4fd}.icon-purple{color:#7759bb;background:#f1edfc}.icon-orange{color:#d1782a;background:#fff2e5}.icon-green{color:#277562;background:#e8f5f0}
.content-panel>.muted,.content-panel>.summary-note{margin:16px 24px}
.content-panel>:deep(.el-alert){margin:18px 24px 0;width:auto}
.content-panel>:deep(.el-table){width:calc(100% - 48px);margin:0 24px 4px}
.content-panel>:deep(.el-table th.el-table__cell){height:46px;background:#f7faf9;color:#5d706b;font-size:13px;font-weight:650}
.content-panel>:deep(.el-table td.el-table__cell){height:48px;color:#41514d;font-size:13px}
.content-panel>.list-pagination{margin:16px 24px 20px}
.content-panel>p:last-child{margin:0 24px 20px!important;font-size:12px!important}
.list-pagination{overflow-x:auto}
.panel-heading.message-heading{flex-wrap:nowrap;align-items:center}
.message-heading-line{display:flex;align-items:center;gap:18px;flex:1;min-width:0;overflow-x:auto;white-space:nowrap;padding:4px 0}
.message-heading-line>.panel-title{flex-shrink:0}
.queue-meta.message-meta{flex-wrap:nowrap;flex-shrink:0;margin:0;gap:12px}
.message-meta .auto-refresh-chip{margin-left:0}
.panel-heading.message-heading>.el-button{flex-shrink:0;margin-left:0}
.content-panel{margin-top:24px;border:1px solid #e2e9ee;border-radius:22px;background:linear-gradient(145deg,#fff,#fafcfe);box-shadow:0 8px 28px rgba(30,58,80,.055)}
.panel-heading{padding:22px 24px;background:linear-gradient(110deg,#f2f7fc 0%,#fbfcff 55%,#f1f8f5 100%)}
.panel-title h3{font-size:17px;font-weight:700;letter-spacing:.2px}
.panel-icon{border-radius:13px;box-shadow:inset 0 1px 0 #fff,0 3px 8px rgba(35,65,90,.04)}
.queue-meta{display:flex;flex-wrap:wrap;align-items:center;gap:10px 16px;margin:16px 24px;color:#718096;font-size:12px;line-height:1.8}
.worker-chip,.count-chip,.auto-refresh-chip{display:inline-flex;align-items:center;gap:7px;padding:3px 11px;border-radius:999px;background:#edf3fa;color:#48617a;font-weight:600}
.auto-refresh-chip{margin-left:auto;background:#edf6f2;color:#3d7461}
.status-dot{width:6px;height:6px;flex-shrink:0;border-radius:50%;background:currentColor}
.content-panel>:deep(.el-table){margin-top:16px;margin-bottom:16px;border:1px solid #e7edf2;border-radius:14px;--el-table-border-color:#edf1f5;--el-table-row-hover-bg-color:#f3f8fc;--el-table-header-bg-color:#f5f8fc}
.content-panel :deep(.el-table__inner-wrapper::before){display:none}
.content-panel :deep(.el-table th.el-table__cell){background:#f3f7fb;color:#62738a;height:48px}
.content-panel :deep(.el-table td.el-table__cell){height:62px;line-height:1.65}
.content-panel :deep(.el-tag){border-radius:999px;margin:3px 3px 3px 0;font-weight:600}
.content-panel :deep(.el-button),.download-pill{height:32px;padding:0 14px;border:0;border-radius:999px;background:linear-gradient(120deg,#285f9e,#5178b6);color:#fff;box-shadow:0 3px 9px rgba(45,87,146,.16);font-size:12px;font-weight:600;text-decoration:none;transition:filter .18s ease,box-shadow .18s ease}
.content-panel :deep(.panel-heading>.el-button){height:35px;padding:0 18px;background:linear-gradient(120deg,#246e65,#3b8977)}
.content-panel :deep(.el-button+.el-button){margin-left:6px}
.content-panel :deep(.el-button:not(.is-disabled):hover),.download-pill:hover{color:#fff;filter:brightness(1.08);box-shadow:0 5px 12px rgba(45,87,146,.22)}
.content-panel :deep(.el-button.is-disabled){opacity:.5;box-shadow:none;cursor:not-allowed}
.content-panel :deep(.el-button:focus-visible),.download-pill:focus-visible,.auto-refresh-chip:focus-visible{outline:3px solid #81a9dc;outline-offset:3px}
.download-pill{display:inline-flex;align-items:center;justify-content:center;background:linear-gradient(120deg,#247365,#3e8b73);white-space:nowrap}
.content-panel :deep(.el-pagination button),.content-panel :deep(.el-pager li){border-radius:999px!important}
.content-panel :deep(.el-pager li.is-active){background:linear-gradient(120deg,#285f9e,#5178b6)!important;color:#fff}
@media(prefers-reduced-motion:reduce){.content-panel :deep(.el-button),.download-pill{transition:none}}
@media(max-width:700px){.queue-meta{margin:14px 18px;gap:8px}.auto-refresh-chip{margin-left:0}.content-panel{border-radius:17px}.panel-heading>.el-button{margin-left:0}}
@media(max-width:700px){.panel-heading{align-items:flex-start;padding:18px;flex-wrap:wrap}.panel-heading>.el-button{margin-left:51px}.content-panel>:deep(.el-table){width:calc(100% - 36px);margin-right:18px;margin-left:18px}.content-panel>.muted{margin:14px 18px}.content-panel>.list-pagination{margin-right:18px;margin-left:18px}}
.resource-metrics{display:grid;grid-template-columns:repeat(auto-fit,minmax(240px,1fr));gap:18px;margin:20px 24px 24px}
.resource-metrics article{border:1px solid #dbe8e1;border-radius:14px;padding:20px 22px;background:linear-gradient(160deg,#fff,#f3f9f5);transition:box-shadow .2s,transform .2s}
.resource-metrics article:hover{box-shadow:0 6px 18px #1b3a3120;transform:translateY(-2px)}
.resource-metrics article>span{font-size:13px;color:#72827e}
.resource-metrics strong{display:block;margin:12px 0;color:#205c50;font-size:28px}
.resource-metrics small{display:block;margin-top:10px;color:#71808e;line-height:1.8}
.resource-note a{color:#246e65;font-weight:600;text-decoration:none}
.resource-note a:hover{text-decoration:underline}
@media(prefers-reduced-motion:reduce){.resource-metrics article{transition:none}}
.monitor-page{padding-bottom:8px}
.monitor-page{--mon-accent:var(--app-primary,#205c50)}
/* 页签栏：与「站点设置」一致，使用主题侧边栏渐变，选中项为白色胶囊 */
.monitor-tabs{position:sticky;top:var(--mon-sticky-top,0px);z-index:30;display:flex;align-items:center;gap:4px;padding:7px;overflow-x:auto;border:1px solid #ffffff2e;border-radius:18px;background:var(--app-side-bg,linear-gradient(165deg,#0f3d3a 0%,#102b2d 50%,#0b2340 100%));box-shadow:0 1px 2px #102b2d14,0 18px 34px -18px #0b2340cc,inset 0 1px 0 #ffffff2e;transition:background .4s}
.monitor-tab{display:inline-flex;align-items:center;justify-content:center;gap:7px;flex:0 0 auto;padding:10px 20px;border:0;border-radius:13px;background:transparent;color:#ffffffbf;font-size:14px;font-weight:600;white-space:nowrap;cursor:pointer;transition:background .25s,color .25s,box-shadow .25s,transform .2s}
.monitor-tab:hover{background:#ffffff1f;color:#fff}
.monitor-tab.active{background:#fff;color:var(--mon-accent);box-shadow:0 8px 18px -8px #00000073}
.monitor-tab:active{transform:scale(.97)}
.monitor-tab:focus-visible{outline:2px solid #fff;outline-offset:2px}
.tab-badge{min-width:20px;padding:0 7px;border-radius:999px;background:#ffffff2e;color:#fff;font-size:12px;font-weight:700;line-height:20px;text-align:center;font-variant-numeric:tabular-nums}
.tab-badge.warn{background:#ffb347;color:#4a2b00}
.monitor-tab.active .tab-badge{background:#e6f1ed;color:var(--mon-accent)}
.monitor-tab.active .tab-badge.warn{background:#ffe9cc;color:#b4620f}
@media(prefers-reduced-motion:reduce){.monitor-tab,.monitor-tabs{transition:none}}
.monitor-page .content-panel{margin-top:16px}
</style>