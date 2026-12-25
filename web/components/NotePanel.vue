<script setup lang="ts">
const props = defineProps<{
  chapterId: number
  initial: string
}>()

const { api } = useApi()
const { pick } = useLocale()
const notes = ref(props.initial || '')
const saving = ref(false)
const saved = ref(false)
const error = ref('')

watch(() => props.initial, (v) => {
  notes.value = v || ''
})

async function save() {
  saving.value = true
  error.value = ''
  saved.value = false
  try {
    await api(`/chapters/${props.chapterId}/note`, {
      method: 'POST',
      body: { content: notes.value }
    })
    saved.value = true
    setTimeout(() => { saved.value = false }, 2500)
  } catch (err) {
    error.value = getErrorMessage(err, pick('保存笔记失败', 'Failed to save note'))
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div class="panel">
    <div class="panel-head">
      <span>📝 {{ pick('我的笔记', 'My Notes') }}</span>
      <span class="muted small">{{ pick('仅自己可见', 'Private to you') }}</span>
    </div>
    <div class="panel-body">
      <textarea
        v-model="notes"
        class="editor-textarea"
        :placeholder="pick('记录这一节的重点、疑问或心得…', 'Write down key points, questions or thoughts for this lesson…')"
      ></textarea>
      <div style="display: flex; align-items: center; justify-content: space-between; margin-top: 12px; gap: 12px">
        <span v-if="error" class="form-error" style="margin: 0">{{ error }}</span>
        <span v-else-if="saved" class="small" style="color: var(--success)">{{ pick('笔记已保存 ✓', 'Note saved ✓') }}</span>
        <span v-else class="muted small">{{ pick('最多 20000 字', 'Up to 20,000 characters') }}</span>
        <button class="btn btn-primary btn-sm" :disabled="saving" @click="save">
          {{ saving ? pick('保存中…', 'Saving…') : pick('保存笔记', 'Save note') }}
        </button>
      </div>
    </div>
  </div>
</template>
