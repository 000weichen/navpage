<script setup lang="ts">
import { computed, ref } from 'vue'
import { FileUp, FolderPlus, ListChecks, Pencil, Plus } from 'lucide-vue-next'
import type { Group } from '../types'
import { moveItem, useSortable } from '../composables/useSortable'
import { useAppStore } from '../stores/app'
import { errMsg, useUiStore } from '../stores/ui'
import BookmarkCard from './BookmarkCard.vue'
import GroupIcon from './GroupIcon.vue'

const props = defineProps<{ group: Group }>()
const store = useAppStore()
const ui = useUiStore()
const gridEl = ref<HTMLElement | null>(null)

// 每个分组一个可排序列表；同组内排序，或拖到其他分组 / 侧边栏分组上跨组移动
useSortable(
  gridEl,
  () => ({
    group: { name: 'bookmarks', pull: true, put: true },
    draggable: '.card-wrap',
    disabled: !store.editMode,
    ghostClass: 'ghost',
  }),
  {
    onStart: () => (store.dragSource = props.group.id),
    onEnd: () => (store.dragSource = ''),
    async onReorder(from, to) {
      moveItem(props.group.bookmarks, from, to)
      try {
        await store.persistBookmarkOrder(props.group.id)
      } catch (err) {
        ui.toast('排序保存失败：' + errMsg(err), 'error')
      }
    },
    async onTransfer(from, to, newIndex) {
      const b = props.group.bookmarks[from]
      const target = to.dataset.groupId ? store.findGroup(to.dataset.groupId) : undefined
      if (!b || !target || target.id === props.group.id) return
      // 侧边栏投放区没有位置信息，追加到末尾
      const index = to.classList.contains('drop-zone') ? -1 : newIndex
      try {
        await store.moveBookmark(b, target.id, index)
        ui.toast(`已移动到「${target.name}」`, 'success')
      } catch (err) {
        ui.toast('移动失败：' + errMsg(err), 'error')
      }
    },
  },
)

function onBackgroundMenu(e: MouseEvent) {
  if (!store.admin) return
  e.preventDefault()
  ui.openMenu(e, [
    { label: '添加书签', icon: Plus, action: () => ui.editBookmark(null, props.group.id) },
    { label: '导入浏览器书签', icon: FileUp, action: () => ui.openImport(props.group.id) },
    { label: '批量选择', icon: ListChecks, action: () => (store.editMode = true) },
    { divider: true, label: '' },
    { label: '编辑分组', icon: Pencil, action: () => ui.editGroup(props.group) },
    { label: '新建分组', icon: FolderPlus, action: () => ui.editGroup(null) },
  ])
}

// 本组离线的书签（只有管理员能看到在线状态）
const offline = computed(() =>
  store.admin ? props.group.bookmarks.filter((b) => b.statusCheck && store.status[b.id]?.online === false) : [],
)

const groupAllSelected = computed(
  () => props.group.bookmarks.length > 0 && props.group.bookmarks.every((b) => store.selected.has(b.id)),
)
function toggleGroup() {
  const on = !groupAllSelected.value
  props.group.bookmarks.forEach((b) => store.toggleSelected(b.id, on))
}
</script>

<template>
  <section :id="'group-' + group.id" class="group-section" :data-group-id="group.id" :aria-labelledby="'gt-' + group.id">
    <h2 :id="'gt-' + group.id" class="group-title" @contextmenu="onBackgroundMenu">
      <GroupIcon :icon="group.icon" :size="20" />
      <span class="name">{{ group.name }}</span>
      <span class="count">{{ group.bookmarks.length }}</span>
      <span v-if="offline.length" class="offline-count" :title="'离线：' + offline.map((b) => b.title).join('、')">
        {{ offline.length }} 个离线
      </span>
      <template v-if="store.admin && store.editMode">
        <button type="button" class="title-btn" :aria-label="'编辑分组 ' + group.name" @click="ui.editGroup(group)">
          <Pencil :size="14" />
        </button>
        <button type="button" class="title-btn" :aria-label="'在 ' + group.name + ' 中添加书签'" @click="ui.editBookmark(null, group.id)">
          <Plus :size="15" />
        </button>
        <button
          type="button"
          class="title-btn"
          :aria-label="'导入浏览器书签到 ' + group.name"
          title="导入浏览器书签"
          @click="ui.openImport(group.id)"
        >
          <FileUp :size="14" />
        </button>
      </template>
      <button
        v-if="store.admin && store.editMode && group.bookmarks.length"
        type="button"
        class="title-btn wide"
        :aria-pressed="groupAllSelected"
        @click="toggleGroup"
      >
        {{ groupAllSelected ? '取消本组' : '全选本组' }}
      </button>
    </h2>
    <div ref="gridEl" class="grid" :data-group-id="group.id" @contextmenu.self="onBackgroundMenu">
      <BookmarkCard v-for="b in group.bookmarks" :key="b.id" :bookmark="b" :group="group" />
      <button v-if="store.admin && store.editMode" type="button" class="add-card" @click="ui.editBookmark(null, group.id)">
        <Plus :size="20" />
        <span>添加书签</span>
      </button>
    </div>
    <p v-if="!group.bookmarks.length && !store.editMode" class="empty-line">
      暂无书签
      <button v-if="store.admin" type="button" class="link" @click="ui.editBookmark(null, group.id)">添加</button>
    </p>
  </section>
</template>

<style scoped>
.group-section {
  /* 粘性顶栏的高度，滚动定位时不被遮挡 */
  scroll-margin-top: 72px;
  margin-bottom: 30px;
  min-width: 0;
}
.group-title {
  display: flex;
  flex-wrap: nowrap;
  align-items: center;
  gap: 8px;
  min-width: 0;
  margin: 0 0 14px;
  font-size: 20px;
  font-weight: 650;
  letter-spacing: -0.01em;
  color: var(--bg-text);
  text-shadow: var(--bg-text-shadow);
}
.name {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.count {
  flex-shrink: 0;
  padding: 0 7px;
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.18);
  font-size: 12px;
  font-weight: 500;
  line-height: 20px;
  white-space: nowrap;
}
.offline-count {
  flex-shrink: 0;
  padding: 1px 8px;
  border-radius: 999px;
  background: var(--offline-badge-bg);
  color: var(--offline-badge-fg);
  font-size: 12px;
  font-weight: 600;
  line-height: 20px;
  white-space: nowrap;
  text-shadow: none;
  cursor: help;
}
.title-btn {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: center;
  width: 26px;
  height: 26px;
  border: none;
  border-radius: 7px;
  background: rgba(255, 255, 255, 0.16);
  color: inherit;
  white-space: nowrap;
  cursor: pointer;
}
.title-btn:hover {
  background: rgba(255, 255, 255, 0.28);
}
.title-btn.wide {
  width: auto;
  padding: 0 10px;
  font-size: 12px;
  font-weight: 500;
  text-shadow: none;
}
.grid {
  display: grid;
  grid-template-columns: var(--grid-cols);
  gap: var(--grid-gap);
  /* 空分组在编辑模式下也要能接收拖入的书签 */
  min-height: 8px;
}
.grid :deep(.ghost) {
  opacity: 0.35;
}
.add-card {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  min-height: 68px;
  border-radius: var(--radius);
  border: 2px dashed rgba(255, 255, 255, 0.45);
  background: rgba(255, 255, 255, 0.08);
  color: var(--bg-text);
  text-shadow: var(--bg-text-shadow);
  cursor: pointer;
}
.add-card:hover {
  background: rgba(255, 255, 255, 0.16);
}
.empty-line {
  margin: -6px 0 0;
  font-size: 13px;
  color: var(--bg-text);
  text-shadow: var(--bg-text-shadow);
  opacity: 0.75;
}
.link {
  border: none;
  background: none;
  color: inherit;
  text-decoration: underline;
  cursor: pointer;
  padding: 0 4px;
}
@media (max-width: 640px) {
  .group-section {
    scroll-margin-top: 60px;
  }
}
</style>
