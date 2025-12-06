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
)

var scraper *mangascraper.Scraper

func main() {
port := flag.Int("port", 8080, "Port to run the server on")
flag.Parse()

scraper = mangascraper.New()

// Routes
http.HandleFunc("/api/sources", corsMiddleware(handleSources))
http.HandleFunc("/api/mangas", corsMiddleware(handleMangas))
http.HandleFunc("/api/search", corsMiddleware(handleSearch))
http.HandleFunc("/api/manga/details", corsMiddleware(handleMangaDetails))
http.HandleFunc("/api/manga/chapters", corsMiddleware(handleChapters))
http.HandleFunc("/api/chapter/pages", corsMiddleware(handlePages))
http.HandleFunc("/api/genres", corsMiddleware(handleGenres))
http.HandleFunc("/api/popular", corsMiddleware(handlePopular))
http.HandleFunc("/api/latest", corsMiddleware(handleLatest))
http.HandleFunc("/health", handleHealth)

addr := fmt.Sprintf(":%d", *port)
log.Printf("MangaScraper API running on http://localhost%s", addr)
log.Printf("Endpoints:")
log.Printf("  GET /api/sources              - List available sources")
log.Printf("  GET /api/mangas?source=X&page=1 - Get mangas from source")
log.Printf("  GET /api/search?source=X&q=query - Search mangas")
log.Printf("  GET /api/manga/details?url=X  - Get manga details")
log.Printf("  GET /api/manga/chapters?url=X - Get manga chapters")
log.Printf("  GET /api/chapter/pages?url=X  - Get chapter pages")
log.Printf("  GET /api/genres?source=X      - Get genres")
log.Printf("  GET /api/popular?source=X     - Get popular mangas")
log.Printf("  GET /api/latest?source=X      - Get latest updates")
log.Fatal(http.ListenAndServe(addr, nil))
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
json.NewEncoder(w).Encode(data)
}

func jsonError(w http.ResponseWriter, message string, code int) {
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

mangas, totalPages, err := scraper.GetAllMangas(source, page)
if err != nil {
jsonError(w, err.Error(), http.StatusInternalServerError)
return
}

jsonResponse(w, map[string]interface{}{
"mangas":     mangas,
"page":       page,
"totalPages": totalPages,
"source":     source,
})
}

func handleSearch(w http.ResponseWriter, r *http.Request) {
source := r.URL.Query().Get("source")
query := r.URL.Query().Get("q")

if query == "" {
jsonError(w, "query parameter 'q' is required", http.StatusBadRequest)
return
}

if source == "" {
// Search all sources
results, err := scraper.SearchAllSources(query)
if err != nil {
jsonError(w, err.Error(), http.StatusInternalServerError)
return
}
jsonResponse(w, results)
} else {
mangas, err := scraper.SearchManga(source, query)
if err != nil {
jsonError(w, err.Error(), http.StatusInternalServerError)
return
}
jsonResponse(w, map[string]interface{}{
"mangas": mangas,
"source": source,
"query":  query,
})
}
}

func handleMangaDetails(w http.ResponseWriter, r *http.Request) {
url := r.URL.Query().Get("url")
if url == "" {
jsonError(w, "query parameter 'url' is required", http.StatusBadRequest)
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
jsonError(w, "query parameter 'url' is required", http.StatusBadRequest)
return
}

chapters, err := scraper.GetChapters(url)
if err != nil {
jsonError(w, err.Error(), http.StatusInternalServerError)
return
}

jsonResponse(w, map[string]interface{}{
"chapters": chapters,
"total":    len(chapters),
})
}

func handlePages(w http.ResponseWriter, r *http.Request) {
url := r.URL.Query().Get("url")
if url == "" {
jsonError(w, "query parameter 'url' is required", http.StatusBadRequest)
return
}

pages, err := scraper.GetChapterPages(url)
if err != nil {
jsonError(w, err.Error(), http.StatusInternalServerError)
return
}

jsonResponse(w, map[string]interface{}{
"pages": pages,
"total": len(pages),
})
}

func handleGenres(w http.ResponseWriter, r *http.Request) {
source := r.URL.Query().Get("source")

if source == "" {
genres, err := scraper.GetAllGenres()
if err != nil {
jsonError(w, err.Error(), http.StatusInternalServerError)
return
}
jsonResponse(w, genres)
} else {
genres, err := scraper.GetGenres(source)
if err != nil {
jsonError(w, err.Error(), http.StatusInternalServerError)
return
}
jsonResponse(w, genres)
}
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

jsonResponse(w, map[string]interface{}{
"mangas": mangas,
"source": source,
})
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

jsonResponse(w, map[string]interface{}{
"mangas": mangas,
"source": source,
})
}
