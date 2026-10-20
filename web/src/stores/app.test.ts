import { beforeEach, describe, expect, it, vi } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'
import { mount } from '@vue/test-utils'
import { nextTick } from 'vue'
import type { Bookmark, Bootstrap, Group } from '../types'
import { defaultSettings, emptyBookmark } from '../utils/defaults'

vi.mock('../api', () => ({
  api: {
    bootstrap: vi.fn(),
    reorderBookmarks: vi.fn(() => Promise.resolve()),
    reorderGroups: vi.fn(() => Promise.resolve({ ids: [] })),
    moveBookmark: vi.fn(() => Promise.resolve()),
    updateSettings: vi.fn(() => Promise.resolve()),
    status: vi.fn(() => Promise.resolve({})),
    deleteBookmarks: vi.fn((ids: string[]) => Promise.resolve({ deleted: ids.length })),
    deleteBookmarksOnUnload: vi.fn(),
    patchBookmarks: vi.fn((ids: string[]) => Promise.resolve({ updated: ids.length })),
    moveBookmarks: vi.fn((ids: string[]) => Promise.resolve({ moved: ids.length })),
  },
  ApiError: class extends Error {},
}))

import { api } from '../api'
import { SIDEBAR_AUTO_COLLAPSE, UNDO_MS, useAppStore } from './app'
import { useUiStore } from './ui'
import Sidebar from '../components/Sidebar.vue'

const bm = (id: string): Bookmark => ({ ...emptyBookmark(), id, title: id, url: `https://${id}.com` })
const groups = (): Group[] => [
  { id: 'g1', name: '常用', icon: '⭐', private: false, bookmarks: [bm('a'), bm('b'), bm('c')] },
  { id: 'g2', name: '开发', icon: 'lucide:code', private: false, bookmarks: [bm('x')] },
]
const boot = (admin: boolean): Bootstrap => ({
  admin, docker: false, version: 'test', data: { version: 1, settings: defaultSettings(), groups: groups() },
})

describe('app store', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    localStorage.clear()
    vi.clearAllMocks()
    // 每次返回新对象，模拟真实的网络请求
    vi.mocked(api.bootstrap).mockImplementation(() => Promise.resolve(boot(true)))
  })

  it('加载数据并切换分组', async () => {
    const s = useAppStore()
    await s.load()
    expect(s.loading).toBe(false)
    expect(s.admin).toBe(true)
    expect(s.activeGroup?.id).toBe('g1')
    const seq = s.scrollRequest.seq
    s.selectGroup('g2')
    expect(s.activeGroup?.id).toBe('g2')
    // 点击分组会请求页面滚动到该分组
    expect(s.scrollRequest).toEqual({ id: 'g2', seq: seq + 1 })
    // 滚动同步高亮时不再触发滚动
    s.selectGroup('g1', false)
    expect(s.activeGroup?.id).toBe('g1')
    expect(s.scrollRequest.seq).toBe(seq + 1)
    s.selectGroup('missing', false)
    expect(s.activeGroup?.id).toBe('g1')
  })

  it('使用页面内嵌的首屏数据，不发请求', async () => {
    const s = useAppStore()
    await s.load(false, boot(false))
    expect(api.bootstrap).not.toHaveBeenCalled()
    expect(s.loading).toBe(false)
    expect(s.groups).toHaveLength(2)
    expect(s.admin).toBe(false)
  })

  it('加载失败时记录错误', async () => {
    vi.mocked(api.bootstrap).mockRejectedValueOnce(new Error('网络错误'))
    const s = useAppStore()
    await s.load()
    expect(s.loadError).toBe('网络错误')
  })

  it('保存排序与跨组移动', async () => {
    const s = useAppStore()
    await s.load()
    const g1 = s.findGroup('g1')!
    g1.bookmarks.reverse()
    await s.persistBookmarkOrder('g1')
    expect(api.reorderBookmarks).toHaveBeenCalledWith('g1', ['c', 'b', 'a'])

    await s.moveBookmark(g1.bookmarks[0], 'g2', 0)
    expect(s.findGroup('g1')!.bookmarks.map((b) => b.id)).toEqual(['b', 'a'])
    expect(s.findGroup('g2')!.bookmarks.map((b) => b.id)).toEqual(['c', 'x'])
    expect(api.moveBookmark).toHaveBeenCalledWith('c', 'g2', 0)
  })

  it('移动失败时重新加载', async () => {
    const s = useAppStore()
    await s.load()
    vi.mocked(api.moveBookmark).mockRejectedValueOnce(new Error('boom'))
    await expect(s.moveBookmark(s.findGroup('g1')!.bookmarks[0], 'g2')).rejects.toThrow('boom')
    expect(s.findGroup('g1')!.bookmarks).toHaveLength(3)
  })

  it('设置修改后自动保存，加载远端数据时不保存', async () => {
    vi.useFakeTimers()
    const s = useAppStore()
    await s.load()
    await nextTick()
    vi.advanceTimersByTime(1000)
    expect(api.updateSettings).not.toHaveBeenCalled()
    s.settings.theme.radius = 20
    await nextTick()
    vi.advanceTimersByTime(600)
    expect(api.updateSettings).toHaveBeenCalledTimes(1)
    vi.useRealTimers()
  })

  it('编辑模式下批量选择与立即删除', async () => {
    const s = useAppStore()
    await s.load()
    s.editMode = true
    s.toggleSelected('a')
    s.toggleSelected('x')
    s.toggleSelected('b')
    s.toggleSelected('b')
    expect([...s.selected].sort()).toEqual(['a', 'x'])

    const n = await s.deleteBookmarks(['a', 'x'])
    expect(n).toBe(2)
    expect(api.deleteBookmarks).toHaveBeenCalledWith(['a', 'x'])
    expect(s.groups[0].bookmarks.map((b) => b.id)).toEqual(['b', 'c'])
    expect(s.groups[1].bookmarks).toHaveLength(0)
    expect(s.selected.size).toBe(0)

    // 退出编辑模式清空选择
    s.toggleSelected('b')
    s.editMode = false
    await nextTick()
    expect(s.selected.size).toBe(0)
  })

  it('删除可撤销：到时才提交，撤销后回到原位', async () => {
    vi.useFakeTimers()
    const s = useAppStore()
    await s.load()
    const ui = useUiStore()

    expect(s.removeBookmarks(['b', 'x'])).toBe(2)
    expect(s.groups[0].bookmarks.map((b) => b.id)).toEqual(['a', 'c'])
    expect(api.deleteBookmarks).not.toHaveBeenCalled()
    const t = ui.toasts.at(-1)!
    expect(t.message).toBe('已删除 2 个书签')
    expect(t.action?.label).toBe('撤销')

    // 撤销期间重新加载，被删除的书签不能“复活”
    await s.load(true)
    expect(s.groups[0].bookmarks.map((b) => b.id)).toEqual(['a', 'c'])

    t.action!.run()
    await vi.advanceTimersByTimeAsync(0)
    expect(s.groups[0].bookmarks.map((b) => b.id)).toEqual(['a', 'b', 'c'])
    expect(s.groups[1].bookmarks.map((b) => b.id)).toEqual(['x'])
    expect(api.deleteBookmarks).not.toHaveBeenCalled()

    // 不撤销：UNDO_MS 后提交
    s.removeBookmarks(['a'])
    await vi.advanceTimersByTimeAsync(UNDO_MS + 10)
    expect(api.deleteBookmarks).toHaveBeenCalledWith(['a'])

    // 连续删除：上一批立即提交，只有最新一批可以撤销
    s.removeBookmarks(['b'])
    s.removeBookmarks(['c'])
    await nextTick()
    expect(api.deleteBookmarks).toHaveBeenLastCalledWith(['b'])
    s.undoRemove()
    await vi.advanceTimersByTimeAsync(0)
    expect(s.groups[0].bookmarks.map((b) => b.id)).toEqual(['c'])
    vi.useRealTimers()
  })

  it('页面关闭时提交待撤销的删除', async () => {
    const s = useAppStore()
    await s.load()
    s.removeBookmarks(['a'])
    s.flushPendingDelete()
    expect(api.deleteBookmarksOnUnload).toHaveBeenCalledWith(['a'])
    // 已提交的不能再撤销
    await s.undoRemove()
    expect(s.groups[0].bookmarks.map((b) => b.id)).toEqual(['b', 'c'])
  })

  it('批量设置与批量移动', async () => {
    const s = useAppStore()
    await s.load()
    await s.patchBookmarks(['a', 'x'], { private: true })
    expect(api.patchBookmarks).toHaveBeenCalledWith(['a', 'x'], { private: true })
    expect(s.findGroup('g1')!.bookmarks[0].private).toBe(true)
    expect(s.findGroup('g2')!.bookmarks[0].private).toBe(true)

    // x 已在目标分组中不动，其余按页面顺序追加
    expect(await s.moveBookmarks(['c', 'a', 'x'], 'g2')).toBe(2)
    expect(api.moveBookmarks).toHaveBeenCalledWith(['c', 'a', 'x'], 'g2')
    expect(s.findGroup('g1')!.bookmarks.map((b) => b.id)).toEqual(['b'])
    expect(s.findGroup('g2')!.bookmarks.map((b) => b.id)).toEqual(['x', 'a', 'c'])

    // 失败时重新加载恢复服务端数据
    vi.mocked(api.moveBookmarks).mockRejectedValueOnce(new Error('boom'))
    await expect(s.moveBookmarks(['b'], 'g2')).rejects.toThrow('boom')
    expect(s.findGroup('g1')!.bookmarks).toHaveLength(3)
  })

  it('分组少时侧边栏默认收起，手动切换后记住', async () => {
    const s = useAppStore()
    expect(s.sidebarCollapsed).toBe(false) // 还没有分组
    await s.load()
    expect(s.groups.length).toBeLessThanOrEqual(SIDEBAR_AUTO_COLLAPSE)
    expect(s.sidebarCollapsed).toBe(true)
    s.toggleSidebar()
    expect(s.sidebarCollapsed).toBe(false)
    expect(localStorage.getItem('np.sidebar')).toBe('0')
    s.toggleSidebar()
    expect(localStorage.getItem('np.sidebar')).toBe('1')
  })

  it('访客修改设置不会保存', async () => {
    vi.mocked(api.bootstrap).mockImplementation(() => Promise.resolve(boot(false)))
    vi.useFakeTimers()
    const s = useAppStore()
    await s.load()
    s.settings.theme.radius = 3
    await nextTick()
    vi.advanceTimersByTime(600)
    expect(api.updateSettings).not.toHaveBeenCalled()
    expect(s.editMode).toBe(false)
    vi.useRealTimers()
  })
})

describe('Sidebar', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    localStorage.clear()
    vi.mocked(api.bootstrap).mockResolvedValue(boot(false))
  })

  it('点击分组切换当前分组', async () => {
    const s = useAppStore()
    await s.load()
    const w = mount(Sidebar)
    const items = w.findAll('.list button.item')
    expect(items.map((b) => b.attributes('title'))).toEqual(['常用', '开发'])
    expect(items[0].attributes('aria-current')).toBe('page')
    await items[1].trigger('click')
    expect(s.activeGroup?.id).toBe('g2')
    expect(w.findAll('.list button.item')[1].attributes('aria-current')).toBe('page')
    w.unmount()
  })

  it('侧边栏的分组位置、形状和透明样式', async () => {
    const s = useAppStore()
    await s.load()
    const w = mount(Sidebar)
    const aside = () => w.get('aside.sidebar').classes()
    expect(aside()).toContain('align-top')
    expect(aside()).not.toContain('docked')
    s.settings.theme.sidebarAlign = 'bottom'
    s.settings.theme.sidebarLayout = 'docked'
    s.settings.theme.sidebarStyle = 'transparent'
    await nextTick()
    expect(aside()).toEqual(expect.arrayContaining(['align-bottom', 'docked', 'see-through']))
    expect(aside()).not.toContain('align-top')
    w.unmount()
  })
})

describe('首屏数据', () => {
  it('读取并移除 index.html 中嵌入的数据', async () => {
    const { takeEmbeddedBootstrap } = await import('./app')
    const el = document.createElement('script')
    el.id = 'np-boot'
    el.type = 'application/json'
    el.textContent = JSON.stringify(boot(true))
    document.head.appendChild(el)
    const bs = takeEmbeddedBootstrap()
    expect(bs?.admin).toBe(true)
    expect(bs?.data.groups).toHaveLength(2)
    expect(document.getElementById('np-boot')).toBeNull()
    expect(takeEmbeddedBootstrap()).toBeNull()

    const bad = document.createElement('script')
    bad.id = 'np-boot'
    bad.type = 'application/json'
    bad.textContent = '{broken'
    document.head.appendChild(bad)
    expect(takeEmbeddedBootstrap()).toBeNull()
  })
})
