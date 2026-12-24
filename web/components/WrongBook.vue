<script setup lang="ts">
import { ElMessage } from 'element-plus'

const emit = defineEmits<{ 'update:count': [count: number] }>()
const { api } = useApi()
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
    ElMessage.warning('请先选择一个选项')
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
      ElMessage.success('回答正确，已从错题本移除')
      await refresh()
    } else {
      ElMessage.warning('回答仍不正确，请查看解析后再试')
    }
  } catch (err) {
    ElMessage.error(getErrorMessage(err, '提交失败'))
  } finally {
    submittingId.value = null
  }
}

async function remove(item: any) {
  try {
    await api(`/me/wrong-questions/${item.id}`, { method: 'DELETE' })
    ElMessage.success('已从错题本移除')
    await refresh()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, '移除失败'))
  }
}
</script>

<template>
  <div class="panel" style="margin-top: 0">
    <div class="panel-head">
      <span>🎯 错题本</span>
      <span class="muted small">共 {{ items.length }} 道错题，重做正确后自动移除</span>
    </div>

    <div class="panel-body">
      <StateBlock v-if="pending" type="loading" compact title="正在加载错题本…" />
      <template v-else-if="items.length">
        <div v-for="item in items" :key="item.id" class="wrong-item">
          <div class="wrong-head">
            <div style="display: flex; align-items: center; gap: 8px; flex-wrap: wrap">
              <span class="tag wrong-tag">答错 {{ item.wrong_count }} 次</span>
              <NuxtLink v-if="item.course_slug" :to="`/learn/${item.course_slug}/${item.chapter_slug}`" class="wrong-source">
                {{ item.course_title }} / {{ item.chapter_title }}
              </NuxtLink>
            </div>
            <button class="btn btn-ghost btn-sm" @click="remove(item)">移除</button>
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
              {{ results[item.id].correct ? '回答正确 ✓' : `回答错误 ✗ 正确答案：${letters[results[item.id].correct_answer]}` }}
            </strong>
            <div v-if="results[item.id].explanation" style="margin-top: 4px">{{ results[item.id].explanation }}</div>
          </div>
          <div style="display: flex; justify-content: flex-end; gap: 8px; margin-top: 10px; flex-wrap: wrap">
            <NuxtLink v-if="item.course_slug" :to="`/learn/${item.course_slug}/${item.chapter_slug}`" class="btn btn-outline btn-sm">
              回到章节复习
            </NuxtLink>
            <button class="btn btn-primary btn-sm" :disabled="submittingId === item.id" @click="submitRedo(item)">
              {{ submittingId === item.id ? '提交中…' : '提交重做' }}
            </button>
          </div>
        </div>
      </template>
      <StateBlock
        v-else
        type="empty"
        compact
        icon="🎯"
        title="错题本是空的"
        description="测验答错的题目会自动收集到这里，重做正确后自动移除"
      />
    </div>
  </div>
</template>
