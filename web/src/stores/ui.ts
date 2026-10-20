import { defineStore } from 'pinia'
import { computed, ref, type Component } from 'vue'
import type { Bookmark, Group } from '../types'

export interface MenuItem {
  label: string
  icon?: Component
  danger?: boolean
  disabled?: boolean
  header?: boolean
  divider?: boolean
  action?: () => void
}

export interface ToastAction {
  label: string
  run: () => void
}

export interface Toast {
  id: number
  message: string
  type: 'info' | 'success' | 'error'
  action?: ToastAction
}

export type SettingsTab = 'appearance' | 'background' | 'search' | 'widgets' | 'network' | 'data' | 'about'

interface ConfirmState {
  open: boolean
  title: string
  message: string
  confirmText: string
  danger: boolean
  resolve?: (ok: boolean) => void
}

let toastSeq = 0

export const useUiStore = defineStore('ui', () => {
  const loginOpen = ref(false)
  const settingsOpen = ref(false)
  const settingsTab = ref<SettingsTab>('appearance')
  const scanOpen = ref(false)
  const paletteOpen = ref(false)
  const drawerOpen = ref(false)

  const groupEditor = ref<{ open: boolean; group: Group | null }>({ open: false, group: null })
  const bookmarkEditor = ref<{ open: boolean; bookmark: Bookmark | null; groupId: string }>({
    open: false, bookmark: null, groupId: '',
  })
  const menu = ref<{ open: boolean; x: number; y: number; items: MenuItem[] }>({ open: false, x: 0, y: 0, items: [] })
  const toasts = ref<Toast[]>([])
  const confirmState = ref<ConfirmState>({ open: false, title: '', message: '', confirmText: '确定', danger: false })

  // 导入浏览器书签；groupId 非空时默认导入到该分组
  const importDialog = ref({ open: false, groupId: '' })
  const healthOpen = ref(false)

  const anyModalOpen = computed(
    () => loginOpen.value || settingsOpen.value || scanOpen.value || paletteOpen.value || healthOpen.value ||
      groupEditor.value.open || bookmarkEditor.value.open || confirmState.value.open || importDialog.value.open,
  )

  function toast(message: string, type: Toast['type'] = 'info', timeout = 3200, action?: ToastAction) {
    const id = ++toastSeq
    toasts.value.push({ id, message, type, action })
    setTimeout(() => dismissToast(id), timeout)
    return id
  }

  function dismissToast(id: number) {
    toasts.value = toasts.value.filter((t) => t.id !== id)
  }

  function confirm(message: string, opts: { title?: string; confirmText?: string; danger?: boolean } = {}) {
    return new Promise<boolean>((resolve) => {
      confirmState.value = {
        open: true, message, title: opts.title ?? '请确认', confirmText: opts.confirmText ?? '确定',
        danger: opts.danger ?? false, resolve,
      }
    })
  }

  function resolveConfirm(ok: boolean) {
    confirmState.value.resolve?.(ok)
    confirmState.value = { ...confirmState.value, open: false, resolve: undefined }
  }

  function openMenu(e: MouseEvent, items: MenuItem[]) {
    menu.value = { open: true, x: e.clientX, y: e.clientY, items }
  }

  /** 在按钮下方打开菜单（键盘触发的点击没有鼠标坐标）。超出视口时由 ContextMenu 自动收回。 */
  function openMenuAt(el: Element, items: MenuItem[]) {
    const r = el.getBoundingClientRect()
    menu.value = { open: true, x: r.left, y: r.bottom + 6, items }
  }

  function closeMenu() {
    menu.value.open = false
  }

  function editBookmark(bookmark: Bookmark | null, groupId: string) {
    bookmarkEditor.value = { open: true, bookmark, groupId }
  }

  function editGroup(group: Group | null) {
    groupEditor.value = { open: true, group }
  }

  function openSettings(tab: SettingsTab = 'appearance') {
    settingsTab.value = tab
    settingsOpen.value = true
  }

  function openImport(groupId = '') {
    settingsOpen.value = false
    importDialog.value = { open: true, groupId }
  }

  return {
    loginOpen, settingsOpen, settingsTab, scanOpen, paletteOpen, drawerOpen, groupEditor, bookmarkEditor, importDialog,
    healthOpen, menu, toasts, confirmState, anyModalOpen, toast, dismissToast, confirm, resolveConfirm, openMenu,
    openMenuAt, closeMenu,
    editBookmark, editGroup, openSettings, openImport,
  }
})

export function errMsg(e: unknown): string {
  return e instanceof Error ? e.message : String(e)
}
