// MangaScraper API Server
// Run with: go run cmd/server/main.go
// Or build: go build -o mangascraper-server cmd/server/main.go
package main

import (
"encoding/json"
"flag"
"fmt"
"log"
"net/http"
"strconv"

"github.com/ThiagoFrag/mangascraper"
"github.com/ThiagoFrag/mangascraper/sync"
)

var scraper *mangascraper.Scraper
var syncHandler *sync.Handler

func main() {
port := flag.Int("port", 8080, "Port to run the server on")
syncFile := flag.String("sync-file", "sync_data.json", "Path to sync data file")
flag.Parse()

scraper = mangascraper.New()

// Initialize sync store and handler
syncStore := sync.NewStore(*syncFile)
syncHandler = sync.NewHandler(syncStore)

// Create mux
mux := http.NewServeMux()

// Routes - Manga
mux.HandleFunc("/api/sources", corsMiddleware(handleSources))
mux.HandleFunc("/api/mangas", corsMiddleware(handleMangas))
mux.HandleFunc("/api/search", corsMiddleware(handleSearch))
mux.HandleFunc("/api/manga/details", corsMiddleware(handleMangaDetails))
mux.HandleFunc("/api/manga/chapters", corsMiddleware(handleChapters))
mux.HandleFunc("/api/chapter/pages", corsMiddleware(handlePages))
mux.HandleFunc("/api/genres", corsMiddleware(handleGenres))
mux.HandleFunc("/api/popular", corsMiddleware(handlePopular))
mux.HandleFunc("/api/latest", corsMiddleware(handleLatest))

// Routes - Sync (using the sync package)
syncHandler.RegisterRoutes(mux)

// Health check
mux.HandleFunc("/health", handleHealth)

addr := fmt.Sprintf(":%d", *port)
log.Printf("MangaScraper API running on http://localhost%s", addr)
log.Printf("Sync data file: %s", *syncFile)
log.Printf("Endpoints:")
log.Printf("  === MANGA ===")
log.Printf("  GET  /api/sources              - List available sources")
log.Printf("  GET  /api/mangas?source=X&page=1 - Get mangas from source")
log.Printf("  GET  /api/search?source=X&q=query - Search mangas")
log.Printf("  GET  /api/manga/details?url=X  - Get manga details")
log.Printf("  GET  /api/manga/chapters?url=X - Get manga chapters")
log.Printf("  GET  /api/chapter/pages?url=X  - Get chapter pages")
log.Printf("  GET  /api/genres?source=X      - Get genres")
log.Printf("  GET  /api/popular?source=X     - Get popular mangas")
log.Printf("  GET  /api/latest?source=X      - Get latest updates")
log.Printf("  === SYNC ===")
log.Printf("  GET  /api/sync?user_id=X       - Get user sync data")
log.Printf("  POST /api/sync                 - Sync user data (merge)")
log.Printf("  POST /api/sync/favorites       - Add favorite")
log.Printf("  DELETE /api/sync/favorites?user_id=X&item_id=Y&type=Z - Remove favorite")
log.Printf("  GET  /api/sync/status          - Get sync stats")
log.Printf("  GET  /api/sync/status?user_id=X - Get user status")
log.Printf("  POST /api/sync/register        - Register new user")
log.Fatal(http.ListenAndServe(addr, mux))
}

func corsMiddleware(next http.HandlerFunc) http.HandlerFunc {
return func(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Access-Control-Allow-Origin", "*")
w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
w.Header().Set("Content-Type", "application/json")

if r.Method == "OPTIONS" {
w.WriteHeader(http.StatusOK)
return
}
next(w, r)
}
}

func jsonResponse(w http.ResponseWriter, data interface{}) {
w.Header().Set("Content-Type", "application/json")
json.NewEncoder(w).Encode(data)
}

func jsonError(w http.ResponseWriter, message string, code int) {
w.Header().Set("Content-Type", "application/json")
w.WriteHeader(code)
json.NewEncoder(w).Encode(map[string]string{"error": message})
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
w.Header().Set("Content-Type", "application/json")
jsonResponse(w, map[string]string{"status": "ok"})
}

func handleSources(w http.ResponseWriter, r *http.Request) {
jsonResponse(w, scraper.GetSourceInfo())
}

func handleMangas(w http.ResponseWriter, r *http.Request) {
source := r.URL.Query().Get("source")
if source == "" {
source = "mangalivre.blog"
}

page := 1
if p := r.URL.Query().Get("page"); p != "" {
if parsed, err := strconv.Atoi(p); err == nil {
page = parsed
}
}

genre := r.URL.Query().Get("genre")

var mangas []mangascraper.Manga
var err error
if genre != "" {
mangas, err = scraper.GetMangasByGenre(source, genre)
} else {
mangas, _, err = scraper.GetAllMangas(source, page)
}

if err != nil {
jsonError(w, err.Error(), http.StatusInternalServerError)
return
}

jsonResponse(w, mangas)
}

func handleSearch(w http.ResponseWriter, r *http.Request) {
source := r.URL.Query().Get("source")
query := r.URL.Query().Get("q")

if source == "" {
source = "mangalivre.blog"
}

if query == "" {
jsonError(w, "query parameter 'q' is required", http.StatusBadRequest)
return
}

mangas, err := scraper.SearchManga(source, query)
if err != nil {
jsonError(w, err.Error(), http.StatusInternalServerError)
return
}

jsonResponse(w, mangas)
}

func handleMangaDetails(w http.ResponseWriter, r *http.Request) {
url := r.URL.Query().Get("url")
if url == "" {
jsonError(w, "url parameter is required", http.StatusBadRequest)
return
}

manga, err := scraper.GetMangaDetails(url)
if err != nil {
jsonError(w, err.Error(), http.StatusInternalServerError)
return
}

jsonResponse(w, manga)
}

func handleChapters(w http.ResponseWriter, r *http.Request) {
url := r.URL.Query().Get("url")
if url == "" {
jsonError(w, "url parameter is required", http.StatusBadRequest)
return
}

chapters, err := scraper.GetChapters(url)
if err != nil {
jsonError(w, err.Error(), http.StatusInternalServerError)
return
}

jsonResponse(w, chapters)
}

func handlePages(w http.ResponseWriter, r *http.Request) {
url := r.URL.Query().Get("url")
if url == "" {
jsonError(w, "url parameter is required", http.StatusBadRequest)
return
}

pages, err := scraper.GetChapterPages(url)
if err != nil {
jsonError(w, err.Error(), http.StatusInternalServerError)
return
}

jsonResponse(w, pages)
}

func handleGenres(w http.ResponseWriter, r *http.Request) {
source := r.URL.Query().Get("source")
if source == "" {
source = "mangalivre.blog"
}

genres, err := scraper.GetGenres(source)
if err != nil {
jsonError(w, err.Error(), http.StatusInternalServerError)
return
}

jsonResponse(w, genres)
}

func handlePopular(w http.ResponseWriter, r *http.Request) {
source := r.URL.Query().Get("source")
if source == "" {
source = "mangalivre.blog"
}

mangas, err := scraper.GetPopularMangas(source)
if err != nil {
jsonError(w, err.Error(), http.StatusInternalServerError)
return
}

jsonResponse(w, mangas)
}

func handleLatest(w http.ResponseWriter, r *http.Request) {
source := r.URL.Query().Get("source")
if source == "" {
source = "mangalivre.blog"
}

mangas, err := scraper.GetLatestUpdates(source)
if err != nil {
jsonError(w, err.Error(), http.StatusInternalServerError)
return
}

jsonResponse(w, mangas)
}
