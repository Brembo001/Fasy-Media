import React, { useEffect, useState } from 'react'
import { Upload, X } from 'lucide-react'
import { api } from '../api/client'
import type { Library } from '../types'

interface UploadMediaModalProps {
  defaultType?: 'movies' | 'shows' | 'videos' | 'music'
  onClose: () => void
  onUploaded: () => void
}

export function UploadMediaModal({ defaultType, onClose, onUploaded }: UploadMediaModalProps) {
  const [libraries, setLibraries] = useState<Library[]>([])
  const [libraryId, setLibraryId] = useState<number>(0)
  const [file, setFile] = useState<File | null>(null)
  const [seriesName, setSeriesName] = useState('')
  const [season, setSeason] = useState(1)
  const [progress, setProgress] = useState(0)
  const [uploading, setUploading] = useState(false)
  const [error, setError] = useState('')

  useEffect(() => {
    api.libraries().then((libs) => {
      setLibraries(libs)
      const preferred = defaultType ? libs.find((l) => l.media_type === defaultType) : libs[0]
      if (preferred) setLibraryId(preferred.id)
      else if (libs[0]) setLibraryId(libs[0].id)
    })
  }, [defaultType])

  const selectedLib = libraries.find((l) => l.id === libraryId)

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!file || !libraryId) return
    setError('')
    setUploading(true)
    setProgress(0)
    try {
      await api.uploadMedia(
        libraryId,
        file,
        {
          series_name: selectedLib?.media_type === 'shows' ? seriesName : undefined,
          season: selectedLib?.media_type === 'shows' ? season : undefined,
        },
        setProgress,
      )
      onUploaded()
      onClose()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Upload failed')
    } finally {
      setUploading(false)
    }
  }

  return (
    <div onClick={onClose} className="fixed inset-0 z-50 flex items-center justify-center bg-black/80 p-4">
      <div
        onClick={(e) => e.stopPropagation()}
        className="w-full max-w-lg rounded-2xl border border-[#262b36] bg-[#13161c] p-6 shadow-2xl"
      >
        <div className="mb-5 flex items-center justify-between">
          <h2 className="text-base font-semibold text-white">Upload Media</h2>
          <button onClick={onClose} className="rounded-lg p-1 text-zinc-400 hover:text-white">
            <X className="h-4 w-4" />
          </button>
        </div>

        {libraries.length === 0 ? (
          <p className="text-sm text-zinc-400">
            No libraries configured yet. Add a library folder in Settings first.
          </p>
        ) : (
          <form onSubmit={handleSubmit} className="space-y-4">
            {error && (
              <div className="rounded-lg border border-red-500/30 bg-red-950/30 px-3 py-2 text-xs text-red-200">
                {error}
              </div>
            )}

            <div>
              <label className="mb-1.5 block text-xs font-medium text-zinc-400">Target Library</label>
              <select
                value={libraryId}
                onChange={(e) => setLibraryId(Number(e.target.value))}
                className="w-full rounded-lg border border-[#262b36] bg-[#0b0d10] px-3 py-2 text-sm text-white outline-none"
              >
                {libraries.map((l) => (
                  <option key={l.id} value={l.id}>
                    {l.name} ({l.media_type})
                  </option>
                ))}
              </select>
            </div>

            {selectedLib?.media_type === 'shows' && (
              <div className="grid grid-cols-3 gap-3">
                <div className="col-span-2">
                  <label className="mb-1.5 block text-xs font-medium text-zinc-400">Series Name</label>
                  <input
                    type="text"
                    value={seriesName}
                    onChange={(e) => setSeriesName(e.target.value)}
                    placeholder="e.g. Dark"
                    className="w-full rounded-lg border border-[#262b36] bg-[#0b0d10] px-3 py-2 text-sm text-white placeholder-zinc-600 outline-none"
                  />
                </div>
                <div>
                  <label className="mb-1.5 block text-xs font-medium text-zinc-400">Season</label>
                  <input
                    type="number"
                    min={1}
                    value={season}
                    onChange={(e) => setSeason(Number(e.target.value))}
                    className="w-full rounded-lg border border-[#262b36] bg-[#0b0d10] px-3 py-2 text-sm text-white outline-none"
                  />
                </div>
              </div>
            )}

            <div>
              <label className="mb-1.5 block text-xs font-medium text-zinc-400">Media File</label>
              <input
                type="file"
                required
                accept="video/*,audio/*,.mkv,.avi,.flac"
                onChange={(e) => setFile(e.target.files?.[0] || null)}
                className="w-full rounded-lg border border-dashed border-[#343b4a] bg-[#0b0d10] p-3 text-xs text-zinc-300 file:mr-3 file:rounded-md file:border-0 file:bg-indigo-600 file:px-3 file:py-1.5 file:text-xs file:font-medium file:text-white"
              />
            </div>

            {uploading && (
              <div className="space-y-1">
                <div className="h-2 w-full overflow-hidden rounded-full bg-[#0b0d10]">
                  <div
                    className="h-full bg-indigo-500 transition-all"
                    style={{ width: `${progress}%` }}
                  />
                </div>
                <p className="text-right font-mono text-[11px] text-zinc-400">{progress}%</p>
              </div>
            )}

            <button
              type="submit"
              disabled={uploading || !file}
              className="inline-flex w-full items-center justify-center gap-2 rounded-lg bg-indigo-600 py-2.5 text-xs font-medium text-white transition hover:bg-indigo-500 disabled:opacity-50"
            >
              <Upload className="h-4 w-4" />
              {uploading ? 'Uploading...' : 'Upload & Index'}
            </button>
          </form>
        )}
      </div>
    </div>
  )
}
