import { useEffect, useState } from 'react'
import { ArrowLeft, Heart, Search, Tv } from 'lucide-react'
import { api, authMediaURL } from '../api/client'
import { MediaCard } from '../components/MediaCard'
import { VideoPlayer } from '../components/VideoPlayer'
import type { MediaItem, ShowSummary } from '../types'

interface LibraryPageProps {
  mode: 'movies' | 'shows' | 'other'
}

export function LibraryPage({ mode }: LibraryPageProps) {
  const [items, setItems] = useState<MediaItem[]>([])
  const [shows, setShows] = useState<ShowSummary[]>([])
  const [selectedSeries, setSelectedSeries] = useState<string | null>(null)
  const [query, setQuery] = useState('')
  const [favOnly, setFavOnly] = useState(false)
  const [playing, setPlaying] = useState<MediaItem | null>(null)
  const [loading, setLoading] = useState(true)

  const load = async () => {
    setLoading(true)
    try {
      if (mode === 'shows' && !selectedSeries) {
        const list = await api.shows()
        setShows(list)
      } else if (mode === 'shows' && selectedSeries) {
        const eps = await api.media({ type: 'episode', series: selectedSeries, q: query })
        setItems(eps)
      } else if (mode === 'movies') {
        const list = await api.media({
          type: 'movie',
          q: query,
          favorite: favOnly ? '1' : undefined,
        })
        setItems(list)
      } else {
        const [videos, tracks] = await Promise.all([
          api.media({ type: 'video', q: query, favorite: favOnly ? '1' : undefined }),
          api.media({ type: 'track', q: query, favorite: favOnly ? '1' : undefined }),
        ])
        setItems([...videos, ...tracks])
      }
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    setSelectedSeries(null)
  }, [mode])

  useEffect(() => {
    load()
  }, [mode, selectedSeries, query, favOnly])

  const title =
    mode === 'movies'
      ? 'Movies'
      : mode === 'shows'
        ? selectedSeries || 'TV Shows'
        : 'Personal Videos & Music'

  return (
    <div className="mx-auto max-w-7xl space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div className="flex items-center gap-3">
          {selectedSeries && (
            <button
              onClick={() => setSelectedSeries(null)}
              className="rounded-lg border border-[#262b36] bg-[#13161c] p-2 text-zinc-300 hover:text-white"
            >
              <ArrowLeft className="h-4 w-4" />
            </button>
          )}
          <h1 className="text-2xl font-semibold tracking-tight text-white">{title}</h1>
        </div>

        <div className="flex items-center gap-3">
          <div className="relative">
            <Search className="absolute top-2.5 left-3 h-4 w-4 text-zinc-500" />
            <input
              type="text"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              placeholder="Search library..."
              className="w-56 rounded-lg border border-[#262b36] bg-[#13161c] py-2 pr-3 pl-9 text-xs text-white placeholder-zinc-500 outline-none focus:border-indigo-500"
            />
          </div>

          {mode !== 'shows' && (
            <button
              onClick={() => setFavOnly(!favOnly)}
              className={`inline-flex items-center gap-1.5 rounded-lg border px-3 py-2 text-xs font-medium transition ${
                favOnly
                  ? 'border-rose-500/40 bg-rose-500/15 text-rose-300'
                  : 'border-[#262b36] bg-[#13161c] text-zinc-400 hover:text-white'
              }`}
            >
              <Heart className="h-3.5 w-3.5" />
              Favorites
            </button>
          )}
        </div>
      </div>

      {loading ? (
        <div className="py-16 text-center text-sm text-zinc-500">Loading...</div>
      ) : mode === 'shows' && !selectedSeries ? (
        shows.length === 0 ? (
          <EmptyLibraryState />
        ) : (
          <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6">
            {shows
              .filter((s) => !query || s.series_name.toLowerCase().includes(query.toLowerCase()))
              .map((sh) => (
                <div
                  key={sh.series_name}
                  onClick={() => setSelectedSeries(sh.series_name)}
                  className="group cursor-pointer overflow-hidden rounded-xl border border-[#1e222b] bg-[#13161c] transition hover:border-[#343b4a]"
                >
                  <div className="relative aspect-[2/3] w-full overflow-hidden bg-[#181c24]">
                    {sh.has_poster ? (
                      <img
                        src={authMediaURL(`/artwork/${sh.sample_id}/poster`)}
                        alt={sh.series_name}
                        className="h-full w-full object-cover"
                      />
                    ) : (
                      <div className="flex h-full w-full flex-col items-center justify-center gap-2 p-4 text-center text-zinc-600">
                        <Tv className="h-8 w-8" />
                        <span className="text-xs font-medium text-zinc-500">{sh.series_name}</span>
                      </div>
                    )}
                  </div>
                  <div className="p-3">
                    <p className="truncate text-sm font-medium text-white">{sh.series_name}</p>
                    <p className="mt-0.5 text-xs text-zinc-500">
                      {sh.season_count} season{sh.season_count === 1 ? '' : 's'} · {sh.episode_count} ep
                    </p>
                  </div>
                </div>
              ))}
          </div>
        )
      ) : items.length === 0 ? (
        <EmptyLibraryState />
      ) : (
        <div className="grid grid-cols-2 gap-4 sm:grid-cols-3 md:grid-cols-4 lg:grid-cols-6">
          {items.map((item) => (
            <MediaCard key={item.id} item={item} onPlay={setPlaying} />
          ))}
        </div>
      )}

      {playing && (
        <VideoPlayer media={playing} onClose={() => setPlaying(null)} onProgressSaved={load} />
      )}
    </div>
  )
}

function EmptyLibraryState() {
  return (
    <div className="rounded-xl border border-[#1e222b] bg-[#13161c] p-10 text-center">
      <p className="text-sm text-zinc-400">No media items found in this library yet.</p>
      <p className="mt-1 text-xs text-zinc-500">
        Add a media folder in Settings and run a library scan.
      </p>
    </div>
  )
}
