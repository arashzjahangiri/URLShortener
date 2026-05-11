package models

type ShortenRequest struct {
	URL   string `json:"url"`
	Alias string `json:"alias,omitempty"` // optional custom short code
}
