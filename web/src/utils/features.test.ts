import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { pinyin } from 'pinyin-pro'
import type { Bookmark, Group } from '../types'
import { emptyBookmark } from './defaults'
import { searchBookmarks, textScore } from './fuzzy'
import { checkHealth, isJunkTitle } from './health'
import { setPinyinForTest } from './pinyin'
import { forgetVisit, recordVisit, scoreOf, topBookmarks, usage } from './usage'

const bm = (id: string, title: string, url = '', internalUrl = ''): Bookmark => ({
  ...emptyBookmark(), id, title, url, internalUrl,
})

describe('isJunkTitle（与后端保持一致）', () => {
  it.each([
    '', '307 Temporary Redirect', '404 Not Found', 'HTTP 502', 'Error', 'a2d8f9590197', '192.168.28.15:443',
    'http://10.0.0.1:8080/', 'localhost', 'Welcome to nginx!', 'Index of /', 'Vite App', '登录', 'fe80::1',
  ])('无意义：%s', (t) => expect(isJunkTitle(t)).toBe(true))

  it.each(['New API', 'MiniDLNA 1.3.3', 'Home Assistant', '我的网盘', 'Error Tracker', 'GitHub'])(
    '正常：%s',
    (t) => expect(isJunkTitle(t)).toBe(false),
  )
})

describe('书签体检', () => {
  const groups = (): Group[] => [
    {
      id: 'g1', name: '常用', icon: '', private: false,
      bookmarks: [
        bm('a', 'OpenWrt', '', 'http://192.168.1.1'),
        bm('b', 'OpenWrt', '', 'http://192.168.1.1/'), // 同地址（末尾斜杠不同）
        bm('c', 'OpenWrt', '', 'http://192.168.1.2'), // 同名不同地址
        bm('d', '307 Temporary Redirect', '', 'http://192.168.1.3:8080'),
        bm('e', '192.168.1.4:9000', '', 'http://192.168.1.4:9000'),
        bm('f', 'GitHub', 'https://github.com'),
      ],
    },
  ]

  it('找出标题异常、重复和离线', () => {
    const r = checkHealth(groups(), {
      f: { online: false, latency: 0, error: '连接超时', checkedAt: '' },
      a: { online: true, latency: 3, checkedAt: '' },
    })
    expect(r.junk.map((x) => x.bookmark.id)).toEqual(['d', 'e'])
    const url = r.duplicates.filter((c) => c.reason === 'url')
    expect(url).toHaveLength(1)
    expect(url[0].items.map((x) => x.bookmark.id)).toEqual(['a', 'b'])
    // 同名但地址不同的单独列出，交给用户判断
    const title = r.duplicates.filter((c) => c.reason === 'title')
    expect(title).toHaveLength(1)
    expect(title[0].items.map((x) => x.bookmark.id)).toEqual(['a', 'b', 'c'])
    expect(r.offline.map((x) => x.bookmark.id)).toEqual(['f'])
    expect(r.total).toBe(2 + 2 + 1)
  })

  it('关闭在线检测的书签不算离线', () => {
    const g = groups()
    g[0].bookmarks[5].statusCheck = false
    expect(checkHealth(g, { f: { online: false, latency: 0, checkedAt: '' } }).offline).toHaveLength(0)
  })
})

describe('使用频率', () => {
  beforeEach(() => {
    localStorage.clear()
    usage.value = {}
  })

  it('按时间衰减，两周前的访问只算一半', () => {
    const now = Date.now()
    expect(scoreOf({ s: 4, t: now - 14 * 24 * 3600 * 1000 }, now)).toBeCloseTo(2)
    expect(scoreOf(undefined)).toBe(0)
  })

  it('记录访问、排序、移除', () => {
    const g: Group = { id: 'g', name: 'g', icon: '', private: false, bookmarks: [bm('a', 'A'), bm('b', 'B'), bm('c', 'C')] }
    recordVisit('a')
    recordVisit('b')
    recordVisit('b')
    recordVisit('b')
    recordVisit('c')
    recordVisit('c')
    // a 只访问了一次，低于默认阈值
    expect(topBookmarks([g], usage.value).map((x) => x.bookmark.id)).toEqual(['b', 'c'])
    expect(JSON.parse(localStorage.getItem('np.usage')!).b.s).toBeCloseTo(3)
    forgetVisit('b')
    expect(topBookmarks([g], usage.value).map((x) => x.bookmark.id)).toEqual(['c'])
  })
})

describe('拼音搜索', () => {
  beforeEach(() => setPinyinForTest(pinyin))
  afterEach(() => setPinyinForTest(null))

  it('全拼和首字母都能匹配', () => {
    expect(textScore('blbl', '哔哩哔哩')).toBeGreaterThan(0)
    expect(textScore('bilibili', '哔哩哔哩')).toBeGreaterThan(0)
    expect(textScore('lyq', '路由器')).toBeGreaterThan(0)
    expect(textScore('fn', '飞牛 fnOS')).toBeGreaterThan(0)
    expect(textScore('zzz', '哔哩哔哩')).toBeLessThan(0)
  })

  it('拼音库未加载时只按字符匹配', () => {
    setPinyinForTest(null)
    expect(textScore('blbl', '哔哩哔哩')).toBeLessThan(0)
    expect(textScore('哔哩', '哔哩哔哩')).toBeGreaterThan(0)
  })

  it('书签搜索同时匹配内网地址', () => {
    const g: Group = {
      id: 'g', name: 'g', icon: '', private: false,
      bookmarks: [bm('a', '哔哩哔哩', 'https://www.bilibili.com'), bm('b', 'NAS', 'https://nas.example.com', 'http://192.168.1.15:5666')],
    }
    expect(searchBookmarks([g], 'blbl').map((h) => h.bookmark.id)).toEqual(['a'])
    expect(searchBookmarks([g], '192.168.1.15').map((h) => h.bookmark.id)).toEqual(['b'])
  })
})
