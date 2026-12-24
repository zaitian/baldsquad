<script setup lang="ts">
import { ElMessage } from 'element-plus'

definePageMeta({
  layout: 'admin',
  middleware: 'admin'
})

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
  if (seconds >= 3600) return `${(seconds / 3600).toFixed(1)} 小时`
  if (seconds >= 60) return `${(seconds / 60).toFixed(1)} 分钟`
  return `${Math.round(seconds)} 秒`
}

function formatPct(value: number) {
  return `${Number(value || 0).toFixed(1)}%`
}

const overviewCards = computed(() => {
  const t = totals.value
  return [
    { label: '页面浏览 PV', value: t.pv ?? 0, icon: '👀', hint: `近 ${days.value} 天` },
    { label: '独立访客 UV', value: t.uv ?? 0, icon: '🧑', hint: `近 ${days.value} 天` },
    {
      label: '学习页停留',
      value: formatDuration(t.dwell_seconds || 0),
      icon: '⏱️',
      hint: `平均 ${formatDuration(t.avg_dwell_seconds || 0)} · ${t.dwell_sessions || 0} 次`
    },
    { label: '代码运行次数', value: t.runs ?? 0, icon: '▶️', hint: '在线运行请求' },
    {
      label: '测验完成率',
      value: formatPct(t.quiz_completion_rate),
      icon: '🧩',
      hint: `开始 ${t.quiz_starts || 0} 次 / 提交 ${t.quiz_submits || 0} 次`
    },
    { label: '平均测验得分', value: Number(t.avg_quiz_score || 0).toFixed(1), icon: '🎯', hint: '提交测验平均分' },
    {
      label: '搜索次数',
      value: search.value.total_searches ?? 0,
      icon: '🔍',
      hint: `无结果 ${search.value.zero_result_searches ?? 0} 次（${formatPct(search.value.zero_result_rate)}）`
    },
    {
      label: '无结果关键词',
      value: search.value.no_result_keywords?.length ?? 0,
      icon: '🕳️',
      hint: `近 ${search.value.days || days.value} 天`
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
    ElMessage.success('CSV 已开始下载')
  } catch (err) {
    ElMessage.error(getErrorMessage(err, '导出失败'))
  } finally {
    exporting.value = ''
  }
}

useHead({ title: '运营报表 - BaldSquad 后台' })
</script>

<template>
  <div>
    <div class="admin-toolbar">
      <div>
        <h2 style="margin: 0; font-size: 19px">运营报表</h2>
        <p class="muted small" style="margin: 2px 0 0">
          访问流量、学习行为、课程完成率与搜索质量，数据来自前端埋点与学习记录
        </p>
      </div>
      <div style="display: flex; gap: 10px; flex-wrap: wrap; align-items: center">
        <el-select v-model="days" style="width: 130px" @change="reload">
          <el-option v-for="option in dayOptions" :key="option" :label="`近 ${option} 天`" :value="option" />
        </el-select>
        <button class="btn btn-outline" @click="reload">刷新</button>
      </div>
    </div>

    <StateBlock v-if="pending" type="loading" title="正在加载运营数据…" />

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
        指标说明：学习页停留按页面可见时长统计（单次不足 1 秒忽略）；测验完成率 = 测验提交次数 / 开始作答次数（上限 100%）；
        课程完成率与章节流失点为累计数据。
      </p>

      <div class="admin-card" style="margin-bottom: 20px">
        <div class="admin-toolbar">
          <div>
            <h3 style="margin: 0; font-size: 15px">📈 每日趋势</h3>
            <p class="muted small" style="margin: 2px 0 0">近 {{ data?.days || days }} 天 PV / UV、学习停留、代码运行与测验数据</p>
          </div>
          <button class="btn btn-outline btn-sm" :disabled="exporting === 'overview'" @click="exportCsv('overview')">
            导出流量 CSV
          </button>
        </div>
        <el-table :data="data?.series || []" style="width: 100%" empty-text="暂无数据">
          <el-table-column prop="date" label="日期" width="120" />
          <el-table-column prop="pv" label="PV" width="80" />
          <el-table-column prop="uv" label="UV" width="80" />
          <el-table-column prop="dwell_sessions" label="停留次数" width="100" />
          <el-table-column label="停留总时长" width="120">
            <template #default="{ row }">{{ formatDuration(row.dwell_seconds) }}</template>
          </el-table-column>
          <el-table-column label="平均停留" width="110">
            <template #default="{ row }">{{ formatDuration(row.avg_dwell_seconds) }}</template>
          </el-table-column>
          <el-table-column prop="runs" label="代码运行" width="100" />
          <el-table-column prop="quiz_starts" label="测验开始" width="100" />
          <el-table-column prop="quiz_submits" label="测验提交" width="100" />
          <el-table-column label="平均得分" width="100">
            <template #default="{ row }">{{ Number(row.avg_quiz_score || 0).toFixed(1) }}</template>
          </el-table-column>
        </el-table>
      </div>

      <div class="admin-card" style="margin-bottom: 20px">
        <div class="admin-toolbar">
          <div>
            <h3 style="margin: 0; font-size: 15px">📚 课程完成率</h3>
            <p class="muted small" style="margin: 2px 0 0">
              共 {{ contentData?.courses?.length || 0 }} 门已发布课程 · 完成率 = 完成全部已发布章节的学习者 / 有学习记录的学习者
            </p>
          </div>
          <button class="btn btn-outline btn-sm" :disabled="exporting === 'courses'" @click="exportCsv('courses')">
            导出课程完成率 CSV
          </button>
        </div>
        <StateBlock v-if="contentPending" type="loading" title="正在加载课程报表…" />
        <el-table v-else :data="contentData?.courses || []" style="width: 100%" empty-text="暂无学习数据">
          <el-table-column label="课程" min-width="200">
            <template #default="{ row }">
              <div style="font-weight: 600">{{ row.title }}</div>
              <div class="muted small">{{ row.slug }}</div>
            </template>
          </el-table-column>
          <el-table-column prop="chapter_count" label="章节数" width="90" />
          <el-table-column prop="learners" label="学习人数" width="100" />
          <el-table-column prop="completed_learners" label="完成人数" width="100" />
          <el-table-column label="完成率" width="110">
            <template #default="{ row }">{{ formatPct(row.completion_rate) }}</template>
          </el-table-column>
          <el-table-column label="平均进度" width="110">
            <template #default="{ row }">{{ formatPct(row.avg_progress) }}</template>
          </el-table-column>
        </el-table>
      </div>

      <div class="admin-card" style="margin-bottom: 20px">
        <div class="admin-toolbar">
          <div>
            <h3 style="margin: 0; font-size: 15px">🪜 章节流失点</h3>
            <p class="muted small" style="margin: 2px 0 0">
              对比上一章节的完成人数，流失人数最多的章节（前 10 个，累计数据）
            </p>
          </div>
          <button class="btn btn-outline btn-sm" :disabled="exporting === 'dropoff'" @click="exportCsv('dropoff')">
            导出流失点 CSV
          </button>
        </div>
        <el-table :data="contentData?.dropoff || []" style="width: 100%" empty-text="暂无流失数据（需要学习者产生章节完成记录）">
          <el-table-column label="课程" min-width="160">
            <template #default="{ row }">{{ row.course_title }}</template>
          </el-table-column>
          <el-table-column label="章节" min-width="200">
            <template #default="{ row }">
              <div style="font-weight: 600">{{ row.chapter_title }}</div>
              <div class="muted small">{{ row.chapter_slug }}</div>
            </template>
          </el-table-column>
          <el-table-column prop="prev_count" label="上一环节人数" width="120" />
          <el-table-column prop="completed_count" label="本章完成人数" width="120" />
          <el-table-column prop="drop_count" label="流失人数" width="100" />
          <el-table-column label="流失率" width="100">
            <template #default="{ row }">{{ formatPct(row.drop_rate) }}</template>
          </el-table-column>
        </el-table>
      </div>

      <div class="admin-card" style="margin-bottom: 20px">
        <div class="admin-toolbar">
          <div>
            <h3 style="margin: 0; font-size: 15px">🔍 搜索无结果词</h3>
            <p class="muted small" style="margin: 2px 0 0">
              近 {{ search.days || days }} 天共搜索 {{ search.total_searches || 0 }} 次，其中无结果
              {{ search.zero_result_searches || 0 }} 次（{{ formatPct(search.zero_result_rate) }}）
            </p>
          </div>
          <button class="btn btn-outline btn-sm" :disabled="exporting === 'search'" @click="exportCsv('search')">
            导出搜索 CSV
          </button>
        </div>
        <el-table :data="search.no_result_keywords || []" style="width: 100%" empty-text="暂无无结果搜索词">
          <el-table-column prop="keyword" label="搜索关键词" min-width="240" />
          <el-table-column prop="count" label="搜索次数" width="120" />
        </el-table>
      </div>

      <div class="admin-card">
        <div class="admin-toolbar">
          <div>
            <h3 style="margin: 0; font-size: 15px">🔥 热门搜索词</h3>
            <p class="muted small" style="margin: 2px 0 0">
              近 {{ search.days || days }} 天搜索次数最多的关键词（前台搜索页也会展示前 8 个）
            </p>
          </div>
          <button class="btn btn-outline btn-sm" :disabled="exporting === 'hot_search'" @click="exportCsv('hot_search')">
            导出热门搜索词 CSV
          </button>
        </div>
        <el-table :data="search.top_keywords || []" style="width: 100%" empty-text="暂无搜索数据">
          <el-table-column prop="keyword" label="搜索关键词" min-width="240" />
          <el-table-column prop="count" label="搜索次数" width="120" />
        </el-table>
      </div>
    </template>
  </div>
</template>
