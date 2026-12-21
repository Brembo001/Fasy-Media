import React, { createContext, useContext, useState } from 'react'
import type { MediaItem } from '../types'

interface AudioContextValue {
  currentTrack: MediaItem | null
  playTrack: (track: MediaItem) => void
  closeTrack: () => void
}

const AudioContext = createContext<AudioContextValue | null>(null)

export function AudioProvider({ children }: { children: React.ReactNode }) {
  const [currentTrack, setCurrentTrack] = useState<MediaItem | null>(null)

  return (
    <AudioContext.Provider
      value={{
        currentTrack,
        playTrack: (track) => setCurrentTrack(track),
        closeTrack: () => setCurrentTrack(null),
      }}
    >
      {children}
    </AudioContext.Provider>
  )
}

export function useAudio() {
  const ctx = useContext(AudioContext)
  if (!ctx) throw new Error('useAudio must be used inside AudioProvider')
  return ctx
}
