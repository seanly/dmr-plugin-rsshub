# Integration Guide

This document explains how to integrate dmr-plugin-rsshub with DMR.

## Plugin Architecture

dmr-plugin-rsshub is an **external plugin** that communicates with DMR via go-plugin RPC. It runs as a separate process and exposes tools through the DMR plugin interface.

## Installation Steps

### 1. Build the Plugin

```bash
cd /path/to/dmr-plugin-rsshub
make build
```

This creates the binary at `dmr-plugin-rsshub` in the project root.

### 2. Configure DMR

Add the plugin to your DMR `config.yaml`:

```yaml
plugins:
  - name: rsshub
    type: external
    path: /absolute/path/to/dmr-plugin-rsshub/dmr-plugin-rsshub
    config:
      base_url: "https://rsshub.app"
      subscriptions_file: "~/.dmr/rsshub_subscriptions.json"
      timeout: "30s"
      cache_ttl: "5m"
```

**Important**: Use absolute paths for the `path` field.

### 3. Verify Installation

Start DMR and check that the plugin loads:

```bash
dmr serve service
```

Check logs for:
```
[dmr-plugin-rsshub] rsshub: init base_url="https://rsshub.app" subscriptions_file="/Users/you/.dmr/rsshub_subscriptions.json"
[dmr-plugin-rsshub] rsshub: initialized with 0 subscriptions
```

### 4. Test the Plugin

Use DMR chat to test the tools:

```bash
dmr chat "List my RSS subscriptions using rssListSubscriptions"
```

## Configuration Options

### base_url (optional)

RSSHub server address. If set, relative URLs in `rssSubscribe` will be resolved against this base.

Example:
```yaml
base_url: "https://rsshub.app"
```

Then you can subscribe with relative paths:
```bash
dmr chat "Subscribe to /xiaoyuzhou/podcast/6021f949a789a3e7e2a3c3c3 using rssSubscribe"
```

### subscriptions_file (required)

Path to JSON file storing subscriptions. Supports:
- Absolute paths: `/Users/you/.dmr/rsshub.json`
- Home expansion: `~/.dmr/rsshub.json`
- Relative paths: `rsshub.json` (relative to config file directory)

### timeout (optional)

HTTP request timeout for fetching RSS feeds. Default: `30s`

### cache_ttl (optional)

Cache TTL for RSS content (not currently used, reserved for future caching). Default: `5m`

## Usage Examples

### Subscribe to a Podcast

```bash
dmr chat "Subscribe to https://feeds.example.com/podcast.xml using rssSubscribe with name 'My Favorite Podcast'"
```

### Check for Updates

```bash
dmr chat "Check for new episodes using rssCheckUpdates"
```

### Browse Episodes

```bash
dmr chat "Show me the latest 5 episodes from subscription 'my-favorite-podcast-1234567890' using rssGetEpisodes"
```

### Automated Updates with Cron

Create a cron job to check for updates:

```bash
# Check every hour at minute 7
7 * * * * dmr chat --tape rsshub-updates "Check RSS updates using rssCheckUpdates and summarize new content"
```

## Troubleshooting

### Plugin Not Loading

Check:
1. Binary path is absolute in config
2. Binary has execute permissions: `chmod +x bin/dmr-plugin-rsshub`
3. DMR logs for error messages

### Subscriptions File Not Found

The plugin will create the file and parent directories automatically on first subscription. If you see errors:
1. Check file path is valid
2. Check directory permissions
3. Use absolute path or `~` expansion

### RSS Feed Parse Errors

Common issues:
1. Invalid RSS/Atom feed format
2. Network timeout (increase `timeout` in config)
3. Server blocking requests (RSS feed requires authentication)

Check DMR logs for detailed error messages.

## Development

### Building from Source

```bash
go build -o bin/dmr-plugin-rsshub .
```

### Running Tests

```bash
go test ./...
```

### Plugin Interface

The plugin implements `proto.DMRPluginInterface`:
- `Init`: Initialize plugin with config
- `Shutdown`: Clean shutdown
- `ProvideTools`: Return tool definitions
- `CallTool`: Execute tool calls

See [external_plugin.go](../../external_plugin.go) for implementation details.
