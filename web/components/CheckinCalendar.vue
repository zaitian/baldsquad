<script setup lang="ts">
const { api } = useApi()
const { data, pending } = await useAsyncData('my-calendar', () => api<any>('/me/calendar', { query: { days: 70 } }))
const calendar = computed<any[]>(() => data.value?.calendar || [])

function dayTitle(day: any) {
  if (!day.active) return `${day.date}：无学习记录`
  const parts: string[] = []
  if (day.completed_chapters) parts.push(`完成 ${day.completed_chapters} 节`)
  if (day.quizzes) parts.push(`答题 ${day.quizzes} 题`)
  if (day.notes) parts.push(`笔记 ${day.notes} 条`)
  return `${day.date}：${parts.join('，')}`
}
</script>

<template>
  <div class="panel">
    <div class="panel-head">
      <span>📅 学习打卡</span>
      <span class="muted small">最近 10 周</span>
    </div>
    <div class="panel-body">
      <StateBlock v-if="pending" type="loading" compact title="正在加载打卡记录…" />
      <template v-else>
        <div class="checkin-stats">
          <div>
            <strong>{{ data?.streak_current || 0 }}</strong>
            <span>当前连续天数</span>
          </div>
          <div>
            <strong>{{ data?.streak_longest || 0 }}</strong>
            <span>最长连续天数</span>
          </div>
          <div>
            <strong>{{ data?.total_active_days || 0 }}</strong>
            <span>累计打卡天数</span>
          </div>
        </div>
        <div class="checkin-grid" role="img" aria-label="最近 10 周学习打卡日历">
          <span
            v-for="day in calendar"
            :key="day.date"
            class="checkin-cell"
            :class="{ active: day.active }"
            :title="dayTitle(day)"
          ></span>
        </div>
        <div class="checkin-legend muted small">
          <span class="checkin-cell"></span> 无学习
          <span class="checkin-cell active"></span> 有学习
          <span style="margin-left: 8px">完成章节、答题或写笔记都会计入打卡</span>
        </div>
      </template>
    </div>
  </div>
</template>
