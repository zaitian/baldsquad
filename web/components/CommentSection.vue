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
  reply_to_username?: string
  created_at: string
  user: CommentUser
}

const props = defineProps<{
  chapterId: number
  comments: CommentItem[]
}>()

const emit = defineEmits<{ refresh: [] }>()
const { api } = useApi()
const { user } = useAuth()
const { pick } = useLocale()

const content = ref('')
const replyTo = ref<CommentItem | null>(null)
const submitting = ref(false)
const error = ref('')

// Replies may nest arbitrarily deep; orphaned replies (parent hidden or removed)
// are promoted to top level so they stay visible.
const childrenMap = computed(() => {
  const ids = new Set(props.comments.map((c) => c.id))
  const map = new Map<number, CommentItem[]>()
  for (const comment of props.comments) {
    const parentKey = comment.parent_id && ids.has(comment.parent_id) ? comment.parent_id : 0
    const list = map.get(parentKey) || []
    list.push(comment)
    map.set(parentKey, list)
  }
  return map
})

const topLevel = computed(() => childrenMap.value.get(0) || [])

function startReply(comment: CommentItem) {
  replyTo.value = comment
  error.value = ''
  const prefix = `@${comment.user.username} `
  if (!content.value.includes(prefix)) {
    content.value = prefix + content.value.trim()
  }
  nextTick(() => {
    const input = document.getElementById('comment-input') as HTMLTextAreaElement | null
    input?.focus()
  })
}

function cancelReply() {
  replyTo.value = null
}

async function submit() {
  error.value = ''
  const text = content.value.trim()
  if (!text) {
    error.value = pick('评论内容不能为空', 'Comment cannot be empty')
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
    error.value = getErrorMessage(err, pick('发表评论失败', 'Failed to post comment'))
  } finally {
    submitting.value = false
  }
}

async function remove(comment: CommentItem) {
  if (!window.confirm(pick('确定删除这条评论吗？其下的回复也会一并删除。', 'Delete this comment? Replies to it will be deleted too.'))) return
  try {
    await api(`/comments/${comment.id}`, { method: 'DELETE' })
    if (replyTo.value?.id === comment.id) replyTo.value = null
    emit('refresh')
  } catch (err) {
    window.alert(getErrorMessage(err, pick('删除评论失败', 'Failed to delete comment')))
  }
}
</script>

<template>
  <div class="panel">
    <div class="panel-head">
      <span>💬 {{ pick('讨论交流', 'Discussion') }}</span>
      <span class="muted small">{{ pick(`${comments.length} 条评论`, `${comments.length} comments`) }}</span>
    </div>

    <div class="panel-body">
      <template v-if="user">
        <div class="comment-form">
          <UserAvatar :user="user" />
          <div style="flex: 1">
            <textarea
              id="comment-input"
              v-model="content"
              class="editor-textarea"
              style="min-height: 76px"
              :placeholder="replyTo
                ? pick(`回复 @${replyTo.user.username}：`, `Reply to @${replyTo.user.username}: `)
                : pick('写下你的想法或问题…（输入 @用户名 可提醒对方）', 'Share your thoughts or questions… (use @username to mention someone)')"
            ></textarea>
            <div style="display: flex; align-items: center; justify-content: space-between; margin-top: 8px; gap: 12px">
              <span v-if="error" class="form-error" style="margin: 0">{{ error }}</span>
              <span v-else-if="replyTo" class="muted small">
                {{ pick(`正在回复 @${replyTo.user.username}`, `Replying to @${replyTo.user.username}`) }}
                <button class="btn btn-ghost btn-sm" style="padding: 2px 6px" @click="cancelReply">{{ pick('取消', 'Cancel') }}</button>
              </span>
              <span v-else class="muted small">{{ pick('理性发言，友善交流', 'Be kind and constructive') }}</span>
              <button class="btn btn-primary btn-sm" :disabled="submitting" @click="submit">
                {{ submitting ? pick('发布中…', 'Posting…') : replyTo ? pick('发布回复', 'Post reply') : pick('发布评论', 'Post comment') }}
              </button>
            </div>
          </div>
        </div>
      </template>
      <template v-else>
        <StateBlock type="empty" compact icon="💬" :title="pick('登录后参与讨论', 'Sign in to join the discussion')">
          <NuxtLink :to="{ path: '/login', query: { redirect: $route.fullPath } }" style="color: var(--primary)">{{ pick('立即登录 →', 'Sign in →') }}</NuxtLink>
        </StateBlock>
      </template>
    </div>

    <div v-if="topLevel.length" class="panel-body comment-list" style="border-top: 1px solid var(--border); padding-top: 8px">
      <CommentNode
        v-for="comment in topLevel"
        :key="comment.id"
        :comment="comment"
        :children-map="childrenMap"
        :depth="0"
        @reply="startReply"
        @remove="remove"
      />
    </div>
    <StateBlock v-else type="empty" compact icon="💬" :title="pick('还没有评论', 'No comments yet')" :description="pick('来发表第一条吧', 'Be the first to comment')" />
  </div>
</template>
