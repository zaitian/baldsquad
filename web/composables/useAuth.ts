export interface AuthUser {
  id: number
  username: string
  email?: string
  avatar?: string
  role: string
  must_change_password?: boolean
  created_at?: string
}

export function useAuth() {
  const token = useCookie<string | null>('bs_token', {
    maxAge: 60 * 60 * 24 * 7,
    sameSite: 'lax',
    path: '/'
  })
  const user = useState<AuthUser | null>('auth_user', () => null)
  const { api } = useApi()

  async function fetchMe(force = false) {
    if (!token.value) {
      user.value = null
      return null
    }
    if (user.value && !force) return user.value
    try {
      user.value = await api<AuthUser>('/auth/me')
    } catch {
      token.value = null
      user.value = null
    }
    return user.value
  }

  async function login(account: string, password: string) {
    const res = await api<any>('/auth/login', { method: 'POST', body: { account, password } })
    token.value = res.token
    user.value = res.user
    return res.user as AuthUser
  }

  async function register(payload: { username: string; email?: string; password: string }) {
    const res = await api<any>('/auth/register', { method: 'POST', body: payload })
    token.value = res.token
    user.value = res.user
    return res.user as AuthUser
  }

  async function logout() {
    if (token.value) {
      try {
        await api('/auth/logout', { method: 'POST' })
      } catch {
        // Clearing local credentials is enough even if the server call fails.
      }
    }
    token.value = null
    user.value = null
  }

  async function changePassword(oldPassword: string, newPassword: string) {
    const res = await api<any>('/auth/password', {
      method: 'POST',
      body: { old_password: oldPassword, new_password: newPassword }
    })
    token.value = res.token
    user.value = res.user
    return res.user as AuthUser
  }

  const isLoggedIn = computed(() => !!token.value && !!user.value)
  const isAdmin = computed(() => user.value?.role === 'admin')
  const isTeacher = computed(() => user.value?.role === 'teacher' || user.value?.role === 'assistant')
  const isStaff = computed(() => isAdmin.value || isTeacher.value)

  return { token, user, fetchMe, login, register, logout, changePassword, isLoggedIn, isAdmin, isTeacher, isStaff }
}
