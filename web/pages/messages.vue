<script setup lang="ts">
definePageMeta({
  middleware: 'auth'
})

const { api } = useApi()
const { user } = useAuth()
const { pick } = useLocale()
const { unreadCount, refreshUnread, setUnread } = useNotifications()

const filter = ref<'all' | 'unread'>('all')
const page = ref(1)
const pageSize = 20

const { data, pending, refresh } = await useAsyncData(
  () => `messages-${filter.value}-${page.value}`,
  () => api<any>('/me/notifications', { query: { page: page.value, page_size: pageSize, unread: filter.value === 'unread' ? 1 : undefined } })
)

watch(data, (value) => {
  if (value && typeof value.unread_count === 'number') setUnread(value.unread_count)
})

if (user.value) {
  await refreshUnread()
}

function setFilter(next: 'all' | 'unread') {
  filter.value = next
  page.value = 1
}

async function markRead(item: any) {
  if (item.read) return
  try {
    const res = await api<{ unread_count: number }>(`/me/notifications/${item.id}/read`, { method: 'POST' })
    item.read = true
    setUnread(res.unread_count)
    if (filter.value === 'unread') await refresh()
  } catch (err) {
    window.alert(getErrorMessage(err, pick('操作失败', 'Operation failed')))
  }
}

async function markAllRead() {
  try {
    const res = await api<{ unread_count: number }>('/me/notifications/read-all', { method: 'POST' })
    setUnread(res.unread_count ?? 0)
    await refresh()
  } catch (err) {
    window.alert(getErrorMessage(err, pick('操作失败', 'Operation failed')))
  }
}

async function remove(item: any) {
  try {
    const res = await api<{ unread_count: number }>(`/me/notifications/${item.id}`, { method: 'DELETE' })
    setUnread(res.unread_count ?? unreadCount.value)
    await refresh()
  } catch (err) {
    window.alert(getErrorMessage(err, pick('删除消息失败', 'Failed to delete message')))
  }
}

function typeMeta(type: string) {
  switch (type) {
    case 'reply':
      return { label: pick('回复', 'Reply'), icon: '💬' }
    case 'mention':
      return { label: pick('@提及', '@Mention'), icon: '📣' }
    case 'audit':
      return { label: pick('审核通知', 'Moderation'), icon: '🛡️' }
    default:
      return { label: pick('通知', 'Notification'), icon: '🔔' }
  }
}

function formatTime(value: string) {
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return value
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

useHead({
  title: () => `${pick('我的消息', 'Messages')} - BaldSquad`,
  meta: [{ name: 'robots', content: 'noindex, nofollow' }]
})
</script>

<template>
  <div>
    <div class="page-head">
      <div class="container">
        <h1 class="page-title">{{ pick('我的消息', 'Messages') }}</h1>
        <p class="page-desc">{{ pick(`回复提醒、@ 提及与审核通知（未读 ${unreadCount} 条）`, `Replies, @ mentions and moderation notices (${unreadCount} unread)`) }}</p>
      </div>
    </div>

    <div class="container section">
      <div class="filter-bar messages-toolbar">
        <button class="filter-chip" :class="{ active: filter === 'all' }" @click="setFilter('all')">{{ pick('全部消息', 'All messages') }}</button>
        <button class="filter-chip" :class="{ active: filter === 'unread' }" @click="setFilter('unread')">
          {{ pick('未读消息', 'Unread') }}{{ unreadCount ? pick(`（${unreadCount}）`, ` (${unreadCount})`) : '' }}
        </button>
        <button class="btn btn-outline btn-sm" :disabled="!unreadCount" @click="markAllRead">{{ pick('全部标为已读', 'Mark all as read') }}</button>
      </div>

      <StateBlock v-if="pending" type="loading" :title="pick('正在加载消息…', 'Loading messages…')" />

      <div v-else-if="data?.items?.length" class="panel messages-panel" style="margin-top: 0">
        <div v-for="item in data.items" :key="item.id" class="message-item" :class="{ unread: !item.read }">
          <span class="message-icon">{{ typeMeta(item.type).icon }}</span>
          <div class="message-main">
            <div class="message-head">
              <span class="message-title">{{ item.title }}</span>
              <span class="tag message-type">{{ typeMeta(item.type).label }}</span>
              <span class="comment-time">{{ formatTime(item.created_at) }}</span>
            </div>
            <div class="message-content">{{ item.content }}</div>
            <div class="message-actions">
              <NuxtLink v-if="item.link" :to="item.link" class="message-link" @click="markRead(item)">{{ pick('查看详情 →', 'View details →') }}</NuxtLink>
              <button v-if="!item.read" @click="markRead(item)">{{ pick('标为已读', 'Mark as read') }}</button>
              <button @click="remove(item)">{{ pick('删除', 'Delete') }}</button>
            </div>
          </div>
        </div>
        <div v-if="(data.total || 0) > pageSize" class="pagination" style="padding: 12px">
          <button class="btn btn-outline btn-sm" :disabled="page <= 1" @click="page--">{{ pick('上一页', 'Previous') }}</button>
          <span class="muted small">{{ pick(`第 ${page} 页`, `Page ${page}`) }}</span>
          <button class="btn btn-outline btn-sm" :disabled="page * pageSize >= (data.total || 0)" @click="page++">{{ pick('下一页', 'Next') }}</button>
        </div>
      </div>

      <StateBlock
        v-else
        type="empty"
        icon="🔔"
        :title="filter === 'unread' ? pick('没有未读消息', 'No unread messages') : pick('还没有消息', 'No messages yet')"
        :description="pick('当有人回复你的评论或 @ 你时，会在这里提醒你', 'You will be notified here when someone replies to you or mentions you')"
      />
    </div>
  </div>
</template>
