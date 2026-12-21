import React, { useEffect, useState } from 'react'
import { Filter, FolderPlus, History, Plus, RefreshCw, Trash2, Upload } from 'lucide-react'
import { api } from '../api/client'
import type { YouTubeCategory, YouTubeChannel, YouTubeRule } from '../types'

export function YouTubeChannelsPage() {
  const [channels, setChannels] = useState<YouTubeChannel[]>([])
  const [categories, setCategories] = useState<YouTubeCategory[]>([])
  const [rules, setRules] = useState<YouTubeRule[]>([])
  const [input, setInput] = useState('')
  const [categoryID, setCategoryID] = useState<string>('')
  const [interval, setIntervalVal] = useState(30)
  const [newCatName, setNewCatName] = useState('')
  const [newRuleKw, setNewRuleKw] = useState('')
  const [adding, setAdding] = useState(false)
  const [statusMsg, setStatusMsg] = useState('')
  const [error, setError] = useState('')

  const load = async () => {
    const [chs, cats, rls] = await Promise.all([
      api.youtubeChannels(),
      api.youtubeCategories(),
      api.youtubeRules(),
    ])
    setChannels(chs)
    setCategories(cats)
    setRules(rls)
  }

  useEffect(() => {
    load().catch(() => {})
  }, [])

  const handleAddChannel = async (e: React.FormEvent) => {
    e.preventDefault()
    setError('')
    setAdding(true)
    try {
      await api.addYouTubeChannel({
        input,
        category_id: categoryID ? Number(categoryID) : null,
        poll_interval_minutes: interval,
      })
      setInput('')
      await load()
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to follow channel')
    } finally {
      setAdding(false)
    }
  }

  const handleCreateCategory = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!newCatName.trim()) return
    await api.createYouTubeCategory({ name: newCatName.trim() })
    setNewCatName('')
    await load()
  }

  const handleUpdateCategory = async (chId: number, catIdStr: string) => {
    await api.updateYouTubeChannel(chId, {
      category_id: catIdStr ? Number(catIdStr) : null,
    })
    await load()
  }

  return (
    <div className="mx-auto max-w-6xl space-y-8">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight text-white">YouTube Channels</h1>
          <p className="mt-1 text-sm text-zinc-400">
            Follow any channel using its URL, @handle, or channel ID — no API key required.
          </p>
        </div>

        <label className="inline-flex cursor-pointer items-center gap-2 rounded-lg border border-[#262b36] bg-[#13161c] px-3.5 py-2 text-xs font-medium text-zinc-200 transition hover:border-indigo-500/50 hover:text-white">
          <Upload className="h-3.5 w-3.5 text-indigo-400" />
          Import (Takeout / NewPipe / OPML)
          <input
            type="file"
            accept=".csv,.json,.opml,.xml"
            className="hidden"
            onChange={async (e) => {
              const f = e.target.files?.[0]
              if (!f) return
              setStatusMsg('Importing subscriptions...')
              try {
                const res = await api.importYouTubeSubscriptions(f)
                setStatusMsg(`Imported ${res.imported} channels (${res.skipped} skipped).`)
                await load()
              } catch (err) {
                setError(err instanceof Error ? err.message : 'Import failed')
                setStatusMsg('')
              }
            }}
          />
        </label>
      </div>

      {statusMsg && (
        <div className="rounded-lg border border-indigo-500/30 bg-indigo-950/20 px-4 py-2 text-xs text-indigo-200">
          {statusMsg}
        </div>
      )}

      {/* Add Channel Form */}
      <form
        onSubmit={handleAddChannel}
        className="rounded-xl border border-[#1e222b] bg-[#13161c] p-5 space-y-4"
      >
        <h2 className="text-sm font-semibold text-white">Follow a Channel</h2>
        {error && (
          <div className="rounded-lg border border-red-500/30 bg-red-950/30 px-3 py-2 text-xs text-red-200">
            {error}
          </div>
        )}
        <div className="grid grid-cols-1 gap-3 md:grid-cols-12">
          <input
            type="text"
            required
            value={input}
            onChange={(e) => setInput(e.target.value)}
            placeholder="https://www.youtube.com/@MKBHD or @handle or UC..."
            className="md:col-span-6 rounded-lg border border-[#262b36] bg-[#0b0d10] px-3.5 py-2 text-sm text-white placeholder-zinc-600 outline-none focus:border-indigo-500"
          />
          <select
            value={categoryID}
            onChange={(e) => setCategoryID(e.target.value)}
            className="md:col-span-3 rounded-lg border border-[#262b36] bg-[#0b0d10] px-3 py-2 text-xs text-zinc-200 outline-none"
          >
            <option value="">No category</option>
            {categories.map((c) => (
              <option key={c.id} value={c.id}>
                {c.name}
              </option>
            ))}
          </select>
          <select
            value={interval}
            onChange={(e) => setIntervalVal(Number(e.target.value))}
            className="md:col-span-1 rounded-lg border border-[#262b36] bg-[#0b0d10] px-2 py-2 text-xs text-zinc-200 outline-none"
            title="Check interval (minutes)"
          >
            <option value={15}>15m</option>
            <option value={30}>30m</option>
            <option value={60}>1h</option>
            <option value={180}>3h</option>
          </select>
          <button
            type="submit"
            disabled={adding}
            className="md:col-span-2 inline-flex items-center justify-center gap-1.5 rounded-lg bg-indigo-600 px-4 py-2 text-xs font-medium text-white transition hover:bg-indigo-500 disabled:opacity-50"
          >
            <Plus className="h-4 w-4" />
            {adding ? 'Adding...' : 'Follow'}
          </button>
        </div>
      </form>

      {/* Categories */}
      <div className="rounded-xl border border-[#1e222b] bg-[#13161c] p-5 space-y-3">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <h2 className="text-sm font-semibold text-white">Categories</h2>
          <form onSubmit={handleCreateCategory} className="flex items-center gap-2">
            <input
              type="text"
              value={newCatName}
              onChange={(e) => setNewCatName(e.target.value)}
              placeholder="New category..."
              className="rounded-lg border border-[#262b36] bg-[#0b0d10] px-3 py-1.5 text-xs text-white placeholder-zinc-600 outline-none focus:border-indigo-500"
            />
            <button
              type="submit"
              className="inline-flex items-center gap-1 rounded-lg border border-[#262b36] bg-[#1a1f29] px-3 py-1.5 text-xs font-medium text-zinc-200 hover:text-white"
            >
              <FolderPlus className="h-3.5 w-3.5" />
              Add
            </button>
          </form>
        </div>
        <div className="flex flex-wrap gap-2">
          {categories.length === 0 ? (
            <span className="text-xs text-zinc-500">No custom categories yet.</span>
          ) : (
            categories.map((c) => (
              <span
                key={c.id}
                className="inline-flex items-center gap-2 rounded-lg border border-[#262b36] bg-[#0b0d10] px-3 py-1 text-xs text-zinc-200"
              >
                {c.name}
                <button
                  onClick={async () => {
                    await api.deleteYouTubeCategory(c.id)
                    await load()
                  }}
                  className="text-zinc-500 hover:text-red-400"
                >
                  ×
                </button>
              </span>
            ))
          )}
        </div>
      </div>

      {/* Keyword Rules */}
      <div className="rounded-xl border border-[#1e222b] bg-[#13161c] p-5 space-y-3">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex items-center gap-2">
            <Filter className="h-4 w-4 text-indigo-400" />
            <h2 className="text-sm font-semibold text-white">Title Filter Rules (Auto-Hide)</h2>
          </div>
          <form
            onSubmit={async (e) => {
              e.preventDefault()
              if (!newRuleKw.trim()) return
              await api.createYouTubeRule(newRuleKw.trim(), 'hide')
              setNewRuleKw('')
              await load()
            }}
            className="flex items-center gap-2"
          >
            <input
              type="text"
              value={newRuleKw}
              onChange={(e) => setNewRuleKw(e.target.value)}
              placeholder="Keyword (e.g. #shorts, Live)..."
              className="rounded-lg border border-[#262b36] bg-[#0b0d10] px-3 py-1.5 text-xs text-white placeholder-zinc-600 outline-none focus:border-indigo-500"
            />
            <button
              type="submit"
              className="rounded-lg border border-[#262b36] bg-[#1a1f29] px-3 py-1.5 text-xs font-medium text-zinc-200 hover:text-white"
            >
              Add Rule
            </button>
          </form>
        </div>
        <div className="flex flex-wrap gap-2">
          {rules.length === 0 ? (
            <span className="text-xs text-zinc-500">No keyword filter rules yet.</span>
          ) : (
            rules.map((rl) => (
              <span
                key={rl.id}
                className="inline-flex items-center gap-2 rounded-lg border border-[#262b36] bg-[#0b0d10] px-3 py-1 text-xs text-zinc-200"
              >
                Hide: <code className="text-indigo-300">{rl.keyword}</code>
                <button
                  onClick={async () => {
                    await api.deleteYouTubeRule(rl.id)
                    await load()
                  }}
                  className="text-zinc-500 hover:text-red-400"
                >
                  ×
                </button>
              </span>
            ))
          )}
        </div>
      </div>

      {/* Channels List */}
      <div className="space-y-3">
        {channels.map((ch) => (
          <div
            key={ch.id}
            className="flex flex-wrap items-center justify-between gap-4 rounded-xl border border-[#1e222b] bg-[#13161c] p-4"
          >
            <div className="flex items-center gap-3.5 min-w-0">
              {ch.thumbnail_url ? (
                <img
                  src={ch.thumbnail_url}
                  alt={ch.title}
                  className="h-11 w-11 rounded-full object-cover bg-zinc-800"
                />
              ) : (
                <div className="flex h-11 w-11 items-center justify-center rounded-full bg-[#1e222b] text-sm font-semibold text-zinc-400">
                  {ch.title.slice(0, 1).toUpperCase()}
                </div>
              )}
              <div className="min-w-0">
                <a
                  href={ch.channel_url}
                  target="_blank"
                  rel="noreferrer"
                  className="truncate text-sm font-medium text-white hover:text-indigo-300"
                >
                  {ch.title}
                </a>
                <p className="text-xs text-zinc-500">
                  {ch.handle || ch.channel_id} · {ch.unwatched_count} unwatched · every {ch.poll_interval_minutes}m
                </p>
                {ch.last_error && (
                  <p className="text-[11px] text-red-400">Error: {ch.last_error}</p>
                )}
              </div>
            </div>

            <div className="flex items-center gap-2">
              <select
                value={ch.category_id ?? ''}
                onChange={(e) => handleUpdateCategory(ch.id, e.target.value)}
                className="rounded-lg border border-[#262b36] bg-[#0b0d10] px-2.5 py-1.5 text-xs text-zinc-300 outline-none"
              >
                <option value="">Uncategorized</option>
                {categories.map((c) => (
                  <option key={c.id} value={c.id}>
                    {c.name}
                  </option>
                ))}
              </select>

              <button
                onClick={async () => {
                  setStatusMsg(`Loading full history for ${ch.title}...`)
                  const res = await api.loadChannelHistory(ch.id)
                  setStatusMsg(`Loaded ${res.total_fetched} videos (${res.new_videos} new) for ${ch.title}.`)
                  await load()
                }}
                className="rounded-lg border border-[#262b36] p-2 text-zinc-400 transition hover:text-indigo-300"
                title="Load entire channel history"
              >
                <History className="h-3.5 w-3.5" />
              </button>

              <button
                onClick={async () => {
                  await api.refreshYouTubeChannel(ch.id)
                  await load()
                }}
                className="rounded-lg border border-[#262b36] p-2 text-zinc-400 transition hover:text-white"
                title="Refresh feed"
              >
                <RefreshCw className="h-3.5 w-3.5" />
              </button>

              <button
                onClick={async () => {
                  await api.deleteYouTubeChannel(ch.id)
                  await load()
                }}
                className="rounded-lg border border-[#262b36] p-2 text-zinc-400 transition hover:border-red-500/40 hover:text-red-400"
                title="Unfollow"
              >
                <Trash2 className="h-3.5 w-3.5" />
              </button>
            </div>
          </div>
        ))}
      </div>
    </div>
  )
}
