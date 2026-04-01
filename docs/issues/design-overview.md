# dmr-plugin-rsshub 设计方案

## 概述

dmr-plugin-rsshub 是一个 DMR 插件，用于订阅和检查 RSS 源的更新。支持播客、博客、新闻等各类 RSS 内容。

## 核心特性

1. **订阅管理**：添加、删除、列出 RSS 订阅
2. **增量检查**：基于 GUID 的去重机制，只返回新内容
3. **类型检测**：自动识别播客（有音频）或博客内容
4. **Cron 集成**：配合 dmr-plugin-cron 实现定时检查
5. **灵活推送**：由 Agent 决定如何处理新内容（飞书、邮件等）

## 架构设计

### 1. 配置结构

```yaml
plugins:
  - name: rsshub
    path: ./dmr-plugin-rsshub
    config:
      # RSSHub 服务器地址（可选）
      base_url: "https://rsshub.opsbox.dev"
      
      # 订阅列表存储路径
      subscriptions_file: "~/.dmr/rsshub_subscriptions.json"
      
      # HTTP 请求超时
      timeout: "30s"
      
      # RSS 缓存 TTL（避免频繁请求）
      cache_ttl: "5m"
```

### 2. 订阅数据结构

```json
{
  "subscriptions": [
    {
      "id": "sub-001",
      "name": "硅谷早知道",
      "url": "https://rsshub.opsbox.dev/xiaoyuzhou/podcast/5e74b52c418a84a046ecaceb",
      "type": "podcast",
      "last_guid": "episode-guid-123",
      "last_check": "2026-04-01T10:00:00Z",
      "enabled": true,
      "metadata": {
        "channel_title": "What's Next｜科技早知道",
        "channel_image": "https://...",
        "channel_description": "..."
      }
    }
  ]
}
```

### 3. 工具接口

#### 3.1 rssSubscribe
添加新订阅，自动解析 RSS 并保存频道信息。

#### 3.2 rssUnsubscribe
删除订阅。

#### 3.3 rssListSubscriptions
列出所有订阅，支持过滤启用/禁用状态。

#### 3.4 rssCheckUpdates（核心）
检查订阅更新，返回自上次检查以来的新内容。

#### 3.5 rssGetEpisodes
获取订阅的最新单集列表（不更新 last_guid）。

## 工作流程

### 用户添加订阅
```
用户: 订阅小宇宙的硅谷早知道
  ↓
Agent: rssSubscribe(url="...")
  ↓
插件: 解析 RSS → 保存订阅 → 返回频道信息
```

### 用户设置定时检查
```
用户: 每天早上 9 点检查 RSS 更新
  ↓
Agent: cronAdd(schedule="0 9 * * *", prompt="检查 RSS 更新并推送")
```

### Cron 触发检查
```
每天 9:00
  ↓
Cron: 触发 RunAgent
  ↓
Agent: rssCheckUpdates()
  ↓
插件: 返回新内容列表
  ↓
Agent: 整理 → feishuSendText 推送
```

## 技术选型

- **RSS 解析**：github.com/mmcdole/gofeed（支持 RSS/Atom/JSON Feed）
- **存储**：JSON 文件（简单、可读、易备份）
- **HTTP 客户端**：标准库 net/http
- **插件框架**：github.com/seanly/dmr/pkg/plugin

## 参考实现

- nookcast/internal/services/rss.go：RSS 解析逻辑
- dmr-plugin-feishu：插件架构参考
- dmr-plugin-cron：定时任务集成

## 文档结构

- design-overview.md：本文档，总体设计
- check-updates-logic.md：检查更新的详细逻辑
- implementation-plan.md：实现计划和任务分解
