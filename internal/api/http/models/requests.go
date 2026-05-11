package models

type ShortenRequest struct {
	URL      string `json:"url"`
	ExpiresIn int   `json:"expires_in,omitempty"` // seconds; 0 = no expiry
}
