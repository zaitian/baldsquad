<script setup lang="ts">
import { ElMessage, ElMessageBox } from 'element-plus'

definePageMeta({
  layout: 'admin',
  middleware: 'admin'
})

const { api } = useApi()

const { data, pending, refresh } = await useAsyncData('admin-webhooks', () => api<any>('/admin/webhooks'))
const eventOptions = computed(() => data.value?.events || ['comment.created', 'chapter.published', 'user.registered'])
const eventLabels: Record<string, string> = {
  'comment.created': '评论发表',
  'chapter.published': '章节发布',
  'user.registered': '用户注册'
}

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
        <el-table-column label="状态" width="90">
          <template #default="{ row }">
            <el-tag :type="row.active ? 'success' : 'info'" size="small">{{ row.active ? '启用' : '停用' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="最近投递" min-width="180">
          <template #default="{ row }">
            <div>{{ statusText(row) }}</div>
            <div class="muted small">{{ row.last_delivery_at ? new Date(row.last_delivery_at).toLocaleString('zh-CN', { hour12: false }) : '—' }}</div>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="220" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="sendTest(row)">发送测试</el-button>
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
  </div>
</template>
