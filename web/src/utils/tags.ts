import type { Bookmark, Group } from '../types'

/** 与后端 maxBookmarkTags / maxTagRunes 一致。 */
export const MAX_TAGS = 8
export const MAX_TAG_LEN = 16

function tidy(raw: string): string {
  return raw.trim().replace(/\s+/g, ' ')
}

/** 表单校验：超长或超过数量返回错误文案，空白和重复会被忽略。 */
export function validateTags(tags: string[] | null | undefined): string | undefined {
  const seen = new Set<string>()
  let n = 0
  for (const raw of tags ?? []) {
    const tag = tidy(raw)
    if (!tag || seen.has(tag)) continue
    if ([...tag].length > MAX_TAG_LEN) return `单个标签不能超过 ${MAX_TAG_LEN} 个字符`
    seen.add(tag)
    n++
    if (n > MAX_TAGS) return `标签最多 ${MAX_TAGS} 个`
  }
  return undefined
}

/** 规整标签：去空白、去重，并截断到上限。nil 视为空数组。 */
export function normalizeTags(tags: string[] | null | undefined): string[] {
  const out: string[] = []
  const seen = new Set<string>()
  for (const raw of tags ?? []) {
    let tag = tidy(raw)
    if (!tag) continue
    if ([...tag].length > MAX_TAG_LEN) tag = [...tag].slice(0, MAX_TAG_LEN).join('').trim()
    if (!tag || seen.has(tag)) continue
    seen.add(tag)
    out.push(tag)
    if (out.length >= MAX_TAGS) break
  }
  return out
}

/** 多个标签取并集：书签含任一选中标签即命中。未选标签时全部通过。 */
export function matchesTags(bookmark: { tags?: string[] | null }, selected: string[]): boolean {
  if (!selected.length) return true
  const have = new Set(bookmark.tags ?? [])
  return selected.some((tag) => have.has(tag))
}

export interface TagCount {
  tag: string
  count: number
}

/**
 * 标签栏折叠。用量最高的 limit 个默认露出，其余收进 +N。
 * 当前选中的标签始终排在最前、单独显示，不进 +N；标签不多、或已经展开时也同样置顶。
 * 刷新后从本机恢复的筛选走同一条路径。
 */
export function visibleTags(tags: TagCount[], selected: string[], limit = 8, expanded = false): TagCount[] {
  const byTag = new Map(tags.map((item) => [item.tag, item]))
  const all = [...tags]
  for (const tag of selected) {
    if (!byTag.has(tag)) {
      const item = { tag, count: 0 }
      all.push(item)
      byTag.set(tag, item)
    }
  }
  const picked = selected.flatMap((tag) => {
    const item = byTag.get(tag)
    return item ? [item] : []
  })
  const pickedSet = new Set(picked.map((item) => item.tag))
  const pin = (list: TagCount[]) => [...picked, ...list.filter((item) => !pickedSet.has(item.tag))]
  if (expanded || all.length <= limit) return pin(all)
  const shown = new Set(all.slice(0, limit).map((item) => item.tag))
  for (const tag of selected) shown.add(tag)
  return pin(all.filter((item) => shown.has(item.tag)))
}

export function collectTags(groups: Group[]): { tag: string; count: number }[] {
  const counts = new Map<string, number>()
  for (const group of groups) {
    for (const bookmark of group.bookmarks) {
      for (const tag of bookmark.tags ?? []) {
        counts.set(tag, (counts.get(tag) ?? 0) + 1)
      }
    }
  }
  return [...counts.entries()]
    .sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0], 'zh'))
    .map(([tag, count]) => ({ tag, count }))
}

/** 按标签筛选分组。返回新数组，不改原数据。没有命中的分组会被隐藏。 */
export function filterByTags(groups: Group[], selected: string[]): Group[] {
  if (!selected.length) return groups
  return groups
    .map((group) => ({ ...group, bookmarks: group.bookmarks.filter((bookmark) => matchesTags(bookmark, selected)) }))
    .filter((group) => group.bookmarks.length > 0)
}

export function withBookmarkTags(groups: Group[]): Group[] {
  return groups.map((group) => ({
    ...group,
    bookmarks: (group.bookmarks ?? []).map((bookmark) => ({
      ...bookmark,
      tags: Array.isArray(bookmark.tags) ? bookmark.tags : [],
    })),
  }))
}

/** 搜索词是否命中任一标签（供搜索与标签筛选叠加）。 */
export function tagSearchText(bookmark: Pick<Bookmark, 'tags'>): string {
  return (bookmark.tags ?? []).join(' ')
}
