package models

// Pair represents a trading pair.
type Pair struct {
	ID   int    `db:"id" json:"id,omitempty"`
	Name string `db:"name" json:"name"`
}
