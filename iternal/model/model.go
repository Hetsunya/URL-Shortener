package model

import "time"

type URL struct {
	Code        string     `bson:"_id"`
	OriginalURL string     `bson:"original_url"`
	CreatedAt   time.Time  `bson:"created_at"`
	ExpiresAt   *time.Time `bson:"expires_at,omitempty"`
	Clicks      int64      `bson:"clicks"`
}
