<script setup lang="ts">
const props = defineProps<{
  chapterId: number
  initial: string
}>()

const { api } = useApi()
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
    error.value = getErrorMessage(err, '保存笔记失败')
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div class="panel">
    <div class="panel-head">
      <span>📝 我的笔记</span>
      <span class="muted small">仅自己可见</span>
    </div>
    <div class="panel-body">
      <textarea
        v-model="notes"
        class="editor-textarea"
        placeholder="记录这一节的重点、疑问或心得…"
      ></textarea>
      <div style="display: flex; align-items: center; justify-content: space-between; margin-top: 12px; gap: 12px">
        <span v-if="error" class="form-error" style="margin: 0">{{ error }}</span>
        <span v-else-if="saved" class="small" style="color: var(--success)">笔记已保存 ✓</span>
        <span v-else class="muted small">最多 20000 字</span>
        <button class="btn btn-primary btn-sm" :disabled="saving" @click="save">
          {{ saving ? '保存中…' : '保存笔记' }}
        </button>
      </div>
    </div>
  </div>
</template>
