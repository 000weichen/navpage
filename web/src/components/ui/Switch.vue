<script setup lang="ts">
import { useId } from 'vue'

defineProps<{ label: string; hint?: string; disabled?: boolean }>()
const model = defineModel<boolean>({ required: true })
const id = useId()
</script>

<template>
  <div class="switch-row">
    <div class="text">
      <label :for="id">{{ label }}</label>
      <div v-if="hint" class="field-hint">{{ hint }}</div>
    </div>
    <button
      :id="id"
      type="button"
      role="switch"
      class="switch"
      :aria-checked="model"
      :disabled="disabled"
      @click="model = !model"
    >
      <span class="knob" />
    </button>
  </div>
</template>

<style scoped>
.switch-row {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 14px;
}
.text {
  flex: 1;
  min-width: 0;
}
.text label {
  font-size: 13px;
  font-weight: 500;
}
.switch {
  position: relative;
  flex-shrink: 0;
  width: 40px;
  height: 22px;
  border-radius: 11px;
  border: none;
  background: rgba(128, 128, 128, 0.35);
  cursor: pointer;
  transition: background 0.15s;
  padding: 0;
}
.switch[aria-checked='true'] {
  background: var(--primary);
}
.switch:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
.knob {
  position: absolute;
  top: 3px;
  left: 3px;
  width: 16px;
  height: 16px;
  border-radius: 50%;
  background: #fff;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.25);
  transition: transform 0.15s;
}
.switch[aria-checked='true'] .knob {
  transform: translateX(18px);
}
</style>
