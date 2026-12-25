<script setup lang="ts">
const { api } = useApi()
const { pick } = useLocale()
const { data, pending } = await useAsyncData('my-calendar', () => api<any>('/me/calendar', { query: { days: 70 } }))
const calendar = computed<any[]>(() => data.value?.calendar || [])

function dayTitle(day: any) {
  if (!day.active) return pick(`${day.date}：无学习记录`, `${day.date}: no learning activity`)
  const parts: string[] = []
  if (day.completed_chapters) parts.push(pick(`完成 ${day.completed_chapters} 节`, `${day.completed_chapters} lessons completed`))
  if (day.quizzes) parts.push(pick(`答题 ${day.quizzes} 题`, `${day.quizzes} quiz answers`))
  if (day.notes) parts.push(pick(`笔记 ${day.notes} 条`, `${day.notes} notes`))
  return `${day.date}${pick('：', ': ')}${parts.join(pick('，', ', '))}`
}
</script>

<template>
  <div class="panel">
    <div class="panel-head">
      <span>📅 {{ pick('学习打卡', 'Check-in') }}</span>
      <span class="muted small">{{ pick('最近 10 周', 'Last 10 weeks') }}</span>
    </div>
    <div class="panel-body">
      <StateBlock v-if="pending" type="loading" compact :title="pick('正在加载打卡记录…', 'Loading check-in history…')" />
      <template v-else>
        <div class="checkin-stats">
          <div>
            <strong>{{ data?.streak_current || 0 }}</strong>
            <span>{{ pick('当前连续天数', 'Current streak') }}</span>
          </div>
          <div>
            <strong>{{ data?.streak_longest || 0 }}</strong>
            <span>{{ pick('最长连续天数', 'Longest streak') }}</span>
          </div>
          <div>
            <strong>{{ data?.total_active_days || 0 }}</strong>
            <span>{{ pick('累计打卡天数', 'Total active days') }}</span>
          </div>
        </div>
        <div class="checkin-grid" role="img" :aria-label="pick('最近 10 周学习打卡日历', 'Learning check-in calendar for the last 10 weeks')">
          <span
            v-for="day in calendar"
            :key="day.date"
            class="checkin-cell"
            :class="{ active: day.active }"
            :title="dayTitle(day)"
          ></span>
        </div>
        <div class="checkin-legend muted small">
          <span class="checkin-cell"></span> {{ pick('无学习', 'No activity') }}
          <span class="checkin-cell active"></span> {{ pick('有学习', 'Active') }}
          <span style="margin-left: 8px">{{ pick('完成章节、答题或写笔记都会计入打卡', 'Completing lessons, answering quizzes or writing notes counts as a check-in') }}</span>
        </div>
      </template>
    </div>
  </div>
</template>
