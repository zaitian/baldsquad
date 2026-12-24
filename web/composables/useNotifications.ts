export function useNotifications() {
  const { api } = useApi()
  const { user } = useAuth()
  const unreadCount = useState<number>('notification_unread', () => 0)

  async function refreshUnread() {
    if (!user.value) {
      unreadCount.value = 0
      return 0
    }
    try {
      const res = await api<{ count: number }>('/me/notifications/unread-count')
      unreadCount.value = Number(res.count) || 0
    } catch {
      // Notification badge failures should never interrupt page rendering.
    }
    return unreadCount.value
  }

  function setUnread(count: number) {
    unreadCount.value = Math.max(0, Number(count) || 0)
  }

  return { unreadCount, refreshUnread, setUnread }
}
