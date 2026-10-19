import { defineStore } from 'pinia'
import { computed, nextTick, ref, watch } from 'vue'
import { api } from '../api'
import type { Bookmark, BookmarkInput, Bootstrap, Group, GroupInput, NetworkMode, Settings, StatusResult } from '../types'
import { defaultSettings } from '../utils/defaults'
import { pickUrl, resolveUseInternal } from '../utils/network'
import { errMsg, useUiStore } from './ui'

function readLocal(key: string): string {
  try {
    return localStorage.getItem(key) ?? ''
  } catch {
    return ''
  }
}

function writeLocal(key: string, value: string) {
  try {
    if (value) localStorage.setItem(key, value)
    else localStorage.removeItem(key)
  } catch {
    /* 隐私模式等场景下忽略 */
  }
}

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
  const editMode = ref(false)
  // 批量选择模式：点击书签切换选中，不打开链接；与编辑模式互斥
  const selectMode = ref(false)
  const selected = ref(new Set<string>())
  const status = ref<Record<string, StatusResult>>({})
  const networkOverride = ref<NetworkMode | ''>(readLocal('np.network') as NetworkMode | '')
  // 正在拖拽的书签所在分组 ID，空字符串表示没有拖拽
  const dragSource = ref('')
  const sidebarCollapsed = ref(readLocal('np.sidebar') === '1')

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
      groups.value = bs.data.groups
      if (!bs.admin) {
        editMode.value = false
        setSelectMode(false)
      }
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
    await api.logout()
    editMode.value = false
    setSelectMode(false)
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

  async function deleteBookmark(id: string) {
    await api.deleteBookmark(id)
    const g = groupOf(id)
    if (g) g.bookmarks = g.bookmarks.filter((b) => b.id !== id)
  }

  // ---- 批量选择 ----
  function setSelectMode(on: boolean) {
    selectMode.value = on
    selected.value.clear()
    if (on) editMode.value = false
  }

  function toggleSelected(id: string, on = !selected.value.has(id)) {
    if (on) selected.value.add(id)
    else selected.value.delete(id)
  }

  /** 批量删除书签（一次请求），并从本地数据和选择中移除。 */
  async function deleteBookmarks(ids: string[]) {
    const res = await api.deleteBookmarks(ids)
    const del = new Set(ids)
    for (const g of groups.value) g.bookmarks = g.bookmarks.filter((b) => !del.has(b.id))
    ids.forEach((id) => selected.value.delete(id))
    return res.deleted
  }

  // 进入编辑模式时退出选择模式
  watch(editMode, (on) => {
    if (on && selectMode.value) setSelectMode(false)
  })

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
    sidebarCollapsed.value = !sidebarCollapsed.value
    writeLocal('np.sidebar', sidebarCollapsed.value ? '1' : '')
  }

  return {
    loading, loadError, admin, docker, version, settings, groups, activeGroupId, activeGroup, scrollRequest,
    editMode, selectMode, selected, setSelectMode, toggleSelected, deleteBookmarks,
    status, networkOverride, networkMode, useInternal, dragSource, sidebarCollapsed,
    hrefOf, findGroup, groupOf, load, selectGroup, login, logout,
    createGroup, updateGroup, deleteGroup, persistGroupOrder,
    createBookmark, updateBookmark, deleteBookmark, persistBookmarkOrder, moveBookmark, batchAdd,
    refreshStatus, refreshIcons, setNetworkOverride, toggleSidebar,
  }
})
