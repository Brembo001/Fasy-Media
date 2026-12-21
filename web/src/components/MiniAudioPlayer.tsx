import { useEffect, useRef, useState } from 'react'
import { Music, Pause, Play, Volume2, X } from 'lucide-react'
import { authMediaURL } from '../api/client'
import { useAudio } from '../context/AudioContext'

export function MiniAudioPlayer() {
  const { currentTrack, closeTrack } = useAudio()
  const audioRef = useRef<HTMLAudioElement>(null)
  const [playing, setPlaying] = useState(false)
  const [currentTime, setCurrentTime] = useState(0)
  const [duration, setDuration] = useState(0)

  useEffect(() => {
    const el = audioRef.current
    if (!el || !currentTrack) return
    el.src = authMediaURL(`/stream/${currentTrack.id}/direct`)
    el.play().then(() => setPlaying(true)).catch(() => setPlaying(false))
  }, [currentTrack])

  if (!currentTrack) return null

  return (
    <div className="fixed inset-x-0 bottom-0 z-40 border-t border-[#262b36] bg-[#11141a]/95 px-5 py-3 backdrop-blur-md lg:left-60">
      <audio
        ref={audioRef}
        onPlay={() => setPlaying(true)}
        onPause={() => setPlaying(false)}
        onTimeUpdate={() => setCurrentTime(audioRef.current?.currentTime || 0)}
        onDurationChange={() => setDuration(audioRef.current?.duration || 0)}
      />
      <div className="mx-auto flex max-w-6xl items-center justify-between gap-4">
        <div className="flex min-w-0 items-center gap-3">
          <div className="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-[#1a1f29] text-indigo-400">
            <Music className="h-5 w-5" />
          </div>
          <div className="min-w-0">
            <p className="truncate text-sm font-medium text-white">{currentTrack.title}</p>
            <p className="truncate text-xs text-zinc-400">
              {currentTrack.artist || 'Unknown Artist'} {currentTrack.album ? `· ${currentTrack.album}` : ''}
            </p>
          </div>
        </div>

        <div className="flex flex-1 max-w-md items-center gap-3">
          <button
            onClick={() => {
              const el = audioRef.current
              if (!el) return
              if (el.paused) el.play()
              else el.pause()
            }}
            className="rounded-full bg-indigo-600 p-2 text-white hover:bg-indigo-500"
          >
            {playing ? <Pause className="h-4 w-4" /> : <Play className="h-4 w-4" />}
          </button>
          <input
            type="range"
            min={0}
            max={duration || 100}
            value={currentTime}
            onChange={(e) => {
              const t = Number(e.target.value)
              if (audioRef.current) audioRef.current.currentTime = t
              setCurrentTime(t)
            }}
            className="h-1 flex-1 cursor-pointer accent-indigo-500"
          />
        </div>

        <div className="flex items-center gap-2">
          <Volume2 className="hidden h-4 w-4 text-zinc-400 sm:block" />
          <button
            onClick={closeTrack}
            className="rounded-lg p-1.5 text-zinc-400 hover:bg-white/5 hover:text-white"
            title="Close player"
          >
            <X className="h-4 w-4" />
          </button>
        </div>
      </div>
    </div>
  )
}
