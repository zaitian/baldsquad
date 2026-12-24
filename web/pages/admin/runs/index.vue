<script setup lang="ts">
definePageMeta({
  layout: 'admin',
  middleware: 'admin'
})

const { api } = useApi()

const days = ref(7)
const dayOptions = [7, 14, 30, 90]
const language = ref('')
const status = ref('')
const keyword = ref('')
const appliedKeyword = ref('')
const page = ref(1)
const pageSize = 20

const statusOptions = [
  { value: 'success', label: '成功' },
  { value: 'error', label: '出错' },
  { value: 'timeout', label: '超时' }
]

const languageLabels: Record<string, string> = {
  javascript: 'JavaScript',
  python: 'Python',
  go: 'Go',
  java: 'Java',
  c: 'C',
  cpp: 'C++',
  php: 'PHP',
  ruby: 'Ruby'
}

const { data: stats, pending: statsPending, refresh: refreshStats } = await useAsyncData(
  () => `admin-runs-stats-${days.value}`,
  () => api<any>('/admin/runs/stats', { query: { days: days.value } })
)

const { data, pending, refresh } = await useAsyncData(
  () => `admin-runs-${page.value}-${language.value}-${status.value}-${appliedKeyword.value}`,
  () =>
    api<any>('/admin/runs', {
      query: {
        page: page.value,
        page_size: pageSize,
        language: language.value || undefined,
        status: status.value || undefined,
        keyword: appliedKeyword.value || undefined
      }
    })
)

async function reloadAll() {
  await Promise.all([refreshStats(), refresh()])
}

function applyFilters() {
  page.value = 1
  refresh()
}

function search() {
  const next = keyword.value.trim()
  const changed = next !== appliedKeyword.value || page.value !== 1
  page.value = 1
  appliedKeyword.value = next
  if (!changed) refresh()
}

function languageName(id: string) {
  return languageLabels[id] || id || '未知'
}

function formatTime(value: string) {
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return value
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

function statusTagType(value: string) {
  if (value === 'success') return 'success'
  if (value === 'timeout') return 'warning'
  return 'danger'
}

function statusLabel(value: string) {
  return statusOptions.find((item) => item.value === value)?.label || value
}

function outputPreview(row: any) {
  const text = (row.status === 'success' ? row.stdout : row.stderr || row.stdout || '').trim()
  return text.length > 200 ? `${text.slice(0, 200)}…` : text || '（无输出）'
}

const totals = computed(() => stats.value?.totals || {})

useHead({ title: '代码运行 - BaldSquad 后台' })
</script>

<template>
  <div>
    <div class="admin-toolbar">
      <div>
        <h2 style="margin: 0; font-size: 19px">代码运行</h2>
        <p class="muted small" style="margin: 2px 0 0">
          在线运行记录与统计 · 当前运行器：{{ stats?.runner === 'docker' ? 'Docker 沙箱' : '本地进程' }}
        </p>
      </div>
      <div style="display: flex; gap: 10px; flex-wrap: wrap; align-items: center">
        <el-select v-model="days" style="width: 130px" @change="refreshStats">
          <el-option v-for="option in dayOptions" :key="option" :label="`近 ${option} 天`" :value="option" />
        </el-select>
        <button class="btn btn-outline" @click="reloadAll">刷新</button>
      </div>
    </div>

    <div class="stat-grid" style="grid-template-columns: repeat(4, 1fr); margin-bottom: 20px">
      <div class="stat-card">
        <div class="value">{{ totals.runs ?? 0 }}</div>
        <div class="label">运行次数</div>
        <div class="muted small" style="margin-top: 2px">近 {{ stats?.days || days }} 天</div>
      </div>
      <div class="stat-card">
        <div class="value">{{ Number(totals.success_rate || 0).toFixed(1) }}%</div>
        <div class="label">成功率</div>
        <div class="muted small" style="margin-top: 2px">成功 {{ totals.success || 0 }} 次</div>
      </div>
      <div class="stat-card">
        <div class="value">{{ Math.round(totals.avg_duration_ms || 0) }} ms</div>
        <div class="label">平均耗时</div>
        <div class="muted small" style="margin-top: 2px">含编译与运行</div>
      </div>
      <div class="stat-card">
        <div class="value">{{ totals.timeout ?? 0 }}</div>
        <div class="label">超时次数</div>
        <div class="muted small" style="margin-top: 2px">出错 {{ totals.error || 0 }} 次</div>
      </div>
    </div>

    <div class="admin-card" style="margin-bottom: 20px">
      <div class="admin-toolbar">
        <div>
          <h3 style="margin: 0; font-size: 15px">🧪 各语言运行情况</h3>
          <p class="muted small" style="margin: 2px 0 0">按语言统计近 {{ stats?.days || days }} 天的运行次数、成功率与平均耗时</p>
        </div>
      </div>
      <el-table v-loading="statsPending" :data="stats?.by_language || []" style="width: 100%" empty-text="暂无运行数据">
        <el-table-column label="语言" width="140">
          <template #default="{ row }">{{ languageName(row.language) }}</template>
        </el-table-column>
        <el-table-column prop="runs" label="运行次数" width="100" />
        <el-table-column prop="success" label="成功" width="90" />
        <el-table-column prop="error" label="出错" width="90" />
        <el-table-column prop="timeout" label="超时" width="90" />
        <el-table-column label="成功率" width="110">
          <template #default="{ row }">{{ Number(row.success_rate || 0).toFixed(1) }}%</template>
        </el-table-column>
        <el-table-column label="平均耗时" min-width="110">
          <template #default="{ row }">{{ Math.round(row.avg_duration_ms || 0) }} ms</template>
        </el-table-column>
      </el-table>
    </div>

    <div class="admin-card" style="margin-bottom: 20px">
      <div class="admin-toolbar">
        <div>
          <h3 style="margin: 0; font-size: 15px">📅 每日运行趋势</h3>
          <p class="muted small" style="margin: 2px 0 0">近 {{ stats?.days || days }} 天每日运行次数与平均耗时</p>
        </div>
      </div>
      <el-table v-loading="statsPending" :data="[...(stats?.daily || [])].reverse()" style="width: 100%" empty-text="暂无运行数据">
        <el-table-column prop="date" label="日期" width="130" />
        <el-table-column prop="runs" label="运行次数" width="100" />
        <el-table-column prop="success" label="成功" width="90" />
        <el-table-column prop="error" label="出错" width="90" />
        <el-table-column prop="timeout" label="超时" width="90" />
        <el-table-column label="平均耗时" min-width="110">
          <template #default="{ row }">{{ Math.round(row.avg_duration_ms || 0) }} ms</template>
        </el-table-column>
      </el-table>
    </div>

    <div class="admin-card">
      <div class="admin-toolbar">
        <div>
          <h3 style="margin: 0; font-size: 15px">📋 运行记录</h3>
          <p class="muted small" style="margin: 2px 0 0">共 {{ data?.total || 0 }} 条记录</p>
        </div>
        <div style="display: flex; gap: 10px; flex-wrap: wrap">
          <el-select v-model="language" placeholder="全部语言" clearable style="width: 140px" @change="applyFilters">
            <el-option v-for="(label, value) in languageLabels" :key="value" :label="label" :value="value" />
          </el-select>
          <el-select v-model="status" placeholder="全部状态" clearable style="width: 130px" @change="applyFilters">
            <el-option v-for="option in statusOptions" :key="option.value" :label="option.label" :value="option.value" />
          </el-select>
          <el-input
            v-model="keyword"
            placeholder="搜索代码内容"
            clearable
            style="width: 200px"
            @keyup.enter="search"
            @clear="search"
          />
          <button class="btn btn-outline" @click="search">搜索</button>
        </div>
      </div>

      <el-table v-loading="pending" :data="data?.items || []" style="width: 100%" empty-text="暂无运行记录">
        <el-table-column prop="id" label="ID" width="70" />
        <el-table-column label="语言" width="110">
          <template #default="{ row }">{{ languageName(row.language) }}</template>
        </el-table-column>
        <el-table-column label="用户" width="130">
          <template #default="{ row }">
            <span v-if="row.username">{{ row.username }}</span>
            <span v-else class="muted small">游客</span>
          </template>
        </el-table-column>
        <el-table-column label="状态" width="90">
          <template #default="{ row }">
            <el-tag :type="statusTagType(row.status)" size="small">{{ statusLabel(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="耗时" width="90">
          <template #default="{ row }">{{ row.duration_ms }} ms</template>
        </el-table-column>
        <el-table-column label="运行器" width="90">
          <template #default="{ row }">{{ row.runner || 'local' }}</template>
        </el-table-column>
        <el-table-column label="代码 / 输出" min-width="320">
          <template #default="{ row }">
            <div class="run-code-preview">{{ row.code }}</div>
            <div class="run-output-preview">{{ outputPreview(row) }}</div>
          </template>
        </el-table-column>
        <el-table-column label="时间" width="150">
          <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
        </el-table-column>
      </el-table>

      <div v-if="(data?.total || 0) > pageSize" style="display: flex; justify-content: center; margin-top: 16px">
        <el-pagination
          v-model:current-page="page"
          :page-size="pageSize"
          :total="data?.total || 0"
          layout="prev, pager, next"
        />
      </div>
    </div>
  </div>
</template>

<style scoped>
.run-code-preview {
  font-family: ui-monospace, SFMono-Regular, Menlo, Consolas, monospace;
  font-size: 12px;
  white-space: pre-wrap;
  word-break: break-all;
  color: #334155;
  max-height: 54px;
  overflow: hidden;
}

.run-output-preview {
  margin-top: 4px;
  font-size: 12px;
  color: var(--text-muted);
  white-space: pre-wrap;
  word-break: break-all;
}
</style>
