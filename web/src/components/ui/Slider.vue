<script setup lang="ts">
import { computed, useId } from 'vue'

const props = withDefaults(
  defineProps<{ label: string; min: number; max: number; step?: number; unit?: string; percent?: boolean }>(),
  { step: 1, unit: '', percent: false },
)
const model = defineModel<number>({ required: true })
const id = useId()
const display = computed(() => (props.percent ? `${Math.round(model.value * 100)}%` : `${model.value}${props.unit}`))
</script>

<template>
  <div class="field">
    <div class="row">
      <label :for="id" class="grow field-label">{{ label }}</label>
      <span class="val">{{ display }}</span>
    </div>
    <input
      :id="id"
      v-model.number="model"
      type="range"
      :min="min"
      :max="max"
      :step="step"
      :aria-valuetext="display"
    />
  </div>
</template>

<style scoped>
.val {
  font-size: 12px;
  color: var(--panel-muted);
  font-variant-numeric: tabular-nums;
}
input[type='range'] {
  width: 100%;
  accent-color: var(--primary);
}
</style>
