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
  comment: CommentItem
  childrenMap: Map<number, CommentItem[]>
  depth: number
}>()

defineEmits<{ reply: [comment: CommentItem]; remove: [comment: CommentItem] }>()

const { user, isAdmin } = useAuth()
const { pick } = useLocale()

const children = computed(() => props.childrenMap.get(props.comment.id) || [])
const nestedClass = computed(() => (props.depth > 0 ? `comment-nested comment-depth-${Math.min(props.depth, 3)}` : ''))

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
  <div :id="`comment-${comment.id}`" class="comment-item" :class="nestedClass">
    <UserAvatar :user="comment.user" :size="depth > 0 ? 'sm' : 'md'" />
    <div class="comment-main">
      <div class="comment-head">
        <span class="comment-author">{{ comment.user.username }}</span>
        <span v-if="comment.user.role === 'admin'" class="tag tag-admin">{{ pick('管理员', 'Admin') }}</span>
        <span class="comment-time">{{ formatTime(comment.created_at) }}</span>
      </div>
      <div class="comment-content">
        <span v-if="comment.reply_to_username" class="comment-reply-to">{{ pick('回复', 'Reply to') }} @{{ comment.reply_to_username }}{{ pick('：', ': ') }}</span>{{ comment.content }}
      </div>
      <div class="comment-actions">
        <button v-if="user" @click="$emit('reply', comment)">{{ pick('回复', 'Reply') }}</button>
        <button v-if="canDelete(comment)" @click="$emit('remove', comment)">{{ pick('删除', 'Delete') }}</button>
      </div>

      <div v-if="children.length" class="comment-children">
        <CommentNode
          v-for="child in children"
          :key="child.id"
          :comment="child"
          :children-map="childrenMap"
          :depth="depth + 1"
          @reply="$emit('reply', $event)"
          @remove="$emit('remove', $event)"
        />
      </div>
    </div>
  </div>
</template>
