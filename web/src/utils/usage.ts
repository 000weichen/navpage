import { ref } from 'vue'
import type { Bookmark, Group } from '../types'
import { readLocal, writeLocal } from './local'

// 书签使用频率，只保存在本设备（localStorage）。分数按时间衰减：两周前的一次点击只算半次。
const KEY = 'np.usage'
const HALF_LIFE = 14 * 24 * 3600 * 1000
const MAX_ENTRIES = 200

export interface UsageEntry {
  /** 上次访问时的衰减分数 */
  s: number
  /** 上次访问时间（毫秒） */
  t: number
}

function load(): Record<string, UsageEntry> {
  try {
    const v = JSON.parse(readLocal(KEY) || '{}')
    return v && typeof v === 'object' ? v : {}
  } catch {
    return {}
  }
}

/** 响应式的使用记录，记录访问后依赖它的计算属性会更新。 */
export const usage = ref<Record<string, UsageEntry>>(load())

export function scoreOf(e: UsageEntry | undefined, now = Date.now()): number {
  if (!e) return 0
  return e.s * Math.pow(0.5, Math.max(0, now - e.t) / HALF_LIFE)
}

export function recordVisit(id: string, now = Date.now()) {
  const next = { ...usage.value, [id]: { s: scoreOf(usage.value[id], now) + 1, t: now } }
  const ids = Object.keys(next)
  if (ids.length > MAX_ENTRIES) {
    ids
      .sort((a, b) => scoreOf(next[a], now) - scoreOf(next[b], now))
      .slice(0, ids.length - MAX_ENTRIES)
      .forEach((k) => delete next[k])
  }
  usage.value = next
  writeLocal(KEY, JSON.stringify(next))
}

/** 从“常用”中移除（清除这个书签的使用记录）。 */
export function forgetVisit(id: string) {
  if (!usage.value[id]) return
  const next = { ...usage.value }
  delete next[id]
  usage.value = next
  writeLocal(KEY, JSON.stringify(next))
}

export interface FrequentItem {
  bookmark: Bookmark
  group: Group
  score: number
}

/** 按使用频率排序的书签，分数低于 minScore 的不算“常用”。 */
export function topBookmarks(
  groups: Group[],
  data: Record<string, UsageEntry>,
  limit = 8,
  minScore = 1.5,
  now = Date.now(),
): FrequentItem[] {
  const out: FrequentItem[] = []
  for (const group of groups) {
    for (const bookmark of group.bookmarks) {
      const score = scoreOf(data[bookmark.id], now)
      if (score >= minScore) out.push({ bookmark, group, score })
    }
  }
  return out.sort((a, b) => b.score - a.score).slice(0, limit)
}
