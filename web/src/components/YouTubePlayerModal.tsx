import { useEffect } from 'react'
import { Bookmark, Check, ExternalLink, X } from 'lucide-react'
import type { YouTubeVideo } from '../types'

interface YouTubePlayerModalProps {
  video: YouTubeVideo
  onClose: () => void
  onToggleWatched: (v: YouTubeVideo) => void
  onToggleWatchLater: (v: YouTubeVideo) => void
}

export function YouTubePlayerModal({
  video,
  onClose,
  onToggleWatched,
  onToggleWatchLater,
}: YouTubePlayerModalProps) {
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose()
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [onClose])

  return (
    <div
      onClick={onClose}
      className="fixed inset-0 z-50 flex items-center justify-center bg-black/85 p-4"
    >
      <div
        onClick={(e) => e.stopPropagation()}
        className="flex w-full max-w-5xl flex-col overflow-hidden rounded-2xl border border-[#262b36] bg-[#13161c] shadow-2xl"
      >
        {/* Header */}
        <div className="flex items-center justify-between border-b border-[#1e222b] px-5 py-3.5">
          <div className="min-w-0 pr-4">
            <h2 className="truncate text-sm font-semibold text-white">{video.title}</h2>
            <p className="text-xs text-zinc-400">
              {video.channel_title} · {new Date(video.published_at).toLocaleString()}
            </p>
          </div>
          <button
            onClick={onClose}
            className="rounded-lg border border-[#262b36] p-1.5 text-zinc-400 transition hover:text-white"
          >
            <X className="h-4 w-4" />
          </button>
        </div>

        {/* Embedded Player */}
        <div className="aspect-video w-full bg-black">
          <iframe
            src={`https://www.youtube-nocookie.com/embed/${encodeURIComponent(video.video_id)}?autoplay=1&rel=0`}
            title={video.title}
            allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture; web-share"
            allowFullScreen
            className="h-full w-full border-0"
          />
        </div>

        {/* Actions & Description */}
        <div className="space-y-3 p-5">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <div className="flex items-center gap-2">
              <button
                onClick={() => onToggleWatched(video)}
                className={`inline-flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-medium transition ${
                  video.watched
                    ? 'bg-emerald-500/20 text-emerald-400'
                    : 'border border-[#262b36] bg-[#0b0d10] text-zinc-300 hover:text-white'
                }`}
              >
                <Check className="h-3.5 w-3.5" />
                {video.watched ? 'Watched' : 'Mark Watched'}
              </button>

              <button
                onClick={() => onToggleWatchLater(video)}
                className={`inline-flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-medium transition ${
                  video.watch_later
                    ? 'bg-indigo-500/20 text-indigo-400'
                    : 'border border-[#262b36] bg-[#0b0d10] text-zinc-300 hover:text-white'
                }`}
              >
                <Bookmark className="h-3.5 w-3.5" />
                {video.watch_later ? 'Saved to Watch Later' : 'Watch Later'}
              </button>
            </div>

            <a
              href={video.video_url}
              target="_blank"
              rel="noreferrer"
              className="inline-flex items-center gap-1 text-xs text-zinc-400 hover:text-white"
            >
              Open on YouTube <ExternalLink className="h-3.5 w-3.5" />
            </a>
          </div>

          {video.description && (
            <p className="max-h-28 overflow-y-auto whitespace-pre-line text-xs leading-relaxed text-zinc-400">
              {video.description}
            </p>
          )}
        </div>
      </div>
    </div>
  )
}
