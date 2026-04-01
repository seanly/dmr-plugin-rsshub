package main

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/seanly/dmr/pkg/plugin/proto"
)

// ExternalPlugin implements proto.DMRPluginInterface for external plugin.
type ExternalPlugin struct {
	mu         sync.Mutex
	cfg        Config
	storage    *Storage
	rssService *RSSService
	hostClient any
}

// NewExternalPlugin creates a new external plugin instance.
func NewExternalPlugin() *ExternalPlugin {
	return &ExternalPlugin{}
}

func (p *ExternalPlugin) SetHostClient(client any) {
	p.hostClient = client
}

func (p *ExternalPlugin) Init(req *proto.InitRequest, resp *proto.InitResponse) error {
	var config map[string]any
	if req.ConfigJSON != "" {
		if err := json.Unmarshal([]byte(req.ConfigJSON), &config); err != nil {
			return fmt.Errorf("unmarshal config: %w", err)
		}
	}

	cfg, err := parseConfig(config)
	if err != nil {
		return err
	}
	p.cfg = cfg

	// Resolve subscriptions file path
	subFile, err := cfg.resolveSubscriptionsFile()
	if err != nil {
		return err
	}

	log.Printf("rsshub: init base_url=%q subscriptions_file=%q", cfg.BaseURL, subFile)

	// Initialize storage
	storage, err := NewStorage(subFile)
	if err != nil {
		return err
	}
	p.storage = storage

	// Initialize RSS service
	p.rssService = NewRSSService(cfg.timeout())

	log.Printf("rsshub: initialized with %d subscriptions", len(storage.List()))

	return nil
}

func (p *ExternalPlugin) Shutdown(req *proto.ShutdownRequest, resp *proto.ShutdownResponse) error {
	log.Printf("rsshub: shutting down")
	return nil
}

func (p *ExternalPlugin) RequestApproval(req *proto.ApprovalRequest, resp *proto.ApprovalResult) error {
	return fmt.Errorf("not implemented")
}

func (p *ExternalPlugin) RequestBatchApproval(req *proto.BatchApprovalRequest, resp *proto.BatchApprovalResult) error {
	return fmt.Errorf("not implemented")
}

func (p *ExternalPlugin) ProvideTools(req *proto.ProvideToolsRequest, resp *proto.ProvideToolsResponse) error {
	resp.Tools = []proto.ToolDef{
		p.rssSubscribeToolDef(),
		p.rssUnsubscribeToolDef(),
		p.rssListSubscriptionsToolDef(),
		p.rssCheckUpdatesToolDef(),
		p.rssGetEpisodesToolDef(),
	}
	return nil
}

func (p *ExternalPlugin) CallTool(req *proto.CallToolRequest, resp *proto.CallToolResponse) error {
	var args map[string]any
	if req.ArgsJSON != "" {
		if err := json.Unmarshal([]byte(req.ArgsJSON), &args); err != nil {
			resp.Error = fmt.Sprintf("unmarshal args: %v", err)
			return nil
		}
	}

	var result any
	var err error

	switch req.Name {
	case "rssSubscribe":
		result, err = p.execSubscribeExt(args)
	case "rssUnsubscribe":
		result, err = p.execUnsubscribeExt(args)
	case "rssListSubscriptions":
		result, err = p.execListSubscriptionsExt(args)
	case "rssCheckUpdates":
		result, err = p.execCheckUpdatesExt(args)
	case "rssGetEpisodes":
		result, err = p.execGetEpisodesExt(args)
	default:
		resp.Error = fmt.Sprintf("unknown tool: %s", req.Name)
		return nil
	}

	if err != nil {
		resp.Error = err.Error()
		return nil
	}

	resultJSON, err := json.Marshal(result)
	if err != nil {
		resp.Error = fmt.Sprintf("marshal result: %v", err)
		return nil
	}

	resp.ResultJSON = string(resultJSON)
	return nil
}

// Tool definitions

func (p *ExternalPlugin) rssSubscribeToolDef() proto.ToolDef {
	params := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"url": map[string]any{
				"type":        "string",
				"description": "RSS feed URL (full URL or relative path if base_url is configured)",
			},
			"name": map[string]any{
				"type":        "string",
				"description": "Subscription name (optional, auto-extracted from RSS if not provided)",
			},
		},
		"required": []string{"url"},
	}
	paramsJSON, _ := json.Marshal(params)

	return proto.ToolDef{
		Name:           "rssSubscribe",
		Description:    "Subscribe to an RSS feed (podcast, blog, news). Automatically parses the feed and saves channel information. For Xiaoyuzhou podcasts, use RSSHub path: /xiaoyuzhou/podcast/{podcast_id} (e.g., /xiaoyuzhou/podcast/5e74b52c418a84a046ecaceb for 硅谷早知道).",
		ParametersJSON: string(paramsJSON),
	}
}

func (p *ExternalPlugin) rssUnsubscribeToolDef() proto.ToolDef {
	params := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"id": map[string]any{
				"type":        "string",
				"description": "Subscription ID",
			},
		},
		"required": []string{"id"},
	}
	paramsJSON, _ := json.Marshal(params)

	return proto.ToolDef{
		Name:           "rssUnsubscribe",
		Description:    "Unsubscribe from an RSS feed by ID.",
		ParametersJSON: string(paramsJSON),
	}
}

func (p *ExternalPlugin) rssListSubscriptionsToolDef() proto.ToolDef {
	params := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"enabled_only": map[string]any{
				"type":        "boolean",
				"description": "If true, only return enabled subscriptions (default: false)",
			},
		},
	}
	paramsJSON, _ := json.Marshal(params)

	return proto.ToolDef{
		Name:           "rssListSubscriptions",
		Description:    "List all RSS subscriptions.",
		ParametersJSON: string(paramsJSON),
	}
}

func (p *ExternalPlugin) rssCheckUpdatesToolDef() proto.ToolDef {
	params := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"id": map[string]any{
				"type":        "string",
				"description": "Subscription ID (optional, checks all enabled subscriptions if not provided)",
			},
			"limit": map[string]any{
				"type":        "integer",
				"description": "Maximum new items per subscription (default: 5)",
			},
		},
	}
	paramsJSON, _ := json.Marshal(params)

	return proto.ToolDef{
		Name:           "rssCheckUpdates",
		Description:    "Check RSS subscriptions for new content since last check. Returns new items and updates last_guid. Designed to be called by cron jobs.",
		ParametersJSON: string(paramsJSON),
	}
}

func (p *ExternalPlugin) rssGetEpisodesToolDef() proto.ToolDef {
	params := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"id": map[string]any{
				"type":        "string",
				"description": "Subscription ID",
			},
			"limit": map[string]any{
				"type":        "integer",
				"description": "Number of items to return (default: 10)",
			},
		},
		"required": []string{"id"},
	}
	paramsJSON, _ := json.Marshal(params)

	return proto.ToolDef{
		Name:           "rssGetEpisodes",
		Description:    "Get latest episodes/articles from a subscription without updating last_guid. Use for browsing content.",
		ParametersJSON: string(paramsJSON),
	}
}

// Tool execution functions

func (p *ExternalPlugin) execSubscribeExt(args map[string]any) (any, error) {
	url, ok := args["url"].(string)
	if !ok || strings.TrimSpace(url) == "" {
		return nil, fmt.Errorf("url is required")
	}

	name := ""
	if v, ok := args["name"].(string); ok {
		name = strings.TrimSpace(v)
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	// Parse RSS to get channel info
	rssData, err := p.rssService.ParseRSS(p.resolveURL(url))
	if err != nil {
		return nil, fmt.Errorf("parse RSS: %w", err)
	}

	// Use channel title if name not provided
	if name == "" {
		name = rssData.Channel.Title
	}

	// Generate ID
	id := generateID(name)

	// Detect content type
	contentType := "blog"
	for _, ep := range rssData.Episodes {
		if ep.AudioURL != "" {
			contentType = "podcast"
			break
		}
	}

	// Create subscription
	sub := &Subscription{
		ID:      id,
		Name:    name,
		URL:     url,
		Type:    contentType,
		Enabled: true,
	}
	sub.Metadata.ChannelTitle = rssData.Channel.Title
	sub.Metadata.ChannelImage = rssData.Channel.Image
	sub.Metadata.ChannelDescription = rssData.Channel.Description

	// Set initial last_guid to latest episode (avoid flooding on first check)
	if len(rssData.Episodes) > 0 {
		sub.LastGUID = rssData.Episodes[0].GUID
	}

	if err := p.storage.Add(sub); err != nil {
		return nil, err
	}

	log.Printf("rsshub: subscribed to %q (id=%s, type=%s)", name, id, contentType)

	return map[string]any{
		"id":      sub.ID,
		"name":    sub.Name,
		"type":    sub.Type,
		"channel": rssData.Channel,
	}, nil
}

func (p *ExternalPlugin) execUnsubscribeExt(args map[string]any) (any, error) {
	id, ok := args["id"].(string)
	if !ok || strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("id is required")
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	if err := p.storage.Delete(id); err != nil {
		return nil, err
	}

	log.Printf("rsshub: unsubscribed %s", id)

	return map[string]any{
		"ok": true,
		"id": id,
	}, nil
}

func (p *ExternalPlugin) execListSubscriptionsExt(args map[string]any) (any, error) {
	enabledOnly := false
	if v, ok := args["enabled_only"].(bool); ok {
		enabledOnly = v
	}

	subs := p.storage.List()

	if enabledOnly {
		var filtered []*Subscription
		for _, sub := range subs {
			if sub.Enabled {
				filtered = append(filtered, sub)
			}
		}
		subs = filtered
	}

	return map[string]any{
		"subscriptions": subs,
		"count":         len(subs),
	}, nil
}

func (p *ExternalPlugin) execCheckUpdatesExt(args map[string]any) (any, error) {
	id := ""
	if v, ok := args["id"].(string); ok {
		id = strings.TrimSpace(v)
	}

	limit := 5
	if v, ok := args["limit"].(float64); ok {
		limit = int(v)
	}

	var toCheck []*Subscription

	if id != "" {
		sub := p.storage.Get(id)
		if sub == nil {
			return nil, fmt.Errorf("subscription %q not found", id)
		}
		toCheck = []*Subscription{sub}
	} else {
		// Check all enabled subscriptions
		for _, sub := range p.storage.List() {
			if sub.Enabled {
				toCheck = append(toCheck, sub)
			}
		}
	}

	var updates []UpdateResult
	totalNew := 0

	for _, sub := range toCheck {
		newItems, err := p.checkSubscriptionUpdates(sub, limit)
		if err != nil {
			log.Printf("rsshub: check subscription %s error: %v", sub.ID, err)
			updates = append(updates, UpdateResult{
				SubscriptionID:   sub.ID,
				SubscriptionName: sub.Name,
				Error:            err.Error(),
			})
			continue
		}

		if len(newItems) > 0 {
			updates = append(updates, UpdateResult{
				SubscriptionID:   sub.ID,
				SubscriptionName: sub.Name,
				NewItems:         newItems,
			})
			totalNew += len(newItems)

			// Update subscription in storage
			if err := p.storage.Update(sub); err != nil {
				log.Printf("rsshub: update subscription %s error: %v", sub.ID, err)
			}
		}
	}

	return map[string]any{
		"updates":         updates,
		"total_new_items": totalNew,
		"checked_count":   len(toCheck),
	}, nil
}

func (p *ExternalPlugin) execGetEpisodesExt(args map[string]any) (any, error) {
	id, ok := args["id"].(string)
	if !ok || strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("id is required")
	}

	limit := 10
	if v, ok := args["limit"].(float64); ok {
		limit = int(v)
	}

	sub := p.storage.Get(id)
	if sub == nil {
		return nil, fmt.Errorf("subscription %q not found", id)
	}

	rssData, err := p.rssService.ParseRSS(p.resolveURL(sub.URL))
	if err != nil {
		return nil, fmt.Errorf("parse RSS: %w", err)
	}

	episodes := rssData.Episodes
	if limit > 0 && len(episodes) > limit {
		episodes = episodes[:limit]
	}

	items := make([]NewItem, len(episodes))
	for i, ep := range episodes {
		items[i] = episodeToNewItem(ep)
	}

	return map[string]any{
		"channel": rssData.Channel,
		"items":   items,
		"count":   len(items),
	}, nil
}

// Helper functions

func (p *ExternalPlugin) resolveURL(url string) string {
	url = strings.TrimSpace(url)
	if strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://") {
		return url
	}
	baseURL := strings.TrimSuffix(strings.TrimSpace(p.cfg.BaseURL), "/")
	if baseURL == "" {
		return url
	}
	return baseURL + "/" + strings.TrimPrefix(url, "/")
}

func (p *ExternalPlugin) checkSubscriptionUpdates(sub *Subscription, limit int) ([]NewItem, error) {
	rssData, err := p.rssService.ParseRSS(p.resolveURL(sub.URL))
	if err != nil {
		return nil, err
	}

	var newItems []NewItem
	foundLastGUID := false

	for _, episode := range rssData.Episodes {
		// First check: only return the latest item
		if sub.LastGUID == "" {
			if len(newItems) == 0 {
				newItems = append(newItems, episodeToNewItem(episode))
			}
			break
		}

		// Found the last known GUID, stop
		if episode.GUID == sub.LastGUID {
			foundLastGUID = true
			break
		}

		// Collect new item
		newItems = append(newItems, episodeToNewItem(episode))

		// Limit
		if limit > 0 && len(newItems) >= limit {
			break
		}
	}

	// GUID not found: limit to 3 items to avoid flooding
	if !foundLastGUID && sub.LastGUID != "" && len(newItems) > 3 {
		log.Printf("rsshub: subscription %s last_guid not found, limiting to 3 items", sub.ID)
		newItems = newItems[:3]
	}

	// Update subscription state
	if len(rssData.Episodes) > 0 {
		sub.LastGUID = rssData.Episodes[0].GUID
		sub.LastCheck = rssData.Channel.parsedLastBuildDate()
		// Update metadata
		sub.Metadata.ChannelTitle = rssData.Channel.Title
		sub.Metadata.ChannelImage = rssData.Channel.Image
		sub.Metadata.ChannelDescription = rssData.Channel.Description
	}

	return newItems, nil
}

func generateID(name string) string {
	// Simple ID generation: lowercase, replace spaces with hyphens
	id := strings.ToLower(name)
	id = strings.ReplaceAll(id, " ", "-")
	id = strings.ReplaceAll(id, "_", "-")
	// Add timestamp suffix to ensure uniqueness
	id = fmt.Sprintf("%s-%d", id, time.Now().Unix())
	return id
}

func episodeToNewItem(ep RSSEpisode) NewItem {
	return NewItem{
		GUID:        ep.GUID,
		Title:       ep.Title,
		Description: ep.Description,
		Link:        ep.Link,
		AudioURL:    ep.AudioURL,
		PubDate:     parseTime(ep.PubDate),
		Duration:    ep.Duration,
		Image:       ep.Image,
	}
}

func parseTime(s string) time.Time {
	t, _ := time.Parse(time.RFC3339, s)
	return t
}

func (c *RSSChannel) parsedLastBuildDate() time.Time {
	t, _ := time.Parse(time.RFC3339, c.LastBuildDate)
	return t
}

