import type { Bookmark, Group } from '../types'
import { hostOf } from './network'

/**
 * 模糊匹配评分：连续子串得分最高，其次按子序列匹配（连续字符、词首加分）。
 * 不匹配返回 -1。
 */
export function fuzzyScore(query: string, text: string): number {
  const q = query.trim().toLowerCase()
  const t = text.toLowerCase()
  if (!q) return 0
  if (!t) return -1
  const idx = t.indexOf(q)
  if (idx >= 0) {
    // 越靠前、越接近完整匹配，分数越高
    return 1000 - idx * 5 - (t.length - q.length)
  }
  let score = 0
  let ti = 0
  let streak = 0
  for (const ch of q) {
    if (ch === ' ') continue
    const found = t.indexOf(ch, ti)
    if (found < 0) return -1
    const wordStart = found === 0 || /[\s\-_./]/.test(t[found - 1])
    streak = found === ti ? streak + 1 : 0
    score += 10 + streak * 5 + (wordStart ? 8 : 0) - Math.min(found - ti, 10)
    ti = found + 1
  }
  return Math.max(1, Math.min(score, 499))
}

export interface SearchHit {
  bookmark: Bookmark
  group: Group
  score: number
}

/** 在所有分组的书签中搜索：标题权重最高，其次是域名和描述。 */
export function searchBookmarks(groups: Group[], query: string, limit = 20): SearchHit[] {
  const q = query.trim()
  if (!q) return []
  const hits: SearchHit[] = []
  for (const group of groups) {
    for (const bookmark of group.bookmarks) {
      const scores = [
        fuzzyScore(q, bookmark.title),
        fuzzyScore(q, hostOf(bookmark.url || bookmark.internalUrl)) * 0.8,
        fuzzyScore(q, bookmark.description) * 0.6,
      ]
      const best = Math.max(...scores)
      if (best > 0) hits.push({ bookmark, group, score: best })
    }
  }
  return hits.sort((a, b) => b.score - a.score).slice(0, limit)
}
