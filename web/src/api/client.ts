import type {
  DashboardData,
  HealthResponse,
  Library,
  MediaItem,
  NetworkInfo,
  NotificationItem,
  ShowSummary,
  User,
  YouTubeCategory,
  YouTubeChannel,
  YouTubeVideo,
} from '../types'

const TOKEN_KEY = 'fasy_token'

export function getToken(): string | null {
  return localStorage.getItem(TOKEN_KEY)
}

export function setToken(token: string | null) {
  if (token) {
    localStorage.setItem(TOKEN_KEY, token)
  } else {
    localStorage.removeItem(TOKEN_KEY)
  }
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const token = getToken()
  const headers = new Headers(init.headers)
  if (token) {
    headers.set('Authorization', `Bearer ${token}`)
  }
  if (init.body && !headers.has('Content-Type')) {
    headers.set('Content-Type', 'application/json')
  }

  const res = await fetch(`/api${path}`, { ...init, headers })
  if (!res.ok) {
    const errBody = await res.json().catch(() => ({}))
    throw new Error(errBody.error || `Request failed (${res.status})`)
  }
  return res.json()
}

export const api = {
  health: () => request<HealthResponse>('/health'),
  setup: (data: { username: string; display_name: string; password: string }) =>
    request<{ token: string; user: User }>('/auth/setup', {
      method: 'POST',
      body: JSON.stringify(data),
    }),
  login: (data: { username: string; password: string }) =>
    request<{ token: string; user: User }>('/auth/login', {
      method: 'POST',
      body: JSON.stringify(data),
    }),
  me: () => request<User>('/auth/me'),
  updatePreferences: (data: { display_name?: string; preferences_json: string }) =>
    request<{ status: string }>('/auth/preferences', {
      method: 'PUT',
      body: JSON.stringify(data),
    }),

  dashboard: () => request<DashboardData>('/dashboard'),
  getWatchTime: () => request<{ total_seconds: number }>('/stats/watch-time'),
  addWatchTime: (seconds: number) =>
    request<{ total_seconds: number }>('/stats/watch-time', {
      method: 'POST',
      body: JSON.stringify({ seconds }),
    }),
  notifications: () => request<NotificationItem[]>('/notifications'),
  readAllNotifications: () => request<{ status: string }>('/notifications/read-all', { method: 'POST' }),

  networkInfo: () => request<NetworkInfo>('/system/network'),
  setNetworkMode: (mode: 'localhost' | 'public') =>
    request<{ bind_host: string; mode: string; restart_required: boolean }>('/system/network', {
      method: 'POST',
      body: JSON.stringify({ mode }),
    }),

  users: () => request<User[]>('/users'),
  createUser: (data: { username: string; display_name: string; password: string; role: 'admin' | 'user' }) =>
    request<User>('/users', { method: 'POST', body: JSON.stringify(data) }),
  deleteUser: (id: number) => request<{ status: string }>(`/users/${id}`, { method: 'DELETE' }),

  libraries: () => request<Library[]>('/libraries'),
  createLibrary: (data: { name: string; path: string; media_type: string; scan_interval_minutes?: number }) =>
    request<Library>('/libraries', { method: 'POST', body: JSON.stringify(data) }),
  deleteLibrary: (id: number) => request<{ status: string }>(`/libraries/${id}`, { method: 'DELETE' }),
  scanLibrary: (id: number) => request<{ status: string; count: number }>(`/libraries/${id}/scan`, { method: 'POST' }),
  uploadMedia: (
    libraryId: number,
    file: File,
    opts: { series_name?: string; season?: number },
    onProgress?: (pct: number) => void,
  ) =>
    new Promise<{ status: string; file_path: string; count: number }>((resolve, reject) => {
      const form = new FormData()
      form.append('file', file)
      if (opts.series_name) form.append('series_name', opts.series_name)
      if (opts.season) form.append('season', String(opts.season))

      const xhr = new XMLHttpRequest()
      xhr.open('POST', `/api/libraries/${libraryId}/upload`)
      const token = getToken()
      if (token) xhr.setRequestHeader('Authorization', `Bearer ${token}`)
      xhr.upload.onprogress = (e) => {
        if (e.lengthComputable && onProgress) {
          onProgress(Math.round((e.loaded / e.total) * 100))
        }
      }
      xhr.onload = () => {
        if (xhr.status >= 200 && xhr.status < 300) {
          resolve(JSON.parse(xhr.responseText))
        } else {
          try {
            reject(new Error(JSON.parse(xhr.responseText).error || 'Upload failed'))
          } catch {
            reject(new Error(`Upload failed (${xhr.status})`))
          }
        }
      }
      xhr.onerror = () => reject(new Error('Network error during upload'))
      xhr.send(form)
    }),

  metadataProviders: () =>
    request<{ tmdb_api_key: string; omdb_api_key: string; opensubtitles_api_key: string; auto_enrich: boolean }>(
      '/system/metadata-providers',
    ),
  saveMetadataProviders: (data: {
    tmdb_api_key: string
    omdb_api_key: string
    opensubtitles_api_key: string
    auto_enrich: boolean
  }) =>
    request<{ status: string }>('/system/metadata-providers', {
      method: 'POST',
      body: JSON.stringify(data),
    }),
  enrichMedia: (id: number) =>
    request<{ status: string; source: string; overview: string; year: number }>(`/media/${id}/enrich`, {
      method: 'POST',
    }),
  transcodingSettings: () => request<{ hw_accel: string }>('/system/transcoding'),
  saveTranscodingSettings: (hw_accel: string) =>
    request<{ hw_accel: string }>('/system/transcoding', {
      method: 'POST',
      body: JSON.stringify({ hw_accel }),
    }),
  checkUpdates: () => request<import('../types').UpdateStatus>('/system/updates'),
  autoUpdate: () =>
    request<{ status: string; commit: string; restarting: boolean }>('/system/update', {
      method: 'POST',
    }),
  searchSubtitles: (q: string, lang = 'bg,en') =>
    request<import('../types').SubtitleSearchResult[]>(
      `/subtitles/search?q=${encodeURIComponent(q)}&lang=${encodeURIComponent(lang)}`,
    ),
  downloadSubtitle: (mediaId: number, file_id: number, language: string) =>
    request<import('../types').SubtitleTrack>(`/media/${mediaId}/subtitles/download`, {
      method: 'POST',
      body: JSON.stringify({ file_id, language }),
    }),

  media: (params: Record<string, string | number | undefined>) => {
    const sp = new URLSearchParams()
    Object.entries(params).forEach(([k, v]) => {
      if (v !== undefined && v !== '') sp.set(k, String(v))
    })
    return request<MediaItem[]>(`/media?${sp.toString()}`)
  },
  shows: () => request<ShowSummary[]>('/media/shows'),
  mediaItem: (id: number) => request<MediaItem>(`/media/${id}`),
  saveProgress: (id: number, position_seconds: number, duration_seconds: number, completed = false) =>
    request<{ status: string; completed: boolean }>(`/media/${id}/progress`, {
      method: 'POST',
      body: JSON.stringify({ position_seconds, duration_seconds, completed }),
    }),
  toggleFavorite: (id: number) =>
    request<{ is_favorite: boolean }>(`/media/${id}/favorite`, { method: 'POST' }),

  youtubeCategories: () => request<YouTubeCategory[]>('/youtube/categories'),
  createYouTubeCategory: (data: { name: string; color?: string }) =>
    request<YouTubeCategory>('/youtube/categories', { method: 'POST', body: JSON.stringify(data) }),
  deleteYouTubeCategory: (id: number) =>
    request<{ status: string }>(`/youtube/categories/${id}`, { method: 'DELETE' }),

  youtubeChannels: () => request<YouTubeChannel[]>('/youtube/channels'),
  addYouTubeChannel: (data: { input: string; category_id?: number | null; poll_interval_minutes?: number }) =>
    request<YouTubeChannel>('/youtube/channels', { method: 'POST', body: JSON.stringify(data) }),
  updateYouTubeChannel: (id: number, data: { category_id?: number | null; poll_interval_minutes?: number }) =>
    request<{ status: string }>(`/youtube/channels/${id}`, { method: 'PATCH', body: JSON.stringify(data) }),
  deleteYouTubeChannel: (id: number) =>
    request<{ status: string }>(`/youtube/channels/${id}`, { method: 'DELETE' }),
  refreshYouTubeChannel: (id: number) =>
    request<{ status: string; new_videos: number }>(`/youtube/channels/${id}/refresh`, { method: 'POST' }),
  refreshAllYouTube: () =>
    request<{ channels_checked: number; new_videos: number }>('/youtube/refresh-all', { method: 'POST' }),

  youtubeFeed: (params: Record<string, string | number | undefined>) => {
    const sp = new URLSearchParams()
    Object.entries(params).forEach(([k, v]) => {
      if (v !== undefined && v !== '') sp.set(k, String(v))
    })
    return request<YouTubeVideo[]>(`/youtube/feed?${sp.toString()}`)
  },
  setYouTubeVideoState: (id: number, state: { watched?: boolean; watch_later?: boolean }) =>
    request<{ watched: boolean; watch_later: boolean }>(`/youtube/videos/${id}/state`, {
      method: 'POST',
      body: JSON.stringify(state),
    }),
  importYouTubeSubscriptions: async (file: File) => {
    const form = new FormData()
    form.append('file', file)
    const token = getToken()
    const res = await fetch('/api/youtube/import', {
      method: 'POST',
      headers: token ? { Authorization: `Bearer ${token}` } : {},
      body: form,
    })
    if (!res.ok) throw new Error((await res.json().catch(() => ({}))).error || 'Import failed')
    return res.json() as Promise<{ total_parsed: number; imported: number; skipped: number }>
  },
  loadChannelHistory: (id: number) =>
    request<{ total_fetched: number; new_videos: number }>(`/youtube/channels/${id}/history`, {
      method: 'POST',
    }),
  sponsorBlock: (videoID: string) =>
    request<import('../types').SponsorSegment[]>(`/youtube/sponsorblock/${encodeURIComponent(videoID)}`),
  youtubeRules: () => request<import('../types').YouTubeRule[]>('/youtube/rules'),
  createYouTubeRule: (keyword: string, action: 'hide' | 'tag') =>
    request<import('../types').YouTubeRule>('/youtube/rules', {
      method: 'POST',
      body: JSON.stringify({ keyword, action }),
    }),
  deleteYouTubeRule: (id: number) =>
    request<{ status: string }>(`/youtube/rules/${id}`, { method: 'DELETE' }),
}

export function authMediaURL(path: string): string {
  const token = getToken()
  return `/api${path}${path.includes('?') ? '&' : '?'}token=${encodeURIComponent(token || '')}`
}
