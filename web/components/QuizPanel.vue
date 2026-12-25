<script setup lang="ts">
interface Quiz {
  id: number
  question: string
  options: string[]
}

interface QuizResult {
  quiz_id: number
  correct: boolean
  correct_answer: number
  explanation: string
}

interface QuizStats {
  attempts?: number
  best_score?: number
  latest_score?: number
  records?: { score: number; created_at: string }[]
}

const props = defineProps<{ quizzes: Quiz[]; chapterId?: number; stats?: QuizStats }>()
const { api } = useApi()
const { pick } = useLocale()
const { getVisitorId, trackQuizStart } = useAnalytics()
const started = ref(false)
const historyStats = ref({
  attempts: props.stats?.attempts || 0,
  best_score: props.stats?.best_score || 0,
  latest_score: props.stats?.latest_score || 0,
  records: [...(props.stats?.records || [])]
})

watch(
  () => props.stats,
  (value) => {
    historyStats.value = {
      attempts: value?.attempts || 0,
      best_score: value?.best_score || 0,
      latest_score: value?.latest_score || 0,
      records: [...(value?.records || [])]
    }
  }
)

const answers = reactive<Record<number, number>>({})
const results = reactive<Record<number, QuizResult>>({})
const submitted = ref(false)
const submitting = ref(false)
const error = ref('')
const score = ref(0)
const correctCount = ref(0)

const letters = 'ABCDEFGH'
const allAnswered = computed(() => props.quizzes.every((q) => answers[q.id] !== undefined))

function choose(quiz: Quiz, index: number) {
  if (submitted.value) return
  if (!started.value) {
    started.value = true
    if (props.chapterId) trackQuizStart(props.chapterId)
  }
  answers[quiz.id] = index
}

async function submit() {
  error.value = ''
  if (!allAnswered.value) {
    error.value = pick('请先完成所有题目再提交', 'Please answer all questions before submitting')
    return
  }
  submitting.value = true
  try {
    const res = await api<any>('/quizzes/submit', {
      method: 'POST',
      body: {
        answers: props.quizzes.map((q) => ({ quiz_id: q.id, answer: answers[q.id] })),
        visitor_id: getVisitorId()
      }
    })
    for (const r of res.results as QuizResult[]) {
      results[r.quiz_id] = r
    }
    score.value = res.score
    correctCount.value = res.correct
    submitted.value = true
    historyStats.value = {
      attempts: historyStats.value.attempts + 1,
      best_score: Math.max(historyStats.value.best_score, res.score),
      latest_score: res.score,
      records: [{ score: res.score, created_at: new Date().toISOString() }, ...historyStats.value.records].slice(0, 5)
    }
  } catch (err) {
    error.value = getErrorMessage(err, pick('提交失败，请稍后再试', 'Submission failed, please try again later'))
  } finally {
    submitting.value = false
  }
}

function reset() {
  submitted.value = false
  error.value = ''
  score.value = 0
  correctCount.value = 0
  for (const key of Object.keys(answers)) delete answers[Number(key)]
  for (const key of Object.keys(results)) delete results[Number(key)]
}

function optionClass(quiz: Quiz, index: number) {
  if (!submitted.value) {
    return { selected: answers[quiz.id] === index }
  }
  const result = results[quiz.id]
  if (!result) return {}
  const isCorrectOption = result.correct_answer === index
  const isPicked = answers[quiz.id] === index
  return {
    correct: isCorrectOption && isPicked,
    wrong: isPicked && !isCorrectOption
  }
}
</script>

<template>
  <div class="panel">
    <div class="panel-head">
      <span>🧩 {{ pick('本节练习', 'Practice Quiz') }}</span>
      <span class="muted small">
        {{ pick(`共 ${quizzes.length} 题`, `${quizzes.length} questions`) }}
        <template v-if="historyStats.attempts">
          {{ pick(`· 已作答 ${historyStats.attempts} 次 · 历史最佳 ${historyStats.best_score} 分`, `· ${historyStats.attempts} attempts · best ${historyStats.best_score}%`) }}
        </template>
      </span>
    </div>

    <div v-for="(quiz, qIndex) in quizzes" :key="quiz.id" class="quiz-item">
      <div class="quiz-question">{{ qIndex + 1 }}. {{ quiz.question }}</div>
      <div
        v-for="(option, oIndex) in quiz.options"
        :key="oIndex"
        class="quiz-option"
        :class="optionClass(quiz, oIndex)"
        @click="choose(quiz, oIndex)"
      >
        <input
          type="radio"
          :name="`quiz-${quiz.id}`"
          :checked="answers[quiz.id] === oIndex"
          :disabled="submitted"
        />
        <span><strong>{{ letters[oIndex] }}.</strong> {{ option }}</span>
      </div>
      <div
        v-if="submitted && results[quiz.id]"
        class="quiz-explain"
        :class="results[quiz.id].correct ? 'ok' : 'bad'"
      >
        <strong>{{ results[quiz.id].correct
          ? pick('回答正确 ✓', 'Correct ✓')
          : pick(`回答错误 ✗ 正确答案：${letters[results[quiz.id].correct_answer]}`, `Incorrect ✗ Correct answer: ${letters[results[quiz.id].correct_answer]}`) }}</strong>
        <div v-if="results[quiz.id].explanation" style="margin-top: 4px">{{ results[quiz.id].explanation }}</div>
      </div>
    </div>

    <div class="quiz-foot">
      <div>
        <span v-if="error" class="form-error" style="margin: 0">{{ error }}</span>
        <span v-else-if="submitted" class="quiz-score">{{ pick(`得分：${score} 分（答对 ${correctCount} / ${quizzes.length} 题）`, `Score: ${score}% (${correctCount} / ${quizzes.length} correct)`) }}</span>
        <span v-else class="muted small">{{ pick('选择每题的答案后提交', 'Choose an answer for each question, then submit') }}</span>
      </div>
      <div style="display: flex; gap: 8px">
        <button v-if="submitted" class="btn btn-outline btn-sm" @click="reset">{{ pick('重新作答', 'Try again') }}</button>
        <button v-else class="btn btn-primary btn-sm" :disabled="submitting" @click="submit">
          {{ submitting ? pick('提交中…', 'Submitting…') : pick('提交答案', 'Submit answers') }}
        </button>
      </div>
    </div>

    <div v-if="historyStats.records.length" class="quiz-history">
      <span class="muted small">{{ pick('最近作答：', 'Recent attempts:') }}</span>
      <span v-for="(record, index) in historyStats.records.slice(0, 3)" :key="index" class="tag">
        {{ pick(`${record.score} 分`, `${record.score}%`) }} · {{ new Date(record.created_at).toLocaleString('zh-CN', { hour12: false }) }}
      </span>
    </div>
  </div>
</template>
