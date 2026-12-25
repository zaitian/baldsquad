<script setup lang="ts">
import { ElMessage } from 'element-plus'

definePageMeta({
  layout: 'admin',
  middleware: 'admin'
})

const { pick } = useLocale()
const { api } = useApi()
const days = ref(7)
const dayOptions = [7, 14, 30, 90]
const exporting = ref('')

const { data, pending, refresh } = await useAsyncData(
  () => `admin-analytics-overview-${days.value}`,
  () => api<any>('/admin/analytics/overview', { query: { days: days.value } })
)

const { data: contentData, pending: contentPending, refresh: refreshContent } = await useAsyncData(
  () => `admin-analytics-content-${days.value}`,
  () => api<any>('/admin/analytics/content', { query: { days: days.value } })
)

async function reload() {
  await Promise.all([refresh(), refreshContent()])
}

const totals = computed(() => data.value?.totals || {})
const search = computed(() => contentData.value?.search || { no_result_keywords: [], top_keywords: [] })

function formatDuration(secondsRaw: number) {
  const seconds = Number(secondsRaw || 0)
  if (seconds >= 3600) return pick(`${(seconds / 3600).toFixed(1)} 小时`, `${(seconds / 3600).toFixed(1)} h`)
  if (seconds >= 60) return pick(`${(seconds / 60).toFixed(1)} 分钟`, `${(seconds / 60).toFixed(1)} min`)
  return pick(`${Math.round(seconds)} 秒`, `${Math.round(seconds)} s`)
}

function formatPct(value: number) {
  return `${Number(value || 0).toFixed(1)}%`
}

const overviewCards = computed(() => {
  const t = totals.value
  return [
    { label: pick('页面浏览 PV', 'Page views (PV)'), value: t.pv ?? 0, icon: '👀', hint: pick(`近 ${days.value} 天`, `Last ${days.value} days`) },
    { label: pick('独立访客 UV', 'Unique visitors (UV)'), value: t.uv ?? 0, icon: '🧑', hint: pick(`近 ${days.value} 天`, `Last ${days.value} days`) },
    {
      label: pick('学习页停留', 'Study page dwell time'),
      value: formatDuration(t.dwell_seconds || 0),
      icon: '⏱️',
      hint: pick(`平均 ${formatDuration(t.avg_dwell_seconds || 0)} · ${t.dwell_sessions || 0} 次`, `Avg ${formatDuration(t.avg_dwell_seconds || 0)} · ${t.dwell_sessions || 0} sessions`)
    },
    { label: pick('代码运行次数', 'Code runs'), value: t.runs ?? 0, icon: '▶️', hint: pick('在线运行请求', 'Online run requests') },
    {
      label: pick('测验完成率', 'Quiz completion rate'),
      value: formatPct(t.quiz_completion_rate),
      icon: '🧩',
      hint: pick(`开始 ${t.quiz_starts || 0} 次 / 提交 ${t.quiz_submits || 0} 次`, `Started ${t.quiz_starts || 0} / submitted ${t.quiz_submits || 0}`)
    },
    { label: pick('平均测验得分', 'Average quiz score'), value: Number(t.avg_quiz_score || 0).toFixed(1), icon: '🎯', hint: pick('提交测验平均分', 'Average score of submitted quizzes') },
    {
      label: pick('搜索次数', 'Searches'),
      value: search.value.total_searches ?? 0,
      icon: '🔍',
      hint: pick(`无结果 ${search.value.zero_result_searches ?? 0} 次（${formatPct(search.value.zero_result_rate)}）`, `${search.value.zero_result_searches ?? 0} with no results (${formatPct(search.value.zero_result_rate)})`)
    },
    {
      label: pick('无结果关键词', 'Zero-result keywords'),
      value: search.value.no_result_keywords?.length ?? 0,
      icon: '🕳️',
      hint: pick(`近 ${search.value.days || days.value} 天`, `Last ${search.value.days || days.value} days`)
    }
  ]
})

async function exportCsv(type: string) {
  exporting.value = type
  try {
    const blob = await api<any>('/admin/analytics/export', {
      query: { type, days: days.value },
      responseType: 'blob'
    })
    const url = URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.download = `baldsquad-${type}-${new Date().toISOString().slice(0, 10)}.csv`
    link.click()
    URL.revokeObjectURL(url)
    ElMessage.success(pick('CSV 已开始下载', 'CSV download started'))
  } catch (err) {
    ElMessage.error(getErrorMessage(err, pick('导出失败', 'Export failed')))
  } finally {
    exporting.value = ''
  }
}

useHead({ title: () => pick('运营报表 - BaldSquad 后台', 'Analytics Report - BaldSquad Admin') })
</script>

<template>
  <div>
    <div class="admin-toolbar">
      <div>
        <h2 style="margin: 0; font-size: 19px">{{ pick('运营报表', 'Analytics Report') }}</h2>
        <p class="muted small" style="margin: 2px 0 0">
          {{ pick('访问流量、学习行为、课程完成率与搜索质量，数据来自前端埋点与学习记录', 'Traffic, learning behavior, course completion, and search quality, based on frontend tracking and learning records') }}
        </p>
      </div>
      <div style="display: flex; gap: 10px; flex-wrap: wrap; align-items: center">
        <el-select v-model="days" style="width: 130px" @change="reload">
          <el-option v-for="option in dayOptions" :key="option" :label="pick(`近 ${option} 天`, `Last ${option} days`)" :value="option" />
        </el-select>
        <button class="btn btn-outline" @click="reload">{{ pick('刷新', 'Refresh') }}</button>
      </div>
    </div>

    <StateBlock v-if="pending" type="loading" :title="pick('正在加载运营数据…', 'Loading analytics data…')" />

    <template v-else>
      <div class="stat-grid" style="grid-template-columns: repeat(4, 1fr); margin-bottom: 20px">
        <div v-for="card in overviewCards" :key="card.label" class="stat-card">
          <div style="display: flex; align-items: center; justify-content: space-between">
            <div class="value" style="font-size: 22px">{{ card.value }}</div>
            <span style="font-size: 20px">{{ card.icon }}</span>
          </div>
          <div class="label">{{ card.label }}</div>
          <div class="muted small" style="margin-top: 2px">{{ card.hint }}</div>
        </div>
      </div>

      <p class="muted small" style="margin: -8px 0 16px">
        {{ pick('指标说明：学习页停留按页面可见时长统计（单次不足 1 秒忽略）；测验完成率 = 测验提交次数 / 开始作答次数（上限 100%）； 课程完成率与章节流失点为累计数据。', 'Metric notes: study page dwell time is based on visible page time (single visits under 1 second are ignored); quiz completion rate = quiz submissions / quiz starts (capped at 100%); course completion rate and chapter drop-off points are cumulative data.') }}
      </p>

      <div class="admin-card" style="margin-bottom: 20px">
        <div class="admin-toolbar">
          <div>
            <h3 style="margin: 0; font-size: 15px">{{ pick('📈 每日趋势', '📈 Daily trend') }}</h3>
            <p class="muted small" style="margin: 2px 0 0">{{ pick(`近 ${data?.days || days} 天 PV / UV、学习停留、代码运行与测验数据`, `PV / UV, study dwell time, code runs, and quiz data for the last ${data?.days || days} days`) }}</p>
          </div>
          <button class="btn btn-outline btn-sm" :disabled="exporting === 'overview'" @click="exportCsv('overview')">
            {{ pick('导出流量 CSV', 'Export traffic CSV') }}
          </button>
        </div>
        <el-table :data="data?.series || []" style="width: 100%" :empty-text="pick('暂无数据', 'No data')">
          <el-table-column prop="date" :label="pick('日期', 'Date')" width="120" />
          <el-table-column prop="pv" label="PV" width="80" />
          <el-table-column prop="uv" label="UV" width="80" />
          <el-table-column prop="dwell_sessions" :label="pick('停留次数', 'Dwell sessions')" width="100" />
          <el-table-column :label="pick('停留总时长', 'Total dwell time')" width="120">
            <template #default="{ row }">{{ formatDuration(row.dwell_seconds) }}</template>
          </el-table-column>
          <el-table-column :label="pick('平均停留', 'Avg dwell')" width="110">
            <template #default="{ row }">{{ formatDuration(row.avg_dwell_seconds) }}</template>
          </el-table-column>
          <el-table-column prop="runs" :label="pick('代码运行', 'Code runs')" width="100" />
          <el-table-column prop="quiz_starts" :label="pick('测验开始', 'Quiz starts')" width="100" />
          <el-table-column prop="quiz_submits" :label="pick('测验提交', 'Quiz submits')" width="100" />
          <el-table-column :label="pick('平均得分', 'Avg score')" width="100">
            <template #default="{ row }">{{ Number(row.avg_quiz_score || 0).toFixed(1) }}</template>
          </el-table-column>
        </el-table>
      </div>

      <div class="admin-card" style="margin-bottom: 20px">
        <div class="admin-toolbar">
          <div>
            <h3 style="margin: 0; font-size: 15px">{{ pick('📚 课程完成率', '📚 Course completion rate') }}</h3>
            <p class="muted small" style="margin: 2px 0 0">
              {{ pick(`共 ${contentData?.courses?.length || 0} 门已发布课程 · 完成率 = 完成全部已发布章节的学习者 / 有学习记录的学习者`, `${contentData?.courses?.length || 0} published courses · Completion rate = learners who completed all published chapters / learners with learning records`) }}
            </p>
          </div>
          <button class="btn btn-outline btn-sm" :disabled="exporting === 'courses'" @click="exportCsv('courses')">
            {{ pick('导出课程完成率 CSV', 'Export course completion CSV') }}
          </button>
        </div>
        <StateBlock v-if="contentPending" type="loading" :title="pick('正在加载课程报表…', 'Loading course report…')" />
        <el-table v-else :data="contentData?.courses || []" style="width: 100%" :empty-text="pick('暂无学习数据', 'No learning data yet')">
          <el-table-column :label="pick('课程', 'Course')" min-width="200">
            <template #default="{ row }">
              <div style="font-weight: 600">{{ row.title }}</div>
              <div class="muted small">{{ row.slug }}</div>
            </template>
          </el-table-column>
          <el-table-column prop="chapter_count" :label="pick('章节数', 'Chapters')" width="90" />
          <el-table-column prop="learners" :label="pick('学习人数', 'Learners')" width="100" />
          <el-table-column prop="completed_learners" :label="pick('完成人数', 'Completed')" width="100" />
          <el-table-column :label="pick('完成率', 'Completion rate')" width="110">
            <template #default="{ row }">{{ formatPct(row.completion_rate) }}</template>
          </el-table-column>
          <el-table-column :label="pick('平均进度', 'Avg progress')" width="110">
            <template #default="{ row }">{{ formatPct(row.avg_progress) }}</template>
          </el-table-column>
        </el-table>
      </div>

      <div class="admin-card" style="margin-bottom: 20px">
        <div class="admin-toolbar">
          <div>
            <h3 style="margin: 0; font-size: 15px">{{ pick('🪜 章节流失点', '🪜 Chapter drop-off points') }}</h3>
            <p class="muted small" style="margin: 2px 0 0">
              {{ pick('对比上一章节的完成人数，流失人数最多的章节（前 10 个，累计数据）', 'Chapters with the most drop-offs compared with the previous chapter (top 10, cumulative data)') }}
            </p>
          </div>
          <button class="btn btn-outline btn-sm" :disabled="exporting === 'dropoff'" @click="exportCsv('dropoff')">
            {{ pick('导出流失点 CSV', 'Export drop-off CSV') }}
          </button>
        </div>
        <el-table :data="contentData?.dropoff || []" style="width: 100%" :empty-text="pick('暂无流失数据（需要学习者产生章节完成记录）', 'No drop-off data yet (requires chapter completion records)')">
          <el-table-column :label="pick('课程', 'Course')" min-width="160">
            <template #default="{ row }">{{ row.course_title }}</template>
          </el-table-column>
          <el-table-column :label="pick('章节', 'Chapter')" min-width="200">
            <template #default="{ row }">
              <div style="font-weight: 600">{{ row.chapter_title }}</div>
              <div class="muted small">{{ row.chapter_slug }}</div>
            </template>
          </el-table-column>
          <el-table-column prop="prev_count" :label="pick('上一环节人数', 'Previous step')" width="120" />
          <el-table-column prop="completed_count" :label="pick('本章完成人数', 'Completed this chapter')" width="120" />
          <el-table-column prop="drop_count" :label="pick('流失人数', 'Drop-offs')" width="100" />
          <el-table-column :label="pick('流失率', 'Drop-off rate')" width="100">
            <template #default="{ row }">{{ formatPct(row.drop_rate) }}</template>
          </el-table-column>
        </el-table>
      </div>

      <div class="admin-card" style="margin-bottom: 20px">
        <div class="admin-toolbar">
          <div>
            <h3 style="margin: 0; font-size: 15px">{{ pick('🔍 搜索无结果词', '🔍 Zero-result search terms') }}</h3>
            <p class="muted small" style="margin: 2px 0 0">
              {{ pick(`近 ${search.days || days} 天共搜索 ${search.total_searches || 0} 次，其中无结果 ${search.zero_result_searches || 0} 次（${formatPct(search.zero_result_rate)}）`, `${search.total_searches || 0} searches in the last ${search.days || days} days, ${search.zero_result_searches || 0} with no results (${formatPct(search.zero_result_rate)})`) }}
            </p>
          </div>
          <button class="btn btn-outline btn-sm" :disabled="exporting === 'search'" @click="exportCsv('search')">
            {{ pick('导出搜索 CSV', 'Export search CSV') }}
          </button>
        </div>
        <el-table :data="search.no_result_keywords || []" style="width: 100%" :empty-text="pick('暂无无结果搜索词', 'No zero-result search terms yet')">
          <el-table-column prop="keyword" :label="pick('搜索关键词', 'Search keyword')" min-width="240" />
          <el-table-column prop="count" :label="pick('搜索次数', 'Searches')" width="120" />
        </el-table>
      </div>

      <div class="admin-card">
        <div class="admin-toolbar">
          <div>
            <h3 style="margin: 0; font-size: 15px">{{ pick('🔥 热门搜索词', '🔥 Top search terms') }}</h3>
            <p class="muted small" style="margin: 2px 0 0">
              {{ pick(`近 ${search.days || days} 天搜索次数最多的关键词（前台搜索页也会展示前 8 个）`, `Most searched keywords in the last ${search.days || days} days (the top 8 are also shown on the search page)`) }}
            </p>
          </div>
          <button class="btn btn-outline btn-sm" :disabled="exporting === 'hot_search'" @click="exportCsv('hot_search')">
            {{ pick('导出热门搜索词 CSV', 'Export top search terms CSV') }}
          </button>
        </div>
        <el-table :data="search.top_keywords || []" style="width: 100%" :empty-text="pick('暂无搜索数据', 'No search data yet')">
          <el-table-column prop="keyword" :label="pick('搜索关键词', 'Search keyword')" min-width="240" />
          <el-table-column prop="count" :label="pick('搜索次数', 'Searches')" width="120" />
        </el-table>
      </div>
    </template>
  </div>
</template>
