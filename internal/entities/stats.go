package entities

type URLStats struct {
	ID          string `json:"id"`
	OriginalURL URL    `json:"original_url"`
	Clicks      int64  `json:"clicks"`
}
