import { describe, expect, it } from 'vitest'
import type { Group, ImportFolder } from '../types'
import { emptyBookmark } from './defaults'
import { defaultSelection, existingUrls, itemKey, pickSelected } from './importSelection'

const folders: ImportFolder[] = [
  { name: '书签栏', bookmarks: [{ title: 'A', url: 'https://a.com/' }, { title: 'B', url: 'https://b.com' }] },
  { name: '工具', bookmarks: [{ title: 'C', url: 'https://c.com' }] },
]

describe('导入选择', () => {
  it('默认不勾选已添加的书签（忽略末尾斜杠和大小写）', () => {
    const groups: Group[] = [
      { id: 'g', name: 'x', icon: '', private: false, bookmarks: [{ ...emptyBookmark(), id: '1', url: 'https://A.com' }] },
    ]
    const sel = defaultSelection(folders, existingUrls(groups))
    expect([...sel].sort()).toEqual([itemKey(0, 1), itemKey(1, 0)])
  })

  it('只保留勾选的书签，去掉空文件夹', () => {
    const picked = pickSelected(folders, new Set([itemKey(0, 1)]))
    expect(picked).toEqual([{ name: '书签栏', bookmarks: [{ title: 'B', url: 'https://b.com' }] }])
  })
})
