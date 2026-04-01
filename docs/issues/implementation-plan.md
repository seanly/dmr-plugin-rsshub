# dmr-plugin-rsshub 实现计划

## 项目结构

```
dmr-plugin-rsshub/
├── main.go                 # 插件入口
├── plugin.go               # 插件主逻辑
├── config.go               # 配置解析
├── subscription.go         # 订阅管理
├── rss_service.go          # RSS 解析服务（复用 nookcast）
├── tools.go                # 工具定义
├── storage.go              # JSON 文件存储
├── go.mod
├── go.sum
├── README.md
└── docs/
    └── issues/
        ├── design-overview.md
        ├── check-updates-logic.md
        └── implementation-plan.md
```

## 实现步骤

### 第 1 步：项目初始化
- [x] 创建目录结构
- [ ] 初始化 go.mod
- [ ] 添加依赖：gofeed, dmr plugin interface

### 第 2 步：配置和数据结构
- [ ] config.go：配置结构和解析
- [ ] subscription.go：订阅数据结构
- [ ] storage.go：JSON 文件读写

### 第 3 步：RSS 解析服务
- [ ] rss_service.go：复用 nookcast 的 RSS 解析逻辑
- [ ] 实现 ParseRSS 和 ParseRSSChannelOnly
- [ ] 实现 GUID 提取和规范化

### 第 4 步：核心插件逻辑
- [ ] plugin.go：实现 Plugin 接口
  - [ ] Name() / Version()
  - [ ] Init()：解析配置，初始化存储
  - [ ] RegisterHooks()：注册 RegisterTools hook
  - [ ] Shutdown()：清理资源

### 第 5 步：工具实现
- [ ] tools.go：实现 5 个工具
  - [ ] rssSubscribe
  - [ ] rssUnsubscribe
  - [ ] rssListSubscriptions
  - [ ] rssCheckUpdates（核心）
  - [ ] rssGetEpisodes

### 第 6 步：订阅管理
- [ ] subscription.go：实现订阅 CRUD
  - [ ] addSubscription()
  - [ ] removeSubscription()
  - [ ] listSubscriptions()
  - [ ] getSubscription()
  - [ ] updateSubscription()

### 第 7 步：更新检查逻辑
- [ ] subscription.go：实现 checkUpdates()
  - [ ] 解析 RSS
  - [ ] 对比 last_guid
  - [ ] 收集新内容
  - [ ] 更新订阅状态

### 第 8 步：测试和文档
- [ ] 编写单元测试
- [ ] 编写 README.md
- [ ] 测试与 dmr-plugin-cron 集成
- [ ] 测试与 dmr-plugin-feishu 集成

## 依赖关系

```yaml
dependencies:
  - github.com/mmcdole/gofeed v1.3.0  # RSS 解析
  - github.com/seanly/dmr v0.0.0      # DMR 插件接口
  - github.com/hashicorp/go-plugin v1.7.0  # 外部插件框架（通过 dmr 引入）
```

## 关键接口

### Plugin 接口（内置插件）
```go
type Plugin interface {
    Name() string
    Version() string
    Init(ctx context.Context, config map[string]any) error
    RegisterHooks(registry *HookRegistry)
    Shutdown(ctx context.Context) error
}
```

### Tool 结构
```go
type Tool struct {
    Name        string
    Description string
    Parameters  map[string]any // JSON Schema
    Handler     func(ctx *ToolContext, args map[string]any) (any, error)
    NeedContext bool
}
```

### ToolContext
```go
type ToolContext struct {
    Tape  string
    RunID string
    Meta  map[string]any
    State map[string]any
}
```

## 配置示例

```yaml
plugins:
  - name: rsshub
    path: ./dmr-plugin-rsshub
    config:
      base_url: "https://rsshub.opsbox.dev"
      subscriptions_file: "~/.dmr/rsshub_subscriptions.json"
      timeout: "30s"
      cache_ttl: "5m"
```

## 使用示例

### 1. 添加订阅
```
用户: 订阅小宇宙的硅谷早知道
Agent: rssSubscribe(url="https://rsshub.opsbox.dev/xiaoyuzhou/podcast/5e74b52c418a84a046ecaceb")
返回: {
  "id": "sub-001",
  "name": "What's Next｜科技早知道",
  "channel": {...}
}
```

### 2. 设置定时检查
```
用户: 每天早上 9 点检查 RSS 更新
Agent: cronAdd(
  schedule="0 9 * * *",
  prompt="检查所有 RSS 订阅更新，如果有新内容整理后发给我"
)
```

### 3. 手动检查
```
用户: 检查 RSS 有没有更新
Agent: rssCheckUpdates()
返回: {
  "updates": [
    {
      "subscription_name": "硅谷早知道",
      "new_items": [...]
    }
  ],
  "total_new_items": 3
}
```

## 注意事项

1. **内置插件 vs 外部插件**：
   - dmr-plugin-rsshub 应该是**内置插件**（直接实现 plugin.Plugin 接口）
   - 不需要使用 hashicorp/go-plugin 的 RPC 机制
   - 参考 dmr/plugins/cron 的实现方式

2. **存储路径解析**：
   - 支持 `~` 展开为用户主目录
   - 相对路径基于 config_base_dir
   - 绝对路径直接使用

3. **并发安全**：
   - 订阅列表读写需要加锁
   - RSS 缓存需要线程安全

4. **错误处理**：
   - RSS 解析失败不应阻塞其他订阅
   - 记录详细日志便于调试

5. **性能优化**：
   - 并发检查多个订阅
   - RSS 内容缓存（5 分钟 TTL）
   - 限制返回数量避免大量数据
