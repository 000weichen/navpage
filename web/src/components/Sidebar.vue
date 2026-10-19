<script setup lang="ts">
import { computed, ref } from 'vue'
import { EyeOff, FolderPlus, PanelLeftClose, PanelLeftOpen, Pencil, Trash2 } from 'lucide-vue-next'
import type { Group } from '../types'
import { moveItem, useSortable } from '../composables/useSortable'
import { useAppStore } from '../stores/app'
import { errMsg, useUiStore } from '../stores/ui'
import DropZone from './DropZone.vue'
import GroupIcon from './GroupIcon.vue'

const store = useAppStore()
const ui = useUiStore()
const collapsed = computed(() => store.sidebarCollapsed)
const listEl = ref<HTMLElement | null>(null)

// 编辑模式下拖拽分组排序；书签拖到分组上的跨组移动由每个分组的 DropZone 接收
useSortable(
  listEl,
  () => ({ draggable: '.item-wrap', disabled: !store.editMode, ghostClass: 'ghost', group: 'groups' }),
  {
    async onReorder(from, to) {
      moveItem(store.groups, from, to)
      try {
        await store.persistGroupOrder()
      } catch (err) {
        ui.toast('排序保存失败：' + errMsg(err), 'error')
      }
    },
  },
)

function select(id: string) {
  store.selectGroup(id)
  ui.drawerOpen = false
}

async function removeGroup(g: Group) {
  const msg = g.bookmarks.length
    ? `确定删除分组「${g.name}」及其中的 ${g.bookmarks.length} 个书签吗？`
    : `确定删除分组「${g.name}」吗？`
  if (!(await ui.confirm(msg, { danger: true, confirmText: '删除' }))) return
  try {
    await store.deleteGroup(g.id)
    ui.toast('分组已删除', 'success')
  } catch (err) {
    ui.toast(errMsg(err), 'error')
  }
}

function onContextMenu(e: MouseEvent, g: Group) {
  if (!store.admin) return
  e.preventDefault()
  ui.openMenu(e, [
    { label: '编辑分组', icon: Pencil, action: () => ui.editGroup(g) },
    { label: '新建分组', icon: FolderPlus, action: () => ui.editGroup(null) },
    { divider: true, label: '' },
    { label: '删除分组', icon: Trash2, danger: true, action: () => removeGroup(g) },
  ])
}
</script>

<template>
  <div v-if="ui.drawerOpen" class="backdrop" @click="ui.drawerOpen = false" />
  <aside class="sidebar" :class="{ collapsed, open: ui.drawerOpen }" aria-label="分组导航">
    <div class="brand">
      <img :src="'/favicon.svg'" alt="" width="28" height="28" />
      <span class="name">{{ store.settings.title }}</span>
    </div>

    <nav class="groups">
      <p class="section">分组</p>
      <div v-if="store.loading" class="loading">
        <div v-for="i in 4" :key="i" class="skeleton sk" />
      </div>
      <ul v-show="!store.loading" ref="listEl" class="list">
        <li v-for="g in store.groups" :key="g.id" class="item-wrap">
          <button
            type="button"
            class="item"
            :class="{ active: store.activeGroup?.id === g.id }"
            :aria-current="store.activeGroup?.id === g.id ? 'page' : undefined"
            :title="g.name"
            @click="select(g.id)"
            @contextmenu="onContextMenu($event, g)"
          >
            <span class="ico"><GroupIcon :icon="g.icon" :size="18" /></span>
            <span class="label">{{ g.name }}</span>
            <EyeOff v-if="g.private" class="meta" :size="13" aria-label="私密分组" />
            <span class="meta count">{{ g.bookmarks.length }}</span>
          </button>
          <button
            v-if="store.editMode"
            type="button"
            class="edit"
            :aria-label="'编辑分组 ' + g.name"
            @click="ui.editGroup(g)"
          >
            <Pencil :size="14" />
          </button>
          <DropZone :group-id="g.id" :active="!!store.dragSource && store.dragSource !== g.id" />
        </li>
      </ul>
      <p v-if="store.dragSource" class="hint">拖到其他分组上可移动书签</p>
    </nav>

    <div class="foot">
      <button v-if="store.admin && store.editMode" type="button" class="item add" @click="ui.editGroup(null)">
        <span class="ico"><FolderPlus :size="18" /></span>
        <span class="label">新建分组</span>
      </button>
      <button
        type="button"
        class="collapse-btn"
        :aria-label="collapsed ? '展开侧边栏' : '收起侧边栏'"
        :title="collapsed ? '展开侧边栏' : '收起侧边栏'"
        @click="store.toggleSidebar()"
      >
        <PanelLeftOpen v-if="collapsed" :size="18" />
        <PanelLeftClose v-else :size="18" />
      </button>
    </div>
  </aside>
</template>

<style scoped>
/* 参考 macOS Finder / 音乐的侧边栏：悬浮的 vibrancy 材质、紧凑的行、中性灰选中态、主题色图标 */
.sidebar {
  --spring: cubic-bezier(0.25, 1, 0.5, 1);
  position: relative;
  z-index: 20;
  display: flex;
  flex-direction: column;
  width: var(--sidebar-width);
  flex-shrink: 0;
  height: calc(100% - 20px);
  margin: 10px 0 10px 10px;
  border-radius: 18px;
  background: var(--sidebar-bg);
  -webkit-backdrop-filter: blur(40px) saturate(1.8);
  backdrop-filter: blur(40px) saturate(1.8);
  border: 0.5px solid var(--sidebar-border);
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.12);
  color: var(--sidebar-fg);
  overflow: hidden;
  transition: width 0.3s var(--spring);
}
.sidebar.collapsed {
  width: 64px;
}
.brand {
  display: flex;
  align-items: center;
  gap: 10px;
  height: 60px;
  padding: 0 18px;
  font-weight: 600;
  font-size: 15px;
  letter-spacing: -0.01em;
}
.brand img {
  flex-shrink: 0;
  border-radius: 7px;
}
/* 与 Finder 一致的小节标题：小号、加粗、次要色 */
.section {
  margin: 6px 10px 4px;
  font-size: 11px;
  font-weight: 600;
  color: var(--sidebar-tertiary);
}
.name,
.label {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.collapsed .name,
.collapsed .label,
.collapsed .meta,
.collapsed .edit,
.collapsed .hint,
.collapsed .section {
  display: none;
}
.groups {
  flex: 1;
  overflow-y: auto;
  padding: 0 10px;
}
.list {
  list-style: none;
  margin: 0;
  padding: 0;
}
.item-wrap {
  position: relative;
  margin-bottom: 1px;
}
.item {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
  height: 34px;
  padding: 0 10px 0 8px;
  border: none;
  border-radius: 8px;
  background: transparent;
  color: inherit;
  cursor: pointer;
  text-align: left;
  font-size: 13.5px;
  transition: background 0.15s;
}
.collapsed .item {
  justify-content: center;
  padding: 0;
}
.item:hover {
  background: var(--sidebar-hover);
}
.item.active {
  background: var(--sidebar-active-bg);
}
/* 线性图标用主题色着色（emoji 保持原色） */
.ico {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  width: 22px;
  height: 22px;
  color: var(--primary);
}
.label {
  flex: 1;
}
.meta {
  flex-shrink: 0;
  color: var(--sidebar-tertiary);
}
/* 数量与 Mail / 提醒事项一致：右对齐的浅灰数字 */
.count {
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}
.collapsed .brand {
  justify-content: center;
  padding: 0;
}
.edit {
  position: absolute;
  right: 30px;
  top: 6px;
  display: flex;
  align-items: center;
  justify-content: center;
  border: none;
  border-radius: 6px;
  background: var(--sidebar-active-bg);
  color: var(--sidebar-muted);
  cursor: pointer;
}
.edit:hover {
  color: var(--sidebar-fg);
}
.list :deep(.ghost) {
  opacity: 0.4;
}
.hint {
  margin: 10px 4px;
  font-size: 12px;
  color: var(--sidebar-muted);
}
.loading .sk {
  height: 34px;
  margin-bottom: 1px;
  border-radius: 8px;
}
.foot {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 8px 10px 10px;
}
.foot .add {
  flex: 1;
  min-width: 0;
}
.collapse-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  width: 30px;
  height: 30px;
  margin-left: auto;
  border: none;
  border-radius: 7px;
  background: transparent;
  color: var(--sidebar-muted);
  cursor: pointer;
  transition: background 0.15s, color 0.15s;
}
.collapse-btn:hover {
  background: var(--sidebar-hover);
  color: var(--sidebar-fg);
}
.collapsed .foot {
  flex-direction: column;
}
.collapsed .collapse-btn {
  margin: 0;
}
.backdrop {
  display: none;
}

@media (max-width: 768px) {
  .sidebar,
  .sidebar.collapsed {
    position: fixed;
    left: 0;
    top: 0;
    bottom: 0;
    height: auto;
    margin: 0;
    border-radius: 0 18px 18px 0;
    width: min(280px, 82vw);
    /* 避开刘海和底部横条 */
    padding: env(safe-area-inset-top) 0 env(safe-area-inset-bottom) env(safe-area-inset-left);
    transform: translateX(-100%);
    transition: transform 0.2s;
    background: var(--panel-bg);
    color: var(--panel-fg);
  }
  .sidebar.open {
    transform: none;
    box-shadow: 0 0 40px rgba(0, 0, 0, 0.35);
  }
  .collapsed .name,
  .collapsed .label,
  .collapsed .meta,
  .collapsed .edit,
  .collapsed .section {
    display: initial;
  }
  .collapsed .section {
    display: block;
  }
  .collapsed .item {
    justify-content: flex-start;
    padding: 0 10px 0 8px;
  }
  .collapsed .brand {
    justify-content: flex-start;
    padding: 0 18px;
  }
  .collapsed .foot {
    flex-direction: row;
  }
  .collapse-btn {
    display: none;
  }
  .backdrop {
    display: block;
    position: fixed;
    inset: 0;
    z-index: 19;
    background: rgba(0, 0, 0, 0.4);
  }
}
</style>
