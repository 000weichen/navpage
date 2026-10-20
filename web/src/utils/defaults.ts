import type { BookmarkInput, Settings } from '../types'

// 与后端 DefaultSettings 一致，仅用于数据加载前的初始渲染
export function defaultSettings(): Settings {
  return {
    title: '我的导航',
    theme: {
      mode: 'auto', preset: 'glass', primary: '#3b82f6', cardStyle: 'glass', cardOpacity: 0.55,
      radius: 14, iconSize: 44, columns: 0, textColor: '', cardLayout: 'row', showDesc: true,
      sidebarStyle: 'glass', sidebarOpacity: 0.72, sidebarLayout: 'floating', sidebarAlign: 'top',
    },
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
    newTab: true, statusCheck: true, private: false,
  }
}
