export function isValidEmail(value: string): boolean {
  return /^[^\s@]+@[^\s@]+\.[^\s@]{2,}$/.test(value)
}

export interface PasswordStrength {
  score: 0 | 1 | 2 | 3
  label: string
  hint: string
  color: string
}

export function passwordStrength(password: string, locale: 'zh' | 'en' = 'zh'): PasswordStrength {
  const en = locale === 'en'
  if (!password) {
    return {
      score: 0,
      label: '',
      hint: en ? 'At least 6 characters; mix letters and numbers' : '至少 6 个字符，建议混合字母与数字',
      color: '#e5e7eb'
    }
  }
  const hasLetter = /[a-zA-Z]/.test(password)
  const hasDigit = /\d/.test(password)
  const hasSymbol = /[^a-zA-Z0-9]/.test(password)

  let level = 0
  if (password.length >= 6) level++
  if (password.length >= 10) level++
  if (hasLetter && hasDigit) level++
  if (hasSymbol || password.length >= 14) level++

  const score = Math.min(level, 3) as 0 | 1 | 2 | 3
  if (password.length < 6) {
    return {
      score: 0,
      label: en ? 'Too short' : '太短',
      hint: en ? 'Password must be at least 6 characters' : '密码至少需要 6 个字符',
      color: '#dc2626'
    }
  }
  if (score <= 1) {
    return {
      score: 1,
      label: en ? 'Weak' : '弱',
      hint: en ? 'Add letters and numbers, and use 10+ characters' : '建议同时包含字母和数字，长度 10 位以上更安全',
      color: '#d97706'
    }
  }
  if (score === 2) {
    return { score: 2, label: en ? 'Medium' : '中', hint: en ? 'Add more length or symbols to make it stronger' : '再加一些长度或符号会更安全', color: '#2563eb' }
  }
  return { score: 3, label: en ? 'Strong' : '强', hint: en ? 'Great password strength' : '密码强度很好', color: '#16a34a' }
}
