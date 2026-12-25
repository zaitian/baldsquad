<script setup lang="ts">
definePageMeta({
  layout: 'admin',
  middleware: 'admin'
})

const { pick } = useLocale()
const { api } = useApi()

const days = ref(7)
const dayOptions = [7, 14, 30, 90]
const language = ref('')
const status = ref('')
const keyword = ref('')
const appliedKeyword = ref('')
const page = ref(1)
const pageSize = 20

const statusOptions = computed(() => [
  { value: 'success', label: pick('成功', 'Success') },
  { value: 'error', label: pick('出错', 'Error') },
  { value: 'timeout', label: pick('超时', 'Timeout') }
])

const languageLabels: Record<string, string> = {
  javascript: 'JavaScript',
  python: 'Python',
  go: 'Go',
  java: 'Java',
  c: 'C',
  cpp: 'C++',
  php: 'PHP',
  ruby: 'Ruby',
  rust: 'Rust',
  kotlin: 'Kotlin',
  csharp: 'C#'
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
  return languageLabels[id] || id || pick('未知', 'Unknown')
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
  return statusOptions.value.find((item) => item.value === value)?.label || value
}

function outputPreview(row: any) {
  const text = (row.status === 'success' ? row.stdout : row.stderr || row.stdout || '').trim()
  return text.length > 200 ? `${text.slice(0, 200)}…` : text || pick('（无输出）', '(no output)')
}

const totals = computed(() => stats.value?.totals || {})

useHead({ title: () => pick('代码运行 - BaldSquad 后台', 'Code Runs - BaldSquad Admin') })
</script>

<template>
  <div>
    <div class="admin-toolbar">
      <div>
        <h2 style="margin: 0; font-size: 19px">{{ pick('代码运行', 'Code Runs') }}</h2>
        <p class="muted small" style="margin: 2px 0 0">
          {{ pick(`在线运行记录与统计 · 当前运行器：${stats?.runner === 'docker' ? pick('Docker 沙箱', 'Docker sandbox') : pick('本地进程', 'Local process')}`, `Online run records and stats · Current runner: ${stats?.runner === 'docker' ? 'Docker sandbox' : 'Local process'}`) }}
        </p>
      </div>
      <div style="display: flex; gap: 10px; flex-wrap: wrap; align-items: center">
        <el-select v-model="days" style="width: 130px" @change="refreshStats">
          <el-option v-for="option in dayOptions" :key="option" :label="pick(`近 ${option} 天`, `Last ${option} days`)" :value="option" />
        </el-select>
        <button class="btn btn-outline" @click="reloadAll">{{ pick('刷新', 'Refresh') }}</button>
      </div>
    </div>

    <div class="stat-grid" style="grid-template-columns: repeat(4, 1fr); margin-bottom: 20px">
      <div class="stat-card">
        <div class="value">{{ totals.runs ?? 0 }}</div>
        <div class="label">{{ pick('运行次数', 'Runs') }}</div>
        <div class="muted small" style="margin-top: 2px">{{ pick(`近 ${stats?.days || days} 天`, `Last ${stats?.days || days} days`) }}</div>
      </div>
      <div class="stat-card">
        <div class="value">{{ Number(totals.success_rate || 0).toFixed(1) }}%</div>
        <div class="label">{{ pick('成功率', 'Success rate') }}</div>
        <div class="muted small" style="margin-top: 2px">{{ pick(`成功 ${totals.success || 0} 次`, `${totals.success || 0} successful`) }}</div>
      </div>
      <div class="stat-card">
        <div class="value">{{ Math.round(totals.avg_duration_ms || 0) }} ms</div>
        <div class="label">{{ pick('平均耗时', 'Avg duration') }}</div>
        <div class="muted small" style="margin-top: 2px">{{ pick('含编译与运行', 'Including compile and run') }}</div>
      </div>
      <div class="stat-card">
        <div class="value">{{ totals.timeout ?? 0 }}</div>
        <div class="label">{{ pick('超时次数', 'Timeouts') }}</div>
        <div class="muted small" style="margin-top: 2px">{{ pick(`出错 ${totals.error || 0} 次`, `${totals.error || 0} errors`) }}</div>
      </div>
    </div>

    <div class="admin-card" style="margin-bottom: 20px">
      <div class="admin-toolbar">
        <div>
          <h3 style="margin: 0; font-size: 15px">{{ pick('🧪 各语言运行情况', '🧪 Runs by language') }}</h3>
          <p class="muted small" style="margin: 2px 0 0">{{ pick(`按语言统计近 ${stats?.days || days} 天的运行次数、成功率与平均耗时`, `Runs, success rate, and average duration by language over the last ${stats?.days || days} days`) }}</p>
        </div>
      </div>
      <el-table v-loading="statsPending" :data="stats?.by_language || []" style="width: 100%" :empty-text="pick('暂无运行数据', 'No run data yet')">
        <el-table-column :label="pick('语言', 'Language')" width="140">
          <template #default="{ row }">{{ languageName(row.language) }}</template>
        </el-table-column>
        <el-table-column prop="runs" :label="pick('运行次数', 'Runs')" width="100" />
        <el-table-column prop="success" :label="pick('成功', 'Success')" width="90" />
        <el-table-column prop="error" :label="pick('出错', 'Error')" width="90" />
        <el-table-column prop="timeout" :label="pick('超时', 'Timeout')" width="90" />
        <el-table-column :label="pick('成功率', 'Success rate')" width="110">
          <template #default="{ row }">{{ Number(row.success_rate || 0).toFixed(1) }}%</template>
        </el-table-column>
        <el-table-column :label="pick('平均耗时', 'Avg duration')" min-width="110">
          <template #default="{ row }">{{ Math.round(row.avg_duration_ms || 0) }} ms</template>
        </el-table-column>
      </el-table>
    </div>

    <div class="admin-card" style="margin-bottom: 20px">
      <div class="admin-toolbar">
        <div>
          <h3 style="margin: 0; font-size: 15px">{{ pick('📅 每日运行趋势', '📅 Daily run trend') }}</h3>
          <p class="muted small" style="margin: 2px 0 0">{{ pick(`近 ${stats?.days || days} 天每日运行次数与平均耗时`, `Daily runs and average duration over the last ${stats?.days || days} days`) }}</p>
        </div>
      </div>
      <el-table v-loading="statsPending" :data="[...(stats?.daily || [])].reverse()" style="width: 100%" :empty-text="pick('暂无运行数据', 'No run data yet')">
        <el-table-column prop="date" :label="pick('日期', 'Date')" width="130" />
        <el-table-column prop="runs" :label="pick('运行次数', 'Runs')" width="100" />
        <el-table-column prop="success" :label="pick('成功', 'Success')" width="90" />
        <el-table-column prop="error" :label="pick('出错', 'Error')" width="90" />
        <el-table-column prop="timeout" :label="pick('超时', 'Timeout')" width="90" />
        <el-table-column :label="pick('平均耗时', 'Avg duration')" min-width="110">
          <template #default="{ row }">{{ Math.round(row.avg_duration_ms || 0) }} ms</template>
        </el-table-column>
      </el-table>
    </div>

    <div class="admin-card">
      <div class="admin-toolbar">
        <div>
          <h3 style="margin: 0; font-size: 15px">{{ pick('📋 运行记录', '📋 Run records') }}</h3>
          <p class="muted small" style="margin: 2px 0 0">{{ pick(`共 ${data?.total || 0} 条记录`, `${data?.total || 0} records`) }}</p>
        </div>
        <div style="display: flex; gap: 10px; flex-wrap: wrap">
          <el-select v-model="language" :placeholder="pick('全部语言', 'All languages')" clearable style="width: 140px" @change="applyFilters">
            <el-option v-for="(label, value) in languageLabels" :key="value" :label="label" :value="value" />
          </el-select>
          <el-select v-model="status" :placeholder="pick('全部状态', 'All statuses')" clearable style="width: 130px" @change="applyFilters">
            <el-option v-for="option in statusOptions" :key="option.value" :label="option.label" :value="option.value" />
          </el-select>
          <el-input
            v-model="keyword"
            :placeholder="pick('搜索代码内容', 'Search code content')"
            clearable
            style="width: 200px"
            @keyup.enter="search"
            @clear="search"
          />
          <button class="btn btn-outline" @click="search">{{ pick('搜索', 'Search') }}</button>
        </div>
      </div>

      <el-table v-loading="pending" :data="data?.items || []" style="width: 100%" :empty-text="pick('暂无运行记录', 'No run records yet')">
        <el-table-column prop="id" label="ID" width="70" />
        <el-table-column :label="pick('语言', 'Language')" width="110">
          <template #default="{ row }">{{ languageName(row.language) }}</template>
        </el-table-column>
        <el-table-column :label="pick('用户', 'User')" width="130">
          <template #default="{ row }">
            <span v-if="row.username">{{ row.username }}</span>
            <span v-else class="muted small">{{ pick('游客', 'Guest') }}</span>
          </template>
        </el-table-column>
        <el-table-column :label="pick('状态', 'Status')" width="90">
          <template #default="{ row }">
            <el-tag :type="statusTagType(row.status)" size="small">{{ statusLabel(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column :label="pick('耗时', 'Duration')" width="90">
          <template #default="{ row }">{{ row.duration_ms }} ms</template>
        </el-table-column>
        <el-table-column :label="pick('运行器', 'Runner')" width="90">
          <template #default="{ row }">{{ row.runner || 'local' }}</template>
        </el-table-column>
        <el-table-column :label="pick('代码 / 输出', 'Code / Output')" min-width="320">
          <template #default="{ row }">
            <div class="run-code-preview">{{ row.code }}</div>
            <div class="run-output-preview">{{ outputPreview(row) }}</div>
          </template>
        </el-table-column>
        <el-table-column :label="pick('时间', 'Time')" width="150">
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
