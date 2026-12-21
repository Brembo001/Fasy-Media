import { useEffect, useRef, useState } from 'react'
import Hls from 'hls.js'
import {
  FastForward,
  Maximize,
  Minimize,
  Pause,
  Play,
  Search,
  Send,
  Subtitles,
  Users,
  Volume2,
  VolumeX,
  X,
} from 'lucide-react'
import { api, authMediaURL, getToken } from '../api/client'
import type { MediaItem, SubtitleSearchResult, SubtitleTrack } from '../types'

interface VideoPlayerProps {
  media: MediaItem
  onClose: () => void
  onSelectMedia?: (next: MediaItem) => void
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

export function VideoPlayer({ media, onClose, onSelectMedia, onProgressSaved }: VideoPlayerProps) {
  const containerRef = useRef<HTMLDivElement>(null)
  const videoRef = useRef<HTMLVideoElement>(null)
  const roomWsRef = useRef<WebSocket | null>(null)
  const remoteSyncRef = useRef(false)

  const [playing, setPlaying] = useState(false)
  const [currentTime, setCurrentTime] = useState(media.position_seconds || 0)
  const [duration, setDuration] = useState(media.duration_seconds || 0)
  const [muted, setMuted] = useState(false)
  const [volume, setVolume] = useState(1)
  const [playbackRate, setPlaybackRate] = useState(1)
  const [fullscreen, setFullscreen] = useState(false)
  const [subtitles, setSubtitles] = useState<SubtitleTrack[]>(media.subtitles || [])
  const [activeSub, setActiveSub] = useState<number | null>(null)
  const [showSubsMenu, setShowSubsMenu] = useState(false)
  const [error, setError] = useState('')

  // Auto-Next Episode
  const [nextEpisode, setNextEpisode] = useState<MediaItem | null>(null)
  const [cancelNext, setCancelNext] = useState(false)

  // OpenSubtitles Search
  const [showSubSearch, setShowSubSearch] = useState(false)
  const [subQuery, setSubQuery] = useState(media.series_name || media.title)
  const [subResults, setSubResults] = useState<SubtitleSearchResult[]>([])
  const [subSearchErr, setSubSearchErr] = useState('')

  // Watch Together
  const [showRoom, setShowRoom] = useState(false)
  const [roomCode, setRoomCode] = useState('')
  const [roomConnected, setRoomConnected] = useState(false)
  const [chatInput, setChatInput] = useState('')
  const [chatLog, setChatLog] = useState<{ sender: string; text: string }[]>([])

  const isAudio = media.media_type === 'track'
  const streamUrl = media.direct_play
    ? authMediaURL(`/stream/${media.id}/direct`)
    : authMediaURL(`/stream/${media.id}/hls/master.m3u8`)

  useEffect(() => {
    setSubtitles(media.subtitles || [])
    setCancelNext(false)
    setNextEpisode(null)
    if (media.media_type === 'episode' && media.series_name) {
      api
        .media({ type: 'episode', series: media.series_name, limit: 200 })
        .then((eps) => {
          const idx = eps.findIndex((e) => e.id === media.id)
          if (idx >= 0 && idx + 1 < eps.length) {
            setNextEpisode(eps[idx + 1])
          }
        })
        .catch(() => {})
    }
  }, [media])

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

  // Periodic progress persistence + watch time counter
  useEffect(() => {
    const save = () => {
      const el = videoRef.current
      if (!el || el.currentTime < 2) return
      api.saveProgress(media.id, el.currentTime, el.duration || duration).catch(() => {})
    }
    const timer = setInterval(() => {
      save()
      const el = videoRef.current
      if (el && !el.paused) {
        api
          .addWatchTime(10)
          .then((r) => window.dispatchEvent(new CustomEvent('fasy:watchtime', { detail: r.total_seconds })))
          .catch(() => {})
      }
    }, 10000)
    return () => {
      clearInterval(timer)
      save()
      onProgressSaved?.()
    }
  }, [media.id, duration, onProgressSaved])

  // Keyboard shortcuts
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.target as HTMLElement)?.tagName === 'INPUT') return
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

  // Watch Together room connection
  const joinRoom = (code: string) => {
    const clean = code.trim().toUpperCase()
    if (!clean) return
    roomWsRef.current?.close()
    const token = getToken() || ''
    const proto = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    const ws = new WebSocket(`${proto}//${window.location.host}/api/ws/room/${encodeURIComponent(clean)}?token=${encodeURIComponent(token)}`)
    ws.onopen = () => {
      setRoomCode(clean)
      setRoomConnected(true)
    }
    ws.onmessage = (ev) => {
      try {
        const msg = JSON.parse(ev.data)
        const el = videoRef.current
        if (msg.type === 'chat' || msg.type === 'join' || msg.type === 'leave') {
          setChatLog((prev) => [...prev.slice(-30), { sender: msg.sender, text: msg.text }])
        } else if (el && (msg.type === 'play' || msg.type === 'pause' || msg.type === 'seek')) {
          remoteSyncRef.current = true
          if (typeof msg.position === 'number' && Math.abs(el.currentTime - msg.position) > 1.5) {
            el.currentTime = msg.position
          }
          if (msg.type === 'play') el.play().catch(() => {})
          if (msg.type === 'pause') el.pause()
          setTimeout(() => {
            remoteSyncRef.current = false
          }, 300)
        }
      } catch {
        // ignore
      }
    }
    ws.onclose = () => setRoomConnected(false)
    roomWsRef.current = ws
  }

  useEffect(() => {
    return () => roomWsRef.current?.close()
  }, [])

  const sendRoomEvent = (type: string, position?: number) => {
    if (remoteSyncRef.current || !roomWsRef.current || roomWsRef.current.readyState !== WebSocket.OPEN) return
    roomWsRef.current.send(JSON.stringify({ type, position }))
  }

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

  const externalSubs = subtitles.filter((s) => s.external)
  const remaining = duration > 0 ? duration - currentTime : Infinity
  const showNextBanner = nextEpisode && !cancelNext && remaining <= 15 && remaining > 0

  return (
    <div ref={containerRef} className="fixed inset-0 z-50 flex flex-col bg-black/95 text-white">
      {/* Top Bar */}
      <div className="flex items-center justify-between border-b border-white/10 px-6 py-3.5">
        <div>
          <h2 className="text-base font-semibold tracking-tight">{media.title}</h2>
          <p className="text-xs text-zinc-400">
            {media.direct_play ? 'Direct Play' : 'HLS Transcode'}
            {media.video_codec ? ` · ${media.video_codec.toUpperCase()}` : ''}
            {media.width && media.height ? ` · ${media.width}×${media.height}` : ''}
          </p>
        </div>

        <div className="flex items-center gap-2">
          <button
            onClick={() => setShowRoom(!showRoom)}
            className={`inline-flex items-center gap-1.5 rounded-lg border px-3 py-1.5 text-xs font-medium transition ${
              roomConnected
                ? 'border-emerald-500/40 bg-emerald-500/15 text-emerald-300'
                : 'border-white/10 text-zinc-300 hover:bg-white/10'
            }`}
          >
            <Users className="h-3.5 w-3.5" />
            {roomConnected ? `Room: ${roomCode}` : 'Watch Together'}
          </button>

          <button
            onClick={() => setShowSubSearch(!showSubSearch)}
            className="inline-flex items-center gap-1.5 rounded-lg border border-white/10 px-3 py-1.5 text-xs font-medium text-zinc-300 hover:bg-white/10"
          >
            <Search className="h-3.5 w-3.5" />
            Subtitles
          </button>

          <button
            onClick={onClose}
            className="rounded-lg border border-white/10 p-2 text-zinc-300 transition hover:bg-white/10 hover:text-white"
            title="Close (Esc)"
          >
            <X className="h-5 w-5" />
          </button>
        </div>
      </div>

      {/* Video Surface + Side Panels */}
      <div className="relative flex flex-1 overflow-hidden bg-black">
        <div className="relative flex flex-1 items-center justify-center">
          {error ? (
            <div className="max-w-md rounded-xl border border-red-500/30 bg-red-950/30 p-6 text-center text-sm text-red-200">
              {error}
            </div>
          ) : (
            <video
              ref={videoRef}
              onClick={togglePlay}
              onPlay={() => {
                setPlaying(true)
                sendRoomEvent('play', videoRef.current?.currentTime)
              }}
              onPause={() => {
                setPlaying(false)
                sendRoomEvent('pause', videoRef.current?.currentTime)
              }}
              onSeeked={() => sendRoomEvent('seek', videoRef.current?.currentTime)}
              onTimeUpdate={() => setCurrentTime(videoRef.current?.currentTime || 0)}
              onDurationChange={() => setDuration(videoRef.current?.duration || 0)}
              onEnded={() => {
                if (nextEpisode && !cancelNext && onSelectMedia) {
                  onSelectMedia(nextEpisode)
                }
              }}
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

          {/* Skip Intro (Episodes in first 2 mins) */}
          {media.media_type === 'episode' && currentTime > 3 && currentTime < 120 && (
            <button
              onClick={() => {
                if (videoRef.current) videoRef.current.currentTime += 85
              }}
              className="absolute right-6 bottom-6 inline-flex items-center gap-1.5 rounded-lg border border-white/20 bg-black/80 px-4 py-2 text-xs font-semibold text-white hover:bg-indigo-600"
            >
              <FastForward className="h-3.5 w-3.5" />
              Skip Intro (+85s)
            </button>
          )}

          {/* Auto-Next Episode Countdown */}
          {showNextBanner && nextEpisode && (
            <div className="absolute right-6 bottom-6 w-72 rounded-xl border border-white/15 bg-[#13161c]/95 p-4 shadow-2xl">
              <p className="text-[11px] uppercase tracking-wider text-zinc-400">
                Up Next in {Math.ceil(remaining)}s
              </p>
              <p className="mt-1 truncate text-sm font-semibold text-white">{nextEpisode.title}</p>
              <div className="mt-3 flex gap-2">
                <button
                  onClick={() => onSelectMedia?.(nextEpisode)}
                  className="flex-1 rounded-lg bg-indigo-600 py-1.5 text-xs font-medium text-white hover:bg-indigo-500"
                >
                  Play Now
                </button>
                <button
                  onClick={() => setCancelNext(true)}
                  className="rounded-lg border border-white/15 px-3 py-1.5 text-xs text-zinc-300 hover:bg-white/5"
                >
                  Cancel
                </button>
              </div>
            </div>
          )}
        </div>

        {/* OpenSubtitles Search Side Panel */}
        {showSubSearch && (
          <div className="flex w-80 flex-col border-l border-white/10 bg-[#13161c] p-4">
            <div className="mb-3 flex items-center justify-between">
              <h3 className="text-xs font-semibold uppercase tracking-wider text-zinc-300">
                OpenSubtitles Search
              </h3>
              <button onClick={() => setShowSubSearch(false)} className="text-zinc-400 hover:text-white">
                <X className="h-4 w-4" />
              </button>
            </div>
            <form
              onSubmit={async (e) => {
                e.preventDefault()
                setSubSearchErr('')
                try {
                  const res = await api.searchSubtitles(subQuery, 'bg,en')
                  setSubResults(res || [])
                } catch (err) {
                  setSubSearchErr(err instanceof Error ? err.message : 'Search failed')
                }
              }}
              className="flex gap-2"
            >
              <input
                type="text"
                value={subQuery}
                onChange={(e) => setSubQuery(e.target.value)}
                className="flex-1 rounded-lg border border-[#262b36] bg-[#0b0d10] px-2.5 py-1.5 text-xs text-white outline-none"
              />
              <button type="submit" className="rounded-lg bg-indigo-600 px-3 py-1.5 text-xs font-medium">
                Find
              </button>
            </form>
            {subSearchErr && <p className="mt-2 text-xs text-red-400">{subSearchErr}</p>}
            <div className="mt-3 flex-1 space-y-2 overflow-y-auto">
              {subResults.map((r) => (
                <div key={r.file_id} className="rounded-lg border border-[#262b36] bg-[#0b0d10] p-2.5">
                  <p className="truncate text-xs font-medium text-white">{r.file_name}</p>
                  <p className="mt-0.5 text-[11px] text-zinc-500">
                    {r.language.toUpperCase()} · {r.downloads} dl
                  </p>
                  <button
                    onClick={async () => {
                      const track = await api.downloadSubtitle(media.id, r.file_id, r.language)
                      setSubtitles((prev) => [...prev, track])
                      setShowSubSearch(false)
                    }}
                    className="mt-2 w-full rounded-md bg-[#1a1f29] py-1 text-[11px] font-medium text-indigo-300 hover:bg-indigo-600 hover:text-white"
                  >
                    Download & Load
                  </button>
                </div>
              ))}
            </div>
          </div>
        )}

        {/* Watch Together Side Panel */}
        {showRoom && (
          <div className="flex w-80 flex-col border-l border-white/10 bg-[#13161c] p-4">
            <div className="mb-3 flex items-center justify-between">
              <h3 className="text-xs font-semibold uppercase tracking-wider text-zinc-300">
                Watch Together
              </h3>
              <button onClick={() => setShowRoom(false)} className="text-zinc-400 hover:text-white">
                <X className="h-4 w-4" />
              </button>
            </div>
            <div className="flex gap-2">
              <input
                type="text"
                value={roomCode}
                onChange={(e) => setRoomCode(e.target.value)}
                placeholder="Room code (e.g. MOVIE1)"
                className="flex-1 rounded-lg border border-[#262b36] bg-[#0b0d10] px-2.5 py-1.5 font-mono text-xs text-white uppercase outline-none"
              />
              <button
                onClick={() => joinRoom(roomCode || Math.random().toString(36).slice(2, 7).toUpperCase())}
                className="rounded-lg bg-indigo-600 px-3 py-1.5 text-xs font-medium"
              >
                Join
              </button>
            </div>

            <div className="mt-3 flex-1 space-y-1.5 overflow-y-auto rounded-lg border border-[#262b36] bg-[#0b0d10] p-2.5 text-xs">
              {chatLog.length === 0 ? (
                <p className="text-zinc-500">Share a room code to sync playback and chat.</p>
              ) : (
                chatLog.map((c, i) => (
                  <p key={i} className="text-zinc-300">
                    <span className="font-semibold text-indigo-400">{c.sender}: </span>
                    {c.text}
                  </p>
                ))
              )}
            </div>

            {roomConnected && (
              <form
                onSubmit={(e) => {
                  e.preventDefault()
                  if (!chatInput.trim()) return
                  roomWsRef.current?.send(JSON.stringify({ type: 'chat', text: chatInput.trim() }))
                  setChatInput('')
                }}
                className="mt-2 flex gap-2"
              >
                <input
                  type="text"
                  value={chatInput}
                  onChange={(e) => setChatInput(e.target.value)}
                  placeholder="Message..."
                  className="flex-1 rounded-lg border border-[#262b36] bg-[#0b0d10] px-2.5 py-1.5 text-xs text-white outline-none"
                />
                <button type="submit" className="rounded-lg bg-indigo-600 p-2 text-white">
                  <Send className="h-3.5 w-3.5" />
                </button>
              </form>
            )}
          </div>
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
