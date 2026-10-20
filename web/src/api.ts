import type {
  AppData, Bookmark, BookmarkInput, BookmarkPatch, Bootstrap, DockerContainer, Group, GroupInput, ImportFolder, ImportResult, Meta, ScanInfo,
  ScanSnapshot, SecretsView, Settings, StatusResult, WeatherData,
} from './types'

export class ApiError extends Error {
  constructor(public status: number, message: string) {
    super(message)
  }
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  // 自定义请求头用于 CSRF 防护，后端会拒绝缺少它的写请求
  const headers: Record<string, string> = { 'X-Requested-With': 'XMLHttpRequest' }
  let payload: BodyInit | undefined
  if (body instanceof FormData) {
    payload = body
  } else if (body !== undefined) {
    headers['Content-Type'] = 'application/json'
    payload = JSON.stringify(body)
  }
  let res: Response
  try {
    res = await fetch(path, { method, headers, body: payload, credentials: 'same-origin' })
  } catch {
    throw new ApiError(0, '网络错误，无法连接服务器')
  }
  if (res.status === 204) return undefined as T
  const text = await res.text()
  let json: unknown
  try {
    json = text ? JSON.parse(text) : undefined
  } catch {
    json = undefined
  }
  if (!res.ok) {
    const msg = (json as { error?: string } | undefined)?.error
    throw new ApiError(res.status, msg || `请求失败（${res.status}）`)
  }
  return json as T
}

const enc = encodeURIComponent

export const api = {
  bootstrap: () => request<Bootstrap>('GET', '/api/data'),
  login: (password: string) => request<{ admin: boolean }>('POST', '/api/auth/login', { password }),
  logout: () => request<{ admin: boolean }>('POST', '/api/auth/logout', {}),
  revokeAll: () => request<{ admin: boolean }>('POST', '/api/auth/revoke', {}),

  updateSettings: (s: Partial<Settings>) => request<Settings>('PUT', '/api/settings', s),
  getSecrets: () => request<SecretsView>('GET', '/api/secrets'),
  putSecrets: (s: { qweatherKey?: string; qweatherHost?: string; notifyUrl?: string }) =>
    request<SecretsView>('PUT', '/api/secrets', s),
  testNotify: () => request<{ ok: boolean }>('POST', '/api/notify/test', {}),

  createGroup: (g: GroupInput) => request<Group>('POST', '/api/groups', g),
  updateGroup: (id: string, g: GroupInput) => request<Group>('PUT', `/api/groups/${enc(id)}`, g),
  deleteGroup: (id: string) => request<void>('DELETE', `/api/groups/${enc(id)}`),
  reorderGroups: (ids: string[]) => request<{ ids: string[] }>('PUT', '/api/groups/order', { ids }),

  createBookmark: (groupId: string, b: BookmarkInput) =>
    request<Bookmark>('POST', `/api/groups/${enc(groupId)}/bookmarks`, b),
  batchBookmarks: (groupId: string, list: Partial<BookmarkInput>[]) =>
    request<{ bookmarks: Bookmark[] }>('POST', `/api/groups/${enc(groupId)}/bookmarks/batch`, { bookmarks: list }),
  updateBookmark: (id: string, b: BookmarkInput) => request<Bookmark>('PUT', `/api/bookmarks/${enc(id)}`, b),
  deleteBookmarks: (ids: string[]) => request<{ deleted: number }>('POST', '/api/bookmarks/delete', { ids }),
  patchBookmarks: (ids: string[], patch: BookmarkPatch) =>
    request<{ updated: number }>('POST', '/api/bookmarks/patch', { ids, ...patch }),
  moveBookmarks: (ids: string[], groupId: string) =>
    request<{ moved: number }>('POST', '/api/bookmarks/move', { ids, groupId }),
  /** 页面关闭时提交尚未执行的删除（keepalive 请求在页面卸载后仍会发出）。 */
  deleteBookmarksOnUnload: (ids: string[]) => {
    try {
      void fetch('/api/bookmarks/delete', {
        method: 'POST',
        keepalive: true,
        credentials: 'same-origin',
        headers: { 'X-Requested-With': 'XMLHttpRequest', 'Content-Type': 'application/json' },
        body: JSON.stringify({ ids }),
      })
    } catch {
      /* 忽略 */
    }
  },
  reorderBookmarks: (groupId: string, ids: string[]) =>
    request<void>('PUT', `/api/groups/${enc(groupId)}/bookmarks/order`, { ids }),
  moveBookmark: (id: string, groupId: string, index = -1) =>
    request<void>('POST', `/api/bookmarks/${enc(id)}/move`, { groupId, index }),

  meta: (url: string) => request<Meta>('GET', `/api/meta?url=${enc(url)}`),
  icon: (url: string, internal: string) =>
    request<{ icon: string }>('GET', `/api/icon?url=${enc(url)}&internal=${enc(internal)}`),
  upload: (file: File, kind: 'icon' | 'background') => {
    const fd = new FormData()
    fd.append('file', file)
    return request<{ path: string }>('POST', `/api/uploads?kind=${kind}`, fd)
  },

  bing: () => request<{ url: string; title: string; copyright: string; date: string }>('GET', '/api/bing'),
  weather: () => request<WeatherData>('GET', '/api/weather'),
  hitokoto: () => request<{ text: string; from: string }>('GET', '/api/hitokoto'),
  status: () => request<Record<string, StatusResult>>('GET', '/api/status'),
  refreshStatus: () => request<void>('POST', '/api/status/refresh', {}),

  exportData: () => request<AppData>('GET', '/api/export'),
  importData: (format: 'json' | 'html', mode: 'replace' | 'merge', content: string) =>
    request<{ groups: number; bookmarks: number }>('POST', '/api/import', { format, mode, content }),
  importPreview: (content: string) => request<{ folders: ImportFolder[] }>('POST', '/api/import/preview', { content }),
  /** groupId 为空时按文件夹建分组，否则全部导入到该分组。 */
  importBookmarks: (folders: ImportFolder[], groupId = '') =>
    request<ImportResult>('POST', '/api/import/bookmarks', { folders, groupId }),

  scanInfo: () => request<ScanInfo>('GET', '/api/scan/info'),
  startScan: (targets: string, portSpec: string) => request<ScanSnapshot>('POST', '/api/scan', { targets, portSpec }),
  getScan: (id: string) => request<ScanSnapshot>('GET', `/api/scan/${enc(id)}`),
  cancelScan: (id: string) => request<void>('DELETE', `/api/scan/${enc(id)}`),
  dockerContainers: () => request<{ containers: DockerContainer[] }>('GET', '/api/docker/containers'),
}
