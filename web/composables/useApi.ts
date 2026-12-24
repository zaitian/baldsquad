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
