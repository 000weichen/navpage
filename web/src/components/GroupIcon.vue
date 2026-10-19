<script setup lang="ts">
import { computed } from 'vue'
import { Folder } from 'lucide-vue-next'
import { lucideOf } from '../utils/icons'

const props = withDefaults(defineProps<{ icon: string; size?: number }>(), { size: 18 })
const comp = computed(() => (props.icon ? lucideOf(props.icon) : Folder))
const text = computed(() => (props.icon && !props.icon.startsWith('lucide:') ? props.icon : ''))
</script>

<template>
  <span class="gicon" :style="{ width: size + 'px', height: size + 'px', fontSize: size * 0.9 + 'px' }" aria-hidden="true">
    <component :is="comp" v-if="comp" :size="size" />
    <template v-else-if="text">{{ text }}</template>
    <Folder v-else :size="size" />
  </span>
</template>

<style scoped>
.gicon {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  line-height: 1;
}
</style>
