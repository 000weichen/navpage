<script setup lang="ts">
import { nextTick, onBeforeUnmount, ref, useId, watch } from 'vue'
import { X } from 'lucide-vue-next'

const props = withDefaults(
  defineProps<{ open: boolean; title: string; width?: string; drawer?: boolean }>(),
  { width: '520px', drawer: false },
)
const emit = defineEmits<{ 'update:open': [boolean] }>()

const titleId = useId()
const panel = ref<HTMLElement | null>(null)
let lastFocus: HTMLElement | null = null

// 后打开的弹窗叠在上面（例如编辑分组里点删除弹出的确认框）。
// 不能依赖 DOM 顺序：异步加载的编辑器会晚于确认框插入 body，同层级时会盖住它。
const zIndex = ref(MODAL_BASE_Z)
let stacked = false
function push() {
  if (stacked) return
  stacked = true
  zIndex.value = MODAL_BASE_Z + ++openCount
}
function pop() {
  if (!stacked) return
  stacked = false
  openCount--
}

const FOCUSABLE = 'button:not([disabled]), [href], input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])'

function close() {
  emit('update:open', false)
}

function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape') {
    e.stopPropagation()
    close()
    return
  }
  // 简单的焦点陷阱：Tab 在弹窗内循环
  if (e.key === 'Tab' && panel.value) {
    const els = Array.from(panel.value.querySelectorAll<HTMLElement>(FOCUSABLE)).filter((el) => el.offsetParent !== null)
    if (!els.length) return
    const first = els[0]
    const last = els[els.length - 1]
    if (e.shiftKey && document.activeElement === first) {
      e.preventDefault()
      last.focus()
    } else if (!e.shiftKey && document.activeElement === last) {
      e.preventDefault()
      first.focus()
    }
  }
}

watch(
  () => props.open,
  async (open) => {
    if (open) {
      push()
      lastFocus = document.activeElement as HTMLElement | null
      await nextTick()
      const auto = panel.value?.querySelector<HTMLElement>('[autofocus]')
      const first = auto ?? panel.value?.querySelector<HTMLElement>('input, select, textarea') ?? panel.value
      first?.focus()
    } else {
      pop()
      lastFocus?.focus?.()
    }
  },
  { immediate: true },
)

onBeforeUnmount(() => {
  pop()
  lastFocus?.focus?.()
})
</script>

<script lang="ts">
// 所有弹窗共享的层级计数：从 100 起按打开顺序递增，同时打开的通常只有 2~3 个，
// 仍低于命令面板（120）、右键菜单（200）和提示消息（300）
const MODAL_BASE_Z = 100
let openCount = 0
</script>

<template>
  <Teleport to="body">
    <Transition :name="drawer ? 'drawer' : 'modal'">
      <div
        v-if="open"
        class="overlay"
        :class="{ 'is-drawer': drawer }"
        :style="{ zIndex }"
        @mousedown.self="close"
        @keydown="onKeydown"
      >
        <div
          ref="panel"
          class="panel"
          role="dialog"
          aria-modal="true"
          :aria-labelledby="titleId"
          tabindex="-1"
          :style="{ width: drawer ? undefined : width }"
        >
          <header class="head">
            <h2 :id="titleId">{{ title }}</h2>
            <slot name="head-extra" />
            <button type="button" class="btn btn-icon btn-sm btn-ghost" aria-label="关闭" @click="close">
              <X :size="18" />
            </button>
          </header>
          <div class="body">
            <slot />
          </div>
          <footer v-if="$slots.footer" class="foot">
            <slot name="footer" />
          </footer>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<style scoped>
.overlay {
  position: fixed;
  inset: 0;
  z-index: 100;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 16px;
  background: rgba(0, 0, 0, 0.4);
}
.panel {
  max-width: 100%;
  max-height: calc(100vh - 32px);
  display: flex;
  flex-direction: column;
  background: var(--panel-bg);
  color: var(--panel-fg);
  border: 1px solid var(--panel-border);
  border-radius: 16px;
  box-shadow: 0 24px 64px rgba(0, 0, 0, 0.3);
  -webkit-backdrop-filter: blur(20px);
  backdrop-filter: blur(20px);
  outline: none;
}
.is-drawer {
  justify-content: flex-end;
  padding: 0;
}
.is-drawer .panel {
  width: min(460px, 100vw);
  height: 100%;
  max-height: 100%;
  border-radius: 0;
  border-width: 0 0 0 1px;
}
.head {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 14px 16px 10px 20px;
}
.head h2 {
  flex: 1;
  margin: 0;
  font-size: 16px;
  font-weight: 600;
}
.body {
  padding: 6px 20px 16px;
  overflow: auto;
  flex: 1;
}
.foot {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 8px;
  padding: 12px 20px 16px;
  border-top: 1px solid var(--panel-border);
}
.modal-enter-active,
.modal-leave-active {
  transition: opacity 0.15s;
}
.modal-enter-active .panel,
.modal-leave-active .panel {
  transition: transform 0.15s;
}
.modal-enter-from,
.modal-leave-to {
  opacity: 0;
}
.modal-enter-from .panel,
.modal-leave-to .panel {
  transform: scale(0.97);
}
.drawer-enter-active,
.drawer-leave-active {
  transition: opacity 0.2s;
}
.drawer-enter-active .panel,
.drawer-leave-active .panel {
  transition: transform 0.2s;
}
.drawer-enter-from,
.drawer-leave-to {
  opacity: 0;
}
.drawer-enter-from .panel,
.drawer-leave-to .panel {
  transform: translateX(100%);
}
@media (max-width: 640px) {
  .overlay:not(.is-drawer) {
    align-items: flex-end;
    padding: 0;
  }
  .overlay:not(.is-drawer) .panel {
    width: 100% !important;
    border-radius: 16px 16px 0 0;
    max-height: 92vh;
    /* dvh 随手机浏览器地址栏收起/展开变化，避免底部按钮被遮住 */
    max-height: 92dvh;
  }
  /* 底部弹出时，按钮栏避开 iPhone 底部横条 */
  .overlay:not(.is-drawer) .foot,
  .overlay:not(.is-drawer) .body:last-child {
    padding-bottom: max(16px, env(safe-area-inset-bottom));
  }
  .is-drawer .body {
    padding-bottom: max(16px, env(safe-area-inset-bottom));
  }
}
</style>
