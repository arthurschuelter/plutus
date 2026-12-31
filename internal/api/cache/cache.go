// Package cache keeps the latest asset quotes in Redis in front of PostgreSQL.
package cache

// Symbol is a quote for an asset symbol.
type Symbol struct {
	Name  string  `json:"Name"`
	Price float64 `json:"Price"`
}
