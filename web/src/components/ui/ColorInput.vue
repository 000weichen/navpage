<script setup lang="ts">
import { ref, useId, watch } from 'vue'

const props = withDefaults(defineProps<{ label: string; allowEmpty?: boolean; emptyLabel?: string }>(), {
  allowEmpty: false,
  emptyLabel: '自动',
})
const model = defineModel<string>({ required: true })
const id = useId()
const text = ref(model.value)
watch(model, (v) => (text.value = v))

function commit() {
  const v = text.value.trim()
  if (/^#([0-9a-f]{3}|[0-9a-f]{6})$/i.test(v) || (props.allowEmpty && v === '')) model.value = v
  else text.value = model.value
}
</script>

<template>
  <div class="field">
    <label :for="id">{{ label }}</label>
    <div class="row">
      <input
        type="color"
        class="swatch"
        :value="model || '#ffffff'"
        :aria-label="label + '（取色器）'"
        @input="model = ($event.target as HTMLInputElement).value"
      />
      <input :id="id" v-model="text" class="input grow" maxlength="7" :placeholder="allowEmpty ? emptyLabel : '#000000'" @change="commit" />
      <button v-if="allowEmpty && model" type="button" class="btn btn-sm" @click="model = ''">{{ emptyLabel }}</button>
    </div>
  </div>
</template>

<style scoped>
.swatch {
  width: 38px;
  height: 38px;
  padding: 2px;
  border-radius: 10px;
  border: 1px solid var(--panel-border);
  background: var(--input-bg);
  cursor: pointer;
  flex-shrink: 0;
}
</style>
