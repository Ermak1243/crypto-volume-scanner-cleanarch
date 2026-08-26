package models

type ExchangePairs struct {
	Pair     string
	Exchange string
}

// Exchange represents a trading exchange.
type Exchange struct {
	ID   int    `db:"id" json:"id,omitempty"`
	Name string `db:"name" json:"name"`
}
