// 与后端 internal/store/models.go 保持一致

export type IconType = 'auto' | 'upload' | 'url' | 'letter'

export interface BookmarkIcon {
  type: IconType
  value: string
}

export interface Bookmark {
  id: string
  title: string
  url: string
  internalUrl: string
  description: string
  icon: BookmarkIcon
  newTab: boolean
  statusCheck: boolean
  private: boolean
  /** 多个标签。旧数据缺失时为空数组 */
  tags: string[]
}

export type BookmarkInput = Omit<Bookmark, 'id'>

/** 批量修改的开关字段，未提供的字段不修改。 */
export type BookmarkPatch = Partial<Pick<Bookmark, 'private' | 'statusCheck' | 'newTab'>>

export interface Group {
  id: string
  name: string
  icon: string
  private: boolean
  bookmarks: Bookmark[]
}

export interface GroupInput {
  name: string
  icon: string
  private: boolean
}

export type ThemeMode = 'light' | 'dark' | 'auto'
export type CardStyle = 'glass' | 'solid' | 'transparent'
export type CardLayout = 'row' | 'tile'

export interface Theme {
  mode: ThemeMode
  preset: string
  primary: string
  cardStyle: CardStyle
  cardOpacity: number
  radius: number
  iconSize: number
  columns: number
  textColor: string
  cardLayout: CardLayout
  showDesc: boolean
  sidebarStyle: CardStyle
  sidebarOpacity: number
  sidebarLayout: SidebarLayout
  sidebarAlign: SidebarAlign
}

/** floating：四周留白的悬浮圆角面板；docked：贴着屏幕左边。 */
export type SidebarLayout = 'floating' | 'docked'

/** 分组列表在侧边栏中的垂直位置（标题始终在顶部，收起按钮始终在底部）。 */
export type SidebarAlign = 'top' | 'center' | 'bottom'

export type BackgroundType = 'bing' | 'upload' | 'url' | 'color' | 'gradient'

export interface Background {
  type: BackgroundType
  upload: string
  url: string
  color: string
  gradient: { from: string; to: string; angle: number }
  blur: number
  mask: number
}

export interface Engine {
  id: string
  name: string
  url: string
}

export interface SearchSettings {
  enabled: boolean
  engine: string
  engines: Engine[]
  newTab: boolean
}

export type WeatherProvider = 'openmeteo' | 'qweather'

export interface WeatherSettings {
  enabled: boolean
  provider: WeatherProvider
  city: string
  useCoords: boolean
  lat: number
  lon: number
}

export interface Widgets {
  clock: boolean
  showSeconds: boolean
  hour12: boolean
  date: boolean
  hitokoto: boolean
  weather: WeatherSettings
  /** 在书签上方显示“最近常用” */
  frequent: boolean
  /** 紧凑模式：缩小时钟，书签更靠上 */
  compact: boolean
}

export type NetworkMode = 'auto' | 'internal' | 'external'

export interface Settings {
  title: string
  theme: Theme
  background: Background
  search: SearchSettings
  widgets: Widgets
  layout: { sidebarCollapsed: boolean; maxWidth: number }
  network: { mode: NetworkMode; internalHosts: string[] }
}

export interface AppData {
  version: number
  settings: Settings
  groups: Group[]
}

export interface Bootstrap {
  admin: boolean
  docker: boolean
  version: string
  data: AppData
}

export interface StatusResult {
  online: boolean
  code?: number
  latency: number
  error?: string
  checkedAt: string
}

export type WeatherIcon = 'clear' | 'partly' | 'cloudy' | 'overcast' | 'fog' | 'drizzle' | 'rain' | 'snow' | 'thunder'

export interface WeatherData {
  provider: string
  location: string
  temp: number
  feelsLike: number
  humidity: number
  windSpeed: number
  text: string
  icon: WeatherIcon
  isDay: boolean
  daily: { date: string; max: number; min: number; text: string; icon: WeatherIcon }[]
  updatedAt: string
}

export interface Meta {
  title: string
  description: string
  icon: string
}

export interface ScanResult {
  ip: string
  port: number
  url: string
  title: string
  service: string
  icon: string
  /** 建议的书签名称（后端已过滤无意义标题） */
  name: string
  /** 服务类别（影音媒体、网络设备等），识别不了时为空 */
  category: string
}

export interface ScanSnapshot {
  id: string
  targets: string
  state: 'running' | 'done' | 'canceled'
  total: number
  done: number
  results: ScanResult[]
  startedAt: string
  finishedAt?: string
}

/** 浏览器书签文件中的一个文件夹（嵌套文件夹已拍平）。 */
export interface ImportFolder {
  name: string
  bookmarks: { title: string; url: string }[]
}

export interface ImportResult {
  groups: number
  bookmarks: number
  duplicates: number
  invalid: number
}

export interface ScanInfo {
  suggestions: string[]
  ports: number[]
  maxHosts: number
  maxProbes: number
  docker: boolean
}

export interface DockerContainer {
  id: string
  name: string
  image: string
  state: string
  ports: { private: number; public: number; ip: string }[]
  labelName?: string
  labelUrl?: string
}

export interface SecretsView {
  qweatherKeySet: boolean
  qweatherHost: string
  /** 是否设置了离线通知地址（地址本身带令牌，不会返回给浏览器） */
  notifySet: boolean
  notifyHost: string
}
