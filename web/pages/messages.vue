<script setup lang="ts">
definePageMeta({
  middleware: 'auth'
})

const { api } = useApi()
const { user } = useAuth()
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
    window.alert(getErrorMessage(err, '操作失败'))
  }
}

async function markAllRead() {
  try {
    const res = await api<{ unread_count: number }>('/me/notifications/read-all', { method: 'POST' })
    setUnread(res.unread_count ?? 0)
    await refresh()
  } catch (err) {
    window.alert(getErrorMessage(err, '操作失败'))
  }
}

async function remove(item: any) {
  try {
    const res = await api<{ unread_count: number }>(`/me/notifications/${item.id}`, { method: 'DELETE' })
    setUnread(res.unread_count ?? unreadCount.value)
    await refresh()
  } catch (err) {
    window.alert(getErrorMessage(err, '删除消息失败'))
  }
}

function typeMeta(type: string) {
  switch (type) {
    case 'reply':
      return { label: '回复', icon: '💬' }
    case 'mention':
      return { label: '@提及', icon: '📣' }
    case 'audit':
      return { label: '审核通知', icon: '🛡️' }
    default:
      return { label: '通知', icon: '🔔' }
  }
}

function formatTime(value: string) {
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return value
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

useHead({
  title: '我的消息 - BaldSquad',
  meta: [{ name: 'robots', content: 'noindex, nofollow' }]
})
</script>

<template>
  <div>
    <div class="page-head">
      <div class="container">
        <h1 class="page-title">我的消息</h1>
        <p class="page-desc">回复提醒、@ 提及与审核通知（未读 {{ unreadCount }} 条）</p>
      </div>
    </div>

    <div class="container section">
      <div class="filter-bar messages-toolbar">
        <button class="filter-chip" :class="{ active: filter === 'all' }" @click="setFilter('all')">全部消息</button>
        <button class="filter-chip" :class="{ active: filter === 'unread' }" @click="setFilter('unread')">
          未读消息{{ unreadCount ? `（${unreadCount}）` : '' }}
        </button>
        <button class="btn btn-outline btn-sm" :disabled="!unreadCount" @click="markAllRead">全部标为已读</button>
      </div>

      <StateBlock v-if="pending" type="loading" title="正在加载消息…" />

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
              <NuxtLink v-if="item.link" :to="item.link" class="message-link" @click="markRead(item)">查看详情 →</NuxtLink>
              <button v-if="!item.read" @click="markRead(item)">标为已读</button>
              <button @click="remove(item)">删除</button>
            </div>
          </div>
        </div>
        <div v-if="(data.total || 0) > pageSize" class="pagination" style="padding: 12px">
          <button class="btn btn-outline btn-sm" :disabled="page <= 1" @click="page--">上一页</button>
          <span class="muted small">第 {{ page }} 页</span>
          <button class="btn btn-outline btn-sm" :disabled="page * pageSize >= (data.total || 0)" @click="page++">下一页</button>
        </div>
      </div>

      <StateBlock
        v-else
        type="empty"
        icon="🔔"
        :title="filter === 'unread' ? '没有未读消息' : '还没有消息'"
        description="当有人回复你的评论或 @ 你时，会在这里提醒你"
      />
    </div>
  </div>
</template>
