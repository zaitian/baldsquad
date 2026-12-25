<script setup lang="ts">
import { ElMessage, ElMessageBox } from 'element-plus'

definePageMeta({
  layout: 'admin',
  middleware: 'admin'
})

const { api } = useApi()

const { data, pending, refresh } = await useAsyncData('admin-webhooks', () => api<any>('/admin/webhooks'))
const { data: docs } = await useAsyncData('admin-webhooks-docs', () => api<any>('/docs'))
const fallbackEvents = [
  'user.registered',
  'comment.created',
  'comment.replied',
  'chapter.published',
  'chapter.completed',
  'course.completed',
  'quiz.submitted'
]
const fallbackEventLabels: Record<string, string> = {
  'user.registered': '用户注册',
  'comment.created': '评论发表',
  'comment.replied': '评论回复',
  'chapter.published': '章节发布',
  'chapter.completed': '章节完成',
  'course.completed': '课程完成',
  'quiz.submitted': '测验提交'
}
const eventOptions = computed(() => {
  const listed = (docs.value?.webhook_events || []).map((item: any) => item.event)
  return listed.length ? listed : fallbackEvents
})
const eventLabels = computed<Record<string, string>>(() => {
  const map: Record<string, string> = { ...fallbackEventLabels }
  for (const item of docs.value?.webhook_events || []) {
    if (item.event) map[item.event] = item.description
  }
  return map
})

const dialogVisible = ref(false)
const saving = ref(false)
const editingId = ref<number | null>(null)
const form = reactive({
  url: '',
  events: [] as string[],
  secret: '',
  active: true
})

function openCreate() {
  editingId.value = null
  Object.assign(form, { url: '', events: ['comment.created'], secret: '', active: true })
  dialogVisible.value = true
}

function openEdit(row: any) {
  editingId.value = row.id
  Object.assign(form, { url: row.url, events: [...(row.events || [])], secret: '', active: !!row.active })
  dialogVisible.value = true
}

async function save() {
  if (!/^https?:\/\//.test(form.url.trim())) {
    ElMessage.warning('请填写有效的 http(s) Webhook 地址')
    return
  }
  if (!form.events.length) {
    ElMessage.warning('请至少选择一个订阅事件')
    return
  }
  saving.value = true
  try {
    const body: Record<string, any> = {
      url: form.url.trim(),
      events: form.events,
      active: form.active
    }
    if (form.secret.trim()) body.secret = form.secret.trim()
    if (editingId.value) {
      await api(`/admin/webhooks/${editingId.value}`, { method: 'PUT', body })
      ElMessage.success('Webhook 已更新')
    } else {
      await api('/admin/webhooks', { method: 'POST', body })
      ElMessage.success('Webhook 已创建')
    }
    dialogVisible.value = false
    await refresh()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, '保存失败'))
  } finally {
    saving.value = false
  }
}

async function sendTest(row: any) {
  try {
    const res = await api<any>(`/admin/webhooks/${row.id}/test`, { method: 'POST' })
    if (res.delivered) ElMessage.success(`测试通知已送达（HTTP ${res.status}）`)
    else ElMessage.warning(`测试通知送达失败（HTTP ${res.status || 0}）`)
    await refresh()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, '测试失败'))
  }
}

async function remove(row: any) {
  try {
    await ElMessageBox.confirm(`确定删除该 Webhook（${row.url}）吗？`, '删除确认', { type: 'warning' })
  } catch {
    return
  }
  try {
    await api(`/admin/webhooks/${row.id}`, { method: 'DELETE' })
    ElMessage.success('Webhook 已删除')
    await refresh()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, '删除失败'))
  }
}

function statusText(row: any) {
  if (!row.last_delivery_at) return '尚未投递'
  return row.last_status >= 200 && row.last_status < 300 ? `成功（${row.last_status}）` : `失败（${row.last_status || '无响应'}）`
}

const deliveryStatusLabels: Record<string, string> = {
  pending: '待重试',
  success: '成功',
  failed: '失败'
}

function deliveryTagType(status: string) {
  if (status === 'success') return 'success'
  if (status === 'pending') return 'warning'
  return 'danger'
}

function deliveryEventLabel(event: string) {
  return event === 'test' ? '测试通知' : eventLabels.value[event] || event
}

function formatTime(value: string | null) {
  if (!value) return '—'
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return value
  return d.toLocaleString('zh-CN', { hour12: false })
}

const logVisible = ref(false)
const logHook = ref<any>(null)
const logStatus = ref('')
const logPage = ref(1)
const logPageSize = 10
const logLoading = ref(false)
const logData = ref<{ items: any[]; total: number }>({ items: [], total: 0 })

async function loadLogs() {
  if (!logHook.value) return
  logLoading.value = true
  try {
    logData.value = await api<any>(`/admin/webhooks/${logHook.value.id}/deliveries`, {
      query: { page: logPage.value, page_size: logPageSize, status: logStatus.value || undefined }
    })
  } catch (err) {
    ElMessage.error(getErrorMessage(err, '加载投递日志失败'))
  } finally {
    logLoading.value = false
  }
}

async function openLogs(row: any) {
  logHook.value = row
  logStatus.value = ''
  logPage.value = 1
  logData.value = { items: [], total: 0 }
  logVisible.value = true
  await loadLogs()
}

function changeLogStatus() {
  logPage.value = 1
  loadLogs()
}

function changeLogPage() {
  loadLogs()
}

async function retryDelivery(row: any) {
  if (!logHook.value) return
  try {
    const res = await api<any>(`/admin/webhooks/${logHook.value.id}/deliveries/${row.id}/retry`, { method: 'POST' })
    if (res.delivered) ElMessage.success(`重试成功（HTTP ${res.delivery?.response_status || 200}）`)
    else ElMessage.warning(`重试仍未成功：${res.delivery?.error || '未知错误'}`)
    await Promise.all([loadLogs(), refresh()])
  } catch (err) {
    ElMessage.error(getErrorMessage(err, '重试失败'))
  }
}

useHead({ title: 'Webhooks - BaldSquad 后台' })
</script>

<template>
  <div>
    <div class="admin-toolbar">
      <div>
        <h2 style="margin: 0; font-size: 19px">Webhooks</h2>
        <p class="muted small" style="margin: 2px 0 0">
          平台事件发生时向你的服务推送 HTTP POST 通知（请求头 <code>X-BaldSquad-Event</code> 与 <code>X-BaldSquad-Signature</code> 用于验签）
        </p>
      </div>
      <div style="display: flex; gap: 10px">
        <button class="btn btn-outline" @click="refresh()">刷新</button>
        <button class="btn btn-primary" @click="openCreate">+ 新建 Webhook</button>
      </div>
    </div>

    <div class="admin-card">
      <el-table v-loading="pending" :data="data?.items || []" style="width: 100%" empty-text="还没有配置 Webhook">
        <el-table-column prop="id" label="ID" width="70" />
        <el-table-column label="回调地址" min-width="260">
          <template #default="{ row }">
            <div style="word-break: break-all">{{ row.url }}</div>
            <div class="muted small">密钥：{{ row.secret }}</div>
          </template>
        </el-table-column>
        <el-table-column label="订阅事件" min-width="200">
          <template #default="{ row }">
            <el-tag v-for="event in row.events" :key="event" size="small" style="margin: 2px 4px 2px 0">
              {{ eventLabels[event] || event }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="110">
          <template #default="{ row }">
            <el-tag :type="row.active ? 'success' : 'info'" size="small">{{ row.active ? '启用' : '停用' }}</el-tag>
            <div v-if="row.pending_deliveries > 0" style="margin-top: 4px">
              <el-tag type="warning" size="small">待重试 {{ row.pending_deliveries }}</el-tag>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="最近投递" min-width="180">
          <template #default="{ row }">
            <div>{{ statusText(row) }}</div>
            <div class="muted small">{{ row.last_delivery_at ? new Date(row.last_delivery_at).toLocaleString('zh-CN', { hour12: false }) : '—' }}</div>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="270" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="sendTest(row)">发送测试</el-button>
            <el-button link type="primary" @click="openLogs(row)">投递日志</el-button>
            <el-button link type="primary" @click="openEdit(row)">编辑</el-button>
            <el-button link type="danger" @click="remove(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <el-dialog v-model="dialogVisible" :title="editingId ? '编辑 Webhook' : '新建 Webhook'" width="560px">
      <el-form label-width="90px">
        <el-form-item label="回调地址" required>
          <el-input v-model="form.url" placeholder="https://example.com/hooks/baldsquad" />
        </el-form-item>
        <el-form-item label="订阅事件" required>
          <el-checkbox-group v-model="form.events">
            <el-checkbox v-for="event in eventOptions" :key="event" :value="event" :label="event">
              {{ eventLabels[event] || event }}（{{ event }}）
            </el-checkbox>
          </el-checkbox-group>
        </el-form-item>
        <el-form-item label="签名密钥">
          <el-input v-model="form.secret" :placeholder="editingId ? '留空表示保持原密钥' : '留空自动生成'" />
          <p class="muted small" style="margin: 4px 0 0">签名算法：HMAC-SHA256(secret, 请求体)，结果放入 X-BaldSquad-Signature</p>
        </el-form-item>
        <el-form-item label="启用">
          <el-switch v-model="form.active" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="save">保存</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="logVisible" :title="`投递日志 - ${logHook?.url || ''}`" width="920px" top="8vh">
      <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 12px; gap: 10px">
        <el-radio-group v-model="logStatus" size="small" @change="changeLogStatus">
          <el-radio-button value="">全部</el-radio-button>
          <el-radio-button value="pending">待重试</el-radio-button>
          <el-radio-button value="success">成功</el-radio-button>
          <el-radio-button value="failed">失败</el-radio-button>
        </el-radio-group>
        <button class="btn btn-outline" @click="loadLogs">刷新</button>
      </div>
      <el-table v-loading="logLoading" :data="logData.items" size="small" style="width: 100%" empty-text="暂无投递记录">
        <el-table-column prop="id" label="ID" width="70" />
        <el-table-column label="事件" width="120">
          <template #default="{ row }">{{ deliveryEventLabel(row.event) }}</template>
        </el-table-column>
        <el-table-column label="状态" width="90">
          <template #default="{ row }">
            <el-tag :type="deliveryTagType(row.status)" size="small">
              {{ deliveryStatusLabels[row.status] || row.status }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="尝试次数" width="100">
          <template #default="{ row }">{{ row.attempts }} / {{ row.max_attempts }}</template>
        </el-table-column>
        <el-table-column label="响应" width="130">
          <template #default="{ row }">
            <div>{{ row.response_status ? `HTTP ${row.response_status}` : '—' }}</div>
            <div class="muted small">{{ row.duration_ms }} ms</div>
          </template>
        </el-table-column>
        <el-table-column label="时间 / 错误" min-width="240">
          <template #default="{ row }">
            <div class="muted small">创建：{{ formatTime(row.created_at) }}</div>
            <div v-if="row.delivered_at" class="muted small">送达：{{ formatTime(row.delivered_at) }}</div>
            <div v-if="row.status === 'pending' && row.next_retry_at" class="muted small">
              下次重试：{{ formatTime(row.next_retry_at) }}
            </div>
            <div v-if="row.error" style="color: #dc2626; word-break: break-all">{{ row.error }}</div>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="90" fixed="right">
          <template #default="{ row }">
            <el-button v-if="row.status !== 'success'" link type="primary" @click="retryDelivery(row)">立即重试</el-button>
            <span v-else class="muted small">已送达</span>
          </template>
        </el-table-column>
      </el-table>
      <div v-if="logData.total > logPageSize" style="display: flex; justify-content: center; margin-top: 14px">
        <el-pagination
          v-model:current-page="logPage"
          :page-size="logPageSize"
          :total="logData.total"
          layout="prev, pager, next"
          @current-change="changeLogPage"
        />
      </div>
    </el-dialog>
  </div>
</template>
