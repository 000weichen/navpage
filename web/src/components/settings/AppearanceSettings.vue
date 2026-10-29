<script setup lang="ts">
import { computed } from 'vue'
import { useAppStore } from '../../stores/app'
import type { CardLayout, CardStyle, SidebarAlign, SidebarLayout, ThemeMode } from '../../types'
import { presets, sidebarSeeThrough, type Preset } from '../../utils/theme'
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
const swatches = ['#0369a1', '#0f766e', '#3b82f6', '#6366f1', '#8b5cf6', '#ec4899', '#f59e0b', '#10b981', '#0f172a']
// 侧边栏设置不属于预设主题，修改时不标记为「自定义」
const sidebarLayouts: { value: SidebarLayout; label: string }[] = [
  { value: 'floating', label: '悬浮圆角' },
  { value: 'docked', label: '贴边' },
]
const sidebarAligns: { value: SidebarAlign; label: string }[] = [
  { value: 'top', label: '靠上' },
  { value: 'center', label: '居中' },
  { value: 'bottom', label: '靠下' },
]
const seeThrough = computed(() => sidebarSeeThrough(theme.value))
const activeNote = computed(() => presets.find((p) => p.id === theme.value.preset)?.note ?? '')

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

    <section>
      <h3 class="settings-sec">预设</h3>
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
            :title="p.note || p.name"
            @click="applyPreset(p)"
          >
            <span class="sw" :style="{ background: p.theme.primary }" />
            <span class="preset-name">{{ p.name }}</span>
          </button>
        </div>
        <p v-if="activeNote" class="field-hint preset-note">推荐背景：{{ activeNote }}</p>
      </div>
    </section>

    <section>
      <h3 class="settings-sec">颜色</h3>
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
      <ColorInput v-model="theme.textColor" label="背景上的文字颜色" allow-empty empty-label="自动（白色）" @update:model-value="custom" />
    </section>

    <section>
      <h3 class="settings-sec">卡片</h3>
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
    </section>

    <section>
      <h3 class="settings-sec">侧边栏</h3>
      <div class="field">
        <span class="field-label">侧边栏样式</span>
        <Segmented v-model="theme.sidebarStyle" :options="styles" label="侧边栏样式" />
      </div>
      <Slider
        v-if="theme.sidebarStyle !== 'transparent'"
        v-model="theme.sidebarOpacity"
        label="侧边栏不透明度"
        :min="0"
        :max="1"
        :step="0.05"
        percent
      />
      <div class="field">
        <span class="field-label">侧边栏形状</span>
        <Segmented v-model="theme.sidebarLayout" :options="sidebarLayouts" label="侧边栏形状" />
      </div>
      <div class="field">
        <span class="field-label">侧边栏分组位置</span>
        <Segmented v-model="theme.sidebarAlign" :options="sidebarAligns" label="侧边栏分组位置" />
        <span class="field-hint">
          <template v-if="seeThrough">文字直接显示在壁纸上，颜色跟随「背景上的文字颜色」。</template>
          手机上侧边栏是弹出的抽屉，始终使用不透明背景。
        </span>
      </div>
    </section>
  </div>
</template>

<style scoped>
.presets {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 8px;
}
.preset {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
  height: 38px;
  padding: 0 10px;
  border-radius: var(--radius-sm);
  border: 1px solid var(--panel-border);
  background: var(--input-bg);
  cursor: pointer;
  font-size: 13px;
}
.preset.on {
  border-color: var(--primary);
  box-shadow: 0 0 0 2px rgba(var(--primary-rgb), 0.25);
}
.preset-name {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.preset-note {
  margin: 8px 0 0;
}
.sw {
  flex-shrink: 0;
  width: 14px;
  height: 14px;
  border-radius: 50%;
}
@media (max-width: 420px) {
  .presets {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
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
