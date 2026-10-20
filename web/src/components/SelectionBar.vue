<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { Activity, CheckCheck, Eye, EyeOff, FolderInput, LoaderCircle, MoreHorizontal, Trash2 } from 'lucide-vue-next'
import type { BookmarkPatch } from '../types'
import { useAppStore } from '../stores/app'
import { errMsg, useUiStore, type MenuItem } from '../stores/ui'

// 编辑模式的底部工具栏：勾选书签后批量移动、设置私密 / 在线检测、删除
const store = useAppStore()
const ui = useUiStore()
const busy = ref(false)

// 只统计仍然存在的书签（重新加载或删除后，选择里可能残留旧 id）
const allIds = computed(() => store.groups.flatMap((g) => g.bookmarks.map((b) => b.id)))
const ids = computed(() => allIds.value.filter((id) => store.selected.has(id)))
const allSelected = computed(() => allIds.value.length > 0 && ids.value.length === allIds.value.length)

function toggleAll() {
  if (allSelected.value) store.selected.clear()
  else allIds.value.forEach((id) => store.selected.add(id))
}

async function run(fn: () => Promise<string>) {
  busy.value = true
  try {
    ui.toast(await fn(), 'success')
  } catch (e) {
    ui.toast('操作失败：' + errMsg(e), 'error')
  } finally {
    busy.value = false
  }
}

function openMove(e: MouseEvent) {
  const list = [...ids.value]
  const items: MenuItem[] = [{ label: '移动到', icon: FolderInput, header: true }]
  store.groups.forEach((g) =>
    items.push({
      label: g.name,
      action: () =>
        void run(async () => {
          const n = await store.moveBookmarks(list, g.id)
          store.selected.clear()
          return n ? `已将 ${n} 个书签移动到「${g.name}」` : `所选书签已在「${g.name}」中`
        }),
    }),
  )
  ui.openMenuAt(e.currentTarget as Element, items)
}

function patch(p: BookmarkPatch, label: string) {
  const list = [...ids.value]
  void run(async () => `已将 ${await store.patchBookmarks(list, p)} 个书签${label}`)
}

function openMore(e: MouseEvent) {
  ui.openMenuAt(e.currentTarget as Element, [
    { label: '设为私密（访客不可见）', icon: EyeOff, action: () => patch({ private: true }, '设为私密') },
    { label: '设为公开', icon: Eye, action: () => patch({ private: false }, '设为公开') },
    { divider: true, label: '' },
    { label: '开启在线检测', icon: Activity, action: () => patch({ statusCheck: true }, '开启在线检测') },
    { label: '关闭在线检测', icon: Activity, action: () => patch({ statusCheck: false }, '关闭在线检测') },
  ])
}

function remove() {
  if (ids.value.length) store.removeBookmarks([...ids.value])
}

// Esc 退出编辑模式（弹窗、菜单打开或正在输入时不处理）
function onKeydown(e: KeyboardEvent) {
  if (e.key !== 'Escape' || ui.anyModalOpen || ui.menu.open) return
  const t = e.target as HTMLElement | null
  if (t && (t.tagName === 'INPUT' || t.tagName === 'TEXTAREA' || t.isContentEditable)) return
  store.editMode = false
}
onMounted(() => window.addEventListener('keydown', onKeydown))
onBeforeUnmount(() => window.removeEventListener('keydown', onKeydown))
</script>

<template>
  <div class="selection-bar" role="toolbar" aria-label="批量操作">
    <span class="count" aria-live="polite">
      <template v-if="ids.length">已选 <b>{{ ids.length }}</b> 个</template>
      <template v-else><span class="hint">勾选书签左上角进行批量操作</span><span class="hint-short">编辑中</span></template>
    </span>
    <button type="button" class="btn btn-sm" :title="allSelected ? '全不选' : '全选'" @click="toggleAll">
      <CheckCheck :size="15" /> <span class="lbl">{{ allSelected ? '全不选' : '全选' }}</span>
    </button>
    <button type="button" class="btn btn-sm" :disabled="!ids.length || busy" title="移动到分组" @click="openMove">
      <FolderInput :size="15" /> <span class="lbl">移动</span>
    </button>
    <button type="button" class="btn btn-sm btn-icon" :disabled="!ids.length || busy" aria-label="更多批量操作" title="私密、在线检测" @click="openMore">
      <LoaderCircle v-if="busy" class="spin" :size="15" />
      <MoreHorizontal v-else :size="16" />
    </button>
    <button type="button" class="btn btn-sm danger" :disabled="!ids.length" title="删除（可撤销）" @click="remove">
      <Trash2 :size="15" /> <span class="lbl">删除</span>
    </button>
    <button type="button" class="btn btn-sm btn-primary" title="退出编辑（Esc）" @click="store.editMode = false">完成</button>
  </div>
</template>

<style scoped>
.selection-bar {
  position: fixed;
  left: 50%;
  bottom: calc(20px + env(safe-area-inset-bottom));
  z-index: 50;
  display: flex;
  align-items: center;
  gap: 8px;
  max-width: calc(100vw - 24px);
  padding: 8px 8px 8px 16px;
  border-radius: 14px;
  background: var(--panel-bg);
  color: var(--panel-fg);
  border: 0.5px solid var(--panel-border);
  box-shadow: 0 10px 40px rgba(0, 0, 0, 0.25);
  -webkit-backdrop-filter: blur(24px) saturate(1.8);
  backdrop-filter: blur(24px) saturate(1.8);
  transform: translateX(-50%);
  animation: rise 0.25s cubic-bezier(0.25, 1, 0.5, 1);
}
.count {
  margin-right: 4px;
  font-size: 13px;
  white-space: nowrap;
}
.count b {
  font-variant-numeric: tabular-nums;
}
.hint {
  color: var(--panel-muted);
}
.hint-short {
  display: none;
  color: var(--panel-muted);
}
.danger:not(:disabled) {
  color: var(--danger);
}
/* 手机上只保留图标，6 个按钮放得下 */
@media (max-width: 560px) {
  .selection-bar {
    gap: 6px;
    padding-left: 12px;
  }
  .lbl,
  .hint {
    display: none;
  }
  .hint-short {
    display: inline;
  }
}
@keyframes rise {
  from {
    opacity: 0;
    transform: translate(-50%, 12px);
  }
}
</style>
