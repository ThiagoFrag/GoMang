package sync

import (
"encoding/json"
"io"
"net/http"
"time"
)

// Handler provides HTTP handlers for sync API endpoints.
// Use with any Go HTTP router.
type Handler struct {
store *Store
}

// NewHandler creates a new sync API handler with the given store.
func NewHandler(store *Store) *Handler {
return &Handler{store: store}
}

// RegisterRoutes registers all sync routes with the default mux.
// Routes registered:
//   - GET/POST /api/sync - Full sync
//   - POST/DELETE /api/sync/favorites - Manage favorites
//   - GET /api/sync/status - Get sync status
//   - POST /api/sync/register - Register new user
//   - GET /health - Health check
func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
mux.HandleFunc("/api/sync", h.corsMiddleware(h.handleSync))
mux.HandleFunc("/api/sync/favorites", h.corsMiddleware(h.handleFavorites))
mux.HandleFunc("/api/sync/status", h.corsMiddleware(h.handleStatus))
mux.HandleFunc("/api/sync/register", h.corsMiddleware(h.handleRegister))
}

func (h *Handler) corsMiddleware(next http.HandlerFunc) http.HandlerFunc {
return func(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Access-Control-Allow-Origin", "*")
w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
w.Header().Set("Content-Type", "application/json")

if r.Method == "OPTIONS" {
w.WriteHeader(http.StatusOK)
return
}
next(w, r)
}
}

func (h *Handler) jsonResponse(w http.ResponseWriter, data interface{}) {
json.NewEncoder(w).Encode(data)
}

func (h *Handler) jsonError(w http.ResponseWriter, message string, code int) {
w.WriteHeader(code)
json.NewEncoder(w).Encode(map[string]interface{}{
"success": false,
"error":   message,
})
}

// handleSync handles GET (fetch) and POST (sync) requests
func (h *Handler) handleSync(w http.ResponseWriter, r *http.Request) {
switch r.Method {
case http.MethodGet:
h.handleGetSync(w, r)
case http.MethodPost:
h.handlePostSync(w, r)
default:
h.jsonError(w, "method not allowed", http.StatusMethodNotAllowed)
}
}

func (h *Handler) handleGetSync(w http.ResponseWriter, r *http.Request) {
userID := r.URL.Query().Get("user_id")
if userID == "" {
h.jsonError(w, "user_id is required", http.StatusBadRequest)
return
}

data := h.store.Get(userID)
if data == nil {
h.jsonResponse(w, SyncResponse{
Success: true,
Message: "user not found",
Data:    nil,
})
return
}

h.jsonResponse(w, SyncResponse{
Success:  true,
Data:     data,
LastSync: data.LastSyncAt,
})
}

func (h *Handler) handlePostSync(w http.ResponseWriter, r *http.Request) {
body, err := io.ReadAll(r.Body)
if err != nil {
h.jsonError(w, "failed to read body", http.StatusBadRequest)
return
}

var clientData SyncData
if err := json.Unmarshal(body, &clientData); err != nil {
h.jsonError(w, "invalid JSON: "+err.Error(), http.StatusBadRequest)
return
}

if clientData.UserID == "" {
h.jsonError(w, "user_id is required", http.StatusBadRequest)
return
}

merged, itemsAdded, err := h.store.Merge(clientData.UserID, &clientData)
if err != nil {
h.jsonError(w, "sync failed: "+err.Error(), http.StatusInternalServerError)
return
}

h.jsonResponse(w, SyncResponse{
Success:    true,
Message:    "sync completed",
Data:       merged,
ItemsAdded: itemsAdded,
LastSync:   merged.LastSyncAt,
})
}

// handleFavorites handles POST (add) and DELETE (remove) favorites
func (h *Handler) handleFavorites(w http.ResponseWriter, r *http.Request) {
switch r.Method {
case http.MethodPost:
h.handleAddFavorite(w, r)
case http.MethodDelete:
h.handleRemoveFavorite(w, r)
default:
h.jsonError(w, "method not allowed", http.StatusMethodNotAllowed)
}
}

func (h *Handler) handleAddFavorite(w http.ResponseWriter, r *http.Request) {
body, err := io.ReadAll(r.Body)
if err != nil {
h.jsonError(w, "failed to read body", http.StatusBadRequest)
return
}

var req struct {
UserID   string       `json:"user_id"`
Favorite FavoriteItem `json:"favorite"`
}
if err := json.Unmarshal(body, &req); err != nil {
h.jsonError(w, "invalid JSON", http.StatusBadRequest)
return
}

if req.UserID == "" || req.Favorite.ItemID == "" {
h.jsonError(w, "user_id and favorite.item_id are required", http.StatusBadRequest)
return
}

if err := h.store.AddFavorite(req.UserID, req.Favorite); err != nil {
h.jsonError(w, "failed to add favorite", http.StatusInternalServerError)
return
}

h.jsonResponse(w, SyncResponse{
Success: true,
Message: "favorite added",
})
}

func (h *Handler) handleRemoveFavorite(w http.ResponseWriter, r *http.Request) {
userID := r.URL.Query().Get("user_id")
itemID := r.URL.Query().Get("item_id")
itemType := r.URL.Query().Get("type")

if userID == "" || itemID == "" {
h.jsonError(w, "user_id and item_id are required", http.StatusBadRequest)
return
}

if itemType == "" {
itemType = "manga" // default
}

if err := h.store.RemoveFavorite(userID, itemID, itemType); err != nil {
h.jsonError(w, "failed to remove favorite", http.StatusInternalServerError)
return
}

h.jsonResponse(w, SyncResponse{
Success: true,
Message: "favorite removed",
})
}

// handleStatus returns sync status for a user
func (h *Handler) handleStatus(w http.ResponseWriter, r *http.Request) {
if r.Method != http.MethodGet {
h.jsonError(w, "method not allowed", http.StatusMethodNotAllowed)
return
}

userID := r.URL.Query().Get("user_id")
if userID == "" {
// Return store stats
h.jsonResponse(w, map[string]interface{}{
"success": true,
"stats":   h.store.GetStats(),
})
return
}

data := h.store.Get(userID)
if data == nil {
h.jsonResponse(w, map[string]interface{}{
"success":    true,
"exists":     false,
"user_id":    userID,
})
return
}

h.jsonResponse(w, map[string]interface{}{
"success":         true,
"exists":          true,
"user_id":         userID,
"username":        data.Username,
"favorites_count": len(data.Favorites),
"history_count":   len(data.WatchHistory) + len(data.ReadHistory),
"last_sync":       data.LastSyncAt,
"created_at":      data.CreatedAt,
})
}

// handleRegister creates or updates a user
func (h *Handler) handleRegister(w http.ResponseWriter, r *http.Request) {
if r.Method != http.MethodPost {
h.jsonError(w, "method not allowed", http.StatusMethodNotAllowed)
return
}

body, err := io.ReadAll(r.Body)
if err != nil {
h.jsonError(w, "failed to read body", http.StatusBadRequest)
return
}

var req struct {
UserID     string `json:"user_id"`
Username   string `json:"username"`
DeviceInfo string `json:"device_info"`
}
if err := json.Unmarshal(body, &req); err != nil {
h.jsonError(w, "invalid JSON", http.StatusBadRequest)
return
}

// Generate user ID if not provided
if req.UserID == "" {
req.UserID = generateUserID()
}

// Check if user exists
existing := h.store.Get(req.UserID)
if existing != nil {
h.jsonResponse(w, SyncResponse{
Success:  true,
Message:  "user already exists",
Data:     existing,
LastSync: existing.LastSyncAt,
})
return
}

// Create new user
now := time.Now().UTC().Format(time.RFC3339)
newUser := &SyncData{
UserID:     req.UserID,
Username:   req.Username,
Favorites:  []FavoriteItem{},
LastSyncAt: now,
CreatedAt:  now,
DeviceInfo: req.DeviceInfo,
}

if err := h.store.Set(req.UserID, newUser); err != nil {
h.jsonError(w, "failed to create user", http.StatusInternalServerError)
return
}

h.jsonResponse(w, SyncResponse{
Success: true,
Message: "user registered",
Data:    newUser,
})
}

func generateUserID() string {
return time.Now().Format("20060102150405") + "_" + randomString(8)
}

func randomString(n int) string {
const letters = "abcdefghijklmnopqrstuvwxyz0123456789"
b := make([]byte, n)
for i := range b {
b[i] = letters[time.Now().UnixNano()%int64(len(letters))]
time.Sleep(time.Nanosecond)
}
return string(b)
}
