<script setup lang="ts">
import { computed } from 'vue'
import { useUiStore } from '../stores/ui'
import Modal from './ui/Modal.vue'

const ui = useUiStore()
const open = computed({
  get: () => ui.confirmState.open,
  set: (v: boolean) => {
    if (!v) ui.resolveConfirm(false)
  },
})
</script>

<template>
  <Modal v-model:open="open" :title="ui.confirmState.title" width="400px">
    <p class="msg">{{ ui.confirmState.message }}</p>
    <template #footer>
      <button type="button" class="btn" @click="ui.resolveConfirm(false)">取消</button>
      <button
        type="button"
        class="btn"
        :class="ui.confirmState.danger ? 'btn-primary danger' : 'btn-primary'"
        autofocus
        @click="ui.resolveConfirm(true)"
      >
        {{ ui.confirmState.confirmText }}
      </button>
    </template>
  </Modal>
</template>

<style scoped>
.msg {
  margin: 0;
  line-height: 1.7;
}
.danger {
  background: var(--danger);
  color: #fff;
}
</style>
