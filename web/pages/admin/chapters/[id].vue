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
    ElMessage.warning('请填写章节标题和 Slug')
    return
  }
  saving.value = true
  try {
    await api(`/admin/chapters/${chapterId.value}`, { method: 'PUT', body: { ...form } })
    ElMessage.success('章节已保存')
    await refresh()
    await loadVersions()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, '保存失败'))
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
    ElMessage.warning('仅支持 JPG / PNG / GIF / WebP 图片')
    return
  }
  if (file.size > 5 * 1024 * 1024) {
    ElMessage.warning('图片大小不能超过 5 MB')
    return
  }
  uploadingImage.value = true
  try {
    const formData = new FormData()
    formData.append('file', file)
    const res = await api<any>('/admin/uploads', { method: 'POST', body: formData })
    const alt = file.name.replace(/\.[^.]+$/, '') || 'image'
    insertAtCursor(`\n![${alt}](${res.url})\n`)
    ElMessage.success('图片已上传并插入 Markdown')
  } catch (err) {
    ElMessage.error(getErrorMessage(err, '图片上传失败'))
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
    ElMessage.error(getErrorMessage(err, '读取版本详情失败'))
  }
}

async function restoreVersion(version: any) {
  if (!version) return
  try {
    await ElMessageBox.confirm(
      `确定回滚到 v${version.version} 吗？当前内容会先自动保存为一个新版本，回滚后可随时再切回。`,
      '回滚版本',
      { type: 'warning', confirmButtonText: '确定回滚', cancelButtonText: '取消' }
    )
  } catch {
    return
  }
  restoring.value = true
  try {
    await api(`/admin/chapters/${chapterId.value}/versions/${version.id}/restore`, { method: 'POST', body: {} })
    versionDetailVisible.value = false
    ElMessage.success(`已回滚到 v${version.version}`)
    await refresh()
    await loadVersions()
  } catch (err) {
    ElMessage.error(getErrorMessage(err, '回滚失败'))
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
    await loadVersions()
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
      <div v-if="reviewNote" class="review-note-banner">
        <strong>审核意见：</strong>{{ reviewNote }}
        <span v-if="data?.chapter?.reviewed_by" class="muted small">（审核人：{{ data.chapter.reviewed_by }}）</span>
      </div>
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
                <el-option v-if="isAdmin" label="已发布" value="published" />
                <el-option label="审核中" value="review" />
                <el-option label="草稿" value="draft" />
              </el-select>
              <div v-if="!isAdmin" class="muted small" style="margin-top: 4px">
                发布需管理员在「内容审核」通过；修改已发布章节会重新进入审核流程
              </div>
            </el-form-item>
          </div>
          <el-form-item label="章节简介">
            <el-input v-model="form.summary" type="textarea" :rows="2" />
          </el-form-item>
        </el-form>

        <div style="display: flex; align-items: center; justify-content: space-between; margin: 10px 0 10px; gap: 10px; flex-wrap: wrap">
          <strong style="font-size: 14px">Markdown 内容</strong>
          <div style="display: flex; gap: 6px; flex-wrap: wrap">
            <el-button size="small" :loading="uploadingImage" @click="pickImage">🖼 插入图片</el-button>
            <input ref="fileInputRef" type="file" accept="image/png,image/jpeg,image/gif,image/webp" style="display: none" @change="onImagePicked" />
            <button class="btn btn-sm" :class="viewMode === 'edit' ? 'btn-primary' : 'btn-outline'" @click="viewMode = 'edit'">编辑</button>
            <button class="btn btn-sm" :class="viewMode === 'split' ? 'btn-primary' : 'btn-outline'" @click="viewMode = 'split'">分栏</button>
            <button class="btn btn-sm" :class="viewMode === 'preview' ? 'btn-primary' : 'btn-outline'" @click="viewMode = 'preview'">预览</button>
          </div>
        </div>

        <div :style="{ display: 'grid', gridTemplateColumns: viewMode === 'split' ? '1fr 1fr' : '1fr', gap: '16px' }">
          <textarea
            v-if="viewMode !== 'preview'"
            ref="editorRef"
            v-model="form.content"
            class="admin-editor"
            placeholder="在这里编写 Markdown 内容…&#10;&#10;提示：可直接粘贴或拖拽图片上传，也可以点击「插入图片」。"
            @paste="onPasteImage"
            @dragover.prevent
            @drop.prevent="onDropImage"
          ></textarea>
          <div v-if="viewMode !== 'edit'" class="markdown-preview markdown-body" v-html="previewHtml"></div>
        </div>
        <p class="muted small" style="margin: 10px 0 0">
          提示：代码块使用 <code>```js run</code> / <code>```python run</code> / <code>```go run</code> 可以开启在线运行；章节标题使用 <code>##</code> 会自动生成目录；图片支持 JPG / PNG / GIF / WebP（≤ 5 MB），可粘贴或拖拽到编辑区。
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

      <div class="admin-card" style="margin-top: 20px">
        <div class="admin-toolbar">
          <div>
            <h3 style="margin: 0; font-size: 16px">历史版本</h3>
            <p class="muted small" style="margin: 2px 0 0">每次保存章节或题目都会自动生成快照，最多保留最近 50 个版本</p>
          </div>
          <button class="btn btn-outline btn-sm" :disabled="versionsLoading" @click="loadVersions">
            {{ versionsLoading ? '加载中…' : '刷新版本' }}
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
                <span>{{ version.title || '未命名章节' }}</span>
                <el-tag size="small" :type="version.status === 'published' ? 'success' : version.status === 'review' ? 'warning' : 'info'">
                  {{ version.status === 'published' ? '已发布' : version.status === 'review' ? '审核中' : '草稿' }}
                </el-tag>
              </div>
              <div class="muted small">
                {{ version.note || '保存' }} · {{ version.operator_name || '系统' }} · {{ new Date(version.created_at).toLocaleString('zh-CN', { hour12: false }) }} · {{ version.quiz_count }} 道题
              </div>
              <div class="muted small version-excerpt">{{ version.excerpt }}</div>
            </div>
            <div style="display: flex; gap: 6px; flex-shrink: 0">
              <button class="btn btn-outline btn-sm" @click="viewVersion(version)">查看</button>
              <button class="btn btn-outline btn-sm" :disabled="restoring" @click="restoreVersion(version)">回滚</button>
            </div>
          </div>
        </div>
        <div v-else class="empty-state" style="padding: 24px">暂无历史版本</div>
      </div>

      <el-dialog v-model="versionDetailVisible" :title="versionDetail ? `版本 v${versionDetail.version} 详情` : '版本详情'" width="760px">
        <div v-if="versionDetail">
          <div class="muted small" style="margin-bottom: 10px">
            {{ versionDetail.note || '保存' }} · {{ versionDetail.operator_name || '系统' }} · {{ new Date(versionDetail.created_at).toLocaleString('zh-CN', { hour12: false }) }}
            · {{ versionDetail.quizzes?.length || 0 }} 道题 · 状态：{{ versionDetail.status === 'published' ? '已发布' : versionDetail.status === 'review' ? '审核中' : '草稿' }}
          </div>
          <div class="markdown-preview markdown-body" style="max-height: 460px" v-html="versionPreviewHtml"></div>
        </div>
        <template #footer>
          <el-button @click="versionDetailVisible = false">关闭</el-button>
          <el-button type="primary" :loading="restoring" @click="restoreVersion(versionDetail)">回滚到此版本</el-button>
        </template>
      </el-dialog>
    </template>
  </div>
</template>
