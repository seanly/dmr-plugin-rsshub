package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/mmcdole/gofeed"
)

// RSSService handles RSS parsing.
type RSSService struct {
	timeout time.Duration
}

// NewRSSService creates a new RSSService.
func NewRSSService(timeout time.Duration) *RSSService {
	return &RSSService{
		timeout: timeout,
	}
}

// RSSChannel represents RSS channel information.
type RSSChannel struct {
	Title         string `json:"title"`
	Description   string `json:"description"`
	Link          string `json:"link"`
	Image         string `json:"image"`
	Language      string `json:"language"`
	LastBuildDate string `json:"last_build_date"`
}

// RSSEpisode represents an RSS item/episode.
type RSSEpisode struct {
	GUID        string `json:"guid"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Link        string `json:"link"`
	PubDate     string `json:"pub_date"`
	Duration    string `json:"duration"`
	AudioURL    string `json:"audio_url"`
	Image       string `json:"image"`
}

// RSSData holds parsed RSS feed data.
type RSSData struct {
	Channel  RSSChannel   `json:"channel"`
	Episodes []RSSEpisode `json:"episodes"`
}

// ParseRSS parses an RSS feed from the given URL.
func (s *RSSService) ParseRSS(url string) (*RSSData, error) {
	client := &http.Client{
		Timeout: s.timeout,
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	// Set User-Agent to mimic browser
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36")
	req.Header.Set("Accept", "application/rss+xml, application/atom+xml, application/xml, text/xml, */*")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch RSS: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("RSS returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	fp := gofeed.NewParser()
	feed, err := fp.ParseString(string(body))
	if err != nil {
		return nil, fmt.Errorf("parse RSS: %w", err)
	}

	return s.convertFeed(feed), nil
}

// ParseRSSChannelOnly parses only the channel information.
func (s *RSSService) ParseRSSChannelOnly(url string) (*RSSChannel, error) {
	data, err := s.ParseRSS(url)
	if err != nil {
		return nil, err
	}
	return &data.Channel, nil
}

func (s *RSSService) convertFeed(feed *gofeed.Feed) *RSSData {
	channel := RSSChannel{
		Title:         strings.TrimSpace(feed.Title),
		Description:   strings.TrimSpace(feed.Description),
		Link:          strings.TrimSpace(feed.Link),
		Image:         s.getFeedImage(feed),
		Language:      strings.TrimSpace(feed.Language),
		LastBuildDate: s.formatDate(feed.UpdatedParsed),
	}

	episodes := make([]RSSEpisode, 0, len(feed.Items))
	for _, item := range feed.Items {
		episode := RSSEpisode{
			GUID:        extractGUID(item),
			Title:       strings.TrimSpace(item.Title),
			Description: strings.TrimSpace(item.Description),
			Link:        strings.TrimSpace(item.Link),
			PubDate:     s.formatDate(item.PublishedParsed),
			Duration:    s.extractDuration(item),
			AudioURL:    s.getAudioURL(item),
			Image:       s.getEpisodeImage(item, channel.Image),
		}
		episodes = append(episodes, episode)
	}

	return &RSSData{
		Channel:  channel,
		Episodes: episodes,
	}
}

func (s *RSSService) getFeedImage(feed *gofeed.Feed) string {
	if feed.Image != nil && feed.Image.URL != "" {
		return strings.TrimSpace(feed.Image.URL)
	}
	if feed.ITunesExt != nil && feed.ITunesExt.Image != "" {
		return strings.TrimSpace(feed.ITunesExt.Image)
	}
	return ""
}

func (s *RSSService) getEpisodeImage(item *gofeed.Item, defaultImage string) string {
	if item.ITunesExt != nil && item.ITunesExt.Image != "" {
		return strings.TrimSpace(item.ITunesExt.Image)
	}
	return defaultImage
}

func (s *RSSService) getAudioURL(item *gofeed.Item) string {
	for _, enclosure := range item.Enclosures {
		if strings.HasPrefix(enclosure.Type, "audio/") {
			return strings.TrimSpace(enclosure.URL)
		}
	}
	if len(item.Enclosures) > 0 {
		return strings.TrimSpace(item.Enclosures[0].URL)
	}
	return ""
}

func (s *RSSService) extractDuration(item *gofeed.Item) string {
	if item.ITunesExt != nil && item.ITunesExt.Duration != "" {
		return formatDuration(item.ITunesExt.Duration)
	}
	return ""
}

func (s *RSSService) formatDate(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format(time.RFC3339)
}

// extractGUID extracts a unique identifier from an RSS item.
func extractGUID(item *gofeed.Item) string {
	// 1. Use <guid> tag
	if item.GUID != "" {
		return normalizeGUID(item.GUID)
	}

	// 2. Use <link> as fallback
	if item.Link != "" {
		return normalizeGUID(item.Link)
	}

	// 3. Hash of title + pubDate
	if item.Title != "" && item.PublishedParsed != nil {
		hash := sha256.Sum256([]byte(
			item.Title + item.PublishedParsed.Format(time.RFC3339),
		))
		return hex.EncodeToString(hash[:16])
	}

	// 4. Hash of title only
	if item.Title != "" {
		hash := sha256.Sum256([]byte(item.Title))
		return hex.EncodeToString(hash[:16])
	}

	return ""
}

// normalizeGUID cleans up GUID strings.
func normalizeGUID(guid string) string {
	guid = strings.TrimSpace(guid)
	guid = strings.ReplaceAll(guid, "\n", "")
	guid = strings.ReplaceAll(guid, "\r", "")
	guid = strings.ReplaceAll(guid, "\t", " ")
	return guid
}

// formatDuration formats duration strings.
func formatDuration(duration string) string {
	if duration == "" {
		return ""
	}

	// Already in HH:MM:SS format
	if matched, _ := regexp.MatchString(`^\d{1,2}:\d{2}:\d{2}$`, duration); matched {
		return duration
	}

	// Already in MM:SS format
	if matched, _ := regexp.MatchString(`^\d{1,2}:\d{2}$`, duration); matched {
		return duration
	}

	// Parse as seconds
	if seconds, err := strconv.Atoi(duration); err == nil {
		hours := seconds / 3600
		minutes := (seconds % 3600) / 60
		secs := seconds % 60

		if hours > 0 {
			return fmt.Sprintf("%d:%02d:%02d", hours, minutes, secs)
		}
		return fmt.Sprintf("%d:%02d", minutes, secs)
	}

	return duration
}

// detectContentType detects if the feed is a podcast or blog.
func detectContentType(feed *gofeed.Feed) string {
	for _, item := range feed.Items {
		for _, enc := range item.Enclosures {
			if strings.HasPrefix(enc.Type, "audio/") {
				return "podcast"
			}
		}
	}
	return "blog"
}
