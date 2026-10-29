<script setup lang="ts">
import { Database, Info, LayoutGrid, Network, Palette, Search, Wallpaper } from 'lucide-vue-next'
import { useUiStore, type SettingsTab } from '../stores/ui'
import Modal from './ui/Modal.vue'
import AboutSettings from './settings/AboutSettings.vue'
import AppearanceSettings from './settings/AppearanceSettings.vue'
import BackgroundSettings from './settings/BackgroundSettings.vue'
import DataSettings from './settings/DataSettings.vue'
import NetworkSettings from './settings/NetworkSettings.vue'
import SearchSettings from './settings/SearchSettings.vue'
import WidgetSettings from './settings/WidgetSettings.vue'

const ui = useUiStore()

const tabs: { id: SettingsTab; label: string; icon: unknown }[] = [
  { id: 'appearance', label: '外观', icon: Palette },
  { id: 'background', label: '背景', icon: Wallpaper },
  { id: 'search', label: '搜索', icon: Search },
  { id: 'widgets', label: '小组件', icon: LayoutGrid },
  { id: 'network', label: '网络', icon: Network },
  { id: 'data', label: '数据', icon: Database },
  { id: 'about', label: '关于', icon: Info },
]
</script>

<template>
  <Modal v-model:open="ui.settingsOpen" title="设置" drawer>
    <div class="tabs" role="tablist" aria-label="设置分类">
      <button
        v-for="t in tabs"
        :id="'tab-' + t.id"
        :key="t.id"
        type="button"
        role="tab"
        :aria-selected="ui.settingsTab === t.id"
        :aria-controls="'panel-' + t.id"
        :class="{ on: ui.settingsTab === t.id }"
        @click="ui.settingsTab = t.id"
      >
        <component :is="t.icon" :size="15" />
        {{ t.label }}
      </button>
    </div>
    <div :id="'panel-' + ui.settingsTab" role="tabpanel" :aria-labelledby="'tab-' + ui.settingsTab" class="panel">
      <AppearanceSettings v-if="ui.settingsTab === 'appearance'" />
      <BackgroundSettings v-else-if="ui.settingsTab === 'background'" />
      <SearchSettings v-else-if="ui.settingsTab === 'search'" />
      <WidgetSettings v-else-if="ui.settingsTab === 'widgets'" />
      <NetworkSettings v-else-if="ui.settingsTab === 'network'" />
      <DataSettings v-else-if="ui.settingsTab === 'data'" />
      <AboutSettings v-else />
    </div>
    <p class="autosave">修改会自动保存</p>
  </Modal>
</template>

<style scoped>
.tabs {
  display: flex;
  flex-wrap: nowrap;
  gap: 4px;
  margin-bottom: 16px;
  position: sticky;
  top: -6px;
  z-index: 1;
  padding: 6px 0;
  overflow-x: auto;
  scrollbar-width: none;
  background: var(--panel-bg);
  -webkit-mask-image: linear-gradient(to right, #000 calc(100% - 16px), transparent);
  mask-image: linear-gradient(to right, #000 calc(100% - 16px), transparent);
}
.tabs::-webkit-scrollbar {
  display: none;
}
.tabs button {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  gap: 5px;
  height: 32px;
  padding: 0 10px;
  border: none;
  border-radius: 8px;
  background: transparent;
  color: var(--panel-muted);
  cursor: pointer;
  font-size: 13px;
}
.tabs button:hover {
  background: var(--hover-bg);
}
.tabs button.on {
  background: rgba(var(--primary-rgb), 0.14);
  color: var(--primary);
}
.autosave {
  margin: 20px 0 0;
  font-size: 12px;
  color: var(--panel-muted);
  text-align: center;
}
.panel :deep(.field),
.panel :deep(.switch-row) {
  margin-bottom: 12px;
}
.panel :deep(.field:last-child),
.panel :deep(.switch-row:last-child) {
  margin-bottom: 0;
}
</style>
