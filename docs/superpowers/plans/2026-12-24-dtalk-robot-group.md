# 钉钉应用机器人（群聊）渠道 DtalkRobot 实现计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 新增「钉钉应用机器人」群聊推送渠道 DtalkRobot，渠道配置 ClientId/ClientSecret/AgentId/RobotCode，实例配置 openConversationId，通过 `POST /v1.0/robot/groupMessages/send` 发群聊消息。

**Architecture:** 完全复用 DtalkDing 渠道模式：`pkg/message` 放 API 客户端（token 数据库缓存 + 凭据指纹 + 代理），`service/.../unified/channels` 放统一渠道实现，way/ins 校验器注册表式挂载，前端 WAYS_DATA 声明式表单。

**Tech Stack:** Go (gin 项目 message-nest)，Vue 3 + Vite，httptest 做单元测试。

**Spec:** `docs/superpowers/specs/2026-12-24-dtalk-robot-group-design.md`

## Global Constraints

- 类型常量 `MessageTypeDtalkRobot = "DtalkRobot"`，token 缓存 section 名 `dtalk_robot_token`，不得与其他渠道冲突。
- 支持内容格式：`text`（msgKey=`sampleText`）与 `markdown`（msgKey=`sampleMarkdown`）。
- 渠道必填字段：`client_id`、`client_secret`、`agent_id`、`robot_code`；实例必填字段：`open_conversation_id`。
- AgentId 仅存储不参与发送 API。
- 支持动态接收者（allowMultiRecip），动态字段为 `open_conversation_id`。
- 发送请求头 `x-acs-dingtalk-access-token`，API 默认 `https://api.dingtalk.com`，支持 `api_host` 与 `proxy_url`（HTTP/HTTPS/SOCKS5）。
- 提交信息用中文，格式与现有提交一致（如 `feat: 新增钉钉DING消息渠道`），结尾加 `Co-Authored-By: Claude <noreply@anthropic.com>`。

## Review Focus

1. `open_conversation_id` 为空或纯空格 → 返回明确错误「群会话ID不能为空」，且不发起 HTTP 请求（ins 校验与客户端双重兜底）。
2. markdown 发送时 `msgParam` 必须同时包含 `title` 与 `text`。
3. `robot_code` 为空 → 客户端报错，不做 client_id 兜底（与 DtalkDing 行为不同，本渠道 robot_code 为必填）。
4. `api_host` 以 `/` 结尾 → 拼接后的 URL 不得出现双斜杠。
5. 发送 API 返回非 2xx 或业务 code 非空 → 错误信息需包含钉钉返回的 code/message。

---

### Task 1: 消息客户端 `DtalkRobot` + 类型常量

**Files:**
- Create: `pkg/message/dtalk_robot.go`
- Create: `pkg/message/dtalk_robot_test.go`
- Modify: `pkg/constant/constant.go:76` — 在 `MessageTypeDtalkDing` 后加一行 `MessageTypeDtalkRobot = "DtalkRobot"`

**Interfaces:**
- Consumes: 无（仅依赖 models.Setting 与标准库；token 缓存照抄 `pkg/message/dtalk_ding.go` 的 `getCachedToken`/`saveCachedToken`/`credentialFingerprint` 模式，section 名 `dtalk_robot_token`）。
- Produces:
  - `type DtalkRobot struct { WayID, ClientId, ClientSecret, AgentId, RobotCode, ApiHost, ProxyURL string }`
  - `func (d *DtalkRobot) GetToken() (string, error)` — POST `{apiHost}/v1.0/oauth2/accessToken`，body `{"appKey":ClientId,"appSecret":ClientSecret}`，响应 `{"accessToken","expireIn"}`；缓存命中/凭据指纹校验逻辑同 DtalkDing。
  - `func (d *DtalkRobot) SendGroupMessage(openConversationId, msgKey string, msgParam map[string]string) ([]byte, error)` — 校验 openConversationId 非空（错误文案「群会话ID不能为空」）、robotCode 非空（「robotCode 不能为空」）、msgParam 非空；获取 token；POST `{apiHost}/v1.0/robot/groupMessages/send`，头 `x-acs-dingtalk-access-token`，body `{"robotCode","openConversationId","msgKey","msgParam":<json字符串>}`（msgParam 先 `json.Marshal` 为字符串）；非 2xx 或响应 `code` 非空返回含 code/message 的错误；成功返回原始 body。
  - `func (d *DtalkRobot) SendTextMessage(openConversationId, text string) ([]byte, error)` — msgKey=`sampleText`，msgParam=`{"content":text}`。
  - `func (d *DtalkRobot) SendMarkdownMessage(openConversationId, title, text string) ([]byte, error)` — msgKey=`sampleMarkdown`，msgParam=`{"title":title,"text":text}`。
  - 内部 `apiHost()`/`getHTTPClient()`/`createSOCKS5Dialer` 照抄 DtalkDing（apiHost TrimRight `/`，代理优先级同 DtalkDing）。
  - 常量 `MessageTypeDtalkRobot`（constant 包，值 "DtalkRobot"）。

- [ ] **Step 1: 写失败测试** `pkg/message/dtalk_robot_test.go`，包名 `message`，用 httptest 仿照 `dtalk_ding_test.go` 写 5 个测试：

```go
func TestDtalkRobotSendTextSuccess(t *testing.T)
// server: /v1.0/oauth2/accessToken 返回 {"accessToken":"tok-123","expireIn":7200}
//         /v1.0/robot/groupMessages/send 断言：
//         - header x-acs-dingtalk-access-token == "tok-123"
//         - body: robotCode=="robot-code", openConversationId=="cid-123",
//           msgKey=="sampleText", msgParam==`{"content":"hello"}` (解码为 string 比较)
//         - 响应 {"processQueryKey":"pqk-1"}
// cli := DtalkRobot{ClientId:"client-id", ClientSecret:"client-secret", RobotCode:"robot-code", ApiHost: server.URL}
// res, err := cli.SendTextMessage("cid-123", "hello") → err==nil 且 res 含 "processQueryKey"
// 断言 token 接口只被调用 1 次

func TestDtalkRobotSendMarkdownSuccess(t *testing.T)
// 断言 msgKey=="sampleMarkdown" 且 msgParam==`{"text":"正文","title":"标题"}`（Go map 序列化键排序）

func TestDtalkRobotSendAPIError(t *testing.T)
// send 接口返回 400 + {"code":"invalid.param","message":"无效参数"} → err 包含 "invalid.param"

func TestDtalkRobotSendEmptyConversationId(t *testing.T)
// SendTextMessage(" ", "hello") → err 包含 "群会话ID不能为空"，且 server 未被调用（用计数断言）

func TestDtalkRobotSendEmptyRobotCode(t *testing.T)
// cli.RobotCode="" 且 ApiHost 指向测试 server → err 包含 "robotCode 不能为空"

func TestDtalkRobotApiHostTrailingSlash(t *testing.T)
// ApiHost = server.URL + "/" → 断言请求路径为 /v1.0/robot/groupMessages/send 而非双斜杠
```

- [ ] **Step 2: 运行测试确认失败**

Run: `cd /e/code/Message-Push-Nest && go test ./pkg/message/ -run 'TestDtalkRobot' -v`
Expected: 编译错误（`DtalkRobot` 未定义）

- [ ] **Step 3: 实现 `pkg/message/dtalk_robot.go`**

按 Interfaces 中 Produces 的签名实现。token 缓存/代理/错误处理整体照抄 `dtalk_ding.go` 对应函数，改 section 名为 `dtalk_robot_token`；同时在 `pkg/constant/constant.go` 添加常量。

- [ ] **Step 4: 运行测试确认通过**

Run: `cd /e/code/Message-Push-Nest && go test ./pkg/message/ ./pkg/constant/`
Expected: PASS（含原有测试）

- [ ] **Step 5: Commit**

```bash
git add pkg/message/dtalk_robot.go pkg/message/dtalk_robot_test.go pkg/constant/constant.go
git commit -m "feat: 新增钉钉应用机器人群聊消息客户端"
```

---

### Task 2: 渠道校验器/测试器 `WayDetailDtalkRobot`

**Files:**
- Modify: `service/send_way_service/way_validator.go` — 在 `WayDetailDtalkDing` 之后新增结构体与两个方法；在 `validatorRegistry`（约 line 39）与 `testerRegistry`（约 line 57）各加一行注册。
- Modify: `service/send_way_service/way_validator_test.go` — 新增 `TestWayDetailDtalkRobotValidate`

**Interfaces:**
- Consumes: `constant.MessageTypeDtalkRobot`（Task 1）、`message.DtalkRobot`（Task 1，用于 Test()）。
- Produces:
  - `type WayDetailDtalkRobot struct`，字段与标签：
    - `ClientId string \`json:"client_id" validate:"required,max=100" label:"钉钉应用ClientId"\``
    - `ClientSecret string \`json:"client_secret" validate:"required,max=100" label:"钉钉应用ClientSecret"\``
    - `AgentId string \`json:"agent_id" validate:"required,max=50" label:"应用AgentId"\``
    - `RobotCode string \`json:"robot_code" validate:"required,max=100" label:"机器人RobotCode"\``
    - `ApiHost string \`json:"api_host" validate:"max=200" label:"自定义API地址"\``
    - `ProxyURL string \`json:"proxy_url" validate:"max=200" label:"代理地址"\``
  - `func (w *WayDetailDtalkRobot) Validate(authJson string) (string, interface{})` — 反序列化失败返回「钉钉应用机器人参数反序列化失败！」，否则 `app.CommonPlaygroundValid(*w)` 返回 `msg, w`（照抄 WayDetailDtalkDing.Validate）。
  - `func (w *WayDetailDtalkRobot) Test() (string, string)` — 构造 `message.DtalkRobot{ClientId, ClientSecret, RobotCode, ApiHost, ProxyURL}` 调 `GetToken()`；失败返回 `fmt.Sprintf("获取钉钉accessToken失败：%s", err)`，成功返回 `"钉钉应用机器人凭据校验成功，机器人/会话需在发送时验证"`（照抄 WayDetailDtalkDing.Test 的返回风格）。
  - 注册表两行：`constant.MessageTypeDtalkRobot: func() WayValidator { return &WayDetailDtalkRobot{} }` 与 `constant.MessageTypeDtalkRobot: func(m interface{}) WayTester { return m.(*WayDetailDtalkRobot) }`

- [ ] **Step 1: 写失败测试** `way_validator_test.go` 新增（照抄 `TestWayDetailDtalkDingValidate` 的表驱动结构）：

```go
func TestWayDetailDtalkRobotValidate(t *testing.T)
// cases:
//   valid:  {"client_id":"a","client_secret":"b","agent_id":"1","robot_code":"r"} → msg==""
//   missing client secret: {"client_id":"a","agent_id":"1","robot_code":"r"} → msg 含 "ClientSecret"
//   missing robot code:    {"client_id":"a","client_secret":"b","agent_id":"1"} → msg 含 "RobotCode"
//   invalid json: `{` → msg 含 "反序列化失败"
// 成功时断言返回对象类型为 *WayDetailDtalkRobot
```

- [ ] **Step 2: 运行测试确认失败**

Run: `cd /e/code/Message-Push-Nest && go test ./service/send_way_service/ -run 'TestWayDetailDtalkRobotValidate' -v`
Expected: 编译错误（`WayDetailDtalkRobot` 未定义）

- [ ] **Step 3: 实现校验器并注册**

按 Interfaces 在 `way_validator.go` 实现并注册。

- [ ] **Step 4: 运行测试确认通过**

Run: `cd /e/code/Message-Push-Nest && go test ./service/send_way_service/`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add service/send_way_service/way_validator.go service/send_way_service/way_validator_test.go
git commit -m "feat: 新增钉钉应用机器人渠道校验器"
```

---

### Task 3: 实例配置与校验 `InsDtalkRobotConfig`

**Files:**
- Modify: `models/send_ins.go:90` — 在 `InsDtalkDingConfig` 后新增结构体。
- Modify: `service/send_ins_service/ins_validator.go` — 注册表（约 line 33）加一行；新增 `InsDtalkRobotValidator`。
- Modify: `service/send_ins_service/ins_validator_test.go` — 新增 `TestInsDtalkRobotValidator`

**Interfaces:**
- Consumes: `constant.MessageTypeDtalkRobot`（Task 1）。
- Produces:
  - `type InsDtalkRobotConfig struct { OpenConversationId string \`json:"open_conversation_id" label:"群会话ID"\` }`（注意：不加 required tag，动态模式需允许为空，校验逻辑同 InsDtalkDingValidator）
  - `type InsDtalkRobotValidator struct{}`，`func (v *InsDtalkRobotValidator) Validate(configJson string) (string, interface{})`：
    - 反序列化失败返回「钉钉应用机器人配置反序列化失败！」
    - `checkAllowMultiRecip(configJson) && strings.TrimSpace(Config.OpenConversationId) == ""` → 返回 `"", Config`
    - `strings.TrimSpace(Config.OpenConversationId) == ""` → 返回「请输入群会话ID」
    - 否则返回 `"", Config`
  - 注册表行：`constant.MessageTypeDtalkRobot: func() InsValidator { return &InsDtalkRobotValidator{} }`

- [ ] **Step 1: 写失败测试** `ins_validator_test.go` 新增（照抄 `TestInsDtalkDingValidator` 表驱动结构）：

```go
func TestInsDtalkRobotValidator(t *testing.T)
// cases:
//   fixed valid:   {"open_conversation_id":"cid-123"} → msg==""
//   fixed empty:   {"open_conversation_id":""} → msg 含 "群会话ID"
//   whitespace:    {"open_conversation_id":"  "} → msg 含 "群会话ID"
//   dynamic empty: {"open_conversation_id":"","allowMultiRecip":true} → msg==""
//   invalid json:  `{` → msg 含 "反序列化失败"
// 成功时断言返回对象类型为 models.InsDtalkRobotConfig
```

- [ ] **Step 2: 运行测试确认失败**

Run: `cd /e/code/Message-Push-Nest && go test ./service/send_ins_service/ -run 'TestInsDtalkRobotValidator' -v`
Expected: 编译错误（`InsDtalkRobotConfig` 未定义）

- [ ] **Step 3: 实现模型与校验器并注册**

按 Interfaces 实现。

- [ ] **Step 4: 运行测试确认通过**

Run: `cd /e/code/Message-Push-Nest && go test ./service/send_ins_service/ ./models/`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add models/send_ins.go service/send_ins_service/ins_validator.go service/send_ins_service/ins_validator_test.go
git commit -m "feat: 新增钉钉应用机器人实例配置校验"
```

---

### Task 4: 统一渠道 `DtalkRobotChannel` + 注册 + 动态接收者

**Files:**
- Create: `service/send_message_service/unified/channels/dtalk_robot.go`
- Create: `service/send_message_service/unified/channels/dtalk_robot_test.go`
- Modify: `service/send_message_service/unified/channels/types.go:29` — 加 `MessageTypeDtalkRobot = constant.MessageTypeDtalkRobot` 重导出
- Modify: `service/send_message_service/unified/channel_registry.go:37,117` — 重导出 + `Register(channels.NewDtalkRobotChannel())`
- Modify: `service/send_message_service/unified/channel_registry_test.go` — 新增 `TestDtalkRobotChannelRegistered`
- Modify: `service/send_message_service/send_message.go:452,498` — `supportsDynamicRecipient` 加 `constant.MessageTypeDtalkRobot: true`；`modifyInsRecipient` 加分支 `else if wayType == constant.MessageTypeDtalkRobot { config["open_conversation_id"] = recipient }`

**Interfaces:**
- Consumes: `WayDetailDtalkRobot`（Task 2）、`InsDtalkRobotConfig` + `InsDtalkRobotValidator`（Task 3）、`message.DtalkRobot`（Task 1）、`MessageTypeDtalkRobot`（Task 1）。
- Produces:
  - `type DtalkRobotChannel struct{ *BaseChannel }`
  - `func NewDtalkRobotChannel() *DtalkRobotChannel` — `NewBaseChannel(MessageTypeDtalkRobot, []string{FormatTypeText, FormatTypeMarkdown})`
  - `func (c *DtalkRobotChannel) SendUnified(msgObj interface{}, ins models.SendTasksIns, content *UnifiedMessageContent) (string, string)`：
    - 类型断言 `*send_way_service.WayDetailDtalkRobot`，失败返回「类型转换失败」
    - `ValidateDiffIns` → 断言 `models.InsDtalkRobotConfig`，失败返回「钉钉应用机器人config校验失败」
    - `c.FormatContent(content)` 得 contentType/formattedContent；`FormatTypeText` → `SendTextMessage(config.OpenConversationId, formattedContent)`；`FormatTypeMarkdown` → `SendMarkdownMessage(config.OpenConversationId, content.Title, formattedContent)`；其余类型返回「未知的钉钉应用机器人发送内容类型：%s」
    - 构造 `message.DtalkRobot{WayID: ins.WayID, ClientId, ClientSecret, AgentId, RobotCode, ApiHost, ProxyURL}`；发送失败返回 `fmt.Sprintf("发送失败：%s", err)`
    - 返回 `string(res), errMsg`（照抄 `dtalk_work.go` 结构）

- [ ] **Step 1: 写失败测试** `dtalk_robot_test.go`，包名 `channels`，照抄 `dtalk_ding_test.go` 结构，4 个测试：

```go
// helper newDtalkRobotTestServer(t)：/v1.0/oauth2/accessToken 返回 token；/v1.0/robot/groupMessages/send
// 解码 body 断言 openConversationId=="cid-123"、robotCode=="robot-code"，返回 {"processQueryKey":"pqk-1"}

func TestDtalkRobotChannelSendUnified(t *testing.T)
// auth := &send_way_service.WayDetailDtalkRobot{ClientId, ClientSecret, RobotCode:"robot-code", ApiHost: server.URL}
// ins := models.SendTasksIns{WayType: constant.MessageTypeDtalkRobot, ContentType: constant.FormatTypeText, Config: `{"open_conversation_id":"cid-123"}`}
// content := &UnifiedMessageContent{Text: "正文"} → errMsg==""，res 含 "processQueryKey"

func TestDtalkRobotChannelSendUnifiedMarkdown(t *testing.T)
// ContentType: FormatTypeMarkdown，content{Title:"标题", Markdown:"**正文**"} → errMsg==""

func TestDtalkRobotChannelSendUnifiedEmptyContent(t *testing.T)
// 空 content → errMsg 含 "内容为空"（与 DtalkDing 测试一致）

func TestDtalkRobotChannelSendUnifiedMissingConversationId(t *testing.T)
// Config: `{"open_conversation_id":""}` 但 auth 指向 server → errMsg 含 "群会话ID"
```

- [ ] **Step 2: 写注册表测试** `channel_registry_test.go` 新增：

```go
func TestDtalkRobotChannelRegistered(t *testing.T)
// GetGlobalChannelRegistry().GetChannel("DtalkRobot") 存在
// GetSupportedFormats() == []string{"text", "markdown"}
```

- [ ] **Step 3: 运行测试确认失败**

Run: `cd /e/code/Message-Push-Nest && go test ./service/send_message_service/unified/... -run 'TestDtalkRobot' -v`
Expected: 编译错误（`NewDtalkRobotChannel` 未定义）

- [ ] **Step 4: 实现渠道、注册并接线动态接收者**

按 Interfaces 实现 4 个文件的修改。

- [ ] **Step 5: 运行测试确认通过**

Run: `cd /e/code/Message-Push-Nest && go test ./service/send_message_service/... ./service/send_way_service/ ./service/send_ins_service/`
Expected: PASS（含既有测试）

- [ ] **Step 6: Commit**

```bash
git add service/send_message_service/unified/ service/send_message_service/send_message.go
git commit -m "feat: 新增钉钉应用机器人统一渠道并注册动态接收者"
```

---

### Task 5: SDK 渠道 `DtalkRobotSDKChannel`

**Files:**
- Create: `pkg/sdk/messenger/channels/dtalk_robot.go`
- Create: `pkg/sdk/messenger/channels/dtalk_robot_test.go`
- Modify: `pkg/sdk/messenger/channels/types.go:76` — 加 `ChannelDtalkRobot = "DtalkRobot"`
- Modify: `pkg/sdk/messenger/messenger.go:51,80` — 重导出常量 + `RegisterChannel(ChannelDtalkRobot, func() Channel { return channels.NewDtalkRobotSDKChannel() })`
- Modify: `pkg/sdk/messenger/README.md` — 在 DtalkDing 参数表后新增 `### DtalkRobot（钉钉应用机器人，群聊）` 参数表：`client_id`✅、`client_secret`✅、`agent_id`✅（说明仅存储）、`robot_code`✅、`open_conversation_id`✅（群会话 ID）、`api_host`❌、`proxy_url`❌。

**Interfaces:**
- Consumes: `message.DtalkRobot`（Task 1）、`ChannelDtalkRobot`（本任务 types.go）。
- Produces:
  - `type DtalkRobotSDKChannel struct{ *BaseChannel }`
  - `func NewDtalkRobotSDKChannel() Channel` — `NewBaseChannel(ChannelDtalkRobot, []string{FormatTypeText, FormatTypeMarkdown})`
  - `func (c *DtalkRobotSDKChannel) Send(config ChannelConfig, msg *Message) (*Result, error)`（照抄 `dtalk_ding.go` SDK 渠道结构）：
    - `client_id`、`client_secret`、`robot_code`、`open_conversation_id` 任一为空 → `SendError("dtalk_robot config missing: <字段> is required")`
    - `c.FormatContent(msg)`：text → `SendTextMessage`；markdown → `SendMarkdownMessage(msg.Title, formattedContent)`；其余 → SendError 内容为空
    - 成功 `SuccessResult(string(res))`，失败 `ErrorResult(string(res), err)`

- [ ] **Step 1: 写失败测试** `pkg/sdk/messenger/channels/dtalk_robot_test.go`，包名 `channels`，httptest server 返回 token + `{"processQueryKey":"pqk-1"}`，3 个测试：

```go
func TestDtalkRobotSDKChannelSend(t *testing.T)
// config: {"client_id":"a","client_secret":"b","robot_code":"r","open_conversation_id":"cid-123","api_host":server.URL}
// msg := &Message{Text: "hello"} → result 无 Error（result.Error=="" 且 result.Success）

func TestDtalkRobotSDKChannelSendMarkdown(t *testing.T)
// msg := &Message{Title:"标题", Markdown:"**正文**"} → Success

func TestDtalkRobotSDKChannelMissingConfig(t *testing.T)
// 依次缺 client_id / open_conversation_id → result.Error 分别含 "client_id" / "open_conversation_id"
```

- [ ] **Step 2: 运行测试确认失败**

Run: `cd /e/code/Message-Push-Nest && go test ./pkg/sdk/messenger/channels/ -run 'TestDtalkRobotSDK' -v`
Expected: 编译错误（`DtalkRobotSDKChannel` 未定义）

- [ ] **Step 3: 实现 SDK 渠道并注册、更新 README**

按 Interfaces 实现全部 5 处文件修改。

- [ ] **Step 4: 运行测试确认通过**

Run: `cd /e/code/Message-Push-Nest && go test ./pkg/sdk/... && go build ./...`
Expected: PASS 且编译无错误

- [ ] **Step 5: Commit**

```bash
git add pkg/sdk/messenger/
git commit -m "feat: 新增钉钉应用机器人SDK渠道"
```

---

### Task 6: 前端渠道表单 + 更新日志

**Files:**
- Modify: `web/src/constant.js:391` — 在 WAYS_DATA 的 `DtalkDing` 项之后新增：

```js
{
    type: 'DtalkRobot',
    label: '钉钉应用机器人',
    dynamicRecipient: {
        support: true,
        field: 'open_conversation_id',
        label: '群会话ID',
        desc: '群会话 openConversationId (cid 开头)',
    },
    inputs: [
        { subLabel: '应用ClientId', value: '', col: 'client_id', desc: "钉钉应用 ClientId（AppKey）" },
        { subLabel: '应用ClientSecret', value: '', col: 'client_secret', desc: "钉钉应用 ClientSecret" },
        { subLabel: '应用AgentId', value: '', col: 'agent_id', desc: "应用 AgentId" },
        { subLabel: '机器人RobotCode', value: '', col: 'robot_code', desc: "应用机器人 RobotCode" },
        { subLabel: '自定义API地址', value: '', col: 'api_host', desc: "可选，默认 https://api.dingtalk.com" },
        { subLabel: '代理地址', value: '', col: 'proxy_url', desc: "可选，支持 HTTP/HTTPS/SOCKS5 代理" },
        { subLabel: '渠道名', value: '', col: 'name', desc: "想要设置的渠道名字" },
    ],
    tips: {
        text: "钉钉应用机器人说明",
        desc: "使用钉钉应用机器人发送群聊消息。<br />1. 在钉钉开放平台创建企业内部应用，获取 ClientId/ClientSecret 和 AgentId，并创建应用机器人获取 RobotCode。<br />2. 需将机器人加入目标群聊，并获取群会话 openConversationId。<br />3. 支持 text 与 markdown 消息。<br />4. 支持 HTTP/HTTPS/SOCKS5 代理。"
    },
    taskInsRadios: [
        { subLabel: 'text', content: 'text' },
        { subLabel: 'markdown', content: 'markdown' },
    ],
    taskInsInputs: [
        { value: '', col: 'open_conversation_id', desc: "群聊会话ID (cid 开头)", label: '群会话ID' },
    ],
},
```

- Modify: `web/src/components/pages/sendWays/WaysForm.vue:279` — 图标映射 `getChannelIcon` 的 map 中加 `'DtalkRobot': Zap`
- Modify: `docs/guide/changelog.md:6` — 在顶部 `## 2026` 下新增日期小节，内容照抄 DtalkDing 条目格式：

```markdown
### 2026.12.24
- **新增钉钉应用机器人渠道（DtalkRobot）**
  - 支持应用机器人发送群聊消息（openConversationId）
  - 支持 text/markdown 消息、固定会话和动态接收者（群发）
  - 支持自定义 API 地址和 HTTP/HTTPS/SOCKS5 代理
  - 渠道测试可验证 ClientId/ClientSecret 并获取 accessToken
```

**Interfaces:**
- Consumes: 无后端接口；前端表单字段 col 名必须与 Task 2/3 的 JSON tag 完全一致（`client_id`、`client_secret`、`agent_id`、`robot_code`、`api_host`、`proxy_url`、`open_conversation_id`）。

- [ ] **Step 1: 修改 constant.js 与 WaysForm.vue、changelog**

按 Files 中的代码实现三处修改。

- [ ] **Step 2: 前端构建验证**

Run: `cd /e/code/Message-Push-Nest/web && npm run build`（若 `node_modules` 不存在先 `npm install`）
Expected: `vue-tsc -b && vite build` 无类型错误、构建成功。

- [ ] **Step 3: Commit**

```bash
git add web/src/constant.js web/src/components/pages/sendWays/WaysForm.vue docs/guide/changelog.md docs/superpowers/specs/2026-12-24-dtalk-robot-group-design.md
git commit -m "feat: 新增钉钉应用机器人前端表单与文档"
```

- [ ] **Step 4: 全量回归**

Run: `cd /e/code/Message-Push-Nest && go test ./...`
Expected: 全部 PASS

---

## 完成标准

- 后台新增渠道「钉钉应用机器人」，创建时必填 ClientId/ClientSecret/AgentId/RobotCode，测试按钮可验证凭据获取 token。
- 实例可配置 open_conversation_id 并发送 text/markdown 群聊消息，支持动态接收者群发。
- SDK、前端、文档、单元测试全部就绪，`go test ./...` 通过。
