<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { FolderPlus } from 'lucide-vue-next'
import { useAppStore } from '../stores/app'
import { useUiStore } from '../stores/ui'
import { filterByTags } from '../utils/tags'
import GroupSection from './GroupSection.vue'

const store = useAppStore()
const ui = useUiStore()
const root = ref<HTMLElement | null>(null)
// 编辑时不过滤，否则拖拽排序会改到副本上
const visibleGroups = computed(() => (store.editMode ? store.groups : filterByTags(store.groups, store.tagFilter)))
const filtering = computed(() => !store.editMode && store.tagFilter.length > 0)
let scroller: HTMLElement | null = null

// 点击侧边栏后的平滑滚动期间，暂停根据滚动位置更新高亮，避免高亮在途经的分组间闪烁
let lockUntil = 0
let idleTimer: ReturnType<typeof setTimeout> | undefined

/** 根据滚动位置找出当前所在的分组：最后一个顶部越过视口上方 1/4 处的分组。 */
function spy() {
  if (!scroller || !root.value || Date.now() < lockUntil) return
  const sections = root.value.querySelectorAll<HTMLElement>('.group-section')
  if (!sections.length) return
  const top = scroller.getBoundingClientRect().top
  const line = top + Math.min(160, scroller.clientHeight / 4)
  let current = sections[0].dataset.groupId ?? ''
  for (const s of sections) {
    if (s.getBoundingClientRect().top <= line) current = s.dataset.groupId ?? current
    else break
  }
  // 滚到底部时，最后一个分组可能永远到不了判定线
  if (scroller.scrollTop + scroller.clientHeight >= scroller.scrollHeight - 4) {
    current = sections[sections.length - 1].dataset.groupId ?? current
  }
  if (current && current !== store.activeGroupId) store.selectGroup(current, false)
}

function onScroll() {
  if (Date.now() < lockUntil) {
    // 滚动停止 150ms 后解除锁定
    clearTimeout(idleTimer)
    idleTimer = setTimeout(() => {
      lockUntil = 0
    }, 150)
    return
  }
  spy()
}

watch(
  () => store.scrollRequest.seq,
  async () => {
    await nextTick()
    const el = document.getElementById('group-' + store.scrollRequest.id)
    if (!el) return
    lockUntil = Date.now() + 1500
    const reduce = matchMedia?.('(prefers-reduced-motion: reduce)').matches
    el.scrollIntoView({ behavior: reduce ? 'auto' : 'smooth', block: 'start' })
  },
)

// 数据变化（加载、增删分组）后重新计算高亮
watch(
  () => store.groups.map((g) => g.id).join(),
  async () => {
    await nextTick()
    spy()
  },
)

onMounted(() => {
  scroller = root.value?.closest<HTMLElement>('.main') ?? null
  scroller?.addEventListener('scroll', onScroll, { passive: true })
  spy()
})
onBeforeUnmount(() => {
  scroller?.removeEventListener('scroll', onScroll)
  clearTimeout(idleTimer)
})
</script>

<template>
  <div ref="root" class="all-groups">
    <p v-if="store.editMode && store.tagFilter.length" class="filter-note">编辑时显示全部书签，标签筛选会暂时暂停</p>
    <div v-if="filtering && !visibleGroups.length" class="empty">
      <p>没有包含所选标签的书签</p>
      <button type="button" class="chip-btn" @click="store.clearTagFilter()">清除筛选</button>
    </div>
    <GroupSection v-for="g in visibleGroups" :key="g.id" :group="g" />
    <button v-if="store.admin && store.editMode && store.groups.length" type="button" class="chip-btn new-group" @click="ui.editGroup(null)">
      <FolderPlus :size="16" /> 新建分组
    </button>
    <div v-if="!store.groups.length" class="empty">
      <p>还没有任何分组</p>
      <button v-if="store.admin" type="button" class="chip-btn" @click="ui.editGroup(null)">
        <FolderPlus :size="16" /> 新建分组
      </button>
      <button v-else type="button" class="chip-btn" @click="ui.loginOpen = true">登录后开始添加</button>
    </div>
    <!-- 让最后一个分组也能滚动到顶部 -->
    <div class="tail" aria-hidden="true" />
  </div>
</template>

<style scoped>
.all-groups {
  min-height: 200px;
}
.new-group {
  margin-bottom: 24px;
}
.empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  padding: 48px 0;
  color: var(--bg-text);
  text-shadow: var(--bg-text-shadow);
}
.empty p {
  margin: 0;
  opacity: 0.85;
}
.filter-note {
  margin: 0 0 12px;
  font-size: 12px;
  color: var(--bg-text);
  text-shadow: var(--bg-text-shadow);
  opacity: 0.8;
}
.tail {
  height: 40vh;
}
</style>
