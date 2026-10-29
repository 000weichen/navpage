import type { Bookmark, Group } from '../types'
import { hostOf } from './network'
import { pinyinVariants } from './pinyin'
import { matchesTags } from './tags'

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

const asciiOnly = /^[\x20-\x7e]+$/

/** 文本及其拼音（全拼、首字母）中的最高分；只有输入是纯字母数字时才匹配拼音。 */
export function textScore(query: string, text: string): number {
  let best = fuzzyScore(query, text)
  if (asciiOnly.test(query)) {
    const q = query.replace(/\s+/g, '')
    for (const v of pinyinVariants(text)) best = Math.max(best, fuzzyScore(q, v) * 0.9)
  }
  return best
}

/** 分组名的匹配分（支持拼音）。 */
export const groupScore = textScore

/**
 * 在所有分组的书签中搜索：标题（含拼音）权重最高，其次是标签、外网 / 内网域名和描述。
 * tags 非空时只保留包含任一标签的书签，与关键词取交集。
 */
export function searchBookmarks(groups: Group[], query: string, limit = 20, tags: string[] = []): SearchHit[] {
  const q = query.trim()
  if (!q) return []
  const hits: SearchHit[] = []
  for (const group of groups) {
    for (const bookmark of group.bookmarks) {
      if (!matchesTags(bookmark, tags)) continue
      const scores = [
        textScore(q, bookmark.title),
        ...(bookmark.tags ?? []).map((tag) => textScore(q, tag) * 0.85),
        fuzzyScore(q, hostOf(bookmark.url)) * 0.8,
        fuzzyScore(q, hostOf(bookmark.internalUrl)) * 0.7,
        fuzzyScore(q, bookmark.description) * 0.6,
      ]
      const best = Math.max(...scores)
      if (best > 0) hits.push({ bookmark, group, score: best })
    }
  }
  return hits.sort((a, b) => b.score - a.score).slice(0, limit)
}
