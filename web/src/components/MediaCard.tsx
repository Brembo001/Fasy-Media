import { Film, Heart, Play, Tv } from 'lucide-react'
import { authMediaURL } from '../api/client'
import type { MediaItem } from '../types'

interface MediaCardProps {
  item: MediaItem
  onPlay: (item: MediaItem) => void
  onSelect?: (item: MediaItem) => void
}

export function MediaCard({ item, onPlay, onSelect }: MediaCardProps) {
  const progressPct =
    item.duration_seconds > 0 && item.position_seconds > 0
      ? Math.min(100, (item.position_seconds / item.duration_seconds) * 100)
      : 0

  return (
    <div
      onClick={() => (onSelect ? onSelect(item) : onPlay(item))}
      className="group cursor-pointer overflow-hidden rounded-xl border border-[#1e222b] bg-[#13161c] transition duration-200 hover:border-[#343b4a]"
    >
      <div className="relative aspect-[2/3] w-full overflow-hidden bg-[#181c24]">
        {item.has_poster ? (
          <img
            src={authMediaURL(`/artwork/${item.id}/poster`)}
            alt={item.title}
            loading="lazy"
            className="h-full w-full object-cover transition duration-300 group-hover:scale-[1.03]"
          />
        ) : (
          <div className="flex h-full w-full flex-col items-center justify-center gap-2 p-4 text-center text-zinc-600">
            {item.media_type === 'episode' ? (
              <Tv className="h-8 w-8" />
            ) : (
              <Film className="h-8 w-8" />
            )}
            <span className="line-clamp-2 text-xs font-medium text-zinc-500">{item.title}</span>
          </div>
        )}

        <button
          onClick={(e) => {
            e.stopPropagation()
            onPlay(item)
          }}
          className="absolute right-3 bottom-3 flex h-10 w-10 items-center justify-center rounded-full bg-indigo-600 text-white opacity-0 shadow-lg transition duration-200 group-hover:opacity-100 hover:bg-indigo-500"
          title="Play"
        >
          <Play className="ml-0.5 h-4 w-4" />
        </button>

        {item.is_favorite && (
          <span className="absolute top-2.5 right-2.5 rounded-full bg-black/60 p-1.5 text-rose-400">
            <Heart className="h-3.5 w-3.5 fill-current" />
          </span>
        )}

        {progressPct > 0 && (
          <div className="absolute inset-x-0 bottom-0 h-1 bg-black/60">
            <div className="h-full bg-indigo-500" style={{ width: `${progressPct}%` }} />
          </div>
        )}
      </div>

      <div className="p-3">
        <p className="truncate text-sm font-medium text-zinc-100">{item.title}</p>
        <p className="mt-0.5 truncate text-xs text-zinc-500">
          {item.media_type === 'episode' && item.series_name
            ? `${item.series_name} · S${String(item.season_number).padStart(2, '0')}E${String(item.episode_number).padStart(2, '0')}`
            : item.year > 0
              ? item.year
              : item.media_type}
        </p>
      </div>
    </div>
  )
}
