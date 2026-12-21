import { useEffect, useState } from 'react'
import { Bookmark, Check, Play, RefreshCw, Search } from 'lucide-react'
import { api } from '../api/client'
import { YouTubePlayerModal } from '../components/YouTubePlayerModal'
import type { YouTubeCategory, YouTubeChannel, YouTubeVideo } from '../types'

export function YouTubeFeedPage() {
  const [videos, setVideos] = useState<YouTubeVideo[]>([])
  const [channels, setChannels] = useState<YouTubeChannel[]>([])
  const [categories, setCategories] = useState<YouTubeCategory[]>([])
  const [channelId, setChannelId] = useState<string>('')
  const [categoryId, setCategoryId] = useState<string>('')
  const [filter, setFilter] = useState<'all' | 'unwatched' | 'watch_later'>('all')
  const [query, setQuery] = useState('')
  const [refreshing, setRefreshing] = useState(false)
  const [hasMore, setHasMore] = useState(true)
  const [playingYT, setPlayingYT] = useState<YouTubeVideo | null>(null)

  const loadMeta = async () => {
    const [chs, cats] = await Promise.all([api.youtubeChannels(), api.youtubeCategories()])
    setChannels(chs)
    setCategories(cats)
  }

  const loadFeed = async (append = false) => {
    const offset = append ? videos.length : 0
    const params: Record<string, string | number | undefined> = {
      channel_id: channelId || undefined,
      category_id: categoryId || undefined,
      q: query || undefined,
      limit: 60,
      offset,
    }
    if (filter === 'unwatched') params.watched = '0'
    if (filter === 'watch_later') params.watch_later = '1'
    const list = await api.youtubeFeed(params)
    setHasMore(list.length === 60)
    if (append) {
      setVideos((prev) => [...prev, ...list])
    } else {
      setVideos(list)
    }
  }

  useEffect(() => {
    loadMeta().catch(() => {})
  }, [])

  useEffect(() => {
    loadFeed().catch(() => {})
  }, [channelId, categoryId, filter, query])

  const handleRefreshAll = async () => {
    setRefreshing(true)
    try {
      await api.refreshAllYouTube()
      await loadFeed()
      await loadMeta()
    } finally {
      setRefreshing(false)
    }
  }

  const toggleWatched = async (v: YouTubeVideo) => {
    const res = await api.setYouTubeVideoState(v.id, { watched: !v.watched })
    setVideos((prev) => prev.map((item) => (item.id === v.id ? { ...item, ...res } : item)))
  }

  const toggleWatchLater = async (v: YouTubeVideo) => {
    const res = await api.setYouTubeVideoState(v.id, { watch_later: !v.watch_later })
    setVideos((prev) => prev.map((item) => (item.id === v.id ? { ...item, ...res } : item)))
  }

  return (
    <div className="mx-auto max-w-7xl space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight text-white">YouTube Feed</h1>
          <p className="mt-1 text-sm text-zinc-400">
            Unified timeline of uploads from your followed channels.
          </p>
        </div>

        <button
          onClick={handleRefreshAll}
          disabled={refreshing}
          className="inline-flex items-center gap-2 rounded-lg bg-indigo-600 px-4 py-2 text-xs font-medium text-white transition hover:bg-indigo-500 disabled:opacity-50"
        >
          <RefreshCw className={`h-3.5 w-3.5 ${refreshing ? 'animate-spin' : ''}`} />
          {refreshing ? 'Checking feeds...' : 'Refresh All'}
        </button>
      </div>

      {/* Filters */}
      <div className="flex flex-wrap items-center gap-3 rounded-xl border border-[#1e222b] bg-[#13161c] p-3">
        <div className="relative flex-1 min-w-[200px]">
          <Search className="absolute top-2.5 left-3 h-4 w-4 text-zinc-500" />
          <input
            type="text"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Search videos or channels..."
            className="w-full rounded-lg border border-[#262b36] bg-[#0b0d10] py-2 pr-3 pl-9 text-xs text-white placeholder-zinc-500 outline-none focus:border-indigo-500"
          />
        </div>

        <select
          value={categoryId}
          onChange={(e) => setCategoryId(e.target.value)}
          className="rounded-lg border border-[#262b36] bg-[#0b0d10] px-3 py-2 text-xs text-zinc-200 outline-none"
        >
          <option value="">All Categories</option>
          {categories.map((c) => (
            <option key={c.id} value={c.id}>
              {c.name}
            </option>
          ))}
        </select>

        <select
          value={channelId}
          onChange={(e) => setChannelId(e.target.value)}
          className="rounded-lg border border-[#262b36] bg-[#0b0d10] px-3 py-2 text-xs text-zinc-200 outline-none"
        >
          <option value="">All Channels</option>
          {channels.map((c) => (
            <option key={c.id} value={c.id}>
              {c.title}
            </option>
          ))}
        </select>

        <div className="flex rounded-lg border border-[#262b36] bg-[#0b0d10] p-0.5 text-xs">
          {(['all', 'unwatched', 'watch_later'] as const).map((f) => (
            <button
              key={f}
              onClick={() => setFilter(f)}
              className={`rounded-md px-3 py-1.5 font-medium capitalize transition ${
                filter === f ? 'bg-[#1e222b] text-white' : 'text-zinc-400 hover:text-white'
              }`}
            >
              {f.replace('_', ' ')}
            </button>
          ))}
        </div>
      </div>

      {/* Video Grid */}
      {videos.length === 0 ? (
        <div className="rounded-xl border border-[#1e222b] bg-[#13161c] p-12 text-center text-sm text-zinc-400">
          No videos match the current filter.
        </div>
      ) : (
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
          {videos.map((v) => (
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
              <div className="flex flex-1 flex-col justify-between p-4">
                <div>
                  <button
                    type="button"
                    onClick={() => setPlayingYT(v)}
                    className="line-clamp-2 text-left text-sm font-medium text-white hover:text-indigo-300"
                  >
                    {v.title}
                  </button>
                  <p className="mt-1.5 text-xs text-zinc-400">{v.channel_title}</p>
                  <p className="mt-0.5 text-[11px] text-zinc-500">
                    {new Date(v.published_at).toLocaleString()}
                  </p>
                </div>

                <div className="mt-4 flex items-center justify-between border-t border-[#1e222b] pt-3">
                  <div className="flex items-center gap-1.5">
                    <button
                      onClick={() => toggleWatched(v)}
                      className={`inline-flex items-center gap-1 rounded-md px-2 py-1 text-[11px] font-medium transition ${
                        v.watched
                          ? 'bg-emerald-500/20 text-emerald-400'
                          : 'bg-[#1a1f29] text-zinc-300 hover:text-white'
                      }`}
                    >
                      <Check className="h-3 w-3" />
                      {v.watched ? 'Watched' : 'Mark read'}
                    </button>
                    <button
                      onClick={() => toggleWatchLater(v)}
                      className={`rounded-md p-1.5 transition ${
                        v.watch_later
                          ? 'bg-indigo-500/20 text-indigo-400'
                          : 'bg-[#1a1f29] text-zinc-400 hover:text-white'
                      }`}
                      title="Watch Later"
                    >
                      <Bookmark className="h-3.5 w-3.5" />
                    </button>
                  </div>
                  <button
                    type="button"
                    onClick={() => setPlayingYT(v)}
                    className="inline-flex items-center gap-1 text-xs text-zinc-400 hover:text-white"
                  >
                    <Play className="h-3 w-3" /> Play
                  </button>
                </div>
              </div>
            </div>
          ))}
        </div>
      )}

      {hasMore && videos.length > 0 && (
        <div className="flex justify-center pt-2">
          <button
            onClick={() => loadFeed(true)}
            className="rounded-lg border border-[#262b36] bg-[#13161c] px-5 py-2 text-xs font-medium text-zinc-300 transition hover:border-indigo-500/50 hover:text-white"
          >
            Load More Videos
          </button>
        </div>
      )}

      {playingYT && (
        <YouTubePlayerModal
          video={playingYT}
          onClose={() => setPlayingYT(null)}
          onToggleWatched={async (v) => {
            await toggleWatched(v)
            setPlayingYT((cur) => (cur ? { ...cur, watched: !cur.watched } : null))
          }}
          onToggleWatchLater={async (v) => {
            await toggleWatchLater(v)
            setPlayingYT((cur) => (cur ? { ...cur, watch_later: !cur.watch_later } : null))
          }}
        />
      )}
    </div>
  )
}
