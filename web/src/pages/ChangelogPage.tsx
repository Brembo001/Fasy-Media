import { useEffect, useState } from 'react'
import { Check, ChevronDown, ChevronRight, DownloadCloud, FileCode2, FileText, GitCommitHorizontal, RefreshCw, X } from 'lucide-react'
import { api } from '../api/client'
import { useAuth } from '../context/AuthContext'
import type { UpdateStatus } from '../types'

function getCommitBadge(message: string): { label: string; cls: string } {
  const m = message.toLowerCase()
  if (m.includes('security') || m.includes('vuln') || m.includes('codeql') || m.includes('dependabot')) {
    return { label: 'Security', cls: 'border-emerald-500/30 bg-emerald-500/15 text-emerald-300' }
  }
  if (m.includes('fix') || m.includes('bug')) {
    return { label: 'Fix', cls: 'border-amber-500/30 bg-amber-500/15 text-amber-300' }
  }
  if (m.includes('add') || m.includes('feature') || m.includes('implement') || m.includes('support')) {
    return { label: 'Feature', cls: 'border-indigo-500/30 bg-indigo-500/15 text-indigo-300' }
  }
  return { label: 'Update', cls: 'border-[#262b36] bg-[#1a1f29] text-zinc-300' }
}

export function ChangelogPage() {
  const { user } = useAuth()
  const isAdmin = user?.role === 'admin'
  const [status, setStatus] = useState<UpdateStatus | null>(null)
  const [loading, setLoading] = useState(true)
  const [updating, setUpdating] = useState(false)
  const [declined, setDeclined] = useState(false)
  const [expanded, setExpanded] = useState<Record<string, boolean>>({})
  const [msg, setMsg] = useState('')

  const load = async () => {
    setLoading(true)
    setDeclined(false)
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
          <h1 className="text-2xl font-semibold tracking-tight text-white">Changelog &amp; Updates</h1>
          <p className="mt-1 text-sm text-zinc-400">
            Detailed release history, modified files, and safe in-place updates.
          </p>
        </div>

        <button
          onClick={load}
          disabled={loading}
          className="inline-flex items-center gap-1.5 rounded-lg border border-[#262b36] bg-[#13161c] px-3.5 py-2 text-xs font-medium text-zinc-200 hover:text-white"
        >
          <RefreshCw className={`h-3.5 w-3.5 ${loading ? 'animate-spin' : ''}`} />
          Check GitHub
        </button>
      </div>

      {/* Interactive Yes/No Update Prompt */}
      {status?.update_available && !declined && (
        <div className="rounded-xl border border-indigo-500/40 bg-indigo-950/20 p-5 space-y-3">
          <div className="flex flex-wrap items-center justify-between gap-4">
            <div className="flex items-center gap-3">
              <DownloadCloud className="h-5 w-5 text-indigo-400 shrink-0" />
              <div>
                <p className="text-sm font-semibold text-white">
                  An update is available ({status.ahead_count} new commit{status.ahead_count === 1 ? '' : 's'}) — Do you want to update now?
                </p>
                <p className="text-xs text-zinc-400">
                  All your libraries, database, settings, and watch history will be preserved.
                </p>
              </div>
            </div>

            {isAdmin && (
              <div className="flex items-center gap-2">
                <button
                  onClick={handleAutoUpdate}
                  disabled={updating}
                  className="inline-flex items-center gap-1.5 rounded-lg bg-indigo-600 px-4 py-2 text-xs font-medium text-white hover:bg-indigo-500 disabled:opacity-50"
                >
                  <Check className="h-3.5 w-3.5" />
                  {updating ? 'Updating...' : 'Yes, Update'}
                </button>
                <button
                  onClick={() => setDeclined(true)}
                  disabled={updating}
                  className="inline-flex items-center gap-1.5 rounded-lg border border-[#262b36] bg-[#13161c] px-4 py-2 text-xs font-medium text-zinc-300 hover:text-white disabled:opacity-50"
                >
                  <X className="h-3.5 w-3.5" />
                  No
                </button>
              </div>
            )}
          </div>
        </div>
      )}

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

      {/* Detailed GitHub Commits & Changed Files */}
      <section className="rounded-xl border border-[#1e222b] bg-[#13161c] p-5 space-y-4">
        <div className="flex items-center gap-2">
          <GitCommitHorizontal className="h-4 w-4 text-indigo-400" />
          <h2 className="text-sm font-semibold text-white">Detailed Commit History &amp; Changed Files</h2>
        </div>

        {!status || status.changelog.length === 0 ? (
          <p className="text-xs text-zinc-500">No commit history loaded.</p>
        ) : (
          <div className="divide-y divide-[#1e222b]">
            {status.changelog.map((c) => {
              const isCurrent = status.current_commit === c.sha
              const badge = getCommitBadge(c.message)
              const hasDetails = Boolean(c.body) || (c.files && c.files.length > 0)
              const isOpen = !!expanded[c.sha]

              return (
                <div key={c.sha} className="py-3.5 first:pt-0 last:pb-0">
                  <div className="flex flex-wrap items-center justify-between gap-3">
                    <div className="min-w-0 flex-1 flex flex-wrap items-center gap-2">
                      <code className="rounded bg-[#0b0d10] px-1.5 py-0.5 font-mono text-[11px] text-indigo-400">
                        {c.short}
                      </code>
                      <span className={`rounded border px-1.5 py-0.5 text-[10px] font-medium ${badge.cls}`}>
                        {badge.label}
                      </span>
                      {isCurrent && (
                        <span className="rounded bg-emerald-500/15 px-1.5 py-0.5 text-[10px] font-medium text-emerald-400">
                          installed
                        </span>
                      )}
                      <span className="text-sm font-medium text-zinc-100">{c.message}</span>
                    </div>

                    <div className="flex items-center gap-3 text-xs text-zinc-500">
                      <span>{new Date(c.date).toLocaleString()}</span>
                      {hasDetails && (
                        <button
                          onClick={() => setExpanded((prev) => ({ ...prev, [c.sha]: !prev[c.sha] }))}
                          className="inline-flex items-center gap-1 rounded border border-[#262b36] bg-[#0b0d10] px-2 py-0.5 text-[11px] text-zinc-300 hover:text-white"
                        >
                          {isOpen ? <ChevronDown className="h-3 w-3" /> : <ChevronRight className="h-3 w-3" />}
                          {c.files?.length ? `${c.files.length} files` : 'Details'}
                        </button>
                      )}
                    </div>
                  </div>

                  {isOpen && hasDetails && (
                    <div className="mt-2.5 space-y-2 rounded-lg border border-[#262b36] bg-[#0b0d10] p-3">
                      {c.body && <p className="whitespace-pre-line text-xs text-zinc-300">{c.body}</p>}
                      {c.files && c.files.length > 0 && (
                        <div className="flex flex-wrap gap-1.5">
                          {c.files.map((f) => (
                            <span
                              key={f}
                              className="inline-flex items-center gap-1 rounded bg-[#151921] px-2 py-0.5 font-mono text-[11px] text-zinc-400"
                            >
                              <FileCode2 className="h-3 w-3 text-indigo-400" />
                              {f}
                            </span>
                          ))}
                        </div>
                      )}
                    </div>
                  )}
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
                return <h3 key={i} className="pt-3 first:pt-0 text-sm font-semibold text-white border-t first:border-t-0 border-[#1e222b]">{t.slice(3)}</h3>
              }
              if (t.startsWith('### ')) {
                return <h4 key={i} className="pt-1 text-xs font-semibold uppercase tracking-wider text-indigo-400">{t.slice(4)}</h4>
              }
              if (t.startsWith('# ')) return null
              if (t.startsWith('- ')) {
                const clean = t.slice(2).replace(/\*\*(.+?)\*\*/g, '$1').replace(/`([^`]+)`/g, '$1')
                const colonIdx = clean.indexOf(':')
                if (colonIdx > 0 && colonIdx < 45) {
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
