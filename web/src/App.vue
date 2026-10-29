<script setup lang="ts">
import { computed, defineAsyncComponent, onBeforeUnmount, onMounted, ref } from 'vue'
import { RefreshCw } from 'lucide-vue-next'
import { takeEmbeddedBootstrap, useAppStore } from './stores/app'
import { useUiStore } from './stores/ui'
import { useTheme } from './composables/useTheme'
import { matchShortcut } from './utils/shortcuts'
import BackgroundLayer from './components/BackgroundLayer.vue'
import BookmarkGrid from './components/BookmarkGrid.vue'
import ClockWidget from './components/ClockWidget.vue'
import CommandPalette from './components/CommandPalette.vue'
import ConfirmDialog from './components/ConfirmDialog.vue'
import ContextMenu from './components/ContextMenu.vue'
import FrequentSection from './components/FrequentSection.vue'
import TagFilter from './components/TagFilter.vue'
import HitokotoWidget from './components/HitokotoWidget.vue'
import LoginDialog from './components/LoginDialog.vue'
import SearchBar from './components/SearchBar.vue'
import Sidebar from './components/Sidebar.vue'
import Toasts from './components/Toasts.vue'
import TopBar from './components/TopBar.vue'

// 只有管理员会用到的组件单独打包，访客不需要下载这部分代码
const SettingsDrawer = defineAsyncComponent(() => import('./components/SettingsDrawer.vue'))
const GroupEditor = defineAsyncComponent(() => import('./components/GroupEditor.vue'))
const BookmarkEditor = defineAsyncComponent(() => import('./components/BookmarkEditor.vue'))
const ScanDialog = defineAsyncComponent(() => import('./components/ScanDialog.vue'))
const ImportDialog = defineAsyncComponent(() => import('./components/ImportDialog.vue'))
const SelectionBar = defineAsyncComponent(() => import('./components/SelectionBar.vue'))
const HealthDialog = defineAsyncComponent(() => import('./components/HealthDialog.vue'))

const store = useAppStore()
const ui = useUiStore()
// 服务端已把首屏数据嵌进页面：在首次渲染前同步应用，主题和书签不会闪烁
const embedded = takeEmbeddedBootstrap()
if (embedded) void store.load(false, embedded)
useTheme()

const searchBar = ref<InstanceType<typeof SearchBar> | null>(null)
const maxWidth = computed(() => `${store.settings.layout.maxWidth}px`)

function onKeydown(e: KeyboardEvent) {
  const action = matchShortcut(e)
  if (action === 'palette') {
    e.preventDefault()
    ui.paletteOpen = !ui.paletteOpen
  } else if (action === 'search' && !ui.anyModalOpen) {
    e.preventDefault()
    searchBar.value?.focus()
  }
}

onMounted(() => {
  if (!embedded) void store.load()
  window.addEventListener('keydown', onKeydown)
})
onBeforeUnmount(() => window.removeEventListener('keydown', onKeydown))
</script>

<template>
  <BackgroundLayer />
  <div class="app">
    <Sidebar />
    <main class="main" aria-label="书签">
      <TopBar />
      <div class="content" :style="{ maxWidth }">
        <ClockWidget />
        <SearchBar ref="searchBar" />
        <TagFilter v-if="!store.loading && !store.loadError" />
        <HitokotoWidget v-if="store.settings.widgets.hitokoto && !store.loading" />
        <FrequentSection v-if="store.settings.widgets.frequent && !store.loading && !store.loadError && !store.editMode" />
        <div v-if="store.loading" class="skeleton-grid" aria-busy="true" aria-label="加载中">
          <div class="skeleton sk-title" />
          <div class="grid">
            <div v-for="i in 8" :key="i" class="skeleton sk-card" />
          </div>
        </div>
        <div v-else-if="store.loadError" class="error" role="alert">
          <p>加载失败：{{ store.loadError }}</p>
          <button type="button" class="chip-btn" @click="store.load()"><RefreshCw :size="16" /> 重试</button>
        </div>
        <BookmarkGrid v-else />
      </div>
    </main>
  </div>

  <CommandPalette />
  <LoginDialog />
  <template v-if="store.admin">
    <SettingsDrawer />
    <GroupEditor />
    <BookmarkEditor />
    <ScanDialog />
    <ImportDialog />
    <HealthDialog v-if="ui.healthOpen" />
    <SelectionBar v-if="store.editMode" />
  </template>
  <ConfirmDialog />
  <ContextMenu />
  <Toasts />
</template>

<style scoped>
.app {
  position: relative;
  z-index: 1;
  display: flex;
  height: 100%;
}
.main {
  flex: 1;
  min-width: 0;
  height: 100%;
  overflow-y: auto;
  overflow-x: hidden;
}
.content {
  margin: 0 auto;
  padding: 0 28px 24px;
}
.skeleton-grid .grid {
  display: grid;
  grid-template-columns: var(--grid-cols);
  gap: var(--grid-gap);
}
.sk-title {
  width: 160px;
  height: 26px;
  margin-bottom: 14px;
}
.sk-card {
  height: 70px;
}
.error {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  padding: 48px 0;
  color: var(--bg-text);
  text-shadow: var(--bg-text-shadow);
}
@media (max-width: 768px) {
  .content {
    padding:
      0
      max(14px, env(safe-area-inset-right))
      calc(24px + env(safe-area-inset-bottom))
      max(14px, env(safe-area-inset-left));
  }
}
</style>
