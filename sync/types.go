package sync

// SyncData represents synchronized user data
type SyncData struct {
UserID       string         `json:"user_id"`
Username     string         `json:"username,omitempty"`
Avatar       string         `json:"avatar,omitempty"`
Favorites    []FavoriteItem `json:"favorites"`
WatchHistory []WatchedItem  `json:"watch_history,omitempty"`
ReadHistory  []ReadItem     `json:"read_history,omitempty"`
Settings     UserSettings   `json:"settings,omitempty"`
LastSyncAt   string         `json:"last_sync_at"`
DeviceInfo   string         `json:"device_info,omitempty"`
CreatedAt    string         `json:"created_at,omitempty"`
}

// FavoriteItem represents a favorited anime or manga
type FavoriteItem struct {
ItemID     string   `json:"item_id"`
Title      string   `json:"title"`
CoverImage string   `json:"cover_image"`
URL        string   `json:"url"`
Type       string   `json:"type"` // "anime" or "manga"
Source     string   `json:"source,omitempty"`
Genres     []string `json:"genres,omitempty"`
AddedAt    string   `json:"added_at"`
LastReadAt string   `json:"last_read_at,omitempty"`
LastRead   string   `json:"last_read,omitempty"` // chapter/episode info
Progress   float64  `json:"progress,omitempty"`  // 0-100
}

// WatchedItem represents a watched anime episode
type WatchedItem struct {
ItemID      string `json:"item_id"`
Title       string `json:"title"`
Image       string `json:"image,omitempty"`
URL         string `json:"url"`
Type        string `json:"type"` // "episode"
Number      int    `json:"number,omitempty"`
WatchedAt   string `json:"watched_at"`
Progress    int    `json:"progress"` // 0-100 percentage
Duration    int    `json:"duration,omitempty"` // seconds
ParentTitle string `json:"parent_title,omitempty"`
ParentURL   string `json:"parent_url,omitempty"`
}

// ReadItem represents a read manga chapter
type ReadItem struct {
ItemID      string `json:"item_id"`
Title       string `json:"title"`
Image       string `json:"image,omitempty"`
URL         string `json:"url"`
Type        string `json:"type"` // "chapter"
Number      int    `json:"number,omitempty"`
ReadAt      string `json:"read_at"`
Progress    int    `json:"progress"` // 0-100 percentage
TotalPages  int    `json:"total_pages,omitempty"`
CurrentPage int    `json:"current_page,omitempty"`
ParentTitle string `json:"parent_title,omitempty"`
ParentURL   string `json:"parent_url,omitempty"`
}

// UserSettings represents user preferences
type UserSettings struct {
ContentLanguage  string `json:"content_language,omitempty"`
DefaultQuality   string `json:"default_quality,omitempty"`
AdultMode        bool   `json:"adult_mode,omitempty"`
AutoPlay         bool   `json:"auto_play,omitempty"`
NotifyNewEpisode bool   `json:"notify_new_episode,omitempty"`
Theme            string `json:"theme,omitempty"`
}

// SyncRequest represents a sync request from client
type SyncRequest struct {
UserID   string   `json:"user_id"`
Data     SyncData `json:"data,omitempty"`
Action   string   `json:"action,omitempty"` // "full", "favorites", "history", "settings"
}

// SyncResponse represents a sync response to client
type SyncResponse struct {
Success      bool      `json:"success"`
Message      string    `json:"message,omitempty"`
Data         *SyncData `json:"data,omitempty"`
ItemsSynced  int       `json:"items_synced,omitempty"`
ItemsAdded   int       `json:"items_added,omitempty"`
ItemsRemoved int       `json:"items_removed,omitempty"`
LastSync     string    `json:"last_sync,omitempty"`
}
