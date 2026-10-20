// 本设备偏好（localStorage）。隐私模式、禁用存储等情况下读写失败时静默忽略。

export function readLocal(key: string): string {
  try {
    return localStorage.getItem(key) ?? ''
  } catch {
    return ''
  }
}

export function writeLocal(key: string, value: string) {
  try {
    if (value) localStorage.setItem(key, value)
    else localStorage.removeItem(key)
  } catch {
    /* 隐私模式等场景下忽略 */
  }
}
