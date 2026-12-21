import { useEffect, useState } from 'react'
import { NavLink, Outlet, useNavigate } from 'react-router-dom'
import {
  Bell,
  Clock,
  FileText,
  Film,
  Home,
  LogOut,
  Menu,
  Music,
  PlaySquare,
  Radio,
  Settings,
  Tv,
  X,
} from 'lucide-react'
import { api, getToken } from '../api/client'
import { useAuth } from '../context/AuthContext'
import type { NotificationItem } from '../types'
import { MiniAudioPlayer } from './MiniAudioPlayer'

const navItems = [
  { to: '/', label: 'Dashboard', icon: Home },
  { to: '/movies', label: 'Movies', icon: Film },
  { to: '/shows', label: 'TV Shows', icon: Tv },
  { to: '/media-other', label: 'Videos & Music', icon: Music },
  { to: '/youtube', label: 'YouTube Feed', icon: PlaySquare },
  { to: '/youtube/channels', label: 'Channels', icon: Radio },
  { to: '/changelog', label: 'Changelog', icon: FileText },
  { to: '/settings', label: 'Settings', icon: Settings },
]

export function Layout() {
  const { user, logout } = useAuth()
  const navigate = useNavigate()
  const [mobileOpen, setMobileOpen] = useState(false)
  const [notifications, setNotifications] = useState<NotificationItem[]>([])
  const [showNotifs, setShowNotifs] = useState(false)
  const [watchSeconds, setWatchSeconds] = useState(0)

  const loadNotifications = () => {
    api.notifications().then(setNotifications).catch(() => {})
  }

  useEffect(() => {
    loadNotifications()
    api.getWatchTime().then((r) => setWatchSeconds(r.total_seconds)).catch(() => {})

    const onWatchTime = (e: Event) => {
      const detail = (e as CustomEvent<number>).detail
      if (typeof detail === 'number') setWatchSeconds(detail)
    }
    window.addEventListener('fasy:watchtime', onWatchTime)

    const token = getToken()
    if (!token) return () => window.removeEventListener('fasy:watchtime', onWatchTime)
    const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    const ws = new WebSocket(`${proto}//${window.location.host}/api/ws?token=${encodeURIComponent(token)}`)
    ws.onmessage = () => {
      loadNotifications()
    }
    return () => {
      window.removeEventListener('fasy:watchtime', onWatchTime)
      ws.close()
    }
  }, [])

  const unreadCount = notifications.filter((n) => !n.read).length

  const markAllRead = async () => {
    await api.readAllNotifications().catch(() => {})
    setNotifications((prev) => prev.map((n) => ({ ...n, read: true })))
  }

  return (
    <div className="flex min-h-screen bg-[#0b0d10] text-[#f3f4f6]">
      {/* Sidebar */}
      <aside
        className={`fixed inset-y-0 left-0 z-40 flex w-60 flex-col border-r border-[#1e222b] bg-[#0f1217] transition-transform duration-200 lg:static lg:translate-x-0 ${
          mobileOpen ? 'translate-x-0' : '-translate-x-full'
        }`}
      >
        <div className="flex h-16 items-center justify-between border-b border-[#1e222b] px-5">
          <div className="flex items-center gap-2.5">
            <div className="flex h-7 w-7 items-center justify-center rounded-lg bg-indigo-600 text-xs font-bold text-white">
              F
            </div>
            <span className="text-sm font-semibold tracking-tight text-white">Fasy Media</span>
          </div>
          <button
            onClick={() => setMobileOpen(false)}
            className="rounded-lg p-1 text-zinc-400 hover:text-white lg:hidden"
          >
            <X className="h-5 w-5" />
          </button>
        </div>

        <nav className="flex-1 space-y-1 p-3">
          {navItems.map(({ to, label, icon: Icon }) => (
            <NavLink
              key={to}
              to={to}
              end={to === '/' || to === '/youtube'}
              onClick={() => setMobileOpen(false)}
              className={({ isActive }) =>
                `flex items-center gap-3 rounded-lg px-3 py-2 text-sm font-medium transition ${
                  isActive
                    ? 'bg-[#1a1f29] text-white'
                    : 'text-zinc-400 hover:bg-[#151921] hover:text-zinc-200'
                }`
              }
            >
              <Icon className="h-4 w-4 shrink-0" />
              <span>{label}</span>
            </NavLink>
          ))}
        </nav>

        <div className="border-t border-[#1e222b] p-3">
          <div className="flex items-center justify-between rounded-lg bg-[#13161c] px-3 py-2.5">
            <div className="min-w-0">
              <p className="truncate text-xs font-medium text-white">{user?.display_name}</p>
              <p className="truncate text-[11px] uppercase tracking-wider text-zinc-500">
                {user?.role}
              </p>
            </div>
            <button
              onClick={logout}
              className="rounded-md p-1.5 text-zinc-400 transition hover:bg-white/5 hover:text-white"
              title="Sign out"
            >
              <LogOut className="h-4 w-4" />
            </button>
          </div>
        </div>
      </aside>

      {/* Main Content */}
      <div className="flex min-w-0 flex-1 flex-col">
        <header className="sticky top-0 z-30 flex h-16 items-center justify-between border-b border-[#1e222b] bg-[#0b0d10]/95 px-6 backdrop-blur-sm">
          <button
            onClick={() => setMobileOpen(true)}
            className="rounded-lg border border-[#262b36] p-2 text-zinc-300 lg:hidden"
          >
            <Menu className="h-4 w-4" />
          </button>

          <div className="hidden text-xs text-zinc-500 lg:block">
            Self-Hosted Media Ecosystem
          </div>

          <div className="relative flex items-center gap-3">
            <div
              className="hidden sm:inline-flex items-center gap-1.5 rounded-lg border border-[#262b36] bg-[#13161c] px-3 py-1.5 font-mono text-xs text-zinc-300"
              title="Total Watch Time"
            >
              <Clock className="h-3.5 w-3.5 text-indigo-400" />
              <span>{formatWatchTime(watchSeconds)}</span>
            </div>

            <button
              onClick={() => setShowNotifs(!showNotifs)}
              className="relative rounded-lg border border-[#262b36] bg-[#13161c] p-2 text-zinc-300 transition hover:border-zinc-600 hover:text-white"
              title="Notifications"
            >
              <Bell className="h-4 w-4" />
              {unreadCount > 0 && (
                <span className="absolute -top-1 -right-1 flex h-4 min-w-4 items-center justify-center rounded-full bg-indigo-600 px-1 text-[10px] font-semibold text-white">
                  {unreadCount}
                </span>
              )}
            </button>

            {showNotifs && (
              <div className="absolute top-12 right-0 z-50 w-80 rounded-xl border border-[#262b36] bg-[#13161c] p-3 shadow-2xl">
                <div className="mb-2 flex items-center justify-between">
                  <span className="text-xs font-semibold text-white">Notifications</span>
                  {unreadCount > 0 && (
                    <button
                      onClick={markAllRead}
                      className="text-[11px] text-indigo-400 hover:text-indigo-300"
                    >
                      Mark all read
                    </button>
                  )}
                </div>
                <div className="max-h-72 space-y-1.5 overflow-y-auto">
                  {notifications.length === 0 ? (
                    <p className="py-6 text-center text-xs text-zinc-500">No notifications yet</p>
                  ) : (
                    notifications.map((n) => (
                      <button
                        key={n.id}
                        onClick={() => {
                          setShowNotifs(false)
                          if (n.link) navigate(n.link)
                        }}
                        className={`w-full rounded-lg p-2.5 text-left transition hover:bg-[#1a1f29] ${
                          n.read ? 'opacity-60' : 'bg-[#171b24]'
                        }`}
                      >
                        <p className="text-xs font-medium text-white">{n.title}</p>
                        <p className="mt-0.5 text-[11px] text-zinc-400">{n.message}</p>
                      </button>
                    ))
                  )}
                </div>
              </div>
            )}
          </div>
        </header>

        <main className="flex-1 p-6 pb-24 lg:p-8 lg:pb-24">
          <Outlet />
        </main>
        <MiniAudioPlayer />
      </div>
    </div>
  )
}

function formatWatchTime(sec: number): string {
  const h = Math.floor(sec / 3600)
  const m = Math.floor((sec % 3600) / 60)
  const s = sec % 60
  if (h > 0) return `${h}h ${m}m`
  if (m > 0) return `${m}m ${s}s`
  return `${s}s`
}
