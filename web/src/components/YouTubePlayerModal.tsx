import { useEffect, useRef, useState } from 'react'
import { Bookmark, Check, ExternalLink, FastForward, ShieldCheck, X } from 'lucide-react'
import { api } from '../api/client'
import type { SponsorSegment, YouTubeVideo } from '../types'

interface YouTubePlayerModalProps {
  video: YouTubeVideo
  onClose: () => void
  onToggleWatched: (v: YouTubeVideo) => void
  onToggleWatchLater: (v: YouTubeVideo) => void
}

function fmtSec(s: number): string {
  const m = Math.floor(s / 60)
  const r = Math.floor(s % 60)
  return `${m}:${String(r).padStart(2, '0')}`
}

export function YouTubePlayerModal({
  video,
  onClose,
  onToggleWatched,
  onToggleWatchLater,
}: YouTubePlayerModalProps) {
  const iframeRef = useRef<HTMLIFrameElement>(null)
  const [segments, setSegments] = useState<SponsorSegment[]>([])
  const [autoSkip, setAutoSkip] = useState(true)
  const [skippedNotice, setSkippedNotice] = useState('')

  useEffect(() => {
    api.sponsorBlock(video.video_id).then(setSegments).catch(() => {})
  }, [video.video_id])

  // Record watch time every 10s while YouTube player modal is open
  useEffect(() => {
    const timer = setInterval(() => {
      api
        .addWatchTime(10)
        .then((r) => window.dispatchEvent(new CustomEvent('fasy:watchtime', { detail: r.total_seconds })))
        .catch(() => {})
    }, 10000)
    return () => clearInterval(timer)
  }, [video.video_id])

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose()
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [onClose])

  // Listen to YouTube IFrame postMessage time updates for SponsorBlock auto-skip
  useEffect(() => {
    if (!autoSkip || segments.length === 0) return

    const sendListen = () => {
      iframeRef.current?.contentWindow?.postMessage(
        JSON.stringify({ event: 'listening', id: 1, channel: 'widget' }),
        '*',
      )
    }
    const timer = setInterval(sendListen, 1000)

    const onMessage = (e: MessageEvent) => {
      if (typeof e.data !== 'string') return
      try {
        const msg = JSON.parse(e.data)
        const cur = msg?.info?.currentTime
        if (typeof cur !== 'number') return
        for (const seg of segments) {
          const [start, end] = seg.segment
          if (cur >= start && cur < end - 0.5) {
            iframeRef.current?.contentWindow?.postMessage(
              JSON.stringify({ event: 'command', func: 'seekTo', args: [end, true] }),
              '*',
            )
            setSkippedNotice(`Skipped ${seg.category} (${fmtSec(start)}–${fmtSec(end)})`)
            setTimeout(() => setSkippedNotice(''), 3000)
            break
          }
        }
      } catch {
        // ignore non-JSON messages
      }
    }

    window.addEventListener('message', onMessage)
    return () => {
      clearInterval(timer)
      window.removeEventListener('message', onMessage)
    }
  }, [autoSkip, segments])

  const seekTo = (sec: number) => {
    iframeRef.current?.contentWindow?.postMessage(
      JSON.stringify({ event: 'command', func: 'seekTo', args: [sec, true] }),
      '*',
    )
  }

  return (
    <div
      onClick={onClose}
      className="fixed inset-0 z-50 flex items-center justify-center bg-black/85 p-4"
    >
      <div
        onClick={(e) => e.stopPropagation()}
        className="flex w-full max-w-5xl flex-col overflow-hidden rounded-2xl border border-[#262b36] bg-[#13161c] shadow-2xl"
      >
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

        <div className="relative aspect-video w-full bg-black">
          <iframe
            ref={iframeRef}
            src={`https://www.youtube-nocookie.com/embed/${encodeURIComponent(video.video_id)}?autoplay=1&rel=0&enablejsapi=1`}
            title={video.title}
            allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture; web-share"
            allowFullScreen
            className="h-full w-full border-0"
          />
          {skippedNotice && (
            <div className="absolute bottom-4 left-4 rounded-lg bg-black/80 px-3 py-1.5 text-xs font-medium text-emerald-300 border border-emerald-500/30">
              {skippedNotice}
            </div>
          )}
        </div>

        <div className="space-y-3 p-5">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <div className="flex flex-wrap items-center gap-2">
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

              <button
                onClick={() => setAutoSkip(!autoSkip)}
                className={`inline-flex items-center gap-1.5 rounded-lg px-3 py-1.5 text-xs font-medium transition ${
                  autoSkip
                    ? 'border border-emerald-500/30 bg-emerald-500/10 text-emerald-300'
                    : 'border border-[#262b36] bg-[#0b0d10] text-zinc-400'
                }`}
                title="Automatically skip SponsorBlock segments"
              >
                <ShieldCheck className="h-3.5 w-3.5" />
                SponsorBlock {autoSkip ? 'On' : 'Off'}
                {segments.length > 0 ? ` (${segments.length})` : ''}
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

          {segments.length > 0 && (
            <div className="flex flex-wrap gap-1.5">
              {segments.map((seg) => (
                <button
                  key={seg.UUID}
                  onClick={() => seekTo(seg.segment[1])}
                  className="inline-flex items-center gap-1 rounded-md border border-[#262b36] bg-[#0b0d10] px-2 py-1 text-[11px] text-zinc-300 hover:border-indigo-500/50"
                  title="Click to jump past this segment"
                >
                  <FastForward className="h-3 w-3 text-indigo-400" />
                  <span className="capitalize">{seg.category}</span>
                  <span className="font-mono text-zinc-500">
                    {fmtSec(seg.segment[0])}–{fmtSec(seg.segment[1])}
                  </span>
                </button>
              ))}
            </div>
          )}

          {video.description && (
            <p className="max-h-24 overflow-y-auto whitespace-pre-line text-xs leading-relaxed text-zinc-400">
              {video.description}
            </p>
          )}
        </div>
      </div>
    </div>
  )
}
