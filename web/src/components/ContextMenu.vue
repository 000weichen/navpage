<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useUiStore, type MenuItem } from '../stores/ui'

const ui = useUiStore()
const el = ref<HTMLElement | null>(null)
const pos = ref({ x: 0, y: 0 })

// 打开时把菜单限制在视口内，并聚焦第一项
watch(
  () => ui.menu.open && ui.menu,
  async () => {
    if (!ui.menu.open) return
    pos.value = { x: ui.menu.x, y: ui.menu.y }
    await nextTick()
    const r = el.value?.getBoundingClientRect()
    if (r) {
      pos.value = {
        x: Math.max(8, Math.min(ui.menu.x, innerWidth - r.width - 8)),
        y: Math.max(8, Math.min(ui.menu.y, innerHeight - r.height - 8)),
      }
    }
    el.value?.querySelector<HTMLElement>('button:not([disabled])')?.focus()
  },
)

function run(item: MenuItem) {
  ui.closeMenu()
  item.action?.()
}

function onKeydown(e: KeyboardEvent) {
  if (!ui.menu.open) return
  if (e.key === 'Escape') ui.closeMenu()
  if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
    e.preventDefault()
    const btns = Array.from(el.value?.querySelectorAll<HTMLElement>('button:not([disabled])') ?? [])
    const i = btns.indexOf(document.activeElement as HTMLElement)
    const next = e.key === 'ArrowDown' ? (i + 1) % btns.length : (i - 1 + btns.length) % btns.length
    btns[next]?.focus()
  }
}

function onPointer(e: Event) {
  if (ui.menu.open && el.value && !el.value.contains(e.target as Node)) ui.closeMenu()
}

onMounted(() => {
  window.addEventListener('keydown', onKeydown)
  window.addEventListener('mousedown', onPointer, true)
  window.addEventListener('scroll', ui.closeMenu, true)
  window.addEventListener('resize', ui.closeMenu)
})
onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKeydown)
  window.removeEventListener('mousedown', onPointer, true)
  window.removeEventListener('scroll', ui.closeMenu, true)
  window.removeEventListener('resize', ui.closeMenu)
})
</script>

<template>
  <Teleport to="body">
    <div v-if="ui.menu.open" ref="el" class="menu" role="menu" :style="{ left: pos.x + 'px', top: pos.y + 'px' }" @contextmenu.prevent>
      <template v-for="(item, i) in ui.menu.items" :key="i">
        <div v-if="item.divider" class="divider" role="separator" />
        <div v-else-if="item.header" class="header">
          <component :is="item.icon" v-if="item.icon" :size="14" />
          {{ item.label }}
        </div>
        <button
          v-else
          type="button"
          role="menuitem"
          :class="{ danger: item.danger }"
          :disabled="item.disabled"
          @click="run(item)"
        >
          <component :is="item.icon" v-if="item.icon" :size="15" />
          <span v-else class="pad" />
          {{ item.label }}
        </button>
      </template>
    </div>
  </Teleport>
</template>

<style scoped>
.menu {
  position: fixed;
  z-index: 200;
  min-width: 180px;
  max-height: 70vh;
  overflow-y: auto;
  padding: 6px;
  border-radius: 12px;
  background: var(--panel-bg);
  color: var(--panel-fg);
  border: 1px solid var(--panel-border);
  box-shadow: 0 12px 36px rgba(0, 0, 0, 0.25);
  -webkit-backdrop-filter: blur(20px);
  backdrop-filter: blur(20px);
}
button {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
  padding: 7px 10px;
  border: none;
  border-radius: 8px;
  background: transparent;
  text-align: left;
  cursor: pointer;
  font-size: 13px;
}
button:hover,
button:focus-visible {
  background: var(--hover-bg);
  outline: none;
}
button.danger {
  color: var(--danger);
}
.pad {
  width: 15px;
}
.header {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 6px 10px 2px;
  font-size: 12px;
  color: var(--panel-muted);
}
.divider {
  height: 1px;
  margin: 4px 6px;
  background: var(--panel-border);
}
</style>
