<script setup lang="ts" generic="T extends string">
defineProps<{ options: { value: T; label: string }[]; label: string }>()
const model = defineModel<T>({ required: true })
</script>

<template>
  <div class="seg" role="radiogroup" :aria-label="label">
    <button
      v-for="o in options"
      :key="o.value"
      type="button"
      role="radio"
      :aria-checked="model === o.value"
      :class="{ on: model === o.value }"
      @click="model = o.value"
    >
      {{ o.label }}
    </button>
  </div>
</template>

<style scoped>
.seg {
  display: flex;
  flex-wrap: wrap;
  gap: 2px;
  padding: 3px;
  border-radius: 10px;
  background: var(--input-bg);
  border: 1px solid var(--panel-border);
}
.seg button {
  flex: 1 1 auto;
  min-width: 0;
  min-height: 30px;
  height: auto;
  padding: 4px 10px;
  white-space: normal;
  border: none;
  border-radius: 7px;
  background: transparent;
  color: var(--panel-muted);
  cursor: pointer;
  font-size: 13px;
}
.seg button.on {
  background: var(--primary);
  color: var(--on-primary);
}
</style>
