import { defineStore } from 'pinia'
import { computed, nextTick, ref, watch } from 'vue'
import { api } from '../api'
import type {
  Bookmark, BookmarkInput, BookmarkPatch, Bootstrap, Group, GroupInput, NetworkMode, Settings, StatusResult,
} from '../types'
import { defaultSettings } from '../utils/defaults'
import { readLocal, writeLocal } from '../utils/local'
import { withBookmarkTags } from '../utils/tags'
import { pickUrl, resolveUseInternal } from '../utils/network'
import { errMsg, useUiStore } from './ui'

/** 删除后可撤销的时间（毫秒），到时才真正提交到服务端。 */
export const UNDO_MS = 6000

/** 分组不多于这个数量、且用户没有手动展开或收起过时，侧边栏默认收起为图标栏。 */
export const SIDEBAR_AUTO_COLLAPSE = 3

/** 读取服务端嵌入 index.html 的首屏数据（只用一次，之后的刷新走接口）。 */
export function takeEmbeddedBootstrap(): Bootstrap | null {
  const el = typeof document !== 'undefined' ? document.getElementById('np-boot') : null
  if (!el) return null
  el.remove()
  try {
    const bs = JSON.parse(el.textContent || '') as Bootstrap
    return bs?.data?.settings ? bs : null
  } catch {
    return null
  }
}

export const useAppStore = defineStore('app', () => {
  const loading = ref(true)
  const loadError = ref('')
  const admin = ref(false)
  const docker = ref(false)
  const version = ref('')
  const settings = ref<Settings>(defaultSettings())
  const groups = ref<Group[]>([])
  // 当前高亮的分组：点击侧边栏或滚动页面时更新
  const activeGroupId = ref('')
  // 请求页面滚动到某个分组（seq 递增以便重复点击同一分组也能触发）
  const scrollRequest = ref({ id: '', seq: 0 })
  // 编辑模式：拖拽排序、点击书签编辑、勾选书签做批量操作
  const editMode = ref(false)
  const selected = ref(new Set<string>())
  const status = ref<Record<string, StatusResult>>({})
  const networkOverride = ref<NetworkMode | ''>(readLocal('np.network') as NetworkMode | '')
  // 正在拖拽的书签所在分组 ID，空字符串表示没有拖拽
  const dragSource = ref('')
  // '1' 收起、'0' 展开、'' 未手动设置（按分组数量自动决定）
  const sidebarPref = ref(readLocal('np.sidebar'))
  // 标签筛选记在本设备，刷新后仍然生效；多个标签为「包含任一」，并与搜索取交集
  const tagFilter = ref<string[]>(readTagFilter())
  const sidebarCollapsed = computed(() =>
    sidebarPref.value ? sidebarPref.value === '1' : groups.value.length > 0 && groups.value.length <= SIDEBAR_AUTO_COLLAPSE,
  )

  // 加载远端数据时不触发设置自动保存
  let applyingRemote = false

  const activeGroup = computed<Group | null>(
    () => groups.value.find((g) => g.id === activeGroupId.value) ?? groups.value[0] ?? null,
  )
  const networkMode = computed<NetworkMode>(() => networkOverride.value || settings.value.network.mode)
  const useInternal = computed(() =>
    resolveUseInternal(networkMode.value, location.hostname, settings.value.network.internalHosts),
  )

  function hrefOf(b: Bookmark): string {
    return pickUrl(b, useInternal.value)
  }

  function findGroup(id: string): Group | undefined {
    return groups.value.find((g) => g.id === id)
  }

  function groupOf(bookmarkId: string): Group | undefined {
    return groups.value.find((g) => g.bookmarks.some((b) => b.id === bookmarkId))
  }

  async function apply(bs: Bootstrap) {
    applyingRemote = true
    try {
      admin.value = bs.admin
      docker.value = bs.docker
      version.value = bs.version
      settings.value = bs.data.settings
      // 等待撤销期间的删除还没提交到服务端，重新加载时不能让它们“复活”
      const hidden = pendingIds()
      const tagged = withBookmarkTags(bs.data.groups)
      groups.value = hidden.size
        ? tagged.map((g) => ({ ...g, bookmarks: g.bookmarks.filter((b) => !hidden.has(b.id)) }))
        : tagged
      if (!bs.admin) editMode.value = false
      document.title = bs.data.settings.title
      await nextTick()
    } finally {
      applyingRemote = false
    }
  }

  /** 加载数据。传入 embedded（index.html 里的首屏数据）时直接使用，不发请求。 */
  async function load(quiet = false, embedded: Bootstrap | null = null) {
    if (!quiet) {
      loading.value = !embedded
      loadError.value = ''
    }
    try {
      await apply(embedded ?? (await api.bootstrap()))
    } catch (e) {
      if (quiet) throw e
      loadError.value = errMsg(e)
    } finally {
      loading.value = false
    }
    if (admin.value) void refreshStatus()
  }

  /** 高亮分组；scroll 为 true 时同时让页面滚动到该分组。 */
  function selectGroup(id: string, scroll = true) {
    activeGroupId.value = id
    if (scroll) scrollRequest.value = { id, seq: scrollRequest.value.seq + 1 }
  }

  async function login(password: string) {
    await api.login(password)
    await load(true)
  }

  async function logout() {
    flushPendingDelete()
    await api.logout()
    editMode.value = false
    status.value = {}
    await load(true)
  }

  // ---- 设置：修改后防抖保存 ----
  let saveTimer: ReturnType<typeof setTimeout> | undefined
  watch(
    settings,
    () => {
      if (applyingRemote || !admin.value) return
      document.title = settings.value.title
      clearTimeout(saveTimer)
      saveTimer = setTimeout(saveSettings, 500)
    },
    { deep: true },
  )

  async function saveSettings() {
    try {
      await api.updateSettings(settings.value)
    } catch (e) {
      useUiStore().toast('设置保存失败：' + errMsg(e), 'error')
    }
  }

  // ---- 分组 ----
  async function createGroup(input: GroupInput) {
    const g = await api.createGroup(input)
    groups.value.push({ ...g, bookmarks: g.bookmarks ?? [] })
    return g
  }

  async function updateGroup(id: string, input: GroupInput) {
    const g = await api.updateGroup(id, input)
    const local = findGroup(id)
    if (local) Object.assign(local, { name: g.name, icon: g.icon, private: g.private })
  }

  async function deleteGroup(id: string) {
    await api.deleteGroup(id)
    groups.value = groups.value.filter((g) => g.id !== id)
    if (activeGroupId.value === id) selectGroup(groups.value[0]?.id ?? '', false)
  }

  /** 把当前本地分组顺序保存到后端（拖拽后调用）。 */
  async function persistGroupOrder() {
    try {
      await api.reorderGroups(groups.value.map((g) => g.id))
    } catch (e) {
      await load(true)
      throw e
    }
  }

  // ---- 书签 ----
  async function createBookmark(groupId: string, input: BookmarkInput) {
    const b = await api.createBookmark(groupId, input)
    findGroup(groupId)?.bookmarks.push(b)
    scheduleIconRefresh([b])
    return b
  }

  async function updateBookmark(id: string, input: BookmarkInput, targetGroupId?: string) {
    const b = await api.updateBookmark(id, input)
    const g = groupOf(id)
    if (g) {
      const i = g.bookmarks.findIndex((x) => x.id === id)
      g.bookmarks.splice(i, 1, b)
    }
    if (targetGroupId && g && g.id !== targetGroupId) await moveBookmark(b, targetGroupId)
    scheduleIconRefresh([b])
    return b
  }

  // ---- 批量选择（编辑模式下勾选书签） ----
  function toggleSelected(id: string, on = !selected.value.has(id)) {
    if (on) selected.value.add(id)
    else selected.value.delete(id)
  }

  // 退出编辑模式时清空选择
  watch(editMode, (on) => {
    if (!on) selected.value.clear()
  })

  /** 立即删除书签（一次请求），并从本地数据和选择中移除。 */
  async function deleteBookmarks(ids: string[]) {
    const res = await api.deleteBookmarks(ids)
    const del = new Set(ids)
    for (const g of groups.value) g.bookmarks = g.bookmarks.filter((b) => !del.has(b.id))
    ids.forEach((id) => selected.value.delete(id))
    return res.deleted
  }

  // ---- 可撤销的删除：先从页面移除，UNDO_MS 后才提交；期间可以撤销 ----
  interface Removed {
    groupId: string
    index: number
    bookmark: Bookmark
  }
  let pending: { items: Removed[]; timer: ReturnType<typeof setTimeout> } | null = null

  function pendingIds(): Set<string> {
    return new Set(pending?.items.map((x) => x.bookmark.id) ?? [])
  }

  async function commitPending() {
    const p = pending
    if (!p) return
    pending = null
    clearTimeout(p.timer)
    try {
      await api.deleteBookmarks(p.items.map((x) => x.bookmark.id))
    } catch (e) {
      useUiStore().toast('删除失败：' + errMsg(e), 'error')
      await load(true).catch(() => {})
    }
  }

  /** 页面关闭或退出登录前，把还在等待撤销的删除立即提交。 */
  function flushPendingDelete() {
    const p = pending
    if (!p) return
    pending = null
    clearTimeout(p.timer)
    api.deleteBookmarksOnUnload(p.items.map((x) => x.bookmark.id))
  }
  if (typeof window !== 'undefined') window.addEventListener('pagehide', flushPendingDelete)

  /** 撤销最近一次删除：书签回到原来的分组和位置，并把顺序同步给服务端。 */
  async function undoRemove() {
    const p = pending
    if (!p) return
    pending = null
    clearTimeout(p.timer)
    const touched = new Set<string>()
    // 按原位置从小到大插回，保证同组多个书签的相对顺序
    for (const x of [...p.items].sort((a, b) => a.index - b.index)) {
      const g = findGroup(x.groupId)
      if (!g) continue
      g.bookmarks.splice(Math.min(x.index, g.bookmarks.length), 0, x.bookmark)
      touched.add(g.id)
    }
    // 撤销期间可能拖拽过排序，服务端上这些书签的位置与本地不同
    for (const id of touched) await persistBookmarkOrder(id).catch(() => {})
  }

  /**
   * 删除书签并显示“撤销”提示。返回删除数量。
   * 同一时间只保留一批待撤销的删除，再次删除时先提交上一批。
   */
  function removeBookmarks(ids: string[]): number {
    void commitPending()
    const want = new Set(ids)
    const items: Removed[] = []
    for (const g of groups.value) {
      g.bookmarks.forEach((b, index) => {
        if (want.has(b.id)) items.push({ groupId: g.id, index, bookmark: b })
      })
      g.bookmarks = g.bookmarks.filter((b) => !want.has(b.id))
    }
    ids.forEach((id) => selected.value.delete(id))
    if (!items.length) return 0
    pending = { items, timer: setTimeout(() => void commitPending(), UNDO_MS) }
    const msg = items.length === 1 ? `已删除「${items[0].bookmark.title}」` : `已删除 ${items.length} 个书签`
    useUiStore().toast(msg, 'success', UNDO_MS, { label: '撤销', run: () => void undoRemove() })
    return items.length
  }

  // ---- 批量修改 / 移动 ----
  /** 批量设置私密、在线检测等开关（乐观更新，失败时重新加载）。 */
  async function patchBookmarks(ids: string[], patch: BookmarkPatch) {
    const want = new Set(ids)
    for (const g of groups.value) for (const b of g.bookmarks) if (want.has(b.id)) Object.assign(b, patch)
    try {
      const res = await api.patchBookmarks(ids, patch)
      if (patch.statusCheck) setTimeout(() => void refreshStatus(), 8000)
      return res.updated
    } catch (e) {
      await load(true).catch(() => {})
      throw e
    }
  }

  /** 把多个书签按页面顺序追加到目标分组末尾（乐观更新，失败时重新加载）。 */
  async function moveBookmarks(ids: string[], groupId: string) {
    const target = findGroup(groupId)
    if (!target) return 0
    const want = new Set(ids)
    const moved: Bookmark[] = []
    for (const g of groups.value) {
      if (g.id === groupId) continue
      moved.push(...g.bookmarks.filter((b) => want.has(b.id)))
      g.bookmarks = g.bookmarks.filter((b) => !want.has(b.id))
    }
    target.bookmarks.push(...moved)
    try {
      await api.moveBookmarks(ids, groupId)
      return moved.length
    } catch (e) {
      await load(true).catch(() => {})
      throw e
    }
  }

  /** 把分组内当前本地书签顺序保存到后端（拖拽后调用）。 */
  async function persistBookmarkOrder(groupId: string) {
    const g = findGroup(groupId)
    if (!g) return
    try {
      await api.reorderBookmarks(groupId, g.bookmarks.map((b) => b.id))
    } catch (e) {
      await load(true)
      throw e
    }
  }

  /** 移动书签到其他分组（乐观更新，失败时重新加载）。 */
  async function moveBookmark(b: Bookmark, groupId: string, index = -1) {
    for (const g of groups.value) {
      const i = g.bookmarks.findIndex((x) => x.id === b.id)
      if (i >= 0) g.bookmarks.splice(i, 1)
    }
    const target = findGroup(groupId)
    if (target) {
      if (index < 0 || index > target.bookmarks.length) target.bookmarks.push(b)
      else target.bookmarks.splice(index, 0, b)
    }
    try {
      await api.moveBookmark(b.id, groupId, index)
    } catch (e) {
      await load(true)
      throw e
    }
  }

  async function batchAdd(groupId: string, list: Partial<BookmarkInput>[]) {
    const res = await api.batchBookmarks(groupId, list)
    findGroup(groupId)?.bookmarks.push(...res.bookmarks)
    scheduleIconRefresh(res.bookmarks)
    return res.bookmarks
  }

  // 自动图标由后端异步抓取，稍后静默拉取一次结果
  let iconTimers: ReturnType<typeof setTimeout>[] = []
  function scheduleIconRefresh(list: Bookmark[]) {
    if (!list.some((b) => b.icon.type === 'auto' && !b.icon.value)) return
    iconTimers.forEach(clearTimeout)
    iconTimers = [8000, 25000].map((ms) => setTimeout(refreshIcons, ms))
  }

  async function refreshIcons() {
    try {
      const bs = await api.bootstrap()
      const fresh = new Map<string, Bookmark>()
      bs.data.groups.forEach((g) => g.bookmarks.forEach((b) => fresh.set(b.id, b)))
      for (const g of groups.value) {
        for (const b of g.bookmarks) {
          const f = fresh.get(b.id)
          if (f && b.icon.type === 'auto' && !b.icon.value && f.icon.value) b.icon.value = f.icon.value
        }
      }
    } catch {
      /* 静默失败 */
    }
  }

  // ---- 在线状态 ----
  async function refreshStatus() {
    try {
      status.value = await api.status()
    } catch {
      /* 忽略 */
    }
  }

  let statusTimer: ReturnType<typeof setInterval> | undefined
  watch(admin, (v) => {
    clearInterval(statusTimer)
    if (v) statusTimer = setInterval(refreshStatus, 60_000)
  })

  // ---- 本地偏好 ----
  function setNetworkOverride(mode: NetworkMode | '') {
    networkOverride.value = mode
    writeLocal('np.network', mode)
  }

  function toggleSidebar() {
    sidebarPref.value = sidebarCollapsed.value ? '0' : '1'
    writeLocal('np.sidebar', sidebarPref.value)
  }

  function setTagFilter(tags: string[]) {
    tagFilter.value = tags
    writeLocal('np.tagFilter', tags.length ? JSON.stringify(tags) : '')
  }

  function toggleTagFilter(tag: string) {
    const cur = tagFilter.value
    setTagFilter(cur.includes(tag) ? cur.filter((item) => item !== tag) : [...cur, tag])
  }

  function clearTagFilter() {
    setTagFilter([])
  }

  return {
    loading, loadError, admin, docker, version, settings, groups, activeGroupId, activeGroup, scrollRequest,
    editMode, selected, toggleSelected, deleteBookmarks, removeBookmarks, undoRemove, flushPendingDelete,
    patchBookmarks, moveBookmarks,
    status, networkOverride, networkMode, useInternal, dragSource, sidebarCollapsed,
    hrefOf, findGroup, groupOf, load, selectGroup, login, logout,
    createGroup, updateGroup, deleteGroup, persistGroupOrder,
    createBookmark, updateBookmark, persistBookmarkOrder, moveBookmark, batchAdd,
    refreshStatus, refreshIcons, setNetworkOverride, toggleSidebar,
    tagFilter, toggleTagFilter, clearTagFilter,
  }
})

function readTagFilter(): string[] {
  try {
    const parsed = JSON.parse(readLocal('np.tagFilter') || '[]') as unknown
    if (!Array.isArray(parsed)) return []
    return parsed.filter((item): item is string => typeof item === 'string' && item.length > 0).slice(0, 8)
  } catch {
    return []
  }
}
