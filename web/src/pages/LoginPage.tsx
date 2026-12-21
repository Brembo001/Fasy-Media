import React, { useState } from 'react'
import { useAuth } from '../context/AuthContext'

export function LoginPage() {
  const { health, login, setup } = useAuth()
  const isSetup = health?.needs_setup ?? false

  const [username, setUsername] = useState('')
  const [displayName, setDisplayName] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [submitting, setSubmitting] = useState(false)

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    setError('')
    setSubmitting(true)
    try {
      if (isSetup) {
        await setup(username, displayName || username, password)
      } else {
        await login(username, password)
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Authentication failed')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="flex min-h-screen items-center justify-center bg-[#0b0d10] px-4">
      <div className="w-full max-w-md rounded-2xl border border-[#1e222b] bg-[#13161c] p-8 shadow-2xl">
        <div className="mb-8 flex items-center gap-3">
          <div className="flex h-9 w-9 items-center justify-center rounded-xl bg-indigo-600 text-sm font-bold text-white">
            F
          </div>
          <div>
            <h1 className="text-lg font-semibold tracking-tight text-white">Fasy Media</h1>
            <p className="text-xs text-zinc-400">
              {isSetup ? 'Create your administrator account' : 'Sign in to your media server'}
            </p>
          </div>
        </div>

        {error && (
          <div className="mb-5 rounded-lg border border-red-500/30 bg-red-950/30 px-4 py-2.5 text-xs text-red-200">
            {error}
          </div>
        )}

        <form onSubmit={handleSubmit} className="space-y-4">
          <div>
            <label className="mb-1.5 block text-xs font-medium text-zinc-400">Username</label>
            <input
              type="text"
              required
              minLength={3}
              value={username}
              onChange={(e) => setUsername(e.target.value)}
              placeholder="admin"
              className="w-full rounded-lg border border-[#262b36] bg-[#0b0d10] px-3.5 py-2.5 text-sm text-white placeholder-zinc-600 outline-none focus:border-indigo-500"
            />
          </div>

          {isSetup && (
            <div>
              <label className="mb-1.5 block text-xs font-medium text-zinc-400">Display Name</label>
              <input
                type="text"
                value={displayName}
                onChange={(e) => setDisplayName(e.target.value)}
                placeholder="Brembo"
                className="w-full rounded-lg border border-[#262b36] bg-[#0b0d10] px-3.5 py-2.5 text-sm text-white placeholder-zinc-600 outline-none focus:border-indigo-500"
              />
            </div>
          )}

          <div>
            <label className="mb-1.5 block text-xs font-medium text-zinc-400">Password</label>
            <input
              type="password"
              required
              minLength={6}
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              placeholder="••••••••"
              className="w-full rounded-lg border border-[#262b36] bg-[#0b0d10] px-3.5 py-2.5 text-sm text-white placeholder-zinc-600 outline-none focus:border-indigo-500"
            />
          </div>

          <button
            type="submit"
            disabled={submitting}
            className="mt-2 w-full rounded-lg bg-indigo-600 py-2.5 text-sm font-medium text-white transition hover:bg-indigo-500 disabled:opacity-50"
          >
            {submitting ? 'Please wait...' : isSetup ? 'Initialize Fasy Media' : 'Sign In'}
          </button>
        </form>
      </div>
    </div>
  )
}
