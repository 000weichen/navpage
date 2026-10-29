<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { useAppStore } from '../stores/app'
import WeatherWidget from './WeatherWidget.vue'

const store = useAppStore()
const w = computed(() => store.settings.widgets)
const now = ref(new Date())
let timer: ReturnType<typeof setInterval> | undefined

onMounted(() => {
  timer = setInterval(() => (now.value = new Date()), 1000)
})
onBeforeUnmount(() => clearInterval(timer))

const time = computed(() =>
  now.value.toLocaleTimeString('zh-CN', {
    hour: '2-digit',
    minute: '2-digit',
    second: w.value.showSeconds ? '2-digit' : undefined,
    hour12: w.value.hour12,
  }),
)
const date = computed(() =>
  now.value.toLocaleDateString('zh-CN', { month: 'long', day: 'numeric', weekday: 'long' }),
)
const visible = computed(() => w.value.clock || w.value.date || w.value.weather.enabled)
</script>

<template>
  <section v-if="visible" class="clock" :class="{ compact: w.compact }" aria-label="时间与天气">
    <time v-if="w.clock" class="time" :datetime="now.toISOString()">{{ time }}</time>
    <div class="sub">
      <span v-if="w.date">{{ date }}</span>
      <WeatherWidget v-if="w.weather.enabled" />
    </div>
  </section>
</template>

<style scoped>
.clock {
  display: flex;
  flex-direction: column;
  align-items: center;
  color: var(--bg-text);
  text-shadow: var(--bg-text-shadow);
  margin: 12px 0 22px;
}
.time {
  font-size: clamp(48px, 9vw, 72px);
  font-weight: 300;
  letter-spacing: 1px;
  line-height: 1.1;
  font-variant-numeric: tabular-nums;
}
.sub {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  justify-content: center;
  gap: 4px 16px;
  font-size: 15px;
  opacity: 0.92;
}
/* 紧凑模式：时间和日期天气排成一行，给书签腾出首屏空间 */
.clock.compact {
  flex-direction: row;
  flex-wrap: wrap;
  justify-content: center;
  align-items: baseline;
  gap: 4px 16px;
  margin: 4px 0 14px;
}
.compact .time {
  font-size: clamp(30px, 5vw, 40px);
  font-weight: 400;
}
.compact .sub {
  font-size: 13px;
}
@media (max-width: 640px) {
  .clock {
    margin: 4px 0 14px;
  }
  .clock:not(.compact) .time {
    font-size: 56px;
  }
}
</style>
