<script setup lang="ts">
interface CommentUser {
  id: number
  username: string
  avatar?: string
  role?: string
}

interface CommentItem {
  id: number
  content: string
  parent_id: number | null
  created_at: string
  user: CommentUser
}

const props = defineProps<{
  chapterId: number
  comments: CommentItem[]
}>()

const emit = defineEmits<{ refresh: [] }>()
const { api } = useApi()
const { user, isAdmin } = useAuth()

const content = ref('')
const replyTo = ref<CommentItem | null>(null)
const submitting = ref(false)
const error = ref('')

const topLevel = computed(() => props.comments.filter((c) => !c.parent_id))
const repliesOf = (id: number) => props.comments.filter((c) => c.parent_id === id)

function startReply(c: CommentItem) {
  replyTo.value = c
  error.value = ''
  nextTick(() => {
    document.getElementById('comment-input')?.focus()
  })
}

function cancelReply() {
  replyTo.value = null
}

async function submit() {
  error.value = ''
  const text = content.value.trim()
  if (!text) {
    error.value = '评论内容不能为空'
    return
  }
  submitting.value = true
  try {
    await api(`/chapters/${props.chapterId}/comments`, {
      method: 'POST',
      body: { content: text, parent_id: replyTo.value?.id ?? null }
    })
    content.value = ''
    replyTo.value = null
    emit('refresh')
  } catch (err) {
    error.value = getErrorMessage(err, '发表评论失败')
  } finally {
    submitting.value = false
  }
}

async function remove(c: CommentItem) {
  if (!window.confirm('确定删除这条评论吗？')) return
  try {
    await api(`/comments/${c.id}`, { method: 'DELETE' })
    emit('refresh')
  } catch (err) {
    window.alert(getErrorMessage(err, '删除评论失败'))
  }
}

function canDelete(c: CommentItem) {
  return !!user.value && (user.value.id === c.user.id || isAdmin.value)
}

function formatTime(value: string) {
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return value
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}
</script>

<template>
  <div class="panel">
    <div class="panel-head">
      <span>💬 讨论交流</span>
      <span class="muted small">{{ comments.length }} 条评论</span>
    </div>

    <div class="panel-body">
      <template v-if="user">
        <div class="comment-form">
          <span class="user-avatar">{{ user.username.slice(0, 1).toUpperCase() }}</span>
          <div style="flex: 1">
            <textarea
              id="comment-input"
              v-model="content"
              class="editor-textarea"
              style="min-height: 76px"
              :placeholder="replyTo ? `回复 @${replyTo.user.username}：` : '写下你的想法或问题…'"
            ></textarea>
            <div style="display: flex; align-items: center; justify-content: space-between; margin-top: 8px; gap: 12px">
              <span v-if="error" class="form-error" style="margin: 0">{{ error }}</span>
              <span v-else-if="replyTo" class="muted small">
                正在回复 @{{ replyTo.user.username }}
                <button class="btn btn-ghost btn-sm" style="padding: 2px 6px" @click="cancelReply">取消</button>
              </span>
              <span v-else class="muted small">理性发言，友善交流</span>
              <button class="btn btn-primary btn-sm" :disabled="submitting" @click="submit">
                {{ submitting ? '发布中…' : replyTo ? '发布回复' : '发布评论' }}
              </button>
            </div>
          </div>
        </div>
      </template>
      <template v-else>
        <StateBlock type="empty" compact icon="💬" title="登录后参与讨论">
          <NuxtLink :to="{ path: '/login', query: { redirect: $route.fullPath } }" style="color: var(--primary)">立即登录 →</NuxtLink>
        </StateBlock>
      </template>
    </div>

    <div v-if="topLevel.length" class="panel-body" style="border-top: 1px solid var(--border); padding-top: 8px">
      <div v-for="comment in topLevel" :key="comment.id" class="comment-item">
        <span class="user-avatar">{{ comment.user.username.slice(0, 1).toUpperCase() }}</span>
        <div class="comment-main">
          <div class="comment-head">
            <span class="comment-author">{{ comment.user.username }}</span>
            <span v-if="comment.user.role === 'admin'" class="tag" style="background: #dbeafe; color: #1d4ed8">管理员</span>
            <span class="comment-time">{{ formatTime(comment.created_at) }}</span>
          </div>
          <div class="comment-content">{{ comment.content }}</div>
          <div class="comment-actions">
            <button v-if="user" @click="startReply(comment)">回复</button>
            <button v-if="canDelete(comment)" @click="remove(comment)">删除</button>
          </div>

          <div v-for="reply in repliesOf(comment.id)" :key="reply.id" class="comment-reply comment-item" style="padding-bottom: 8px">
            <span class="user-avatar" style="width: 26px; height: 26px; font-size: 12px">{{ reply.user.username.slice(0, 1).toUpperCase() }}</span>
            <div class="comment-main">
              <div class="comment-head">
                <span class="comment-author">{{ reply.user.username }}</span>
                <span v-if="reply.user.role === 'admin'" class="tag" style="background: #dbeafe; color: #1d4ed8">管理员</span>
                <span class="comment-time">{{ formatTime(reply.created_at) }}</span>
              </div>
              <div class="comment-content">{{ reply.content }}</div>
              <div class="comment-actions">
                <button v-if="user" @click="startReply(comment)">回复</button>
                <button v-if="canDelete(reply)" @click="remove(reply)">删除</button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
    <StateBlock v-else type="empty" compact icon="💬" title="还没有评论" description="来发表第一条吧" />
  </div>
</template>
