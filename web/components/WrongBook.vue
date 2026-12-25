<script setup lang="ts">
import { ElMessage } from 'element-plus'

const emit = defineEmits<{ 'update:count': [count: number] }>()
const { api } = useApi()
const { pick } = useLocale()
const { data, pending, refresh } = await useAsyncData('my-wrong-questions', () => api<any>('/me/wrong-questions'))
const items = computed<any[]>(() => data.value?.items || [])

watch(items, (list) => emit('update:count', list.length), { immediate: true })

const answers = reactive<Record<number, number>>({})
const results = reactive<Record<number, any>>({})
const submittingId = ref<number | null>(null)
const letters = 'ABCDEFGH'

async function submitRedo(item: any) {
  const answer = answers[item.id]
  if (answer === undefined) {
    ElMessage.warning(pick('请先选择一个选项', 'Please select an option first'))
    return
  }
  submittingId.value = item.id
  try {
    const res = await api<any>('/quizzes/submit', {
      method: 'POST',
      body: { answers: [{ quiz_id: item.quiz_id, answer }] }
    })
    const result = res.results?.[0]
    if (result) results[item.id] = result
    if (result?.correct) {
      ElMessage.success(pick('回答正确，已从错题本移除', 'Correct — removed from your wrong answers'))
      await refresh()
    } else {
      ElMessage.warning(pick('回答仍不正确，请查看解析后再试', 'Still incorrect — check the explanation and try again'))
    }
  } catch (err) {
    ElMessage.error(getErrorMessage(err, pick('提交失败', 'Submission failed')))
  } finally {
    submittingId.value = null
  }
}

async function remove(item: any) {
  try {
    await api(`/me/wrong-questions/${item.id}`, { method: 'DELETE' })
    ElMessage.success(pick('已从错题本移除', 'Removed from wrong answers'))
    await refresh()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, pick('移除失败', 'Failed to remove')))
  }
}
</script>

<template>
  <div class="panel" style="margin-top: 0">
    <div class="panel-head">
      <span>🎯 {{ pick('错题本', 'Wrong Answers') }}</span>
      <span class="muted small">{{ pick(`共 ${items.length} 道错题，重做正确后自动移除`, `${items.length} questions — removed automatically once answered correctly`) }}</span>
    </div>

    <div class="panel-body">
      <StateBlock v-if="pending" type="loading" compact :title="pick('正在加载错题本…', 'Loading wrong answers…')" />
      <template v-else-if="items.length">
        <div v-for="item in items" :key="item.id" class="wrong-item">
          <div class="wrong-head">
            <div style="display: flex; align-items: center; gap: 8px; flex-wrap: wrap">
              <span class="tag wrong-tag">{{ pick(`答错 ${item.wrong_count} 次`, `${item.wrong_count} wrong attempts`) }}</span>
              <NuxtLink v-if="item.course_slug" :to="`/learn/${item.course_slug}/${item.chapter_slug}`" class="wrong-source">
                {{ item.course_title }} / {{ item.chapter_title }}
              </NuxtLink>
            </div>
            <button class="btn btn-ghost btn-sm" @click="remove(item)">{{ pick('移除', 'Remove') }}</button>
          </div>
          <div class="wrong-question">{{ item.question }}</div>
          <div
            v-for="(option, index) in item.options"
            :key="index"
            class="quiz-option"
            :class="{ selected: answers[item.id] === index }"
            @click="answers[item.id] = index"
          >
            <input type="radio" :name="`wrong-${item.id}`" :checked="answers[item.id] === index" />
            <span><strong>{{ letters[index] }}.</strong> {{ option }}</span>
          </div>
          <div
            v-if="results[item.id]"
            class="quiz-explain"
            :class="results[item.id].correct ? 'ok' : 'bad'"
          >
            <strong>
              {{ results[item.id].correct
                ? pick('回答正确 ✓', 'Correct ✓')
                : pick(`回答错误 ✗ 正确答案：${letters[results[item.id].correct_answer]}`, `Incorrect ✗ Correct answer: ${letters[results[item.id].correct_answer]}`) }}
            </strong>
            <div v-if="results[item.id].explanation" style="margin-top: 4px">{{ results[item.id].explanation }}</div>
          </div>
          <div style="display: flex; justify-content: flex-end; gap: 8px; margin-top: 10px; flex-wrap: wrap">
            <NuxtLink v-if="item.course_slug" :to="`/learn/${item.course_slug}/${item.chapter_slug}`" class="btn btn-outline btn-sm">
              {{ pick('回到章节复习', 'Review the chapter') }}
            </NuxtLink>
            <button class="btn btn-primary btn-sm" :disabled="submittingId === item.id" @click="submitRedo(item)">
              {{ submittingId === item.id ? pick('提交中…', 'Submitting…') : pick('提交重做', 'Submit') }}
            </button>
          </div>
        </div>
      </template>
      <StateBlock
        v-else
        type="empty"
        compact
        icon="🎯"
        :title="pick('错题本是空的', 'No wrong answers')"
        :description="pick('测验答错的题目会自动收集到这里，重做正确后自动移除', 'Incorrect quiz answers are collected here automatically and removed once answered correctly')"
      />
    </div>
  </div>
</template>
