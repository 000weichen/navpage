<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { api } from '../api'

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
  <button v-if="quote" type="button" class="hito" title="点击换一句" :disabled="loading" @click="load">
    <span class="text">「{{ quote.text }}」</span>
    <span v-if="quote.from" class="from">—— {{ quote.from }}</span>
  </button>
</template>

<style scoped>
.hito {
  display: block;
  max-width: 680px;
  margin: 0 auto 28px;
  padding: 4px 10px;
  border: none;
  border-radius: 8px;
  background: transparent;
  color: var(--bg-text);
  text-shadow: var(--bg-text-shadow);
  font-size: 14px;
  text-align: center;
  cursor: pointer;
  opacity: 0.9;
}
.hito:hover {
  background: rgba(255, 255, 255, 0.08);
}
.from {
  margin-left: 6px;
  font-size: 12px;
  opacity: 0.8;
}
</style>
