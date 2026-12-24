<script setup lang="ts">
import { ElMessage } from 'element-plus'

definePageMeta({
  layout: 'admin',
  middleware: 'admin'
})

const route = useRoute()
const chapterId = computed(() => String(route.params.id))
const { api } = useApi()
const { render } = useMarkdown()

const { data, pending, refresh } = await useAsyncData(
  () => `admin-chapter-${chapterId.value}`,
  () => api<any>(`/admin/chapters/${chapterId.value}`)
)

const form = reactive({ title: '', slug: '', summary: '', content: '', sort: 0, status: 'published' })
const quizzes = ref<any[]>([])
const saving = ref(false)
const savingQuizzes = ref(false)
const viewMode = ref<'split' | 'edit' | 'preview'>('split')
const letters = 'ABCDEFGH'

function loadFromData() {
  const chapter = data.value?.chapter
  if (chapter) {
    Object.assign(form, {
      title: chapter.title,
      slug: chapter.slug,
      summary: chapter.summary,
      content: chapter.content,
      sort: chapter.sort,
      status: chapter.status
    })
  }
  quizzes.value = (data.value?.quizzes || []).map((q: any) => ({
    question: q.question,
    options: [...q.options],
    answer: q.answer,
    explanation: q.explanation
  }))
}

loadFromData()

const previewHtml = computed(() => render(form.content || '').html)

async function saveChapter() {
  if (!form.title.trim() || !form.slug.trim()) {
    ElMessage.warning('请填写章节标题和 Slug')
    return
  }
  saving.value = true
  try {
    await api(`/admin/chapters/${chapterId.value}`, { method: 'PUT', body: { ...form } })
    ElMessage.success('章节已保存')
    await refresh()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, '保存失败'))
  } finally {
    saving.value = false
  }
}

function addQuiz() {
  quizzes.value.push({ question: '', options: ['', ''], answer: 0, explanation: '' })
}

function addOption(quiz: any) {
  quiz.options.push('')
}

function removeOption(quiz: any, index: number) {
  if (quiz.options.length <= 2) return
  quiz.options.splice(index, 1)
  if (quiz.answer >= quiz.options.length) {
    quiz.answer = quiz.options.length - 1
  } else if (quiz.answer === index) {
    quiz.answer = 0
  }
}

async function saveQuizzes() {
  for (let i = 0; i < quizzes.value.length; i++) {
    const q = quizzes.value[i]
    if (!q.question.trim()) {
      ElMessage.warning(`第 ${i + 1} 题的题干不能为空`)
      return
    }
    if (q.options.some((opt: string) => !opt.trim())) {
      ElMessage.warning(`第 ${i + 1} 题存在空选项`)
      return
    }
  }
  savingQuizzes.value = true
  try {
    await api(`/admin/chapters/${chapterId.value}/quizzes`, {
      method: 'PUT',
      body: { quizzes: quizzes.value.map((q) => ({ ...q })) }
    })
    ElMessage.success('题目已保存')
    await refresh()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, '保存题目失败'))
  } finally {
    savingQuizzes.value = false
  }
}

useHead({ title: () => `${form.title || '章节编辑'} - BaldSquad 后台` })
</script>

<template>
  <div>
    <div class="admin-toolbar">
      <div>
        <div class="breadcrumb" style="margin-bottom: 6px">
          <NuxtLink to="/admin/courses">课程管理</NuxtLink>
          <span>/</span>
          <NuxtLink v-if="data?.chapter?.course_id" :to="`/admin/courses/${data.chapter.course_id}`">{{ data?.course?.title || '章节列表' }}</NuxtLink>
          <span>/</span>
          <span>{{ form.title || '编辑章节' }}</span>
        </div>
        <h2 style="margin: 0; font-size: 19px">编辑章节内容</h2>
      </div>
      <div style="display: flex; gap: 10px">
        <NuxtLink
          v-if="data?.course?.slug && data?.chapter?.slug"
          :to="`/learn/${data.course.slug}/${data.chapter.slug}`"
          target="_blank"
          class="btn btn-outline"
        >
          前台查看 ↗
        </NuxtLink>
        <button class="btn btn-primary" :disabled="saving" @click="saveChapter">
          {{ saving ? '保存中…' : '保存章节' }}
        </button>
      </div>
    </div>

    <div v-if="pending" class="admin-card">加载中…</div>

    <template v-else>
      <div class="admin-card">
        <el-form label-width="80px">
          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 0 20px">
            <el-form-item label="章节标题" required>
              <el-input v-model="form.title" />
            </el-form-item>
            <el-form-item label="Slug" required>
              <el-input v-model="form.slug" />
            </el-form-item>
            <el-form-item label="排序">
              <el-input-number v-model="form.sort" :min="0" />
            </el-form-item>
            <el-form-item label="状态">
              <el-select v-model="form.status" style="width: 100%">
                <el-option label="已发布" value="published" />
                <el-option label="草稿" value="draft" />
              </el-select>
            </el-form-item>
          </div>
          <el-form-item label="章节简介">
            <el-input v-model="form.summary" type="textarea" :rows="2" />
          </el-form-item>
        </el-form>

        <div style="display: flex; align-items: center; justify-content: space-between; margin: 10px 0 10px">
          <strong style="font-size: 14px">Markdown 内容</strong>
          <div style="display: flex; gap: 6px">
            <button class="btn btn-sm" :class="viewMode === 'edit' ? 'btn-primary' : 'btn-outline'" @click="viewMode = 'edit'">编辑</button>
            <button class="btn btn-sm" :class="viewMode === 'split' ? 'btn-primary' : 'btn-outline'" @click="viewMode = 'split'">分栏</button>
            <button class="btn btn-sm" :class="viewMode === 'preview' ? 'btn-primary' : 'btn-outline'" @click="viewMode = 'preview'">预览</button>
          </div>
        </div>

        <div :style="{ display: 'grid', gridTemplateColumns: viewMode === 'split' ? '1fr 1fr' : '1fr', gap: '16px' }">
          <textarea
            v-if="viewMode !== 'preview'"
            v-model="form.content"
            class="admin-editor"
            placeholder="在这里编写 Markdown 内容…&#10;&#10;提示：代码块信息后可加 run，例如 ```js run，即可在教程页在线运行。"
          ></textarea>
          <div v-if="viewMode !== 'edit'" class="markdown-preview markdown-body" v-html="previewHtml"></div>
        </div>
        <p class="muted small" style="margin: 10px 0 0">
          提示：代码块使用 <code>```js run</code> / <code>```python run</code> / <code>```go run</code> 可以开启在线运行；章节标题使用 <code>##</code> 会自动生成目录。
        </p>
      </div>

      <div class="admin-card" style="margin-top: 20px">
        <div class="admin-toolbar">
          <div>
            <h3 style="margin: 0; font-size: 16px">随堂练习</h3>
            <p class="muted small" style="margin: 2px 0 0">共 {{ quizzes.length }} 道题，用于章节页的测验模块</p>
          </div>
          <div style="display: flex; gap: 10px">
            <button class="btn btn-outline btn-sm" @click="addQuiz">+ 添加题目</button>
            <button class="btn btn-primary btn-sm" :disabled="savingQuizzes" @click="saveQuizzes">
              {{ savingQuizzes ? '保存中…' : '保存题目' }}
            </button>
          </div>
        </div>

        <div
          v-for="(quiz, qi) in quizzes"
          :key="qi"
          style="border: 1px solid var(--border); border-radius: 10px; padding: 16px; margin-bottom: 14px"
        >
          <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 10px">
            <strong>第 {{ qi + 1 }} 题</strong>
            <el-button link type="danger" @click="quizzes.splice(qi, 1)">删除题目</el-button>
          </div>
          <el-input v-model="quiz.question" placeholder="请输入题干" style="margin-bottom: 10px" />
          <div
            v-for="(opt, oi) in quiz.options"
            :key="oi"
            style="display: flex; align-items: center; gap: 10px; margin-bottom: 8px"
          >
            <el-radio :model-value="quiz.answer" :value="oi" @change="quiz.answer = oi">正确</el-radio>
            <el-input v-model="quiz.options[oi]" :placeholder="`选项 ${letters[oi] || oi + 1}`" />
            <el-button link type="danger" :disabled="quiz.options.length <= 2" @click="removeOption(quiz, oi)">删除</el-button>
          </div>
          <el-button link type="primary" @click="addOption(quiz)">+ 添加选项</el-button>
          <el-input v-model="quiz.explanation" placeholder="答案解析（选填）" style="margin-top: 10px" />
        </div>

        <div v-if="!quizzes.length" class="empty-state" style="padding: 24px">还没有题目，点击「添加题目」创建第一道随堂练习</div>
      </div>
    </template>
  </div>
</template>
