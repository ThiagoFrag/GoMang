package sync

import (
"encoding/json"
"os"
gosync "sync"
"time"
)

// Store manages synchronized user data with thread-safe operations.
// It persists data to a JSON file and provides CRUD operations.
type Store struct {
mu       gosync.RWMutex
users    map[string]*SyncData
filePath string
}

// NewStore creates a new sync store with the specified file path.
// If the file exists, it loads existing data.
func NewStore(filePath string) *Store {
s := &Store{
users:    make(map[string]*SyncData),
filePath: filePath,
}
s.load()
return s
}

// load reads data from disk
func (s *Store) load() {
s.mu.Lock()
defer s.mu.Unlock()

data, err := os.ReadFile(s.filePath)
if err != nil {
s.users = make(map[string]*SyncData)
return
}

if err := json.Unmarshal(data, &s.users); err != nil {
s.users = make(map[string]*SyncData)
}
}

// save persists data to disk
func (s *Store) save() error {
data, err := json.MarshalIndent(s.users, "", "  ")
if err != nil {
return err
}
return os.WriteFile(s.filePath, data, 0644)
}

// Get retrieves user data by ID. Returns nil if not found.
func (s *Store) Get(userID string) *SyncData {
s.mu.RLock()
defer s.mu.RUnlock()
if data, ok := s.users[userID]; ok {
// Return a copy to prevent race conditions
copied := *data
return &copied
}
return nil
}

// Set stores user data. Overwrites existing data.
func (s *Store) Set(userID string, data *SyncData) error {
s.mu.Lock()
defer s.mu.Unlock()
s.users[userID] = data
return s.save()
}

// Delete removes user data.
func (s *Store) Delete(userID string) error {
s.mu.Lock()
defer s.mu.Unlock()
delete(s.users, userID)
return s.save()
}

// Exists checks if a user exists in the store.
func (s *Store) Exists(userID string) bool {
s.mu.RLock()
defer s.mu.RUnlock()
_, ok := s.users[userID]
return ok
}

// ListUsers returns all user IDs in the store.
func (s *Store) ListUsers() []string {
s.mu.RLock()
defer s.mu.RUnlock()
users := make([]string, 0, len(s.users))
for id := range s.users {
users = append(users, id)
}
return users
}

// Merge combines client data with existing server data using smart merge strategies.
// - Favorites: Union of both sets (no duplicates by ItemID)
// - History: Union, keeping most recent entry per ItemID
// - Settings: Client settings take precedence
func (s *Store) Merge(userID string, clientData *SyncData) (*SyncData, int, error) {
s.mu.Lock()
defer s.mu.Unlock()

serverData := s.users[userID]
itemsAdded := 0

if serverData == nil {
// First sync - use client data directly
clientData.LastSyncAt = time.Now().UTC().Format(time.RFC3339)
if clientData.CreatedAt == "" {
clientData.CreatedAt = clientData.LastSyncAt
}
s.users[userID] = clientData
s.save()
return clientData, len(clientData.Favorites), nil
}

// Count items before merge
beforeCount := len(serverData.Favorites)

// Merge favorites
mergedFavorites := mergeFavorites(serverData.Favorites, clientData.Favorites)

// Merge watch history
mergedWatchHistory := mergeWatchHistory(serverData.WatchHistory, clientData.WatchHistory)

// Merge read history
mergedReadHistory := mergeReadHistory(serverData.ReadHistory, clientData.ReadHistory)

// Create merged data
merged := &SyncData{
UserID:       userID,
Username:     coalesce(clientData.Username, serverData.Username),
Avatar:       coalesce(clientData.Avatar, serverData.Avatar),
Favorites:    mergedFavorites,
WatchHistory: mergedWatchHistory,
ReadHistory:  mergedReadHistory,
Settings:     clientData.Settings, // Client settings win
LastSyncAt:   time.Now().UTC().Format(time.RFC3339),
DeviceInfo:   clientData.DeviceInfo,
CreatedAt:    serverData.CreatedAt,
}

s.users[userID] = merged
s.save()

itemsAdded = len(mergedFavorites) - beforeCount
if itemsAdded < 0 {
itemsAdded = 0
}

return merged, itemsAdded, nil
}

// AddFavorite adds a single favorite item to user data.
func (s *Store) AddFavorite(userID string, item FavoriteItem) error {
s.mu.Lock()
defer s.mu.Unlock()

data := s.users[userID]
if data == nil {
data = &SyncData{
UserID:    userID,
Favorites: []FavoriteItem{},
CreatedAt: time.Now().UTC().Format(time.RFC3339),
}
}

// Check if already exists
for i, f := range data.Favorites {
if f.ItemID == item.ItemID && f.Type == item.Type {
// Update existing
data.Favorites[i] = item
data.LastSyncAt = time.Now().UTC().Format(time.RFC3339)
s.users[userID] = data
return s.save()
}
}

// Add new
if item.AddedAt == "" {
item.AddedAt = time.Now().UTC().Format(time.RFC3339)
}
data.Favorites = append(data.Favorites, item)
data.LastSyncAt = time.Now().UTC().Format(time.RFC3339)
s.users[userID] = data
return s.save()
}

// RemoveFavorite removes a favorite item from user data.
func (s *Store) RemoveFavorite(userID, itemID, itemType string) error {
s.mu.Lock()
defer s.mu.Unlock()

data := s.users[userID]
if data == nil {
return nil
}

newFavorites := make([]FavoriteItem, 0, len(data.Favorites))
for _, f := range data.Favorites {
if !(f.ItemID == itemID && f.Type == itemType) {
newFavorites = append(newFavorites, f)
}
}

data.Favorites = newFavorites
data.LastSyncAt = time.Now().UTC().Format(time.RFC3339)
s.users[userID] = data
return s.save()
}

// GetStats returns statistics about the store.
func (s *Store) GetStats() map[string]interface{} {
s.mu.RLock()
defer s.mu.RUnlock()

totalFavorites := 0
totalHistory := 0
for _, data := range s.users {
totalFavorites += len(data.Favorites)
totalHistory += len(data.WatchHistory) + len(data.ReadHistory)
}

return map[string]interface{}{
"total_users":     len(s.users),
"total_favorites": totalFavorites,
"total_history":   totalHistory,
}
}

// === Helper functions ===

func coalesce(a, b string) string {
if a != "" {
return a
}
return b
}

func mergeFavorites(server, client []FavoriteItem) []FavoriteItem {
seen := make(map[string]FavoriteItem)

// Add server favorites first
for _, item := range server {
key := item.Type + ":" + item.ItemID
seen[key] = item
}

// Merge client favorites (newer wins)
for _, item := range client {
key := item.Type + ":" + item.ItemID
if existing, ok := seen[key]; ok {
// Keep the one with more recent activity
if item.LastReadAt > existing.LastReadAt || item.AddedAt > existing.AddedAt {
seen[key] = item
}
} else {
seen[key] = item
}
}

result := make([]FavoriteItem, 0, len(seen))
for _, item := range seen {
result = append(result, item)
}
return result
}

func mergeWatchHistory(server, client []WatchedItem) []WatchedItem {
seen := make(map[string]WatchedItem)

for _, item := range server {
key := item.ItemID
seen[key] = item
}

for _, item := range client {
key := item.ItemID
if existing, ok := seen[key]; ok {
if item.WatchedAt > existing.WatchedAt {
seen[key] = item
}
} else {
seen[key] = item
}
}

result := make([]WatchedItem, 0, len(seen))
for _, item := range seen {
result = append(result, item)
}

// Limit to 200 items
if len(result) > 200 {
result = result[:200]
}
return result
}

func mergeReadHistory(server, client []ReadItem) []ReadItem {
seen := make(map[string]ReadItem)

for _, item := range server {
key := item.ItemID
seen[key] = item
}

for _, item := range client {
key := item.ItemID
if existing, ok := seen[key]; ok {
if item.ReadAt > existing.ReadAt {
seen[key] = item
}
} else {
seen[key] = item
}
}

result := make([]ReadItem, 0, len(seen))
for _, item := range seen {
result = append(result, item)
}

// Limit to 200 items
if len(result) > 200 {
result = result[:200]
}
return result
}
