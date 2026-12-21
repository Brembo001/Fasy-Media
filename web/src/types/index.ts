export type UserRole = 'admin' | 'user'

export interface User {
  id: number
  username: string
  display_name: string
  role: UserRole
  preferences_json: string
  created_at: string
}

export interface HealthResponse {
  status: string
  version: string
  needs_setup: boolean
  bind_host: string
  port: number
  ffmpeg_available: boolean
}

export interface Library {
  id: number
  name: string
  path: string
  media_type: 'movies' | 'shows' | 'videos' | 'music'
  scan_interval_minutes: number
  last_scanned_at?: string
  item_count?: number
  created_at: string
}

export interface SubtitleTrack {
  index: number
  language: string
  title: string
  format: string
  external: boolean
}

export interface AudioTrack {
  index: number
  language: string
  title: string
  codec: string
  channels: number
}

export interface MediaItem {
  id: number
  library_id: number
  media_type: 'movie' | 'episode' | 'video' | 'track'
  title: string
  sort_title: string
  overview: string
  year: number
  series_name?: string
  season_number?: number
  episode_number?: number
  artist?: string
  album?: string
  file_path: string
  file_size: number
  duration_seconds: number
  video_codec?: string
  audio_codec?: string
  width?: number
  height?: number
  has_poster: boolean
  has_backdrop: boolean
  subtitles: SubtitleTrack[]
  audio_tracks: AudioTrack[]
  direct_play: boolean
  position_seconds: number
  completed: boolean
  is_favorite: boolean
  added_at: string
}

export interface ShowSummary {
  series_name: string
  episode_count: number
  season_count: number
  sample_id: number
  has_poster: boolean
  year: number
}

export interface YouTubeCategory {
  id: number
  user_id: number
  name: string
  color: string
  sort_order: number
}

export interface YouTubeChannel {
  id: number
  channel_id: string
  handle: string
  title: string
  description: string
  thumbnail_url: string
  feed_url: string
  channel_url: string
  category_id?: number
  category_name?: string
  poll_interval_minutes: number
  last_checked_at?: string
  last_error?: string
  unwatched_count: number
}

export interface YouTubeVideo {
  id: number
  video_id: string
  channel_db_id: number
  channel_id: string
  channel_title: string
  channel_thumbnail: string
  title: string
  description: string
  thumbnail_url: string
  video_url: string
  published_at: string
  discovered_at: string
  watched: boolean
  watch_later: boolean
}

export interface NotificationItem {
  id: number
  user_id: number
  type: string
  title: string
  message: string
  link: string
  read: boolean
  created_at: string
}

export interface MediaStats {
  total_movies: number
  total_episodes: number
  total_shows: number
  total_videos: number
  total_tracks: number
  total_youtube_channels: number
  unwatched_youtube: number
  total_watch_seconds: number
}

export interface DashboardData {
  continue_watching: MediaItem[]
  recent_movies: MediaItem[]
  recent_episodes: MediaItem[]
  recommended: MediaItem[]
  latest_youtube: YouTubeVideo[]
  favorite_channels: YouTubeChannel[]
  stats: MediaStats
}

export interface NetworkInfo {
  bind_host: string
  mode: 'localhost' | 'public'
  port: number
  access_urls: string[]
}

export interface YouTubeRule {
  id: number
  user_id: number
  keyword: string
  action: 'hide' | 'tag'
  created_at: string
}

export interface SponsorSegment {
  category: string
  segment: [number, number]
  UUID: string
}

export interface SubtitleSearchResult {
  file_id: number
  file_name: string
  language: string
  release: string
  downloads: number
}

export interface CommitInfo {
  sha: string
  short: string
  message: string
  body?: string
  files?: string[]
  author: string
  date: string
}

export interface UpdateStatus {
  current_commit: string
  latest_commit: string
  update_available: boolean
  ahead_count: number
  changelog: CommitInfo[]
  changelog_md: string
}
