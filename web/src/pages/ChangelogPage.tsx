import { useEffect, useState } from 'react'
import { DownloadCloud, FileText, GitCommitHorizontal, RefreshCw } from 'lucide-react'
import { api } from '../api/client'
import { useAuth } from '../context/AuthContext'
import type { UpdateStatus } from '../types'

export function ChangelogPage() {
  const { user } = useAuth()
  const isAdmin = user?.role === 'admin'
  const [status, setStatus] = useState<UpdateStatus | null>(null)
  const [loading, setLoading] = useState(true)
  const [updating, setUpdating] = useState(false)
  const [msg, setMsg] = useState('')

  const load = async () => {
    setLoading(true)
    try {
      const res = await api.checkUpdates()
      setStatus(res)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    load().catch(() => setLoading(false))
  }, [])

  const handleAutoUpdate = async () => {
    setUpdating(true)
    setMsg('Pulling latest changes from GitHub and rebuilding (all user data is preserved)...')
    try {
      await api.autoUpdate()
      setMsg('Updated! Restarting server and reloading...')
      setTimeout(() => window.location.reload(), 3000)
    } catch (err) {
      setMsg(err instanceof Error ? err.message : 'Auto-update failed')
      setUpdating(false)
    }
  }

  return (
    <div className="mx-auto max-w-5xl space-y-8">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight text-white">Changelog & Updates</h1>
          <p className="mt-1 text-sm text-zinc-400">
            Release history, recent GitHub commits, and safe in-place updates.
          </p>
        </div>

        <div className="flex items-center gap-2">
          <button
            onClick={load}
            disabled={loading}
            className="inline-flex items-center gap-1.5 rounded-lg border border-[#262b36] bg-[#13161c] px-3.5 py-2 text-xs font-medium text-zinc-200 hover:text-white"
          >
            <RefreshCw className={`h-3.5 w-3.5 ${loading ? 'animate-spin' : ''}`} />
            Check GitHub
          </button>
          {isAdmin && status?.update_available && (
            <button
              onClick={handleAutoUpdate}
              disabled={updating}
              className="inline-flex items-center gap-1.5 rounded-lg bg-indigo-600 px-4 py-2 text-xs font-medium text-white hover:bg-indigo-500 disabled:opacity-50"
            >
              <DownloadCloud className="h-3.5 w-3.5" />
              {updating ? 'Updating...' : `Auto-Update (${status.ahead_count})`}
            </button>
          )}
        </div>
      </div>

      {msg && (
        <div className="rounded-xl border border-indigo-500/30 bg-indigo-950/20 px-4 py-3 text-xs text-indigo-200">
          {msg}
        </div>
      )}

      {status && (
        <div className="grid grid-cols-1 gap-4 sm:grid-cols-3">
          <div className="rounded-xl border border-[#1e222b] bg-[#13161c] p-4">
            <p className="text-xs text-zinc-400">Installed Commit</p>
            <p className="mt-1.5 font-mono text-sm font-semibold text-white">
              {status.current_commit ? status.current_commit.slice(0, 7) : 'unknown'}
            </p>
          </div>
          <div className="rounded-xl border border-[#1e222b] bg-[#13161c] p-4">
            <p className="text-xs text-zinc-400">Latest on GitHub</p>
            <p className="mt-1.5 font-mono text-sm font-semibold text-indigo-300">
              {status.latest_commit ? status.latest_commit.slice(0, 7) : 'offline'}
            </p>
          </div>
          <div className="rounded-xl border border-[#1e222b] bg-[#13161c] p-4">
            <p className="text-xs text-zinc-400">Status</p>
            <p className={`mt-1.5 text-sm font-semibold ${status.update_available ? 'text-amber-300' : 'text-emerald-400'}`}>
              {status.update_available
                ? `${status.ahead_count} update${status.ahead_count === 1 ? '' : 's'} available`
                : 'Up to date'}
            </p>
          </div>
        </div>
      )}

      {/* Recent GitHub Commits */}
      <section className="rounded-xl border border-[#1e222b] bg-[#13161c] p-5 space-y-4">
        <div className="flex items-center gap-2">
          <GitCommitHorizontal className="h-4 w-4 text-indigo-400" />
          <h2 className="text-sm font-semibold text-white">Recent Changes (GitHub)</h2>
        </div>

        {!status || status.changelog.length === 0 ? (
          <p className="text-xs text-zinc-500">No commit history loaded.</p>
        ) : (
          <div className="divide-y divide-[#1e222b]">
            {status.changelog.map((c) => {
              const isCurrent = status.current_commit === c.sha
              return (
                <div key={c.sha} className="flex flex-wrap items-center justify-between gap-3 py-3 first:pt-0 last:pb-0">
                  <div className="min-w-0 flex-1">
                    <div className="flex items-center gap-2">
                      <code className="rounded bg-[#0b0d10] px-1.5 py-0.5 font-mono text-[11px] text-indigo-400">
                        {c.short}
                      </code>
                      {isCurrent && (
                        <span className="rounded bg-emerald-500/15 px-1.5 py-0.5 text-[10px] font-medium text-emerald-400">
                          installed
                        </span>
                      )}
                      <span className="truncate text-sm text-zinc-100">{c.message}</span>
                    </div>
                  </div>
                  <div className="text-xs text-zinc-500">
                    {c.author} · {new Date(c.date).toLocaleString()}
                  </div>
                </div>
              )
            })}
          </div>
        )}
      </section>

      {/* CHANGELOG.md */}
      {status?.changelog_md && (
        <section className="rounded-xl border border-[#1e222b] bg-[#13161c] p-5 space-y-3">
          <div className="flex items-center gap-2">
            <FileText className="h-4 w-4 text-indigo-400" />
            <h2 className="text-sm font-semibold text-white">Release Notes</h2>
          </div>
          <div className="space-y-2 rounded-lg border border-[#262b36] bg-[#0b0d10] p-4 text-xs leading-relaxed text-zinc-300">
            {status.changelog_md.split('\n').map((line, i) => {
              const t = line.trim()
              if (!t) return <div key={i} className="h-1" />
              if (t.startsWith('## ')) {
                return <h3 key={i} className="pt-2 text-sm font-semibold text-white">{t.slice(3)}</h3>
              }
              if (t.startsWith('### ')) {
                return <h4 key={i} className="pt-1 text-xs font-semibold uppercase tracking-wider text-indigo-400">{t.slice(4)}</h4>
              }
              if (t.startsWith('# ')) return null
              if (t.startsWith('- ')) {
                const clean = t.slice(2).replace(/\*\*(.+?)\*\*/g, '$1').replace(/`([^`]+)`/g, '$1')
                const colonIdx = clean.indexOf(':')
                if (colonIdx > 0 && colonIdx < 40) {
                  return (
                    <div key={i} className="flex gap-2 pl-2">
                      <span className="text-indigo-400">•</span>
                      <span>
                        <strong className="font-medium text-white">{clean.slice(0, colonIdx)}:</strong>
                        {clean.slice(colonIdx + 1)}
                      </span>
                    </div>
                  )
                }
                return <div key={i} className="pl-2">• {clean}</div>
              }
              return <p key={i} className="text-zinc-400">{t.replace(/\*\*(.+?)\*\*/g, '$1')}</p>
            })}
          </div>
        </section>
      )}
    </div>
  )
}
