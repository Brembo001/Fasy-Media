import React, { useEffect, useState } from 'react'
import { DownloadCloud, FolderPlus, Globe, Key, Lock, RefreshCw, Trash2, UserPlus } from 'lucide-react'
import { api } from '../api/client'
import { useAuth } from '../context/AuthContext'
import type { Library, NetworkInfo, UpdateStatus, User } from '../types'

export function SettingsPage() {
  const { user, health } = useAuth()
  const isAdmin = user?.role === 'admin'

  const [libraries, setLibraries] = useState<Library[]>([])
  const [users, setUsers] = useState<User[]>([])
  const [network, setNetwork] = useState<NetworkInfo | null>(null)
  const [networkNotice, setNetworkNotice] = useState('')

  const [tmdbKey, setTmdbKey] = useState('')
  const [omdbKey, setOmdbKey] = useState('')
  const [openSubKey, setOpenSubKey] = useState('')
  const [autoEnrich, setAutoEnrich] = useState(false)
  const [hwAccel, setHwAccel] = useState('none')
  const [metaSaved, setMetaSaved] = useState('')
  const [updateStatus, setUpdateStatus] = useState<UpdateStatus | null>(null)
  const [updating, setUpdating] = useState(false)
  const [updateMsg, setUpdateMsg] = useState('')

  const [libName, setLibName] = useState('')
  const [libPath, setLibPath] = useState('')
  const [libType, setLibType] = useState<'movies' | 'shows' | 'videos' | 'music'>('movies')
  const [libError, setLibError] = useState('')

  const [newUsername, setNewUsername] = useState('')
  const [newDisplay, setNewDisplay] = useState('')
  const [newPassword, setNewPassword] = useState('')
  const [newRole, setNewRole] = useState<'user' | 'admin'>('user')

  const load = async () => {
    const [libs, net] = await Promise.all([api.libraries(), api.networkInfo()])
    setLibraries(libs)
    setNetwork(net)
    if (isAdmin) {
      const [u, mp, tc, upd] = await Promise.all([
        api.users(),
        api.metadataProviders(),
        api.transcodingSettings(),
        api.checkUpdates().catch(() => null),
      ])
      setUsers(u)
      setTmdbKey(mp.tmdb_api_key || '')
      setOmdbKey(mp.omdb_api_key || '')
      setOpenSubKey(mp.opensubtitles_api_key || '')
      setAutoEnrich(!!mp.auto_enrich)
      setHwAccel(tc.hw_accel || 'none')
      setUpdateStatus(upd)
    }
  }

  useEffect(() => {
    load().catch(() => {})
  }, [isAdmin])

  const handleAddLibrary = async (e: React.FormEvent) => {
    e.preventDefault()
    setLibError('')
    try {
      await api.createLibrary({ name: libName, path: libPath, media_type: libType })
      setLibName('')
      setLibPath('')
      await load()
    } catch (err) {
      setLibError(err instanceof Error ? err.message : 'Failed to add library')
    }
  }

  const handleSwitchNetwork = async (mode: 'localhost' | 'public') => {
    const res = await api.setNetworkMode(mode)
    setNetwork((prev) => (prev ? { ...prev, mode, bind_host: res.bind_host } : prev))
    setNetworkNotice('Saved to .env. Restart Fasy Media for the new bind address to take effect.')
  }

  const handleCreateUser = async (e: React.FormEvent) => {
    e.preventDefault()
    await api.createUser({
      username: newUsername,
      display_name: newDisplay || newUsername,
      password: newPassword,
      role: newRole,
    })
    setNewUsername('')
    setNewDisplay('')
    setNewPassword('')
    await load()
  }

  return (
    <div className="mx-auto max-w-5xl space-y-8">
      <div>
        <h1 className="text-2xl font-semibold tracking-tight text-white">Settings</h1>
        <p className="mt-1 text-sm text-zinc-400">
          Manage libraries, network access, users, and server status.
        </p>
      </div>

      {/* Network Access Mode */}
      {network && (
        <section className="rounded-xl border border-[#1e222b] bg-[#13161c] p-5 space-y-4">
          <div className="flex items-center justify-between">
            <div>
              <h2 className="text-sm font-semibold text-white">Network Access</h2>
              <p className="text-xs text-zinc-400">
                Choose whether Fasy Media is restricted to this computer or accessible on your network.
              </p>
            </div>
            <span className="rounded-md border border-[#262b36] bg-[#0b0d10] px-2.5 py-1 font-mono text-xs text-zinc-300">
              {network.bind_host}:{network.port}
            </span>
          </div>

          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <button
              disabled={!isAdmin}
              onClick={() => handleSwitchNetwork('localhost')}
              className={`flex items-start gap-3 rounded-xl border p-4 text-left transition ${
                network.mode === 'localhost'
                  ? 'border-indigo-500 bg-indigo-600/10'
                  : 'border-[#262b36] bg-[#0b0d10] hover:border-zinc-600'
              }`}
            >
              <Lock className="mt-0.5 h-4 w-4 text-indigo-400" />
              <div>
                <p className="text-sm font-medium text-white">Localhost Only (127.0.0.1)</p>
                <p className="mt-0.5 text-xs text-zinc-400">Only accessible from this machine.</p>
              </div>
            </button>

            <button
              disabled={!isAdmin}
              onClick={() => handleSwitchNetwork('public')}
              className={`flex items-start gap-3 rounded-xl border p-4 text-left transition ${
                network.mode === 'public'
                  ? 'border-indigo-500 bg-indigo-600/10'
                  : 'border-[#262b36] bg-[#0b0d10] hover:border-zinc-600'
              }`}
            >
              <Globe className="mt-0.5 h-4 w-4 text-indigo-400" />
              <div>
                <p className="text-sm font-medium text-white">Anyone / LAN (0.0.0.0)</p>
                <p className="mt-0.5 text-xs text-zinc-400">
                  Accessible from phones, TVs, and other devices.
                </p>
              </div>
            </button>
          </div>

          {networkNotice && <p className="text-xs text-amber-300">{networkNotice}</p>}

          <div className="text-xs text-zinc-500">
            Active URLs:{' '}
            {network.access_urls.map((u) => (
              <code key={u} className="mr-2 rounded bg-[#0b0d10] px-1.5 py-0.5 text-zinc-300">
                {u}
              </code>
            ))}
          </div>
        </section>
      )}

      {/* Media Libraries */}
      <section className="rounded-xl border border-[#1e222b] bg-[#13161c] p-5 space-y-4">
        <div className="flex items-center justify-between">
          <h2 className="text-sm font-semibold text-white">Media Libraries</h2>
          <span className="text-xs text-zinc-500">
            FFmpeg: {health?.ffmpeg_available ? 'Available' : 'Not detected (Direct Play only)'}
          </span>
        </div>

        {isAdmin && (
          <form onSubmit={handleAddLibrary} className="grid grid-cols-1 gap-3 md:grid-cols-12">
            <input
              type="text"
              required
              value={libName}
              onChange={(e) => setLibName(e.target.value)}
              placeholder="Library Name (e.g. Movies)"
              className="md:col-span-3 rounded-lg border border-[#262b36] bg-[#0b0d10] px-3 py-2 text-xs text-white placeholder-zinc-600 outline-none focus:border-indigo-500"
            />
            <input
              type="text"
              required
              value={libPath}
              onChange={(e) => setLibPath(e.target.value)}
              placeholder="/path/to/media"
              className="md:col-span-5 rounded-lg border border-[#262b36] bg-[#0b0d10] px-3 py-2 font-mono text-xs text-white placeholder-zinc-600 outline-none focus:border-indigo-500"
            />
            <select
              value={libType}
              onChange={(e) => setLibType(e.target.value as typeof libType)}
              className="md:col-span-2 rounded-lg border border-[#262b36] bg-[#0b0d10] px-3 py-2 text-xs text-zinc-200 outline-none"
            >
              <option value="movies">Movies</option>
              <option value="shows">TV Shows</option>
              <option value="videos">Personal Videos</option>
              <option value="music">Music</option>
            </select>
            <button
              type="submit"
              className="md:col-span-2 inline-flex items-center justify-center gap-1.5 rounded-lg bg-indigo-600 px-3 py-2 text-xs font-medium text-white hover:bg-indigo-500"
            >
              <FolderPlus className="h-3.5 w-3.5" />
              Add
            </button>
          </form>
        )}

        {libError && <p className="text-xs text-red-400">{libError}</p>}

        <div className="space-y-2">
          {libraries.length === 0 ? (
            <p className="text-xs text-zinc-500">No libraries configured yet.</p>
          ) : (
            libraries.map((l) => (
              <div
                key={l.id}
                className="flex items-center justify-between rounded-lg border border-[#262b36] bg-[#0b0d10] px-4 py-3"
              >
                <div>
                  <p className="text-sm font-medium text-white">
                    {l.name}{' '}
                    <span className="ml-1.5 rounded bg-[#1a1f29] px-1.5 py-0.5 text-[10px] uppercase text-zinc-400">
                      {l.media_type}
                    </span>
                  </p>
                  <p className="mt-0.5 font-mono text-xs text-zinc-500">
                    {l.path} · {l.item_count ?? 0} items
                  </p>
                </div>
                {isAdmin && (
                  <div className="flex items-center gap-2">
                    <button
                      onClick={async () => {
                        await api.scanLibrary(l.id)
                        await load()
                      }}
                      className="rounded-lg border border-[#262b36] p-2 text-zinc-400 hover:text-white"
                      title="Scan library"
                    >
                      <RefreshCw className="h-3.5 w-3.5" />
                    </button>
                    <button
                      onClick={async () => {
                        await api.deleteLibrary(l.id)
                        await load()
                      }}
                      className="rounded-lg border border-[#262b36] p-2 text-zinc-400 hover:text-red-400"
                      title="Remove library"
                    >
                      <Trash2 className="h-3.5 w-3.5" />
                    </button>
                  </div>
                )}
              </div>
            ))
          )}
        </div>
      </section>

      {/* Metadata APIs (Admin only) */}
      {isAdmin && (
        <section className="rounded-xl border border-[#1e222b] bg-[#13161c] p-5 space-y-4">
          <div className="flex items-center gap-2">
            <Key className="h-4 w-4 text-indigo-400" />
            <div>
              <h2 className="text-sm font-semibold text-white">Movie & TV Metadata APIs</h2>
              <p className="text-xs text-zinc-400">
                Connect TMDb or OMDb API keys to fetch posters, backdrops, overviews, and release years.
              </p>
            </div>
          </div>

          <form
            onSubmit={async (e) => {
              e.preventDefault()
              setMetaSaved('')
              await Promise.all([
                api.saveMetadataProviders({
                  tmdb_api_key: tmdbKey,
                  omdb_api_key: omdbKey,
                  opensubtitles_api_key: openSubKey,
                  auto_enrich: autoEnrich,
                }),
                api.saveTranscodingSettings(hwAccel),
              ])
              setMetaSaved('API keys & transcoding settings saved.')
            }}
            className="grid grid-cols-1 gap-3 md:grid-cols-2"
          >
            <div>
              <label className="mb-1 block text-xs font-medium text-zinc-400">TMDb API Key</label>
              <input
                type="password"
                value={tmdbKey}
                onChange={(e) => setTmdbKey(e.target.value)}
                placeholder="Enter TMDb v3 API key..."
                className="w-full rounded-lg border border-[#262b36] bg-[#0b0d10] px-3 py-2 font-mono text-xs text-white placeholder-zinc-600 outline-none focus:border-indigo-500"
              />
            </div>
            <div>
              <label className="mb-1 block text-xs font-medium text-zinc-400">OMDb API Key</label>
              <input
                type="password"
                value={omdbKey}
                onChange={(e) => setOmdbKey(e.target.value)}
                placeholder="Enter OMDb API key..."
                className="w-full rounded-lg border border-[#262b36] bg-[#0b0d10] px-3 py-2 font-mono text-xs text-white placeholder-zinc-600 outline-none focus:border-indigo-500"
              />
            </div>
            <div>
              <label className="mb-1 block text-xs font-medium text-zinc-400">OpenSubtitles API Key</label>
              <input
                type="password"
                value={openSubKey}
                onChange={(e) => setOpenSubKey(e.target.value)}
                placeholder="Enter OpenSubtitles REST API key..."
                className="w-full rounded-lg border border-[#262b36] bg-[#0b0d10] px-3 py-2 font-mono text-xs text-white placeholder-zinc-600 outline-none focus:border-indigo-500"
              />
            </div>
            <div>
              <label className="mb-1 block text-xs font-medium text-zinc-400">Hardware Transcoding (FFmpeg)</label>
              <select
                value={hwAccel}
                onChange={(e) => setHwAccel(e.target.value)}
                className="w-full rounded-lg border border-[#262b36] bg-[#0b0d10] px-3 py-2 text-xs text-white outline-none focus:border-indigo-500"
              >
                <option value="none">Software (CPU - libx264)</option>
                <option value="vaapi">Linux VA-API (AMD / Intel)</option>
                <option value="nvenc">NVIDIA NVENC (CUDA)</option>
                <option value="qsv">Intel Quick Sync (QSV)</option>
              </select>
            </div>
            <div className="md:col-span-2 flex flex-wrap items-center justify-between gap-3 pt-1">
              <label className="inline-flex items-center gap-2 text-xs text-zinc-300">
                <input
                  type="checkbox"
                  checked={autoEnrich}
                  onChange={(e) => setAutoEnrich(e.target.checked)}
                  className="rounded border-[#262b36] bg-[#0b0d10]"
                />
                Automatically enrich new items when possible
              </label>
              <button
                type="submit"
                className="rounded-lg bg-indigo-600 px-4 py-2 text-xs font-medium text-white hover:bg-indigo-500"
              >
                Save API Keys
              </button>
            </div>
          </form>
          {metaSaved && <p className="text-xs text-emerald-400">{metaSaved}</p>}
        </section>
      )}

      {/* System Updates & Changelog (Admin only) */}
      {isAdmin && (
        <section className="rounded-xl border border-[#1e222b] bg-[#13161c] p-5 space-y-4">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <div className="flex items-center gap-2">
              <DownloadCloud className="h-4 w-4 text-indigo-400" />
              <div>
                <h2 className="text-sm font-semibold text-white">Updates & Changelog</h2>
                <p className="text-xs text-zinc-400">
                  {updateStatus?.update_available
                    ? `Update available (${updateStatus.ahead_count} commits ahead on GitHub)`
                    : 'Fasy Media is up to date.'}
                </p>
              </div>
            </div>
            <div className="flex items-center gap-2">
              <button
                onClick={async () => {
                  const u = await api.checkUpdates()
                  setUpdateStatus(u)
                }}
                className="rounded-lg border border-[#262b36] bg-[#0b0d10] px-3 py-1.5 text-xs font-medium text-zinc-300 hover:text-white"
              >
                Check GitHub
              </button>
              {updateStatus?.update_available && (
                <button
                  disabled={updating}
                  onClick={async () => {
                    setUpdating(true)
                    setUpdateMsg('Updating from GitHub & rebuilding...')
                    try {
                      await api.autoUpdate()
                      setUpdateMsg('Updated! Restarting & reloading...')
                      setTimeout(() => window.location.reload(), 3000)
                    } catch (err) {
                      setUpdateMsg(err instanceof Error ? err.message : 'Update failed')
                      setUpdating(false)
                    }
                  }}
                  className="rounded-lg bg-indigo-600 px-3.5 py-1.5 text-xs font-medium text-white hover:bg-indigo-500 disabled:opacity-50"
                >
                  {updating ? 'Updating...' : 'Auto-Update'}
                </button>
              )}
            </div>
          </div>

          {updateMsg && <p className="text-xs text-indigo-300">{updateMsg}</p>}

          {updateStatus && updateStatus.changelog.length > 0 && (
            <div className="max-h-52 space-y-1.5 overflow-y-auto rounded-lg border border-[#262b36] bg-[#0b0d10] p-3">
              {updateStatus.changelog.map((c) => (
                <div key={c.sha} className="flex items-baseline justify-between gap-3 text-xs">
                  <div className="min-w-0">
                    <code className="mr-2 text-indigo-400">{c.short}</code>
                    <span className="text-zinc-200">{c.message}</span>
                  </div>
                  <span className="shrink-0 text-[11px] text-zinc-500">
                    {new Date(c.date).toLocaleDateString()}
                  </span>
                </div>
              ))}
            </div>
          )}
        </section>
      )}

      {/* Users (Admin only) */}
      {isAdmin && (
        <section className="rounded-xl border border-[#1e222b] bg-[#13161c] p-5 space-y-4">
          <h2 className="text-sm font-semibold text-white">User Accounts</h2>

          <form onSubmit={handleCreateUser} className="grid grid-cols-1 gap-3 md:grid-cols-12">
            <input
              type="text"
              required
              minLength={3}
              value={newUsername}
              onChange={(e) => setNewUsername(e.target.value)}
              placeholder="Username"
              className="md:col-span-3 rounded-lg border border-[#262b36] bg-[#0b0d10] px-3 py-2 text-xs text-white placeholder-zinc-600 outline-none"
            />
            <input
              type="text"
              value={newDisplay}
              onChange={(e) => setNewDisplay(e.target.value)}
              placeholder="Display Name"
              className="md:col-span-3 rounded-lg border border-[#262b36] bg-[#0b0d10] px-3 py-2 text-xs text-white placeholder-zinc-600 outline-none"
            />
            <input
              type="password"
              required
              minLength={6}
              value={newPassword}
              onChange={(e) => setNewPassword(e.target.value)}
              placeholder="Password"
              className="md:col-span-2 rounded-lg border border-[#262b36] bg-[#0b0d10] px-3 py-2 text-xs text-white placeholder-zinc-600 outline-none"
            />
            <select
              value={newRole}
              onChange={(e) => setNewRole(e.target.value as 'user' | 'admin')}
              className="md:col-span-2 rounded-lg border border-[#262b36] bg-[#0b0d10] px-3 py-2 text-xs text-zinc-200 outline-none"
            >
              <option value="user">Standard User</option>
              <option value="admin">Administrator</option>
            </select>
            <button
              type="submit"
              className="md:col-span-2 inline-flex items-center justify-center gap-1.5 rounded-lg bg-indigo-600 px-3 py-2 text-xs font-medium text-white hover:bg-indigo-500"
            >
              <UserPlus className="h-3.5 w-3.5" />
              Create
            </button>
          </form>

          <div className="space-y-2">
            {users.map((u) => (
              <div
                key={u.id}
                className="flex items-center justify-between rounded-lg border border-[#262b36] bg-[#0b0d10] px-4 py-2.5"
              >
                <div>
                  <p className="text-sm font-medium text-white">
                    {u.display_name}{' '}
                    <span className="ml-1.5 text-xs text-zinc-500">@{u.username}</span>
                  </p>
                </div>
                <div className="flex items-center gap-3">
                  <span className="rounded bg-[#1a1f29] px-2 py-0.5 text-[10px] uppercase text-zinc-400">
                    {u.role}
                  </span>
                  {u.id !== user?.id && (
                    <button
                      onClick={async () => {
                        await api.deleteUser(u.id)
                        await load()
                      }}
                      className="text-zinc-500 hover:text-red-400"
                    >
                      <Trash2 className="h-3.5 w-3.5" />
                    </button>
                  )}
                </div>
              </div>
            ))}
          </div>
        </section>
      )}
    </div>
  )
}
