<script setup lang="ts">
import { ElMessage, ElMessageBox } from 'element-plus'

definePageMeta({
  layout: 'admin',
  middleware: 'admin'
})

const { api } = useApi()
const { pick, locale } = useLocale()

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
const fallbackEventLabels = computed<Record<string, string>>(() => ({
  'user.registered': pick('用户注册', 'User registered'),
  'comment.created': pick('评论发表', 'Comment posted'),
  'comment.replied': pick('评论回复', 'Comment reply'),
  'chapter.published': pick('章节发布', 'Chapter published'),
  'chapter.completed': pick('章节完成', 'Chapter completed'),
  'course.completed': pick('课程完成', 'Course completed'),
  'quiz.submitted': pick('测验提交', 'Quiz submitted')
}))
const eventLabelsEn: Record<string, string> = {
  'user.registered': 'User registered',
  'comment.created': 'Comment posted',
  'comment.replied': 'Comment reply',
  'chapter.published': 'Chapter published',
  'chapter.completed': 'Chapter completed',
  'course.completed': 'Course completed',
  'quiz.submitted': 'Quiz submitted',
  test: 'Test notification'
}
const eventOptions = computed(() => {
  const listed = (docs.value?.webhook_events || []).map((item: any) => item.event)
  return listed.length ? listed : fallbackEvents
})
const eventLabels = computed<Record<string, string>>(() => {
  if (locale.value === 'en') return { ...eventLabelsEn }
  const map: Record<string, string> = { ...fallbackEventLabels.value }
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
    ElMessage.warning(pick('请填写有效的 http(s) Webhook 地址', 'Please enter a valid http(s) Webhook URL'))
    return
  }
  if (!form.events.length) {
    ElMessage.warning(pick('请至少选择一个订阅事件', 'Please select at least one event to subscribe'))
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
      ElMessage.success(pick('Webhook 已更新', 'Webhook updated'))
    } else {
      await api('/admin/webhooks', { method: 'POST', body })
      ElMessage.success(pick('Webhook 已创建', 'Webhook created'))
    }
    dialogVisible.value = false
    await refresh()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, pick('保存失败', 'Save failed')))
  } finally {
    saving.value = false
  }
}

async function sendTest(row: any) {
  try {
    const res = await api<any>(`/admin/webhooks/${row.id}/test`, { method: 'POST' })
    if (res.delivered)
      ElMessage.success(pick(`测试通知已送达（HTTP ${res.status}）`, `Test notification delivered (HTTP ${res.status})`))
    else
      ElMessage.warning(
        pick(`测试通知送达失败（HTTP ${res.status || 0}）`, `Test notification delivery failed (HTTP ${res.status || 0})`)
      )
    await refresh()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, pick('测试失败', 'Test failed')))
  }
}

async function remove(row: any) {
  try {
    await ElMessageBox.confirm(
      pick(`确定删除该 Webhook（${row.url}）吗？`, `Delete this Webhook (${row.url})?`),
      pick('删除确认', 'Delete confirmation'),
      { type: 'warning' }
    )
  } catch {
    return
  }
  try {
    await api(`/admin/webhooks/${row.id}`, { method: 'DELETE' })
    ElMessage.success(pick('Webhook 已删除', 'Webhook deleted'))
    await refresh()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, pick('删除失败', 'Delete failed')))
  }
}

function statusText(row: any) {
  if (!row.last_delivery_at) return pick('尚未投递', 'Not delivered yet')
  return row.last_status >= 200 && row.last_status < 300
    ? pick(`成功（${row.last_status}）`, `Success (${row.last_status})`)
    : pick(`失败（${row.last_status || '无响应'}）`, `Failed (${row.last_status || 'No response'})`)
}

const deliveryStatusLabels = computed<Record<string, string>>(() => ({
  pending: pick('待重试', 'Pending retry'),
  success: pick('成功', 'Success'),
  failed: pick('失败', 'Failed')
}))

function deliveryTagType(status: string) {
  if (status === 'success') return 'success'
  if (status === 'pending') return 'warning'
  return 'danger'
}

function deliveryEventLabel(event: string) {
  return event === 'test' ? pick('测试通知', 'Test notification') : eventLabels.value[event] || event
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
    ElMessage.error(getErrorMessage(err, pick('加载投递日志失败', 'Failed to load delivery logs')))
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
    if (res.delivered)
      ElMessage.success(
        pick(
          `重试成功（HTTP ${res.delivery?.response_status || 200}）`,
          `Retry succeeded (HTTP ${res.delivery?.response_status || 200})`
        )
      )
    else
      ElMessage.warning(
        pick(
          `重试仍未成功：${res.delivery?.error || '未知错误'}`,
          `Retry still failed: ${res.delivery?.error || 'Unknown error'}`
        )
      )
    await Promise.all([loadLogs(), refresh()])
  } catch (err) {
    ElMessage.error(getErrorMessage(err, pick('重试失败', 'Retry failed')))
  }
}

useHead({ title: () => pick('Webhooks - BaldSquad 后台', 'Webhooks - BaldSquad Admin') })
</script>

<template>
  <div>
    <div class="admin-toolbar">
      <div>
        <h2 style="margin: 0; font-size: 19px">Webhooks</h2>
        <p class="muted small" style="margin: 2px 0 0">
          {{ pick('平台事件发生时向你的服务推送 HTTP POST 通知（请求头 ', 'Push HTTP POST notifications to your service when platform events happen (headers ') }}<code>X-BaldSquad-Event</code>{{ pick(' 与 ', ' and ') }}<code>X-BaldSquad-Signature</code>{{ pick(' 用于验签）', ' are used for signature verification)') }}
        </p>
      </div>
      <div style="display: flex; gap: 10px">
        <button class="btn btn-outline" @click="refresh()">{{ pick('刷新', 'Refresh') }}</button>
        <button class="btn btn-primary" @click="openCreate">{{ pick('+ 新建 Webhook', '+ New Webhook') }}</button>
      </div>
    </div>

    <div class="admin-card">
      <el-table
        v-loading="pending"
        :data="data?.items || []"
        style="width: 100%"
        :empty-text="pick('还没有配置 Webhook', 'No Webhooks configured yet')"
      >
        <el-table-column prop="id" label="ID" width="70" />
        <el-table-column :label="pick('回调地址', 'Callback URL')" min-width="260">
          <template #default="{ row }">
            <div style="word-break: break-all">{{ row.url }}</div>
            <div class="muted small">{{ pick('密钥：', 'Secret: ') }}{{ row.secret }}</div>
          </template>
        </el-table-column>
        <el-table-column :label="pick('订阅事件', 'Subscribed events')" min-width="200">
          <template #default="{ row }">
            <el-tag v-for="event in row.events" :key="event" size="small" style="margin: 2px 4px 2px 0">
              {{ eventLabels[event] || event }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column :label="pick('状态', 'Status')" width="110">
          <template #default="{ row }">
            <el-tag :type="row.active ? 'success' : 'info'" size="small">
              {{ row.active ? pick('启用', 'Enabled') : pick('停用', 'Disabled') }}
            </el-tag>
            <div v-if="row.pending_deliveries > 0" style="margin-top: 4px">
              <el-tag type="warning" size="small">
                {{ pick(`待重试 ${row.pending_deliveries}`, `Retry pending ${row.pending_deliveries}`) }}
              </el-tag>
            </div>
          </template>
        </el-table-column>
        <el-table-column :label="pick('最近投递', 'Last delivery')" min-width="180">
          <template #default="{ row }">
            <div>{{ statusText(row) }}</div>
            <div class="muted small">{{ row.last_delivery_at ? new Date(row.last_delivery_at).toLocaleString('zh-CN', { hour12: false }) : '—' }}</div>
          </template>
        </el-table-column>
        <el-table-column :label="pick('操作', 'Actions')" width="270" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="sendTest(row)">{{ pick('发送测试', 'Send test') }}</el-button>
            <el-button link type="primary" @click="openLogs(row)">{{ pick('投递日志', 'Delivery logs') }}</el-button>
            <el-button link type="primary" @click="openEdit(row)">{{ pick('编辑', 'Edit') }}</el-button>
            <el-button link type="danger" @click="remove(row)">{{ pick('删除', 'Delete') }}</el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>

    <el-dialog
      v-model="dialogVisible"
      :title="editingId ? pick('编辑 Webhook', 'Edit Webhook') : pick('新建 Webhook', 'New Webhook')"
      width="560px"
    >
      <el-form label-width="90px">
        <el-form-item :label="pick('回调地址', 'Callback URL')" required>
          <el-input v-model="form.url" placeholder="https://example.com/hooks/baldsquad" />
        </el-form-item>
        <el-form-item :label="pick('订阅事件', 'Subscribed events')" required>
          <el-checkbox-group v-model="form.events">
            <el-checkbox v-for="event in eventOptions" :key="event" :value="event" :label="event">
              {{ eventLabels[event] || event }}{{ pick('（', ' (') }}{{ event }}{{ pick('）', ')') }}
            </el-checkbox>
          </el-checkbox-group>
        </el-form-item>
        <el-form-item :label="pick('签名密钥', 'Signing secret')">
          <el-input
            v-model="form.secret"
            :placeholder="editingId ? pick('留空表示保持原密钥', 'Leave blank to keep the existing secret') : pick('留空自动生成', 'Leave blank to auto-generate')"
          />
          <p class="muted small" style="margin: 4px 0 0">
            {{ pick('签名算法：HMAC-SHA256(secret, 请求体)，结果放入 X-BaldSquad-Signature', 'Signature algorithm: HMAC-SHA256(secret, request body), result sent in X-BaldSquad-Signature') }}
          </p>
        </el-form-item>
        <el-form-item :label="pick('启用', 'Enabled')">
          <el-switch v-model="form.active" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">{{ pick('取消', 'Cancel') }}</el-button>
        <el-button type="primary" :loading="saving" @click="save">{{ pick('保存', 'Save') }}</el-button>
      </template>
    </el-dialog>

    <el-dialog
      v-model="logVisible"
      :title="pick(`投递日志 - ${logHook?.url || ''}`, `Delivery logs - ${logHook?.url || ''}`)"
      width="920px"
      top="8vh"
    >
      <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 12px; gap: 10px">
        <el-radio-group v-model="logStatus" size="small" @change="changeLogStatus">
          <el-radio-button value="">{{ pick('全部', 'All') }}</el-radio-button>
          <el-radio-button value="pending">{{ pick('待重试', 'Pending retry') }}</el-radio-button>
          <el-radio-button value="success">{{ pick('成功', 'Success') }}</el-radio-button>
          <el-radio-button value="failed">{{ pick('失败', 'Failed') }}</el-radio-button>
        </el-radio-group>
        <button class="btn btn-outline" @click="loadLogs">{{ pick('刷新', 'Refresh') }}</button>
      </div>
      <el-table
        v-loading="logLoading"
        :data="logData.items"
        size="small"
        style="width: 100%"
        :empty-text="pick('暂无投递记录', 'No delivery records yet')"
      >
        <el-table-column prop="id" label="ID" width="70" />
        <el-table-column :label="pick('事件', 'Event')" width="120">
          <template #default="{ row }">{{ deliveryEventLabel(row.event) }}</template>
        </el-table-column>
        <el-table-column :label="pick('状态', 'Status')" width="90">
          <template #default="{ row }">
            <el-tag :type="deliveryTagType(row.status)" size="small">
              {{ deliveryStatusLabels[row.status] || row.status }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column :label="pick('尝试次数', 'Attempts')" width="100">
          <template #default="{ row }">{{ row.attempts }} / {{ row.max_attempts }}</template>
        </el-table-column>
        <el-table-column :label="pick('响应', 'Response')" width="130">
          <template #default="{ row }">
            <div>{{ row.response_status ? `HTTP ${row.response_status}` : '—' }}</div>
            <div class="muted small">{{ row.duration_ms }} ms</div>
          </template>
        </el-table-column>
        <el-table-column :label="pick('时间 / 错误', 'Time / Error')" min-width="240">
          <template #default="{ row }">
            <div class="muted small">{{ pick('创建：', 'Created: ') }}{{ formatTime(row.created_at) }}</div>
            <div v-if="row.delivered_at" class="muted small">
              {{ pick('送达：', 'Delivered: ') }}{{ formatTime(row.delivered_at) }}
            </div>
            <div v-if="row.status === 'pending' && row.next_retry_at" class="muted small">
              {{ pick('下次重试：', 'Next retry: ') }}{{ formatTime(row.next_retry_at) }}
            </div>
            <div v-if="row.error" style="color: #dc2626; word-break: break-all">{{ row.error }}</div>
          </template>
        </el-table-column>
        <el-table-column :label="pick('操作', 'Actions')" width="90" fixed="right">
          <template #default="{ row }">
            <el-button v-if="row.status !== 'success'" link type="primary" @click="retryDelivery(row)">
              {{ pick('立即重试', 'Retry now') }}
            </el-button>
            <span v-else class="muted small">{{ pick('已送达', 'Delivered') }}</span>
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
