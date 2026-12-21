import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { Bookmark, Check, Clock, DownloadCloud, ExternalLink, FileText, Film, PlaySquare, Radio, SlidersHorizontal, Tv } from 'lucide-react'
import { api } from '../api/client'
import { MediaCard } from '../components/MediaCard'
import { VideoPlayer } from '../components/VideoPlayer'
import { YouTubePlayerModal } from '../components/YouTubePlayerModal'
import { useAuth } from '../context/AuthContext'
import type { DashboardData, MediaItem, UpdateStatus, YouTubeVideo } from '../types'

export function DashboardPage() {
  const { user } = useAuth()
  const isAdmin = user?.role === 'admin'
  const [data, setData] = useState<DashboardData | null>(null)
  const [playing, setPlaying] = useState<MediaItem | null>(null)
  const [playingYT, setPlayingYT] = useState<YouTubeVideo | null>(null)
  const [customizing, setCustomizing] = useState(false)
  const [updateInfo, setUpdateInfo] = useState<UpdateStatus | null>(null)
  const [showChangelog, setShowChangelog] = useState(false)
  const [updating, setUpdating] = useState(false)
  const [updateMsg, setUpdateMsg] = useState('')
  const [dismissedUpdate, setDismissedUpdate] = useState(false)

  const defaultSections = {
    stats: true,
    continue_watching: true,
    latest_youtube: true,
    recent_movies: true,
    recent_episodes: true,
    recommended: true,
    channels: true,
  }

  const [sections, setSections] = useState<Record<string, boolean>>(() => {
    try {
      const parsed = JSON.parse(user?.preferences_json || '{}')
      return { ...defaultSections, ...(parsed.dashboard_sections || {}) }
    } catch {
      return defaultSections
    }
  })

  const load = () => {
    api.dashboard().then(setData).catch(() => {})
  }

  useEffect(() => {
    load()
    api
      .checkUpdates()
      .then((u) => {
        setUpdateInfo(u)
        if (u?.latest_commit && localStorage.getItem(`fasy_dismissed_${u.latest_commit}`) === '1') {
          setDismissedUpdate(true)
        }
      })
      .catch(() => {})
  }, [])

  const handleAutoUpdate = async () => {
    setUpdating(true)
    setUpdateMsg('Pulling latest code from GitHub and rebuilding (your data & media are preserved)...')
    try {
      await api.autoUpdate()
      setUpdateMsg('Updated! Restarting server and reloading...')
      setTimeout(() => window.location.reload(), 3000)
    } catch (err) {
      setUpdateMsg(err instanceof Error ? err.message : 'Auto-update failed')
      setUpdating(false)
    }
  }

  const toggleSection = async (key: string) => {
    const next = { ...sections, [key]: !sections[key] }
    setSections(next)
    try {
      const cur = JSON.parse(user?.preferences_json || '{}')
      await api.updatePreferences({
        preferences_json: JSON.stringify({ ...cur, dashboard_sections: next }),
      })
    } catch {
      // ignore
    }
  }

  const toggleYouTubeWatched = async (id: number, watched: boolean) => {
    await api.setYouTubeVideoState(id, { watched: !watched })
    load()
  }

  const toggleYouTubeWatchLater = async (id: number, watchLater: boolean) => {
    await api.setYouTubeVideoState(id, { watch_later: !watchLater })
    load()
  }

  if (!data) {
    return <div className="py-16 text-center text-sm text-zinc-500">Loading dashboard...</div>
  }

  return (
    <div className="mx-auto max-w-7xl space-y-10">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight text-white">
            Welcome back, {user?.display_name}
          </h1>
          <p className="mt-1 text-sm text-zinc-400">
            Your personal library and followed YouTube channels in one place.
          </p>
        </div>

        <button
          onClick={() => setCustomizing(!customizing)}
          className="inline-flex items-center gap-2 rounded-lg border border-[#262b36] bg-[#13161c] px-3.5 py-2 text-xs font-medium text-zinc-300 transition hover:border-zinc-600 hover:text-white"
        >
          <SlidersHorizontal className="h-3.5 w-3.5" />
          Customize Dashboard
        </button>
      </div>

      {/* GitHub Update Notification Banner */}
      {updateInfo?.update_available && !dismissedUpdate && (
        <div className="rounded-xl border border-indigo-500/40 bg-indigo-950/20 p-4 space-y-3">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <div className="flex items-center gap-3">
              <DownloadCloud className="h-5 w-5 text-indigo-400 shrink-0" />
              <div>
                <p className="text-sm font-semibold text-white">
                  New update available on GitHub ({updateInfo.ahead_count} commit{updateInfo.ahead_count === 1 ? '' : 's'} ahead) — Download &amp; install now?
                </p>
                <p className="text-xs text-zinc-400">
                  Current: <code className="text-zinc-300">{updateInfo.current_commit.slice(0, 7)}</code> → Latest:{' '}
                  <code className="text-indigo-300">{updateInfo.latest_commit.slice(0, 7)}</code> (your database, settings &amp; media are preserved)
                </p>
              </div>
            </div>

            <div className="flex items-center gap-2">
              <button
                onClick={() => setShowChangelog(!showChangelog)}
                className="inline-flex items-center gap-1.5 rounded-lg border border-[#262b36] bg-[#13161c] px-3 py-1.5 text-xs font-medium text-zinc-200 hover:text-white"
              >
                <FileText className="h-3.5 w-3.5" />
                {showChangelog ? 'Hide Changelog' : 'Changelog'}
              </button>
              {isAdmin && (
                <>
                  <button
                    onClick={handleAutoUpdate}
                    disabled={updating}
                    className="inline-flex items-center gap-1.5 rounded-lg bg-indigo-600 px-3.5 py-1.5 text-xs font-medium text-white transition hover:bg-indigo-500 disabled:opacity-50"
                  >
                    <Check className="h-3.5 w-3.5" />
                    {updating ? 'Updating...' : 'Yes, Update'}
                  </button>
                  <button
                    disabled={updating}
                    onClick={() => {
                      if (updateInfo.latest_commit) {
                        localStorage.setItem(`fasy_dismissed_${updateInfo.latest_commit}`, '1')
                      }
                      setDismissedUpdate(true)
                    }}
                    className="rounded-lg border border-[#262b36] bg-[#13161c] px-3 py-1.5 text-xs font-medium text-zinc-300 hover:text-white disabled:opacity-50"
                  >
                    No
                  </button>
                </>
              )}
            </div>
          </div>

          {updateMsg && <p className="text-xs text-indigo-200">{updateMsg}</p>}

          {showChangelog && (
            <div className="max-h-56 space-y-1.5 overflow-y-auto rounded-lg border border-[#262b36] bg-[#0b0d10] p-3">
              {updateInfo.changelog.slice(0, Math.max(updateInfo.ahead_count, 5)).map((c) => (
                <div key={c.sha} className="flex items-baseline justify-between gap-3 text-xs">
                  <div className="min-w-0">
                    <code className="mr-2 text-indigo-400">{c.short}</code>
                    <span className="text-zinc-200">{c.message}</span>
                  </div>
                  <span className="shrink-0 text-[11px] text-zinc-500">
                    {new Date(c.date).toLocaleDateString()}
                  </span>
                </div>
              ))}
            </div>
          )}
        </div>
      )}

      {customizing && (
        <div className="rounded-xl border border-[#262b36] bg-[#13161c] p-4">
          <p className="mb-3 text-xs font-semibold uppercase tracking-wider text-zinc-400">
            Visible Dashboard Sections
          </p>
          <div className="flex flex-wrap gap-2">
            {Object.entries(sections).map(([key, enabled]) => (
              <button
                key={key}
                onClick={() => toggleSection(key)}
                className={`rounded-lg border px-3 py-1.5 text-xs font-medium capitalize transition ${
                  enabled
                    ? 'border-indigo-500/50 bg-indigo-600/20 text-indigo-200'
                    : 'border-[#262b36] bg-[#0b0d10] text-zinc-500'
                }`}
              >
                {key.replace('_', ' ')}
              </button>
            ))}
          </div>
        </div>
      )}

      {/* Stats */}
      {sections.stats && (
        <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 lg:grid-cols-5">
          <StatCard label="Movies" value={data.stats.total_movies} icon={<Film className="h-4 w-4 text-zinc-400" />} />
          <StatCard label="TV Shows" value={data.stats.total_shows} sub={`${data.stats.total_episodes} episodes`} icon={<Tv className="h-4 w-4 text-zinc-400" />} />
          <StatCard label="YouTube Channels" value={data.stats.total_youtube_channels} icon={<Radio className="h-4 w-4 text-zinc-400" />} />
          <StatCard label="Unwatched Videos" value={data.stats.unwatched_youtube} icon={<PlaySquare className="h-4 w-4 text-zinc-400" />} />
          <StatCard
            label="Total Watch Time"
            value={formatTotalWatch(data.stats.total_watch_seconds)}
            icon={<Clock className="h-4 w-4 text-indigo-400" />}
          />
        </div>
      )}

      {/* Continue Watching */}
      {sections.continue_watching && data.continue_watching.length > 0 && (
        <section className="space-y-4">
          <h2 className="text-base font-semibold tracking-tight text-white">Continue Watching</h2>
          <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6">
            {data.continue_watching.map((item) => (
              <MediaCard key={item.id} item={item} onPlay={setPlaying} />
            ))}
          </div>
        </section>
      )}

      {/* Latest YouTube Uploads */}
      {sections.latest_youtube && (
        <section className="space-y-4">
          <div className="flex items-center justify-between">
            <h2 className="text-base font-semibold tracking-tight text-white">
              Latest from Followed Channels
            </h2>
            <Link to="/youtube" className="text-xs font-medium text-indigo-400 hover:text-indigo-300">
              View all uploads
            </Link>
          </div>
          {data.latest_youtube.length === 0 ? (
            <div className="rounded-xl border border-[#1e222b] bg-[#13161c] p-8 text-center">
              <p className="text-sm text-zinc-400">No YouTube channels followed yet.</p>
              <Link
                to="/youtube/channels"
                className="mt-3 inline-block rounded-lg bg-indigo-600 px-4 py-2 text-xs font-medium text-white hover:bg-indigo-500"
              >
                Add YouTube Channel
              </Link>
            </div>
          ) : (
            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-4">
              {data.latest_youtube.slice(0, 8).map((v) => (
                <div
                  key={v.id}
                  className={`flex flex-col overflow-hidden rounded-xl border border-[#1e222b] bg-[#13161c] transition hover:border-[#343b4a] ${
                    v.watched ? 'opacity-60' : ''
                  }`}
                >
                  <button
                    type="button"
                    onClick={() => setPlayingYT(v)}
                    className="relative aspect-video w-full overflow-hidden bg-black text-left"
                  >
                    <img
                      src={v.thumbnail_url}
                      alt={v.title}
                      loading="lazy"
                      className="h-full w-full object-cover"
                    />
                  </button>
                  <div className="flex flex-1 flex-col justify-between p-3.5">
                    <div>
                      <button
                        type="button"
                        onClick={() => setPlayingYT(v)}
                        className="line-clamp-2 text-left text-sm font-medium text-zinc-100 hover:text-white"
                      >
                        {v.title}
                      </button>
                      <p className="mt-1 text-xs text-zinc-500">
                        {v.channel_title} · {new Date(v.published_at).toLocaleDateString()}
                      </p>
                    </div>
                    <div className="mt-3 flex items-center justify-between border-t border-[#1e222b] pt-2.5">
                      <div className="flex items-center gap-1.5">
                        <button
                          onClick={() => toggleYouTubeWatched(v.id, v.watched)}
                          className={`rounded-md p-1.5 text-xs transition ${
                            v.watched
                              ? 'bg-emerald-500/20 text-emerald-400'
                              : 'text-zinc-400 hover:bg-white/5 hover:text-white'
                          }`}
                          title={v.watched ? 'Mark unwatched' : 'Mark watched'}
                        >
                          <Check className="h-3.5 w-3.5" />
                        </button>
                        <button
                          onClick={() => toggleYouTubeWatchLater(v.id, v.watch_later)}
                          className={`rounded-md p-1.5 text-xs transition ${
                            v.watch_later
                              ? 'bg-indigo-500/20 text-indigo-400'
                              : 'text-zinc-400 hover:bg-white/5 hover:text-white'
                          }`}
                          title="Watch Later"
                        >
                          <Bookmark className="h-3.5 w-3.5" />
                        </button>
                      </div>
                      <a
                        href={v.video_url}
                        target="_blank"
                        rel="noreferrer"
                        className="inline-flex items-center gap-1 text-[11px] text-zinc-400 hover:text-white"
                      >
                        Watch <ExternalLink className="h-3 w-3" />
                      </a>
                    </div>
                  </div>
                </div>
              ))}
            </div>
          )}
        </section>
      )}

      {/* Recent Movies */}
      {sections.recent_movies && data.recent_movies.length > 0 && (
        <section className="space-y-4">
          <div className="flex items-center justify-between">
            <h2 className="text-base font-semibold tracking-tight text-white">Recently Added Movies</h2>
            <Link to="/movies" className="text-xs font-medium text-indigo-400 hover:text-indigo-300">
              Browse all
            </Link>
          </div>
          <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6">
            {data.recent_movies.map((item) => (
              <MediaCard key={item.id} item={item} onPlay={setPlaying} />
            ))}
          </div>
        </section>
      )}

      {/* Recent Episodes */}
      {sections.recent_episodes && data.recent_episodes.length > 0 && (
        <section className="space-y-4">
          <div className="flex items-center justify-between">
            <h2 className="text-base font-semibold tracking-tight text-white">Recently Added Episodes</h2>
            <Link to="/shows" className="text-xs font-medium text-indigo-400 hover:text-indigo-300">
              Browse shows
            </Link>
          </div>
          <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6">
            {data.recent_episodes.map((item) => (
              <MediaCard key={item.id} item={item} onPlay={setPlaying} />
            ))}
          </div>
        </section>
      )}

      {/* Recommended */}
      {sections.recommended && data.recommended.length > 0 && (
        <section className="space-y-4">
          <h2 className="text-base font-semibold tracking-tight text-white">Recommended from Library</h2>
          <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6">
            {data.recommended.map((item) => (
              <MediaCard key={item.id} item={item} onPlay={setPlaying} />
            ))}
          </div>
        </section>
      )}

      {playing && (
        <VideoPlayer media={playing} onClose={() => setPlaying(null)} onProgressSaved={load} />
      )}

      {playingYT && (
        <YouTubePlayerModal
          video={playingYT}
          onClose={() => setPlayingYT(null)}
          onToggleWatched={(v) => {
            toggleYouTubeWatched(v.id, v.watched)
            setPlayingYT({ ...v, watched: !v.watched })
          }}
          onToggleWatchLater={(v) => {
            toggleYouTubeWatchLater(v.id, v.watch_later)
            setPlayingYT({ ...v, watch_later: !v.watch_later })
          }}
        />
      )}
    </div>
  )
}

function formatTotalWatch(sec: number): string {
  const h = Math.floor(sec / 3600)
  const m = Math.floor((sec % 3600) / 60)
  if (h > 0) return `${h}h ${m}m`
  if (m > 0) return `${m}m`
  return `${sec}s`
}

function StatCard({ label, value, sub, icon }: { label: string; value: number | string; sub?: string; icon: React.ReactNode }) {
  return (
    <div className="rounded-xl border border-[#1e222b] bg-[#13161c] p-4">
      <div className="flex items-center justify-between">
        <span className="text-xs font-medium text-zinc-400">{label}</span>
        {icon}
      </div>
      <p className="mt-2 text-2xl font-semibold tracking-tight text-white">{value}</p>
      {sub && <p className="mt-0.5 text-xs text-zinc-500">{sub}</p>}
    </div>
  )
}
