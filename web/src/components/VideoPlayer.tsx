import { useEffect, useRef, useState } from 'react'
import Hls from 'hls.js'
import {
  Maximize,
  Minimize,
  Pause,
  Play,
  Subtitles,
  Volume2,
  VolumeX,
  X,
} from 'lucide-react'
import { api, authMediaURL } from '../api/client'
import type { MediaItem } from '../types'

interface VideoPlayerProps {
  media: MediaItem
  onClose: () => void
  onProgressSaved?: () => void
}

function formatTime(sec: number): string {
  if (!isFinite(sec) || sec < 0) return '0:00'
  const h = Math.floor(sec / 3600)
  const m = Math.floor((sec % 3600) / 60)
  const s = Math.floor(sec % 60)
  if (h > 0) return `${h}:${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`
  return `${m}:${String(s).padStart(2, '0')}`
}

export function VideoPlayer({ media, onClose, onProgressSaved }: VideoPlayerProps) {
  const containerRef = useRef<HTMLDivElement>(null)
  const videoRef = useRef<HTMLVideoElement>(null)
  const [playing, setPlaying] = useState(false)
  const [currentTime, setCurrentTime] = useState(media.position_seconds || 0)
  const [duration, setDuration] = useState(media.duration_seconds || 0)
  const [muted, setMuted] = useState(false)
  const [volume, setVolume] = useState(1)
  const [playbackRate, setPlaybackRate] = useState(1)
  const [fullscreen, setFullscreen] = useState(false)
  const [activeSub, setActiveSub] = useState<number | null>(null)
  const [showSubsMenu, setShowSubsMenu] = useState(false)
  const [error, setError] = useState('')

  const isAudio = media.media_type === 'track'
  const streamUrl = media.direct_play
    ? authMediaURL(`/stream/${media.id}/direct`)
    : authMediaURL(`/stream/${media.id}/hls/master.m3u8`)

  useEffect(() => {
    const el = videoRef.current
    if (!el) return

    let hls: Hls | null = null
    if (!media.direct_play && !el.canPlayType('application/vnd.apple.mpegurl')) {
      if (Hls.isSupported()) {
        hls = new Hls()
        hls.loadSource(streamUrl)
        hls.attachMedia(el)
        hls.on(Hls.Events.ERROR, (_, data) => {
          if (data.fatal) setError('Transcoding or playback failed. Ensure FFmpeg is installed.')
        })
      } else {
        setError('HLS playback is not supported in this browser.')
      }
    } else {
      el.src = streamUrl
    }

    const handleLoaded = () => {
      if (media.position_seconds > 5 && media.position_seconds < (el.duration || Infinity) - 10) {
        el.currentTime = media.position_seconds
      }
      el.play().catch(() => {})
    }

    el.addEventListener('loadedmetadata', handleLoaded)
    return () => {
      el.removeEventListener('loadedmetadata', handleLoaded)
      if (hls) hls.destroy()
    }
  }, [media.id, streamUrl, media.direct_play, media.position_seconds])

  // Periodic progress persistence
  useEffect(() => {
    const save = () => {
      const el = videoRef.current
      if (!el || el.currentTime < 2) return
      api.saveProgress(media.id, el.currentTime, el.duration || duration).catch(() => {})
    }
    const timer = setInterval(save, 10000)
    return () => {
      clearInterval(timer)
      save()
      onProgressSaved?.()
    }
  }, [media.id, duration, onProgressSaved])

  // Keyboard shortcuts
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      const el = videoRef.current
      if (!el) return
      if (e.key === 'Escape' && !document.fullscreenElement) {
        onClose()
      } else if (e.key === ' ' || e.key.toLowerCase() === 'k') {
        e.preventDefault()
        if (el.paused) el.play()
        else el.pause()
      } else if (e.key.toLowerCase() === 'f') {
        toggleFullscreen()
      } else if (e.key.toLowerCase() === 'm') {
        el.muted = !el.muted
        setMuted(el.muted)
      } else if (e.key === 'ArrowRight') {
        el.currentTime = Math.min(el.duration || 0, el.currentTime + 10)
      } else if (e.key === 'ArrowLeft') {
        el.currentTime = Math.max(0, el.currentTime - 10)
      } else if (e.key === 'ArrowUp') {
        e.preventDefault()
        el.volume = Math.min(1, el.volume + 0.1)
        setVolume(el.volume)
      } else if (e.key === 'ArrowDown') {
        e.preventDefault()
        el.volume = Math.max(0, el.volume - 0.1)
        setVolume(el.volume)
      }
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [onClose])

  const togglePlay = () => {
    const el = videoRef.current
    if (!el) return
    if (el.paused) el.play()
    else el.pause()
  }

  const toggleFullscreen = () => {
    if (!containerRef.current) return
    if (!document.fullscreenElement) {
      containerRef.current.requestFullscreen().then(() => setFullscreen(true)).catch(() => {})
    } else {
      document.exitFullscreen().then(() => setFullscreen(false)).catch(() => {})
    }
  }

  const changeSubtitle = (idx: number | null) => {
    setActiveSub(idx)
    setShowSubsMenu(false)
    const el = videoRef.current
    if (!el) return
    for (let i = 0; i < el.textTracks.length; i++) {
      el.textTracks[i].mode = i === idx ? 'showing' : 'hidden'
    }
  }

  const externalSubs = media.subtitles.filter((s) => s.external)

  return (
    <div
      ref={containerRef}
      className="fixed inset-0 z-50 flex flex-col bg-black/95 text-white"
    >
      {/* Top Bar */}
      <div className="flex items-center justify-between border-b border-white/10 px-6 py-4">
        <div>
          <h2 className="text-base font-semibold tracking-tight">{media.title}</h2>
          <p className="text-xs text-zinc-400">
            {media.direct_play ? 'Direct Play' : 'HLS Transcode'}
            {media.video_codec ? ` · ${media.video_codec.toUpperCase()}` : ''}
            {media.width && media.height ? ` · ${media.width}×${media.height}` : ''}
          </p>
        </div>
        <button
          onClick={onClose}
          className="rounded-lg border border-white/10 p-2 text-zinc-300 transition hover:bg-white/10 hover:text-white"
          title="Close (Esc)"
        >
          <X className="h-5 w-5" />
        </button>
      </div>

      {/* Video Surface */}
      <div className="relative flex flex-1 items-center justify-center overflow-hidden bg-black">
        {error ? (
          <div className="max-w-md rounded-xl border border-red-500/30 bg-red-950/30 p-6 text-center text-sm text-red-200">
            {error}
          </div>
        ) : (
          <video
            ref={videoRef}
            onClick={togglePlay}
            onPlay={() => setPlaying(true)}
            onPause={() => setPlaying(false)}
            onTimeUpdate={() => setCurrentTime(videoRef.current?.currentTime || 0)}
            onDurationChange={() => setDuration(videoRef.current?.duration || 0)}
            className={isAudio ? 'h-24 w-full max-w-xl' : 'max-h-full max-w-full cursor-pointer'}
            crossOrigin="anonymous"
          >
            {externalSubs.map((sub) => (
              <track
                key={sub.index}
                kind="subtitles"
                label={sub.title || sub.language}
                srcLang={sub.language}
                src={authMediaURL(`/stream/${media.id}/subtitle/${sub.index}`)}
              />
            ))}
          </video>
        )}
      </div>

      {/* Controls */}
      <div className="border-t border-white/10 bg-[#0b0d10] px-6 py-4">
        <input
          type="range"
          min={0}
          max={duration || 100}
          value={currentTime}
          onChange={(e) => {
            const t = Number(e.target.value)
            if (videoRef.current) videoRef.current.currentTime = t
            setCurrentTime(t)
          }}
          className="mb-3 h-1.5 w-full cursor-pointer accent-indigo-500"
        />

        <div className="flex flex-wrap items-center justify-between gap-4">
          <div className="flex items-center gap-3">
            <button
              onClick={togglePlay}
              className="rounded-lg bg-indigo-600 p-2 text-white transition hover:bg-indigo-500"
            >
              {playing ? <Pause className="h-4 w-4" /> : <Play className="h-4 w-4" />}
            </button>

            <button
              onClick={() => {
                if (!videoRef.current) return
                videoRef.current.muted = !videoRef.current.muted
                setMuted(videoRef.current.muted)
              }}
              className="rounded-lg p-2 text-zinc-300 transition hover:bg-white/10"
            >
              {muted || volume === 0 ? <VolumeX className="h-4 w-4" /> : <Volume2 className="h-4 w-4" />}
            </button>

            <input
              type="range"
              min={0}
              max={1}
              step={0.05}
              value={muted ? 0 : volume}
              onChange={(e) => {
                const v = Number(e.target.value)
                if (videoRef.current) {
                  videoRef.current.volume = v
                  videoRef.current.muted = v === 0
                }
                setVolume(v)
                setMuted(v === 0)
              }}
              className="h-1 w-20 cursor-pointer accent-indigo-500"
            />

            <span className="font-mono text-xs text-zinc-400">
              {formatTime(currentTime)} / {formatTime(duration)}
            </span>
          </div>

          <div className="relative flex items-center gap-2">
            {/* Playback speed */}
            <select
              value={playbackRate}
              onChange={(e) => {
                const r = Number(e.target.value)
                setPlaybackRate(r)
                if (videoRef.current) videoRef.current.playbackRate = r
              }}
              className="rounded-lg border border-white/10 bg-[#13161c] px-2.5 py-1.5 text-xs text-zinc-200 outline-none"
            >
              {[0.5, 0.75, 1, 1.25, 1.5, 2].map((r) => (
                <option key={r} value={r}>
                  {r}x
                </option>
              ))}
            </select>

            {/* Subtitles */}
            {externalSubs.length > 0 && (
              <div className="relative">
                <button
                  onClick={() => setShowSubsMenu(!showSubsMenu)}
                  className={`rounded-lg border border-white/10 p-2 transition ${
                    activeSub !== null ? 'bg-indigo-600 text-white' : 'text-zinc-300 hover:bg-white/10'
                  }`}
                  title="Subtitles"
                >
                  <Subtitles className="h-4 w-4" />
                </button>
                {showSubsMenu && (
                  <div className="absolute right-0 bottom-11 w-48 rounded-xl border border-white/10 bg-[#13161c] p-1.5 shadow-xl">
                    <button
                      onClick={() => changeSubtitle(null)}
                      className={`w-full rounded-lg px-3 py-1.5 text-left text-xs ${
                        activeSub === null ? 'bg-indigo-600 text-white' : 'text-zinc-300 hover:bg-white/5'
                      }`}
                    >
                      Off
                    </button>
                    {externalSubs.map((s, i) => (
                      <button
                        key={s.index}
                        onClick={() => changeSubtitle(i)}
                        className={`w-full rounded-lg px-3 py-1.5 text-left text-xs ${
                          activeSub === i ? 'bg-indigo-600 text-white' : 'text-zinc-300 hover:bg-white/5'
                        }`}
                      >
                        {s.title || s.language}
                      </button>
                    ))}
                  </div>
                )}
              </div>
            )}

            <button
              onClick={toggleFullscreen}
              className="rounded-lg border border-white/10 p-2 text-zinc-300 transition hover:bg-white/10"
              title="Fullscreen (F)"
            >
              {fullscreen ? <Minimize className="h-4 w-4" /> : <Maximize className="h-4 w-4" />}
            </button>
          </div>
        </div>
      </div>
    </div>
  )
}
