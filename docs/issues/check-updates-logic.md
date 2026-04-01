# RSS 更新检查逻辑详解

## RSS Feed 结构特点

RSS feed 通常按**时间倒序**排列，最新内容在最前面：

```xml
<rss>
  <channel>
    <title>硅谷早知道</title>
    <item>
      <guid>episode-123</guid>  <!-- 最新 -->
      <title>EP123: AI 的下一个十年</title>
      <pubDate>2026-04-01T08:00:00Z</pubDate>
      <enclosure url="https://audio.mp3" type="audio/mpeg"/>
    </item>
    <item>
      <guid>episode-122</guid>  <!-- 次新 -->
      <title>EP122: ...</title>
    </item>
    <item>
      <guid>episode-121</guid>  <!-- 更早 -->
    </item>
  </channel>
</rss>
```

## 核心数据结构

```go
type Subscription struct {
    ID        string    `json:"id"`
    Name      string    `json:"name"`
    URL       string    `json:"url"`
    Type      string    `json:"type"`      // podcast/blog/news
    LastGUID  string    `json:"last_guid"` // 上次检查时的最新 GUID
    LastCheck time.Time `json:"last_check"`
    Enabled   bool      `json:"enabled"`
    Metadata  struct {
        ChannelTitle       string `json:"channel_title"`
        ChannelImage       string `json:"channel_image"`
        ChannelDescription string `json:"channel_description"`
    } `json:"metadata"`
}

type NewItem struct {
    GUID        string    `json:"guid"`
    Title       string    `json:"title"`
    Description string    `json:"description"`
    Link        string    `json:"link"`
    AudioURL    string    `json:"audio_url,omitempty"`
    PubDate     time.Time `json:"pub_date"`
    Duration    string    `json:"duration,omitempty"`
}
```

## 检查逻辑流程

### 1. 基本流程

```go
func (p *Plugin) checkSubscriptionUpdates(sub *Subscription, limit int) ([]NewItem, error) {
    // 1. 解析 RSS
    feed, err := p.rssService.ParseRSS(p.resolveURL(sub.URL))
    if err != nil {
        return nil, fmt.Errorf("parse RSS: %w", err)
    }
    
    // 2. 收集新内容
    var newItems []NewItem
    foundLastGUID := false
    
    for _, episode := range feed.Episodes {
        // 首次检查：只返回最新一条
        if sub.LastGUID == "" {
            if len(newItems) == 0 {
                newItems = append(newItems, convertToNewItem(episode))
            }
            break
        }
        
        // 遇到上次记录的 GUID，停止
        if episode.GUID == sub.LastGUID {
            foundLastGUID = true
            break
        }
        
        // 收集新内容
        newItems = append(newItems, convertToNewItem(episode))
        
        // 限制返回数量
        if limit > 0 && len(newItems) >= limit {
            break
        }
    }
    
    // 3. 更新订阅状态
    if len(feed.Episodes) > 0 {
        sub.LastGUID = feed.Episodes[0].GUID
        sub.LastCheck = time.Now()
    }
    
    // 4. 处理 GUID 未找到的情况
    if !foundLastGUID && sub.LastGUID != "" && len(newItems) > 0 {
        log.Printf("WARNING: subscription %s last_guid not found, may have duplicates", sub.ID)
        // 限制返回数量，避免推送大量旧内容
        if len(newItems) > 3 {
            newItems = newItems[:3]
        }
    }
    
    return newItems, nil
}
```

### 2. 关键场景处理

#### 场景 1：首次检查（冷启动）

```
订阅状态：last_guid = ""
RSS 内容：[e123, e122, e121, ..., e1]（共 100 条）

问题：如果返回所有历史内容，会推送 100 条

解决方案：
- 只返回最新 1 条：newItems = [e123]
- 更新 last_guid = "e123"
- 下次检查从 e123 开始增量更新
```

#### 场景 2：正常增量更新

```
订阅状态：last_guid = "e120"
RSS 内容：[e123, e122, e121, e120, e119, ...]

检查过程：
1. 遍历 e123 → 新内容，加入 newItems
2. 遍历 e122 → 新内容，加入 newItems
3. 遍历 e121 → 新内容，加入 newItems
4. 遍历 e120 → 找到 last_guid，停止
5. 返回：[e123, e122, e121]
6. 更新：last_guid = "e123"
```

#### 场景 3：没有新内容

```
订阅状态：last_guid = "e123"
RSS 内容：[e123, e122, e121, ...]

检查过程：
1. 遍历 e123 → 等于 last_guid，停止
2. 返回：[]（空列表）
3. 不更新 last_guid
```

#### 场景 4：GUID 未找到（异常）

```
订阅状态：last_guid = "e100"
RSS 内容：[e123, e122, e121]（只保留最新 20 条）

可能原因：
- RSS 源删除了旧内容
- RSS 源更换了 GUID 生成规则
- last_guid 记录错误

检查过程：
1. 遍历所有内容，都没找到 e100
2. foundLastGUID = false
3. 返回：[e123, e122, e121]（可能重复推送）
4. 限制返回数量为 3 条，减少重复
5. 记录警告日志
6. 更新：last_guid = "e123"
```

## GUID 处理

### 1. GUID 提取优先级

```go
func extractGUID(item *gofeed.Item) string {
    // 1. 优先使用 <guid> 标签
    if item.GUID != "" {
        return normalizeGUID(item.GUID)
    }
    
    // 2. 使用 <link> 作为备选
    if item.Link != "" {
        return normalizeGUID(item.Link)
    }
    
    // 3. 使用标题 + 发布时间的哈希
    if item.Title != "" && item.PublishedParsed != nil {
        hash := sha256.Sum256([]byte(
            item.Title + item.PublishedParsed.Format(time.RFC3339),
        ))
        return hex.EncodeToString(hash[:16])
    }
    
    // 4. 最后使用标题哈希
    if item.Title != "" {
        hash := sha256.Sum256([]byte(item.Title))
        return hex.EncodeToString(hash[:16])
    }
    
    return ""
}
```

### 2. GUID 规范化

```go
func normalizeGUID(guid string) string {
    guid = strings.TrimSpace(guid)
    guid = strings.ReplaceAll(guid, "\n", "")
    guid = strings.ReplaceAll(guid, "\r", "")
    guid = strings.ReplaceAll(guid, "\t", " ")
    return guid
}
```

## 内容顺序

RSS 是倒序（新→旧），返回时保持倒序：

```
返回：[e123, e122, e121]
推送时用户看到：
  - EP123: AI 的下一个十年（最新）
  - EP122: ...
  - EP121: ...
```

如果需要正序，可以反转：

```go
func reverseItems(items []NewItem) []NewItem {
    for i, j := 0, len(items)-1; i < j; i, j = i+1, j-1 {
        items[i], items[j] = items[j], items[i]
    }
    return items
}
```

## 性能优化

### 1. 并发检查多个订阅

```go
func (p *Plugin) checkAllSubscriptions(subs []*Subscription, limit int) []UpdateResult {
    var wg sync.WaitGroup
    results := make(chan UpdateResult, len(subs))
    
    for _, sub := range subs {
        wg.Add(1)
        go func(s *Subscription) {
            defer wg.Done()
            items, err := p.checkSubscriptionUpdates(s, limit)
            results <- UpdateResult{
                Subscription: s,
                NewItems:     items,
                Error:        err,
            }
        }(sub)
    }
    
    go func() {
        wg.Wait()
        close(results)
    }()
    
    var allResults []UpdateResult
    for r := range results {
        allResults = append(allResults, r)
    }
    return allResults
}
```

### 2. RSS 缓存

```go
type rssCache struct {
    mu    sync.RWMutex
    cache map[string]*cachedFeed
}

type cachedFeed struct {
    feed      *models.RSSData
    fetchedAt time.Time
}

func (c *rssCache) get(url string, ttl time.Duration) *models.RSSData {
    c.mu.RLock()
    defer c.mu.RUnlock()
    
    if cached, ok := c.cache[url]; ok {
        if time.Since(cached.fetchedAt) < ttl {
            return cached.feed
        }
    }
    return nil
}

func (c *rssCache) set(url string, feed *models.RSSData) {
    c.mu.Lock()
    defer c.mu.Unlock()
    c.cache[url] = &cachedFeed{
        feed:      feed,
        fetchedAt: time.Now(),
    }
}
```

## 测试用例

```go
func TestCheckUpdates(t *testing.T) {
    tests := []struct {
        name      string
        lastGUID  string
        feedItems []string  // GUID 列表（倒序）
        wantNew   []string  // 期望的新 GUID
    }{
        {
            name:      "首次检查",
            lastGUID:  "",
            feedItems: []string{"e3", "e2", "e1"},
            wantNew:   []string{"e3"},
        },
        {
            name:      "有一条新内容",
            lastGUID:  "e2",
            feedItems: []string{"e3", "e2", "e1"},
            wantNew:   []string{"e3"},
        },
        {
            name:      "有三条新内容",
            lastGUID:  "e1",
            feedItems: []string{"e4", "e3", "e2", "e1"},
            wantNew:   []string{"e4", "e3", "e2"},
        },
        {
            name:      "没有新内容",
            lastGUID:  "e3",
            feedItems: []string{"e3", "e2", "e1"},
            wantNew:   []string{},
        },
        {
            name:      "last_guid 未找到",
            lastGUID:  "e0",
            feedItems: []string{"e3", "e2", "e1"},
            wantNew:   []string{"e3", "e2", "e1"},
        },
        {
            name:      "限制返回数量",
            lastGUID:  "e1",
            feedItems: []string{"e10", "e9", "e8", "e7", "e6", "e5", "e4", "e3", "e2", "e1"},
            wantNew:   []string{"e10", "e9", "e8", "e7", "e6"}, // limit=5
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // 测试实现...
        })
    }
}
```

## 边界情况总结

| 场景 | last_guid | RSS 内容 | 返回结果 | 处理策略 |
|------|-----------|----------|----------|----------|
| 首次检查 | "" | [e3, e2, e1] | [e3] | 只返回最新 1 条 |
| 正常更新 | e1 | [e3, e2, e1] | [e3, e2] | 遍历到 e1 停止 |
| 无新内容 | e3 | [e3, e2, e1] | [] | 第一条就匹配 |
| GUID 丢失 | e0 | [e3, e2, e1] | [e3, e2, e3] | 限制返回 3 条 |
| 空 feed | e1 | [] | [] | 不更新 last_guid |
| 大量新内容 | e1 | [e20, ..., e1] | [e20, ..., e11] | 限制 limit=10 |
