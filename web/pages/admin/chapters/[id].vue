<script setup lang="ts">
import { ElMessage, ElMessageBox } from 'element-plus'

definePageMeta({
  layout: 'admin',
  middleware: 'admin'
})

const route = useRoute()
const chapterId = computed(() => String(route.params.id))
const { api } = useApi()
const { render } = useMarkdown()
const { isAdmin } = useAuth()
const { pick } = useLocale()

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
const editorRef = ref<HTMLTextAreaElement | null>(null)
const fileInputRef = ref<HTMLInputElement | null>(null)
const uploadingImage = ref(false)
const versions = ref<any[]>([])
const versionsLoading = ref(false)
const versionDetailVisible = ref(false)
const versionDetail = ref<any | null>(null)
const restoring = ref(false)

const reviewNote = computed(() => String(data.value?.chapter?.review_note || ''))

const statusText = computed<Record<string, string>>(() => ({
  published: pick('已发布', 'Published'),
  review: pick('审核中', 'In Review'),
  draft: pick('草稿', 'Draft')
}))

function loadFromData() {
  const chapter = data.value?.chapter
  if (chapter) {
    Object.assign(form, {
      title: chapter.title,
      slug: chapter.slug,
      summary: chapter.summary,
      content: chapter.content,
      sort: chapter.sort,
      // 教师 / 助教编辑已发布章节时默认提交审核
      status: isAdmin.value ? chapter.status : chapter.status === 'published' ? 'review' : chapter.status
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
watch(data, () => loadFromData())

const previewHtml = computed(() => render(form.content || '').html)
const versionPreviewHtml = computed(() => render(versionDetail.value?.content || '').html)

async function loadVersions() {
  versionsLoading.value = true
  try {
    const res = await api<any>(`/admin/chapters/${chapterId.value}/versions`)
    versions.value = res.items || []
  } catch {
    // 版本列表加载失败不阻塞主编辑区
  } finally {
    versionsLoading.value = false
  }
}

async function saveChapter() {
  if (!form.title.trim() || !form.slug.trim()) {
    ElMessage.warning(pick('请填写章节标题和 Slug', 'Please fill in the chapter title and Slug'))
    return
  }
  saving.value = true
  try {
    await api(`/admin/chapters/${chapterId.value}`, { method: 'PUT', body: { ...form } })
    ElMessage.success(pick('章节已保存', 'Chapter saved'))
    await refresh()
    await loadVersions()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, pick('保存失败', 'Save failed')))
  } finally {
    saving.value = false
  }
}

function insertAtCursor(text: string) {
  const el = editorRef.value
  if (!el) {
    form.content = (form.content || '') + text
    return
  }
  const start = el.selectionStart ?? form.content.length
  const end = el.selectionEnd ?? start
  form.content = form.content.slice(0, start) + text + form.content.slice(end)
  nextTick(() => {
    el.focus()
    const pos = start + text.length
    el.setSelectionRange(pos, pos)
  })
}

async function handleImageFile(file?: File | null) {
  if (!file) return
  if (!/^image\/(png|jpeg|gif|webp)$/.test(file.type)) {
    ElMessage.warning(pick('仅支持 JPG / PNG / GIF / WebP 图片', 'Only JPG / PNG / GIF / WebP images are supported'))
    return
  }
  if (file.size > 5 * 1024 * 1024) {
    ElMessage.warning(pick('图片大小不能超过 5 MB', 'Image size cannot exceed 5 MB'))
    return
  }
  uploadingImage.value = true
  try {
    const formData = new FormData()
    formData.append('file', file)
    const res = await api<any>('/admin/uploads', { method: 'POST', body: formData })
    const alt = file.name.replace(/\.[^.]+$/, '') || 'image'
    insertAtCursor(`\n![${alt}](${res.url})\n`)
    ElMessage.success(pick('图片已上传并插入 Markdown', 'Image uploaded and inserted into Markdown'))
  } catch (err) {
    ElMessage.error(getErrorMessage(err, pick('图片上传失败', 'Image upload failed')))
  } finally {
    uploadingImage.value = false
  }
}

function onPasteImage(event: ClipboardEvent) {
  const items = event.clipboardData?.items
  if (!items) return
  for (const item of Array.from(items)) {
    if (item.kind === 'file' && item.type.startsWith('image/')) {
      const file = item.getAsFile()
      if (file) {
        event.preventDefault()
        handleImageFile(file)
        break
      }
    }
  }
}

function onDropImage(event: DragEvent) {
  const file = event.dataTransfer?.files?.[0]
  if (file) handleImageFile(file)
}

function onImagePicked(event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  if (file) handleImageFile(file)
  input.value = ''
}

function pickImage() {
  fileInputRef.value?.click()
}

async function viewVersion(version: any) {
  try {
    const res = await api<any>(`/admin/chapters/${chapterId.value}/versions/${version.id}`)
    versionDetail.value = res.version
    versionDetailVisible.value = true
  } catch (err) {
    ElMessage.error(getErrorMessage(err, pick('读取版本详情失败', 'Failed to load version details')))
  }
}

async function restoreVersion(version: any) {
  if (!version) return
  try {
    await ElMessageBox.confirm(
      pick(
        `确定回滚到 v${version.version} 吗？当前内容会先自动保存为一个新版本，回滚后可随时再切回。`,
        `Restore to v${version.version}? The current content will be saved as a new version first, and you can switch back anytime.`
      ),
      pick('回滚版本', 'Restore Version'),
      { type: 'warning', confirmButtonText: pick('确定回滚', 'Confirm Restore'), cancelButtonText: pick('取消', 'Cancel') }
    )
  } catch {
    return
  }
  restoring.value = true
  try {
    await api(`/admin/chapters/${chapterId.value}/versions/${version.id}/restore`, { method: 'POST', body: {} })
    versionDetailVisible.value = false
    ElMessage.success(pick(`已回滚到 v${version.version}`, `Restored to v${version.version}`))
    await refresh()
    await loadVersions()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, pick('回滚失败', 'Restore failed')))
  } finally {
    restoring.value = false
  }
}

loadVersions()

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
      ElMessage.warning(pick(`第 ${i + 1} 题的题干不能为空`, `Question ${i + 1} cannot be empty`))
      return
    }
    if (q.options.some((opt: string) => !opt.trim())) {
      ElMessage.warning(pick(`第 ${i + 1} 题存在空选项`, `Question ${i + 1} has an empty option`))
      return
    }
  }
  savingQuizzes.value = true
  try {
    await api(`/admin/chapters/${chapterId.value}/quizzes`, {
      method: 'PUT',
      body: { quizzes: quizzes.value.map((q) => ({ ...q })) }
    })
    ElMessage.success(pick('题目已保存', 'Questions saved'))
    await refresh()
    await loadVersions()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, pick('保存题目失败', 'Failed to save questions')))
  } finally {
    savingQuizzes.value = false
  }
}

useHead({ title: () => pick(`${form.title || '章节编辑'} - BaldSquad 后台`, `${form.title || 'Edit Chapter'} - BaldSquad Admin`) })
</script>

<template>
  <div>
    <div class="admin-toolbar">
      <div>
        <div class="breadcrumb" style="margin-bottom: 6px">
          <NuxtLink to="/admin/courses">{{ pick('课程管理', 'Courses') }}</NuxtLink>
          <span>/</span>
          <NuxtLink v-if="data?.chapter?.course_id" :to="`/admin/courses/${data.chapter.course_id}`">{{ data?.course?.title || pick('章节列表', 'Chapters') }}</NuxtLink>
          <span>/</span>
          <span>{{ form.title || pick('编辑章节', 'Edit Chapter') }}</span>
        </div>
        <h2 style="margin: 0; font-size: 19px">{{ pick('编辑章节内容', 'Edit Chapter Content') }}</h2>
      </div>
      <div style="display: flex; gap: 10px">
        <NuxtLink
          v-if="data?.course?.slug && data?.chapter?.slug"
          :to="`/learn/${data.course.slug}/${data.chapter.slug}`"
          target="_blank"
          class="btn btn-outline"
        >
          {{ pick('前台查看 ↗', 'View Site ↗') }}
        </NuxtLink>
        <button class="btn btn-primary" :disabled="saving" @click="saveChapter">
          {{ saving ? pick('保存中…', 'Saving…') : pick('保存章节', 'Save Chapter') }}
        </button>
      </div>
    </div>

    <div v-if="pending" class="admin-card">{{ pick('加载中…', 'Loading…') }}</div>

    <template v-else>
      <div v-if="reviewNote" class="review-note-banner">
        <strong>{{ pick('审核意见：', 'Review note:') }}</strong>{{ reviewNote }}
        <span v-if="data?.chapter?.reviewed_by" class="muted small">{{ pick('（审核人：', ' (Reviewer: ') }}{{ data.chapter.reviewed_by }}{{ pick('）', ')') }}</span>
      </div>
      <div class="admin-card">
        <el-form label-width="80px">
          <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 0 20px">
            <el-form-item :label="pick('章节标题', 'Chapter Title')" required>
              <el-input v-model="form.title" />
            </el-form-item>
            <el-form-item label="Slug" required>
              <el-input v-model="form.slug" />
            </el-form-item>
            <el-form-item :label="pick('排序', 'Sort')">
              <el-input-number v-model="form.sort" :min="0" />
            </el-form-item>
            <el-form-item :label="pick('状态', 'Status')">
              <el-select v-model="form.status" style="width: 100%">
                <el-option v-if="isAdmin" :label="pick('已发布', 'Published')" value="published" />
                <el-option :label="pick('审核中', 'In Review')" value="review" />
                <el-option :label="pick('草稿', 'Draft')" value="draft" />
              </el-select>
              <div v-if="!isAdmin" class="muted small" style="margin-top: 4px">
                {{ pick('发布需管理员在「内容审核」通过；修改已发布章节会重新进入审核流程', 'Publishing requires admin approval in "Review"; editing a published chapter sends it back to review') }}
              </div>
            </el-form-item>
          </div>
          <el-form-item :label="pick('章节简介', 'Summary')">
            <el-input v-model="form.summary" type="textarea" :rows="2" />
          </el-form-item>
        </el-form>

        <div style="display: flex; align-items: center; justify-content: space-between; margin: 10px 0 10px; gap: 10px; flex-wrap: wrap">
          <strong style="font-size: 14px">{{ pick('Markdown 内容', 'Markdown Content') }}</strong>
          <div style="display: flex; gap: 6px; flex-wrap: wrap">
            <el-button size="small" :loading="uploadingImage" @click="pickImage">{{ pick('🖼 插入图片', '🖼 Insert Image') }}</el-button>
            <input ref="fileInputRef" type="file" accept="image/png,image/jpeg,image/gif,image/webp" style="display: none" @change="onImagePicked" />
            <button class="btn btn-sm" :class="viewMode === 'edit' ? 'btn-primary' : 'btn-outline'" @click="viewMode = 'edit'">{{ pick('编辑', 'Edit') }}</button>
            <button class="btn btn-sm" :class="viewMode === 'split' ? 'btn-primary' : 'btn-outline'" @click="viewMode = 'split'">{{ pick('分栏', 'Split') }}</button>
            <button class="btn btn-sm" :class="viewMode === 'preview' ? 'btn-primary' : 'btn-outline'" @click="viewMode = 'preview'">{{ pick('预览', 'Preview') }}</button>
          </div>
        </div>

        <div :style="{ display: 'grid', gridTemplateColumns: viewMode === 'split' ? '1fr 1fr' : '1fr', gap: '16px' }">
          <textarea
            v-if="viewMode !== 'preview'"
            ref="editorRef"
            v-model="form.content"
            class="admin-editor"
            :placeholder="pick('在这里编写 Markdown 内容…\n\n提示：可直接粘贴或拖拽图片上传，也可以点击「插入图片」。', 'Write Markdown here…\n\nTip: paste or drag images to upload directly, or use the Insert Image button.')"
            @paste="onPasteImage"
            @dragover.prevent
            @drop.prevent="onDropImage"
          ></textarea>
          <div v-if="viewMode !== 'edit'" class="markdown-preview markdown-body" v-html="previewHtml"></div>
        </div>
        <p class="muted small" style="margin: 10px 0 0">
          {{ pick('提示：代码块使用 ', 'Tip: code blocks using ') }}<code>```js run</code> / <code>```python run</code> / <code>```go run</code>{{ pick(' 可以开启在线运行；章节标题使用 ', ' can run online; chapter headings using ') }}<code>##</code>{{ pick(' 会自动生成目录；图片支持 JPG / PNG / GIF / WebP（≤ 5 MB），可粘贴或拖拽到编辑区。', ' generate a table of contents automatically; images support JPG / PNG / GIF / WebP (≤ 5 MB) and can be pasted or dragged into the editor.') }}
        </p>
      </div>

      <div class="admin-card" style="margin-top: 20px">
        <div class="admin-toolbar">
          <div>
            <h3 style="margin: 0; font-size: 16px">{{ pick('随堂练习', 'Practice Quizzes') }}</h3>
            <p class="muted small" style="margin: 2px 0 0">{{ pick(`共 ${quizzes.length} 道题，用于章节页的测验模块`, `${quizzes.length} question${quizzes.length === 1 ? '' : 's'} for the quiz section on the chapter page`) }}</p>
          </div>
          <div style="display: flex; gap: 10px">
            <button class="btn btn-outline btn-sm" @click="addQuiz">{{ pick('+ 添加题目', '+ Add Question') }}</button>
            <button class="btn btn-primary btn-sm" :disabled="savingQuizzes" @click="saveQuizzes">
              {{ savingQuizzes ? pick('保存中…', 'Saving…') : pick('保存题目', 'Save Questions') }}
            </button>
          </div>
        </div>

        <div
          v-for="(quiz, qi) in quizzes"
          :key="qi"
          style="border: 1px solid var(--border); border-radius: 10px; padding: 16px; margin-bottom: 14px"
        >
          <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 10px">
            <strong>{{ pick(`第 ${qi + 1} 题`, `Question ${qi + 1}`) }}</strong>
            <el-button link type="danger" @click="quizzes.splice(qi, 1)">{{ pick('删除题目', 'Delete Question') }}</el-button>
          </div>
          <el-input v-model="quiz.question" :placeholder="pick('请输入题干', 'Enter the question')" style="margin-bottom: 10px" />
          <div
            v-for="(opt, oi) in quiz.options"
            :key="oi"
            style="display: flex; align-items: center; gap: 10px; margin-bottom: 8px"
          >
            <el-radio :model-value="quiz.answer" :value="oi" @change="quiz.answer = oi">{{ pick('正确', 'Correct') }}</el-radio>
            <el-input v-model="quiz.options[oi]" :placeholder="pick(`选项 ${letters[oi] || oi + 1}`, `Option ${letters[oi] || oi + 1}`)" />
            <el-button link type="danger" :disabled="quiz.options.length <= 2" @click="removeOption(quiz, oi)">{{ pick('删除', 'Delete') }}</el-button>
          </div>
          <el-button link type="primary" @click="addOption(quiz)">{{ pick('+ 添加选项', '+ Add Option') }}</el-button>
          <el-input v-model="quiz.explanation" :placeholder="pick('答案解析（选填）', 'Answer explanation (optional)')" style="margin-top: 10px" />
        </div>

        <div v-if="!quizzes.length" class="empty-state" style="padding: 24px">{{ pick('还没有题目，点击「添加题目」创建第一道随堂练习', 'No questions yet — click "Add Question" to create the first practice question') }}</div>
      </div>

      <div class="admin-card" style="margin-top: 20px">
        <div class="admin-toolbar">
          <div>
            <h3 style="margin: 0; font-size: 16px">{{ pick('历史版本', 'Version History') }}</h3>
            <p class="muted small" style="margin: 2px 0 0">{{ pick('每次保存章节或题目都会自动生成快照，最多保留最近 50 个版本', 'A snapshot is generated automatically each time you save the chapter or questions; the latest 50 versions are kept') }}</p>
          </div>
          <button class="btn btn-outline btn-sm" :disabled="versionsLoading" @click="loadVersions">
            {{ versionsLoading ? pick('加载中…', 'Loading…') : pick('刷新版本', 'Refresh Versions') }}
          </button>
        </div>

        <div v-if="versions.length">
          <div
            v-for="version in versions"
            :key="version.id"
            class="version-row"
          >
            <div class="version-main">
              <div class="version-title">
                <span class="version-badge">v{{ version.version }}</span>
                <span>{{ version.title || pick('未命名章节', 'Untitled Chapter') }}</span>
                <el-tag size="small" :type="version.status === 'published' ? 'success' : version.status === 'review' ? 'warning' : 'info'">
                  {{ statusText[version.status] || statusText.draft }}
                </el-tag>
              </div>
              <div class="muted small">
                {{ version.note || pick('保存', 'Saved') }} · {{ version.operator_name || pick('系统', 'System') }} · {{ new Date(version.created_at).toLocaleString('zh-CN', { hour12: false }) }} · {{ pick(`${version.quiz_count} 道题`, `${version.quiz_count} question${version.quiz_count === 1 ? '' : 's'}`) }}
              </div>
              <div class="muted small version-excerpt">{{ version.excerpt }}</div>
            </div>
            <div style="display: flex; gap: 6px; flex-shrink: 0">
              <button class="btn btn-outline btn-sm" @click="viewVersion(version)">{{ pick('查看', 'View') }}</button>
              <button class="btn btn-outline btn-sm" :disabled="restoring" @click="restoreVersion(version)">{{ pick('回滚', 'Restore') }}</button>
            </div>
          </div>
        </div>
        <div v-else class="empty-state" style="padding: 24px">{{ pick('暂无历史版本', 'No version history yet') }}</div>
      </div>

      <el-dialog v-model="versionDetailVisible" :title="versionDetail ? pick(`版本 v${versionDetail.version} 详情`, `Version v${versionDetail.version} Details`) : pick('版本详情', 'Version Details')" width="760px">
        <div v-if="versionDetail">
          <div class="muted small" style="margin-bottom: 10px">
            {{ versionDetail.note || pick('保存', 'Saved') }} · {{ versionDetail.operator_name || pick('系统', 'System') }} · {{ new Date(versionDetail.created_at).toLocaleString('zh-CN', { hour12: false }) }}
            · {{ pick(`${versionDetail.quizzes?.length || 0} 道题`, `${versionDetail.quizzes?.length || 0} question${(versionDetail.quizzes?.length || 0) === 1 ? '' : 's'}`) }} · {{ pick('状态：', 'Status: ') }}{{ statusText[versionDetail.status] || statusText.draft }}
          </div>
          <div class="markdown-preview markdown-body" style="max-height: 460px" v-html="versionPreviewHtml"></div>
        </div>
        <template #footer>
          <el-button @click="versionDetailVisible = false">{{ pick('关闭', 'Close') }}</el-button>
          <el-button type="primary" :loading="restoring" @click="restoreVersion(versionDetail)">{{ pick('回滚到此版本', 'Restore This Version') }}</el-button>
        </template>
      </el-dialog>
    </template>
  </div>
</template>
