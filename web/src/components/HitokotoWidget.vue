<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { api } from '../api'
import { useAppStore } from '../stores/app'

const store = useAppStore()
const compact = computed(() => store.settings.widgets.compact)
const quote = ref<{ text: string; from: string } | null>(null)
const loading = ref(false)

async function load() {
  loading.value = true
  try {
    quote.value = await api.hitokoto()
  } catch {
    /* 一言失败不影响主页面 */
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <button v-if="quote" type="button" class="hito" :class="{ compact }" title="点击换一句" :disabled="loading" @click="load">
    <span class="text">「{{ quote.text }}」</span>
    <span v-if="quote.from" class="from">—— {{ quote.from }}</span>
  </button>
</template>

<style scoped>
.hito {
  display: block;
  max-width: 680px;
  margin: 0 auto 20px;
  padding: 4px 10px;
  border: none;
  border-radius: 8px;
  background: transparent;
  color: var(--bg-text);
  text-shadow: var(--bg-text-shadow);
  font-size: 15px;
  text-align: center;
  cursor: pointer;
  opacity: 0.9;
}
.hito:hover {
  background: rgba(255, 255, 255, 0.08);
}
/* 紧凑模式：一行小字，放不下就省略 */
.hito.compact {
  max-width: min(560px, 100%);
  margin-bottom: 18px;
  font-size: 12.5px;
  opacity: 0.75;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.from {
  margin-left: 6px;
  font-size: 12px;
  opacity: 0.8;
}
</style>
