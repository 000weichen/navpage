import type { BookmarkInput, Settings, Theme } from '../types'
import { presets } from './theme'

/** 与后端 DefaultSettings、预设「清透冰蓝」一致。 */
function defaultTheme(): Theme {
  const ice = presets.find((p) => p.id === 'ice')?.theme ?? {}
  return {
    mode: ice.mode ?? 'auto',
    preset: 'ice',
    primary: ice.primary ?? '#0369a1',
    cardStyle: ice.cardStyle ?? 'glass',
    cardOpacity: ice.cardOpacity ?? 0.76,
    radius: ice.radius ?? 16,
    iconSize: ice.iconSize ?? 44,
    columns: 0,
    textColor: ice.textColor ?? '',
    cardLayout: ice.cardLayout ?? 'row',
    showDesc: ice.showDesc ?? true,
    sidebarStyle: ice.sidebarStyle ?? 'glass',
    sidebarOpacity: ice.sidebarOpacity ?? 0.78,
    sidebarLayout: ice.sidebarLayout ?? 'floating',
    sidebarAlign: ice.sidebarAlign ?? 'top',
  }
}

// 与后端 DefaultSettings 一致，仅用于数据加载前的初始渲染
export function defaultSettings(): Settings {
  return {
    title: '我的导航',
    theme: defaultTheme(),
    background: {
      type: 'bing', upload: '', url: '', color: '#1e293b',
      gradient: { from: '#4f46e5', to: '#06b6d4', angle: 135 }, blur: 0, mask: 0.25,
    },
    search: { enabled: true, engine: 'bing', engines: [], newTab: true },
    widgets: {
      clock: true, showSeconds: false, hour12: false, date: true, hitokoto: true, frequent: true, compact: false,
      weather: { enabled: false, provider: 'openmeteo', city: '北京', useCoords: false, lat: 0, lon: 0 },
    },
    layout: { sidebarCollapsed: false, maxWidth: 1200 },
    network: { mode: 'auto', internalHosts: [] },
  }
}

export function emptyBookmark(): BookmarkInput {
  return {
    title: '', url: '', internalUrl: '', description: '', icon: { type: 'auto', value: '' },
    newTab: true, statusCheck: true, private: false, tags: [],
  }
}
