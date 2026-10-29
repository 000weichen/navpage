import { describe, expect, it } from 'vitest'
import type { Group } from '../types'
import { emptyBookmark } from './defaults'
import { searchBookmarks } from './fuzzy'
import { collectTags, filterByTags, matchesTags, normalizeTags, validateTags, visibleTags } from './tags'

function group(bookmarks: { id: string; title: string; url: string; tags?: string[]; description?: string }[]): Group {
  return {
    id: 'g', name: '分组', icon: '', private: false,
    bookmarks: bookmarks.map((b) => ({ ...emptyBookmark(), description: '', ...b, tags: b.tags ?? [] })),
  }
}

describe('tags', () => {
  it('缺失标签视为空数组，并截断、去重', () => {
    expect(normalizeTags(undefined)).toEqual([])
    expect(normalizeTags(null)).toEqual([])
    expect(normalizeTags([' 影视 ', '影视', '', '下载'])).toEqual(['影视', '下载'])
    expect(normalizeTags(['一二三四五六七八九十一二三四五六七八'])).toEqual(['一二三四五六七八九十一二三四五六'])
    expect(normalizeTags(['1', '2', '3', '4', '5', '6', '7', '8', '9'])).toHaveLength(8)
  })

  it('校验长度和数量', () => {
    expect(validateTags(['代码', '文档'])).toBeUndefined()
    expect(validateTags(['一二三四五六七八九十一二三四五六七八'])).toMatch(/16/)
    expect(validateTags(['1', '2', '3', '4', '5', '6', '7', '8', '9'])).toMatch(/8/)
  })

  it('多标签为包含任一，并与搜索取交集', () => {
    const groups = [
      group([
        { id: 'media', title: 'Jellyfin', url: 'https://jellyfin.example.com', tags: ['影视', '家庭'] },
        { id: 'dl', title: 'qBittorrent', url: 'https://dl.example.com', tags: ['下载'] },
        { id: 'both', title: 'NAS', url: 'https://nas.example.com', tags: ['影视', '下载'], description: '文件' },
      ]),
    ]
    expect(filterByTags(groups, []).flatMap((g) => g.bookmarks.map((b) => b.id))).toEqual(['media', 'dl', 'both'])
    expect(filterByTags(groups, ['下载']).flatMap((g) => g.bookmarks.map((b) => b.id))).toEqual(['dl', 'both'])
    expect(filterByTags(groups, ['影视', '下载']).flatMap((g) => g.bookmarks.map((b) => b.id)).sort()).toEqual(['both', 'dl', 'media'])
    expect(matchesTags({ tags: ['影视'] }, ['下载'])).toBe(false)
    expect(Object.fromEntries(collectTags(groups).map((item) => [item.tag, item.count]))).toEqual({ 影视: 2, 下载: 2, 家庭: 1 })
    expect(groups[0].bookmarks).toHaveLength(3)

    expect(searchBookmarks(groups, '下载').map((hit) => hit.bookmark.id).sort()).toEqual(['both', 'dl'])
    expect(searchBookmarks(groups, 'jelly', 20, ['下载'])).toEqual([])
    expect(searchBookmarks(groups, 'nas', 20, ['影视']).map((hit) => hit.bookmark.id)).toEqual(['both'])
    expect(searchBookmarks(groups, '文件', 20, ['下载']).map((hit) => hit.bookmark.id)).toEqual(['both'])
  })

  it('已选标签始终露在 +N 外面，包括刷新后恢复的筛选', () => {
    const tags = Array.from({ length: 12 }, (_, i) => ({ tag: `标签${i}`, count: 12 - i }))
    // 与 localStorage 恢复后的 tagFilter 相同：两个低用量标签
    const saved = ['标签11', '标签10']
    const visible = visibleTags(tags, saved, 8, false)
    const names = visible.map((item) => item.tag)
    expect(names.slice(0, 2)).toEqual(saved)
    expect(names).toEqual(['标签11', '标签10', ...tags.slice(0, 8).map((item) => item.tag)])
    const hidden = tags.map((item) => item.tag).filter((tag) => !names.includes(tag))
    expect(hidden).toEqual(['标签8', '标签9'])

    // 已选本来就在前 8 个时，不额外撑开，未选的仍收进 +N
    expect(visibleTags(tags, ['标签0'], 8, false).map((item) => item.tag)).toEqual(
      tags.slice(0, 8).map((item) => item.tag),
    )
    // 标签不够折叠时，已选仍然置顶
    expect(visibleTags(tags.slice(0, 5), ['标签4', '标签2'], 8, false).map((item) => item.tag)).toEqual([
      '标签4', '标签2', '标签0', '标签1', '标签3',
    ])
    // 展开后全部可见，已选仍排在最前
    const expanded = visibleTags(tags, saved, 8, true).map((item) => item.tag)
    expect(expanded).toHaveLength(12)
    expect(expanded.slice(0, 2)).toEqual(saved)
    // 书签已删、筛选还在时，选中项仍显示，方便用户看到并清除
    const stale = visibleTags(tags, ['已删除'], 8, false)
    expect(stale[0]).toEqual({ tag: '已删除', count: 0 })
    expect(stale.map((item) => item.tag)).toContain('已删除')
  })
})
