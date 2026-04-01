package main

import "time"

// Subscription represents an RSS subscription.
type Subscription struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	URL       string    `json:"url"`
	Type      string    `json:"type"` // podcast, blog, news
	LastGUID  string    `json:"last_guid"`
	LastCheck time.Time `json:"last_check"`
	Enabled   bool      `json:"enabled"`
	Metadata  struct {
		ChannelTitle       string `json:"channel_title"`
		ChannelImage       string `json:"channel_image"`
		ChannelDescription string `json:"channel_description"`
	} `json:"metadata"`
}

// NewItem represents a new RSS item (episode/article).
type NewItem struct {
	GUID        string    `json:"guid"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Link        string    `json:"link"`
	AudioURL    string    `json:"audio_url,omitempty"`
	PubDate     time.Time `json:"pub_date"`
	Duration    string    `json:"duration,omitempty"`
	Image       string    `json:"image,omitempty"`
}

// UpdateResult holds the result of checking one subscription.
type UpdateResult struct {
	SubscriptionID   string    `json:"subscription_id"`
	SubscriptionName string    `json:"subscription_name"`
	NewItems         []NewItem `json:"new_items"`
	Error            string    `json:"error,omitempty"`
}
