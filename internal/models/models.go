package models

import "time"

type UserRole string

const (
	RoleAdmin UserRole = "admin"
	RoleUser  UserRole = "user"
)

type User struct {
	ID              int64     `json:"id"`
	Username        string    `json:"username"`
	DisplayName     string    `json:"display_name"`
	PasswordHash    string    `json:"-"`
	Role            UserRole  `json:"role"`
	PreferencesJSON string    `json:"preferences_json"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type Library struct {
	ID                  int64      `json:"id"`
	Name                string     `json:"name"`
	Path                string     `json:"path"`
	MediaType           string     `json:"media_type"` // movies, shows, videos, music
	ScanIntervalMinutes int        `json:"scan_interval_minutes"`
	LastScannedAt       *time.Time `json:"last_scanned_at,omitempty"`
	ItemCount           int        `json:"item_count,omitempty"`
	CreatedAt           time.Time  `json:"created_at"`
}

type SubtitleTrack struct {
	Index    int    `json:"index"`
	Language string `json:"language"`
	Title    string `json:"title"`
	Format   string `json:"format"`
	External bool   `json:"external"`
	FilePath string `json:"-"`
}

type AudioTrack struct {
	Index    int    `json:"index"`
	Language string `json:"language"`
	Title    string `json:"title"`
	Codec    string `json:"codec"`
	Channels int    `json:"channels"`
}

type MediaItem struct {
	ID              int64           `json:"id"`
	LibraryID       int64           `json:"library_id"`
	MediaType       string          `json:"media_type"` // movie, episode, video, track
	Title           string          `json:"title"`
	SortTitle       string          `json:"sort_title"`
	Overview        string          `json:"overview"`
	Year            int             `json:"year"`
	SeriesName      string          `json:"series_name,omitempty"`
	SeasonNumber    int             `json:"season_number,omitempty"`
	EpisodeNumber   int             `json:"episode_number,omitempty"`
	Artist          string          `json:"artist,omitempty"`
	Album           string          `json:"album,omitempty"`
	FilePath        string          `json:"file_path"`
	FileSize        int64           `json:"file_size"`
	DurationSeconds float64         `json:"duration_seconds"`
	VideoCodec      string          `json:"video_codec,omitempty"`
	AudioCodec      string          `json:"audio_codec,omitempty"`
	Width           int             `json:"width,omitempty"`
	Height          int             `json:"height,omitempty"`
	HasPoster       bool            `json:"has_poster"`
	HasBackdrop     bool            `json:"has_backdrop"`
	PosterPath      string          `json:"-"`
	BackdropPath    string          `json:"-"`
	Subtitles       []SubtitleTrack `json:"subtitles"`
	AudioTracks     []AudioTrack    `json:"audio_tracks"`
	DirectPlay      bool            `json:"direct_play"`
	PositionSeconds float64         `json:"position_seconds"`
	Completed       bool            `json:"completed"`
	IsFavorite      bool            `json:"is_favorite"`
	AddedAt         time.Time       `json:"added_at"`
}

type ShowSummary struct {
	SeriesName   string `json:"series_name"`
	EpisodeCount int    `json:"episode_count"`
	SeasonCount  int    `json:"season_count"`
	SampleID     int64  `json:"sample_id"`
	HasPoster    bool   `json:"has_poster"`
	Year         int    `json:"year"`
}

type YouTubeCategory struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Name      string    `json:"name"`
	Color     string    `json:"color"`
	SortOrder int       `json:"sort_order"`
	CreatedAt time.Time `json:"created_at"`
}

type YouTubeChannel struct {
	ID                  int64      `json:"id"`
	ChannelID           string     `json:"channel_id"`
	Handle              string     `json:"handle"`
	Title               string     `json:"title"`
	Description         string     `json:"description"`
	ThumbnailURL        string     `json:"thumbnail_url"`
	FeedURL             string     `json:"feed_url"`
	ChannelURL          string     `json:"channel_url"`
	CategoryID          *int64     `json:"category_id,omitempty"`
	CategoryName        string     `json:"category_name,omitempty"`
	PollIntervalMinutes int        `json:"poll_interval_minutes"`
	LastCheckedAt       *time.Time `json:"last_checked_at,omitempty"`
	LastError           string     `json:"last_error,omitempty"`
	UnwatchedCount      int        `json:"unwatched_count"`
	IsFavorite          bool       `json:"is_favorite"`
	CreatedAt           time.Time  `json:"created_at"`
}

type YouTubeVideo struct {
	ID               int64     `json:"id"`
	VideoID          string    `json:"video_id"`
	ChannelDBID      int64     `json:"channel_db_id"`
	ChannelID        string    `json:"channel_id"`
	ChannelTitle     string    `json:"channel_title"`
	ChannelThumbnail string    `json:"channel_thumbnail"`
	Title            string    `json:"title"`
	Description      string    `json:"description"`
	ThumbnailURL     string    `json:"thumbnail_url"`
	VideoURL         string    `json:"video_url"`
	PublishedAt      time.Time `json:"published_at"`
	DiscoveredAt     time.Time `json:"discovered_at"`
	Watched          bool      `json:"watched"`
	WatchLater       bool      `json:"watch_later"`
}

type YouTubeRule struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Keyword   string    `json:"keyword"`
	Action    string    `json:"action"` // hide, tag
	CreatedAt time.Time `json:"created_at"`
}

type Notification struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Type      string    `json:"type"`
	Title     string    `json:"title"`
	Message   string    `json:"message"`
	Link      string    `json:"link"`
	Read      bool      `json:"read"`
	CreatedAt time.Time `json:"created_at"`
}

type MediaStats struct {
	TotalMovies          int   `json:"total_movies"`
	TotalEpisodes        int   `json:"total_episodes"`
	TotalShows           int   `json:"total_shows"`
	TotalVideos          int   `json:"total_videos"`
	TotalTracks          int   `json:"total_tracks"`
	TotalYouTubeChannels int   `json:"total_youtube_channels"`
	UnwatchedYouTube     int   `json:"unwatched_youtube"`
	TotalWatchSeconds    int64 `json:"total_watch_seconds"`
}

type DashboardResponse struct {
	ContinueWatching []MediaItem      `json:"continue_watching"`
	RecentMovies     []MediaItem      `json:"recent_movies"`
	RecentEpisodes   []MediaItem      `json:"recent_episodes"`
	Recommended      []MediaItem      `json:"recommended"`
	LatestYouTube    []YouTubeVideo   `json:"latest_youtube"`
	FavoriteChannels []YouTubeChannel `json:"favorite_channels"`
	Stats            MediaStats       `json:"stats"`
}
