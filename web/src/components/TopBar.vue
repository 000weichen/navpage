<script setup lang="ts">
import { computed } from 'vue'
import { Globe, House, ListChecks, LogIn, LogOut, Menu, Radar, Search, Settings, SquarePen } from 'lucide-vue-next'
import type { NetworkMode } from '../types'
import { useAppStore } from '../stores/app'
import { errMsg, useUiStore } from '../stores/ui'

const store = useAppStore()
const ui = useUiStore()

// 本设备的网络模式：跟随设置 -> 内网 -> 外网 -> 跟随设置
const order: (NetworkMode | '')[] = ['', 'internal', 'external']
const netLabel = computed(() => {
  const effective = store.useInternal ? '内网' : '外网'
  return store.networkOverride ? effective : `自动·${effective}`
})
const netIcon = computed(() => (store.useInternal ? House : Globe))

function cycleNetwork() {
  const i = order.indexOf(store.networkOverride)
  const next = order[(i + 1) % order.length]
  store.setNetworkOverride(next)
  ui.toast(next === '' ? '已切换为自动识别内外网' : next === 'internal' ? '已切换为内网地址' : '已切换为外网地址')
}

async function logout() {
  try {
    await store.logout()
    ui.toast('已退出登录')
  } catch (e) {
    ui.toast(errMsg(e), 'error')
  }
}
</script>

<template>
  <header class="topbar">
    <button type="button" class="chip-btn menu-btn" aria-label="打开分组菜单" @click="ui.drawerOpen = true">
      <Menu :size="18" />
    </button>
    <div class="spacer" />
    <button type="button" class="chip-btn" aria-label="快速跳转（Ctrl+K）" title="快速跳转（Ctrl+K）" @click="ui.paletteOpen = true">
      <Search :size="16" />
      <kbd class="kbd">Ctrl K</kbd>
    </button>
    <button
      type="button"
      class="chip-btn"
      :title="`当前使用${store.useInternal ? '内网' : '外网'}地址，点击切换（仅对本设备生效）`"
      :aria-label="`网络模式：${netLabel}，点击切换`"
      @click="cycleNetwork"
    >
      <component :is="netIcon" :size="16" />
      <span class="txt">{{ netLabel }}</span>
    </button>
    <template v-if="store.admin">
      <button
        type="button"
        class="chip-btn"
        :class="{ active: store.selectMode }"
        :aria-pressed="store.selectMode"
        title="批量选择：选中多个书签后删除"
        @click="store.setSelectMode(!store.selectMode)"
      >
        <ListChecks :size="16" />
        <span class="txt">{{ store.selectMode ? '完成' : '选择' }}</span>
      </button>
      <button
        type="button"
        class="chip-btn"
        :class="{ active: store.editMode }"
        :aria-pressed="store.editMode"
        title="编辑模式：拖拽排序、编辑书签"
        @click="store.editMode = !store.editMode"
      >
        <SquarePen :size="16" />
        <span class="txt">{{ store.editMode ? '完成' : '编辑' }}</span>
      </button>
      <button type="button" class="chip-btn" aria-label="扫描局域网服务" title="扫描局域网服务" @click="ui.scanOpen = true">
        <Radar :size="16" />
      </button>
      <button type="button" class="chip-btn" aria-label="设置" title="设置" @click="ui.openSettings()">
        <Settings :size="16" />
      </button>
      <button type="button" class="chip-btn" aria-label="退出登录" title="退出登录" @click="logout">
        <LogOut :size="16" />
      </button>
    </template>
    <button v-else type="button" class="chip-btn" aria-label="管理员登录" title="管理员登录" @click="ui.loginOpen = true">
      <LogIn :size="16" />
    </button>
  </header>
</template>

<style scoped>
.topbar {
  position: sticky;
  top: 0;
  z-index: 10;
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 14px 20px;
}
.spacer {
  flex: 1;
}
.menu-btn {
  display: none;
}
.kbd {
  font-family: inherit;
  font-size: 11px;
  opacity: 0.8;
}
@media (max-width: 768px) {
  .menu-btn {
    display: inline-flex;
  }
  .topbar {
    padding: 10px 12px;
  }
  .txt,
  .kbd {
    display: none;
  }
}
</style>
