<script setup lang="ts">
import { CircleAlert, Check, Info, X } from 'lucide-vue-next'
import { useUiStore } from '../stores/ui'

const ui = useUiStore()
</script>

<template>
  <Teleport to="body">
    <div class="toasts" role="status" aria-live="polite">
      <TransitionGroup name="toast">
        <div v-for="t in ui.toasts" :key="t.id" class="toast" :class="t.type">
          <CircleAlert v-if="t.type === 'error'" :size="16" />
          <Check v-else-if="t.type === 'success'" :size="16" />
          <Info v-else :size="16" />
          <span class="msg">{{ t.message }}</span>
          <button
            v-if="t.action"
            type="button"
            class="action"
            @click="t.action.run(); ui.dismissToast(t.id)"
          >
            {{ t.action.label }}
          </button>
          <button type="button" class="close" aria-label="关闭提示" @click="ui.dismissToast(t.id)"><X :size="14" /></button>
        </div>
      </TransitionGroup>
    </div>
  </Teleport>
</template>

<style scoped>
.toasts {
  position: fixed;
  left: 50%;
  bottom: calc(24px + env(safe-area-inset-bottom));
  transform: translateX(-50%);
  z-index: 300;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  pointer-events: none;
}
.toast {
  display: flex;
  align-items: center;
  gap: 8px;
  max-width: min(480px, 92vw);
  padding: 9px 10px 9px 14px;
  border-radius: 12px;
  background: var(--panel-bg);
  color: var(--panel-fg);
  border: 1px solid var(--panel-border);
  box-shadow: 0 10px 30px rgba(0, 0, 0, 0.25);
  font-size: 13px;
  pointer-events: auto;
}
.toast.success svg:first-child {
  color: var(--success);
}
.toast.error svg:first-child {
  color: var(--danger);
}
.msg {
  flex: 1;
}
button {
  border: none;
  background: transparent;
  cursor: pointer;
  display: flex;
}
.close {
  opacity: 0.6;
  padding: 2px;
}
.action {
  padding: 3px 10px;
  border-radius: 7px;
  color: var(--primary);
  font-weight: 600;
  white-space: nowrap;
}
.action:hover {
  background: var(--hover-bg);
}
.toast-enter-active,
.toast-leave-active {
  transition: all 0.2s;
}
.toast-enter-from,
.toast-leave-to {
  opacity: 0;
  transform: translateY(8px);
}
</style>
