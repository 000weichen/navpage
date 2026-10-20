import type { Bookmark, Group, StatusResult } from '../types'

// 与后端 internal/scan/naming.go 的 IsJunkTitle 保持一致
const statusTitleRe = /^(?:HTTP\s*)?[1-5]\d{2}\b/
const junkPhraseRe =
  /\b(?:bad request|bad gateway|forbidden|unauthorized|not found|moved permanently|temporary redirect|permanent redirect|service unavailable|gateway time-?out|internal server error|access denied|it works!?)\b|^index of \/|^(?:error|redirect(?:ing)?|loading\.*|untitled|document|home|login|sign in|welcome|default page|test page|vite app|react app)$|^welcome to (?:nginx|openresty|tengine|caddy|apache|iis)|无法访问|访问被拒绝|页面不存在|^(?:登录|首页|错误|加载中\.*)$/i
const hexIdRe = /^[0-9a-f]{12}(?:[0-9a-f]{52})?$/
const addrTitleRe = /^(?:https?:\/\/)?(?:\d{1,3}(?:\.\d{1,3}){3}|\[[0-9a-f:]+\]|localhost)(?::\d{1,5})?\/?$/i
const bareIpv6Re = /^[0-9a-f]*:[0-9a-f:]+$/i

/** 标题是否没有信息量（HTTP 状态页、报错页、容器 ID、裸地址等），不适合作为书签名称。 */
export function isJunkTitle(title: string): boolean {
  const t = title.trim()
  if (!t) return true
  return (
    statusTitleRe.test(t) ||
    junkPhraseRe.test(t) ||
    hexIdRe.test(t.toLowerCase()) ||
    addrTitleRe.test(t) ||
    bareIpv6Re.test(t)
  )
}

export const normUrl = (u: string) => u.trim().replace(/\/+$/, '').toLowerCase()

export interface HealthItem {
  bookmark: Bookmark
  group: Group
}

export interface DuplicateCluster {
  key: string
  /** url：地址完全相同，可以放心删掉多余的；title：名称相同但地址不同，可能是不同设备 */
  reason: 'url' | 'title'
  items: HealthItem[]
}

export interface HealthReport {
  junk: HealthItem[]
  duplicates: DuplicateCluster[]
  offline: (HealthItem & { status: StatusResult })[]
  total: number
}

/** 书签体检：标题异常、重复（同地址 / 同名）、当前离线。 */
export function checkHealth(groups: Group[], status: Record<string, StatusResult> = {}): HealthReport {
  const all: HealthItem[] = groups.flatMap((group) => group.bookmarks.map((bookmark) => ({ bookmark, group })))
  const junk = all.filter((x) => isJunkTitle(x.bookmark.title))

  const duplicates: DuplicateCluster[] = []
  const byUrl = new Map<string, HealthItem[]>()
  for (const x of all) {
    const keys = new Set([x.bookmark.url, x.bookmark.internalUrl].filter(Boolean).map(normUrl))
    keys.forEach((k) => byUrl.set(k, [...(byUrl.get(k) ?? []), x]))
  }
  // 同一组书签可能因外网、内网地址都相同而出现两次，按成员去重
  const seenClusters = new Set<string>()
  const inUrlCluster = new Set<string>()
  for (const [key, items] of byUrl) {
    if (items.length < 2) continue
    const sig = items.map((x) => x.bookmark.id).sort().join()
    if (seenClusters.has(sig)) continue
    seenClusters.add(sig)
    items.forEach((x) => inUrlCluster.add(x.bookmark.id))
    duplicates.push({ key, reason: 'url', items })
  }
  const byTitle = new Map<string, HealthItem[]>()
  for (const x of all) {
    if (isJunkTitle(x.bookmark.title)) continue
    const k = x.bookmark.title.trim().toLowerCase()
    byTitle.set(k, [...(byTitle.get(k) ?? []), x])
  }
  for (const [key, items] of byTitle) {
    // 已经全部出现在同一个地址重复里的，不再重复列出
    if (items.length < 2 || items.every((x) => inUrlCluster.has(x.bookmark.id))) continue
    duplicates.push({ key, reason: 'title', items })
  }

  const offline = all
    .filter((x) => x.bookmark.statusCheck && status[x.bookmark.id] && !status[x.bookmark.id].online)
    .map((x) => ({ ...x, status: status[x.bookmark.id] }))

  return { junk, duplicates, offline, total: junk.length + duplicates.length + offline.length }
}
