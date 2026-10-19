import type { Component } from 'vue'
import {
  Book, BookOpen, Bookmark, Bot, Box, Briefcase, Camera, ChartBar, Cloud, Code, Coffee, Cpu, Database,
  Download, Film, Folder, Gamepad2, Globe, GraduationCap, HardDrive, Heart, House, Image, Layers, Lock,
  Mail, MapPin, MessageCircle, Monitor, Music, Network, Newspaper, Package, Plane, Router, Rss, Server,
  Settings, Shield, ShoppingCart, Smartphone, Sparkles, Star, Terminal, Tv, Video, Wallet, Wifi, Wrench, Zap,
  GitBranch, Container,
} from 'lucide-vue-next'

// 分组可选的内置图标（只打包这里列出的图标）
export const groupIcons: Record<string, Component> = {
  house: House, star: Star, folder: Folder, bookmark: Bookmark, code: Code, terminal: Terminal,
  'git-branch': GitBranch, server: Server, container: Container, database: Database, 'hard-drive': HardDrive,
  network: Network, router: Router, wifi: Wifi, cloud: Cloud, shield: Shield, lock: Lock, cpu: Cpu,
  monitor: Monitor, smartphone: Smartphone, wrench: Wrench, settings: Settings, globe: Globe, film: Film,
  tv: Tv, video: Video, music: Music, camera: Camera, image: Image, 'gamepad-2': Gamepad2, book: Book,
  'book-open': BookOpen, 'graduation-cap': GraduationCap, newspaper: Newspaper, rss: Rss,
  briefcase: Briefcase, 'chart-bar': ChartBar, wallet: Wallet, 'shopping-cart': ShoppingCart,
  'message-circle': MessageCircle, mail: Mail, download: Download, package: Package, box: Box,
  layers: Layers, bot: Bot, sparkles: Sparkles, zap: Zap, heart: Heart, coffee: Coffee, plane: Plane,
  'map-pin': MapPin,
}

export function lucideOf(value: string): Component | null {
  if (!value.startsWith('lucide:')) return null
  return groupIcons[value.slice(7)] ?? null
}

export const emojiChoices = ['⭐', '🏠', '💻', '🛠️', '📚', '🎬', '🎵', '🎮', '📰', '💼', '☁️', '🔒', '🧪', '🤖', '🛒', '📷', '✈️', '❤️']
