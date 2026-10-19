<script setup lang="ts">
import { computed } from 'vue'
import { useAppStore } from '../../stores/app'
import type { CardLayout, CardStyle, ThemeMode } from '../../types'
import { presets, type Preset } from '../../utils/theme'
import ColorInput from '../ui/ColorInput.vue'
import Segmented from '../ui/Segmented.vue'
import Slider from '../ui/Slider.vue'
import Switch from '../ui/Switch.vue'

const store = useAppStore()
const theme = computed(() => store.settings.theme)

const modes: { value: ThemeMode; label: string }[] = [
  { value: 'auto', label: '跟随系统' },
  { value: 'light', label: '浅色' },
  { value: 'dark', label: '深色' },
]
const styles: { value: CardStyle; label: string }[] = [
  { value: 'glass', label: '毛玻璃' },
  { value: 'solid', label: '实色' },
  { value: 'transparent', label: '透明' },
]
const layouts: { value: CardLayout; label: string }[] = [
  { value: 'row', label: '横向（图标+文字）' },
  { value: 'tile', label: '方块（图标在上）' },
]
const swatches = ['#3b82f6', '#6366f1', '#8b5cf6', '#ec4899', '#ef4444', '#f59e0b', '#10b981', '#06b6d4', '#0f172a']

function applyPreset(p: Preset) {
  Object.assign(store.settings.theme, p.theme, { preset: p.id })
}

// 手动调整后标记为自定义
function custom() {
  theme.value.preset = 'custom'
}
</script>

<template>
  <div>
    <div class="field">
      <label for="site-title">站点标题</label>
      <input id="site-title" v-model="store.settings.title" class="input" maxlength="40" />
    </div>

    <div class="field">
      <span class="field-label">预设主题</span>
      <div class="presets">
        <button
          v-for="p in presets"
          :key="p.id"
          type="button"
          class="preset"
          :class="{ on: theme.preset === p.id }"
          :aria-pressed="theme.preset === p.id"
          @click="applyPreset(p)"
        >
          <span class="sw" :style="{ background: p.theme.primary }" />
          {{ p.name }}
        </button>
      </div>
    </div>

    <div class="field">
      <span class="field-label">颜色模式</span>
      <Segmented v-model="theme.mode" :options="modes" label="颜色模式" />
    </div>

    <div class="field">
      <span class="field-label">主题色</span>
      <div class="swatches">
        <button
          v-for="c in swatches"
          :key="c"
          type="button"
          class="swatch"
          :class="{ on: theme.primary === c }"
          :style="{ background: c }"
          :aria-label="'主题色 ' + c"
          @click="theme.primary = c; custom()"
        />
      </div>
    </div>
    <ColorInput v-model="theme.primary" label="自定义主题色" @update:model-value="custom" />

    <div class="field">
      <span class="field-label">卡片样式</span>
      <Segmented v-model="theme.cardStyle" :options="styles" label="卡片样式" @update:model-value="custom" />
    </div>
    <Slider v-if="theme.cardStyle !== 'transparent'" v-model="theme.cardOpacity" label="卡片不透明度" :min="0" :max="1" :step="0.05" percent @update:model-value="custom" />

    <div class="field">
      <span class="field-label">卡片布局</span>
      <Segmented v-model="theme.cardLayout" :options="layouts" label="卡片布局" @update:model-value="custom" />
    </div>
    <Switch v-if="theme.cardLayout === 'row'" v-model="theme.showDesc" label="显示书签描述" />

    <Slider v-model="theme.radius" label="圆角" :min="0" :max="32" unit="px" @update:model-value="custom" />
    <Slider v-model="theme.iconSize" label="图标大小" :min="24" :max="96" :step="2" unit="px" @update:model-value="custom" />
    <Slider v-model="theme.columns" label="每行列数（0 = 自动）" :min="0" :max="12" @update:model-value="custom" />
    <Slider v-model="store.settings.layout.maxWidth" label="内容最大宽度" :min="720" :max="3000" :step="20" unit="px" />

    <ColorInput v-model="theme.textColor" label="背景上的文字颜色" allow-empty empty-label="自动（白色）" @update:model-value="custom" />
  </div>
</template>

<style scoped>
.presets {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 8px;
}
.preset {
  display: flex;
  align-items: center;
  gap: 8px;
  height: 38px;
  padding: 0 10px;
  border-radius: 10px;
  border: 1px solid var(--panel-border);
  background: var(--input-bg);
  cursor: pointer;
  font-size: 13px;
}
.preset.on {
  border-color: var(--primary);
  box-shadow: 0 0 0 2px rgba(var(--primary-rgb), 0.25);
}
.sw {
  width: 14px;
  height: 14px;
  border-radius: 50%;
}
.swatches {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
.swatch {
  width: 28px;
  height: 28px;
  border-radius: 50%;
  border: 2px solid transparent;
  cursor: pointer;
  box-shadow: inset 0 0 0 1px rgba(0, 0, 0, 0.1);
}
.swatch.on {
  border-color: var(--panel-fg);
}
</style>
