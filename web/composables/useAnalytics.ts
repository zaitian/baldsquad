const VISITOR_COOKIE = 'bs_vid'

export function useAnalytics() {
  const { api } = useApi()
  const visitorCookie = useCookie<string | null>(VISITOR_COOKIE, {
    maxAge: 60 * 60 * 24 * 365,
    sameSite: 'lax',
    path: '/'
  })

  function getVisitorId(): string {
    if (visitorCookie.value) return visitorCookie.value
    const id = import.meta.client
      ? (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function'
          ? crypto.randomUUID()
          : `${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 10)}`)
      : `ssr-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 10)}`
    visitorCookie.value = id
    return id
  }

  function postEvent(path: string, body: Record<string, any>) {
    if (!import.meta.client) return
    api(path, { method: 'POST', body: { ...body, visitor_id: getVisitorId() } }).catch(() => {
      // 埋点失败不影响主流程
    })
  }

  function trackPageView(path: string) {
    if (!path || path.startsWith('/api/')) return
    postEvent('/analytics/pageview', { path })
  }

  function trackDwell(chapterId: number, durationMs: number) {
    if (!chapterId || durationMs < 1000) return
    postEvent('/analytics/dwell', { chapter_id: chapterId, duration_ms: Math.round(durationMs) })
  }

  function trackQuizStart(chapterId: number) {
    if (!chapterId) return
    postEvent('/analytics/quiz-start', { chapter_id: chapterId })
  }

  return { getVisitorId, trackPageView, trackDwell, trackQuizStart }
}
