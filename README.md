# dmr-plugin-rsshub

External plugin for DMR that provides RSS/RSSHub subscription management.

## Features

- Subscribe to RSS feeds (podcasts, blogs, news)
- Automatic content type detection (podcast vs blog)
- Incremental update checking with GUID tracking
- JSON-based subscription storage
- Cron-friendly update checking
- Browse episodes without updating state

## Installation

1. Build the plugin:
```bash
make build
```

2. Configure in DMR's `config.yaml`:
```yaml
plugins:
  - name: rsshub
    type: external
    path: /path/to/dmr-plugin-rsshub/dmr-plugin-rsshub
    config:
      base_url: "https://rsshub.app"  # Optional RSSHub server
      subscriptions_file: "~/.dmr/rsshub_subscriptions.json"
```

## Configuration

- `base_url`: RSSHub server address (optional). If set, relative URLs will be resolved against this base.
- `subscriptions_file`: Path to JSON file storing subscriptions. Supports `~` expansion and relative paths.
- `timeout`: HTTP request timeout (default: 30s)
- `cache_ttl`: RSS content cache TTL (default: 5m)

## Tools

### rssSubscribe

Subscribe to an RSS feed.

```json
{
  "url": "https://example.com/feed.xml",
  "name": "My Podcast"  // Optional, auto-extracted if not provided
}
```

### rssUnsubscribe

Unsubscribe from a feed.

```json
{
  "id": "my-podcast-1234567890"
}
```

### rssListSubscriptions

List all subscriptions.

```json
{
  "enabled_only": false  // Optional, default false
}
```

### rssCheckUpdates

Check for new content since last check. Updates `last_guid` for each subscription.

```json
{
  "id": "my-podcast-1234567890",  // Optional, checks all enabled if not provided
  "limit": 5  // Optional, max new items per subscription
}
```

### rssGetEpisodes

Browse latest episodes without updating state.

```json
{
  "id": "my-podcast-1234567890",
  "limit": 10  // Optional, default 10
}
```

## Usage with Cron

Set up a cron job to check for updates:

```bash
# Check every hour at minute 7
7 * * * * dmr chat --tape rsshub-updates "Check RSS updates using rssCheckUpdates tool"
```

## Development

See [docs/issues/](docs/issues/) for design documentation:
- [design-overview.md](docs/issues/design-overview.md) - Architecture and design decisions
- [check-updates-logic.md](docs/issues/check-updates-logic.md) - Update checking algorithm
- [implementation-plan.md](docs/issues/implementation-plan.md) - Implementation details

## License

MIT
