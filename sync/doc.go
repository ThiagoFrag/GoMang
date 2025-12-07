// Package sync provides synchronization functionality for GoAnime applications.
// It allows syncing favorites, watch history, and settings between devices.
//
// Usage:
//
//import "github.com/ThiagoFrag/mangascraper/sync"
//
//// Create a new sync store
//store := sync.NewStore("data/sync.json")
//
//// Get user data
//userData := store.Get("user_123")
//
//// Merge client data with server
//merged, err := store.Merge("user_123", clientData)
package sync
