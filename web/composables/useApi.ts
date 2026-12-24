export interface ApiError {
  data?: { error?: string }
  statusMessage?: string
  message?: string
}

export function useApi() {
  const config = useRuntimeConfig()
  const token = useCookie<string | null>('bs_token')

  const api = <T = any>(path: string, options: Record<string, any> = {}) => {
    const headers: Record<string, string> = { ...(options.headers || {}) }
    if (token.value) {
      headers.Authorization = `Bearer ${token.value}`
    }
    return $fetch<T>(path, {
      baseURL: config.public.apiBase,
      ...options,
      headers
    })
  }

  return { api }
}

export function getErrorMessage(err: unknown, fallback = '操作失败，请稍后再试'): string {
  const e = err as ApiError
  return e?.data?.error || e?.statusMessage || e?.message || fallback
}

// pageError converts an API failure into a Nuxt error so SSR pages return the
// real HTTP status code (e.g. 404 for missing courses/chapters) instead of 200.
export function pageError(err: unknown, fallbackMessage = '页面不存在或暂时不可用') {
  const e = err as ApiError & { statusCode?: number; status?: number }
  const rawStatus = Number(e?.statusCode || e?.status || 500)
  const statusCode = Number.isFinite(rawStatus) && rawStatus >= 400 ? rawStatus : 500
  const statusMessage = e?.data?.error || (statusCode === 404 ? '页面不存在' : fallbackMessage)
  return createError({ statusCode, statusMessage, fatal: true })
}
