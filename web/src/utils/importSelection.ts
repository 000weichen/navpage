import type { Group, ImportFolder } from '../types'

/** 比较地址时忽略末尾斜杠和大小写。 */
export const normUrl = (u: string) => u.trim().replace(/\/+$/, '').toLowerCase()

/** 预览中一个书签的选择键：文件夹下标 + 书签下标。 */
export const itemKey = (fi: number, bi: number) => `${fi}:${bi}`

/** 现有书签的地址集合（外网和内网地址），用于标记“已添加”。 */
export function existingUrls(groups: Group[]): Set<string> {
  const s = new Set<string>()
  for (const g of groups) {
    for (const b of g.bookmarks) {
      if (b.url) s.add(normUrl(b.url))
      if (b.internalUrl) s.add(normUrl(b.internalUrl))
    }
  }
  return s
}

/** 默认勾选：尚未添加过的书签。 */
export function defaultSelection(folders: ImportFolder[], existing: Set<string>): Set<string> {
  const s = new Set<string>()
  folders.forEach((f, fi) =>
    f.bookmarks.forEach((b, bi) => {
      if (!existing.has(normUrl(b.url))) s.add(itemKey(fi, bi))
    }),
  )
  return s
}

/** 按勾选结果生成要导入的文件夹，没有勾选任何书签的文件夹会被去掉。 */
export function pickSelected(folders: ImportFolder[], selected: Set<string>): ImportFolder[] {
  return folders
    .map((f, fi) => ({ name: f.name, bookmarks: f.bookmarks.filter((_, bi) => selected.has(itemKey(fi, bi))) }))
    .filter((f) => f.bookmarks.length > 0)
}
