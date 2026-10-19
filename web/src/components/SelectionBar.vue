<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { CheckCheck, LoaderCircle, Trash2, X } from 'lucide-vue-next'
import { useAppStore } from '../stores/app'
import { errMsg, useUiStore } from '../stores/ui'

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

async function remove() {
  const n = ids.value.length
  if (!n) return
  if (!(await ui.confirm(`确定删除选中的 ${n} 个书签吗？此操作无法撤销。`, { danger: true, confirmText: '删除' }))) return
  busy.value = true
  try {
    const deleted = await store.deleteBookmarks(ids.value)
    ui.toast(`已删除 ${deleted} 个书签`, 'success')
  } catch (e) {
    ui.toast('删除失败：' + errMsg(e), 'error')
    await store.load(true)
  } finally {
    busy.value = false
  }
}

// Esc 退出选择模式（弹窗、菜单打开或正在输入时不处理）
function onKeydown(e: KeyboardEvent) {
  if (e.key !== 'Escape' || ui.anyModalOpen || ui.menu.open) return
  const t = e.target as HTMLElement | null
  if (t && (t.tagName === 'INPUT' || t.tagName === 'TEXTAREA' || t.isContentEditable)) return
  store.setSelectMode(false)
}
onMounted(() => window.addEventListener('keydown', onKeydown))
onBeforeUnmount(() => window.removeEventListener('keydown', onKeydown))
</script>

<template>
  <div class="selection-bar" role="toolbar" aria-label="批量操作">
    <span class="count" aria-live="polite">已选 <b>{{ ids.length }}</b> 个</span>
    <button type="button" class="btn btn-sm" @click="toggleAll">
      <CheckCheck :size="15" /> {{ allSelected ? '全不选' : '全选' }}
    </button>
    <button type="button" class="btn btn-sm danger" :disabled="!ids.length || busy" @click="remove">
      <LoaderCircle v-if="busy" class="spin" :size="15" />
      <Trash2 v-else :size="15" />
      删除
    </button>
    <button type="button" class="btn btn-sm btn-ghost" aria-label="退出选择模式" title="退出选择（Esc）" @click="store.setSelectMode(false)">
      <X :size="16" />
    </button>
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
.danger:not(:disabled) {
  color: var(--danger);
}
@media (max-width: 400px) {
  .selection-bar {
    gap: 6px;
    padding-left: 12px;
  }
}
@keyframes rise {
  from {
    opacity: 0;
    transform: translate(-50%, 12px);
  }
}
</style>
