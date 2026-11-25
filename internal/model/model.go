package model

import "time"

type Url struct {
	ID          int       `json:"id"`
	OriginalUrl string    `json:"original-url"`
	ShortCode   string    `json:"short-code"`
	ClickCount  int       `json:"click-count"`
	CreatedAt   time.Time `json:"created-at"`
}
