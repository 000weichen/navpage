<script setup lang="ts">
import { computed, ref } from 'vue'
import { ChevronLeft, ChevronRight, EyeOff, FolderPlus, Pencil, Trash2 } from 'lucide-vue-next'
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
            <GroupIcon :icon="g.icon" :size="18" />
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
        <FolderPlus :size="18" />
        <span class="label">新建分组</span>
      </button>
      <button
        type="button"
        class="item collapse-btn"
        :aria-label="collapsed ? '展开侧边栏' : '收起侧边栏'"
        :title="collapsed ? '展开侧边栏' : '收起侧边栏'"
        @click="store.toggleSidebar()"
      >
        <ChevronRight v-if="collapsed" :size="18" />
        <ChevronLeft v-else :size="18" />
        <span class="label">收起</span>
      </button>
    </div>
  </aside>
</template>

<style scoped>
.sidebar {
  position: relative;
  z-index: 20;
  display: flex;
  flex-direction: column;
  width: var(--sidebar-width);
  flex-shrink: 0;
  height: 100%;
  background: var(--sidebar-bg);
  -webkit-backdrop-filter: blur(20px) saturate(1.4);
  backdrop-filter: blur(20px) saturate(1.4);
  border-right: 1px solid rgba(255, 255, 255, 0.12);
  color: var(--sidebar-fg);
  transition: width 0.2s;
}
.sidebar.collapsed {
  width: 64px;
}
.brand {
  display: flex;
  align-items: center;
  gap: 10px;
  height: 64px;
  padding: 0 18px;
  font-weight: 600;
  font-size: 16px;
}
.brand img {
  flex-shrink: 0;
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
.collapsed .hint {
  display: none;
}
.groups {
  flex: 1;
  overflow-y: auto;
  padding: 4px 10px;
}
.list {
  list-style: none;
  margin: 0;
  padding: 0;
}
.item-wrap {
  position: relative;
  margin-bottom: 2px;
}
.item {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
  height: 40px;
  padding: 0 12px;
  border: none;
  border-radius: 10px;
  background: transparent;
  color: inherit;
  cursor: pointer;
  text-align: left;
  font-size: 14px;
}
.collapsed .item {
  justify-content: center;
  padding: 0;
}
.item:hover {
  background: var(--hover-bg);
}
.item.active {
  background: var(--primary);
  color: var(--on-primary);
}
.label {
  flex: 1;
}
.meta {
  flex-shrink: 0;
  opacity: 0.65;
}
.count {
  font-size: 12px;
}
.edit {
  position: absolute;
  right: 36px;
  top: 8px;
  width: 24px;
  height: 24px;
  display: flex;
  align-items: center;
  justify-content: center;
  border: none;
  border-radius: 6px;
  background: rgba(0, 0, 0, 0.15);
  color: inherit;
  cursor: pointer;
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
  height: 36px;
  margin-bottom: 8px;
  border-radius: 10px;
}
.foot {
  padding: 10px;
  border-top: 1px solid rgba(128, 128, 128, 0.15);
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
    width: min(280px, 82vw);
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
  .collapsed .edit {
    display: initial;
  }
  .collapsed .item {
    justify-content: flex-start;
    padding: 0 12px;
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
