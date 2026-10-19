import type { Bookmark, NetworkMode } from '../types'

function ipv4(host: string): number[] | null {
  const m = /^(\d{1,3})\.(\d{1,3})\.(\d{1,3})\.(\d{1,3})$/.exec(host)
  if (!m) return null
  const parts = m.slice(1).map(Number)
  return parts.every((n) => n <= 255) ? parts : null
}

/** 判断主机名是否为内网地址（私有 IP、localhost、.local/.lan 等，或用户自定义的内网域名）。 */
export function isPrivateHost(hostname: string, extra: string[] = []): boolean {
  const h = hostname.toLowerCase().replace(/^\[|\]$/g, '').replace(/\.$/, '')
  if (!h) return false
  for (const e of extra) {
    const x = e.toLowerCase().trim()
    if (!x) continue
    if (x.startsWith('*.') ? h.endsWith(x.slice(1)) : h === x) return true
  }
  const ip = ipv4(h)
  if (ip) {
    const [a, b] = ip
    return (
      a === 10 || a === 127 ||
      (a === 172 && b >= 16 && b <= 31) ||
      (a === 192 && b === 168) ||
      (a === 169 && b === 254) ||
      (a === 100 && b >= 64 && b <= 127) // CGNAT / Tailscale
    )
  }
  if (h.includes(':')) {
    // IPv6：回环、ULA(fc00::/7)、链路本地(fe80::/10)
    return h === '::1' || /^f[cd][0-9a-f]{2}:/.test(h) || /^fe[89ab][0-9a-f]:/.test(h)
  }
  if (h === 'localhost' || !h.includes('.')) return true
  return ['.local', '.lan', '.home', '.internal', '.localdomain', '.home.arpa', '.localhost'].some((s) => h.endsWith(s))
}

/** 根据网络模式和当前访问地址决定是否使用内网地址。 */
export function resolveUseInternal(mode: NetworkMode, hostname: string, extra: string[] = []): boolean {
  if (mode === 'internal') return true
  if (mode === 'external') return false
  return isPrivateHost(hostname, extra)
}

/** 选择书签实际打开的地址：内网模式优先内网地址，任一为空时回退到另一个。 */
export function pickUrl(b: Pick<Bookmark, 'url' | 'internalUrl'>, useInternal: boolean): string {
  if (useInternal && b.internalUrl) return b.internalUrl
  return b.url || b.internalUrl
}

export function hostOf(url: string): string {
  try {
    return new URL(url).host
  } catch {
    return url
  }
}
