# 钉钉应用机器人（群聊）推送渠道设计

**日期**: 2026-12-24
**状态**: 待实现

## 概述

在现有 Message-Nest 消息推送平台中新增「钉钉应用机器人」群聊推送渠道，类型常量为 `DtalkRobot`。该渠道使用钉钉开放平台新版 OAuth2 鉴权，通过企业内部应用机器人向群聊会话发送消息。

## 与现有钉钉渠道的区别

| 特性 | 钉钉机器人 (Dtalk) | 钉钉工作通知 (DtalkWork) | 钉钉DING (DtalkDing) | 钉钉应用机器人 (DtalkRobot) |
|------|-------------------|-------------------------|---------------------|---------------------------|
| 鉴权 | webhook access_token + 加签 | ClientId + ClientSecret (OAuth2) | ClientId + ClientSecret (OAuth2) | ClientId + ClientSecret (OAuth2) |
| 发送对象 | 群聊（webhook） | 指定员工/部门/全部 | 指定成员（DING） | 群聊会话（openConversationId） |
| API | `/robot/send` | `/v1.0/robot/oToMessages/batchSend` | `/v1.0/robot/ding/send` | `/v1.0/robot/groupMessages/send` |
| 实例配置 | 无 | to_user / to_dept / to_all | to_user | open_conversation_id |

## 架构设计

完全参照 `DtalkDing` 的实现模式，包括：
- Token 缓存机制（数据库 settings 表，含凭据指纹校验，提前 5 分钟刷新）
- HTTP/SOCKS5 代理支持
- 动态接收者（群发）支持

## API 客户端

### 获取 AccessToken

```
POST https://api.dingtalk.com/v1.0/oauth2/accessToken
Body: { "appKey": "<clientId>", "appSecret": "<clientSecret>" }
Response: { "accessToken": "...", "expireIn": 7200 }
```

### 发送群聊消息

```
POST https://api.dingtalk.com/v1.0/robot/groupMessages/send
Headers: { "x-acs-dingtalk-access-token": "<accessToken>" }
Body: {
  "robotCode": "<robotCode>",
  "openConversationId": "<openConversationId>",
  "msgKey": "sampleText" | "sampleMarkdown",
  "msgParam": "{ \"content\": \"...\" }" | "{ \"title\": \"...\", \"text\": \"...\" }"
}
```

前置条件：机器人需被加入目标群聊；openConversationId 由调用方提供（可通过钉钉开放平台查询机器人所在群会话列表获得）。

## 渠道配置 (WayDetailDtalkRobot)

| 字段 | JSON Key | 必填 | 说明 |
|------|----------|------|------|
| ClientId | `client_id` | 是 | 钉钉应用 ClientId（AppKey） |
| ClientSecret | `client_secret` | 是 | 钉钉应用 ClientSecret |
| AgentId | `agent_id` | 是 | 应用 AgentId（发送 API 不使用，仅存储） |
| RobotCode | `robot_code` | 是 | 应用机器人 RobotCode |
| 自定义API | `api_host` | 否 | 自定义 API 地址，默认 `https://api.dingtalk.com` |
| 代理 | `proxy_url` | 否 | HTTP/HTTPS/SOCKS5 代理 |

## 实例配置 (InsDtalkRobotConfig)

| 字段 | JSON Key | 必填 | 说明 |
|------|----------|------|------|
| 群会话ID | `open_conversation_id` | 是 | 群聊会话 ID（cid 开头） |

支持动态接收者模式（allowMultiRecip）。

## 支持的消息格式

- text（sampleText）
- markdown（sampleMarkdown）

## 需修改/新增的文件清单

### 新增文件
1. `pkg/message/dtalk_robot.go` — 钉钉应用机器人 API 客户端
2. `service/send_message_service/unified/channels/dtalk_robot.go` — 统一渠道实现
3. `pkg/sdk/messenger/channels/dtalk_robot.go` — SDK 层渠道
4. 测试文件：`pkg/message/dtalk_robot_test.go`、`service/send_message_service/unified/channels/dtalk_robot_test.go`

### 修改文件
5. `pkg/constant/constant.go` — 添加 `MessageTypeDtalkRobot` 常量
6. `pkg/sdk/messenger/channels/types.go` — 添加 `ChannelDtalkRobot` 常量
7. `pkg/sdk/messenger/messenger.go` — 注册 SDK 渠道
8. `service/send_message_service/unified/channels/types.go` — 添加常量重导出
9. `service/send_message_service/unified/channel_registry.go` — 注册新渠道
10. `service/send_way_service/way_validator.go` — 添加校验器和测试器
11. `service/send_ins_service/ins_validator.go` — 添加实例校验器
12. `models/send_ins.go` — 添加 `InsDtalkRobotConfig` 结构体
13. `service/send_message_service/send_message.go` — 添加到群发支持列表
14. `web/src/constant.js` — 前端 WAYS_DATA 配置
15. `web/src/components/pages/sendWays/WaysForm.vue` — 渠道图标映射
16. 已有测试文件补充：`way_validator_test.go`、`ins_validator_test.go`、`channel_registry_test.go`
17. `pkg/sdk/messenger/README.md` — SDK 参数文档
18. `docs/guide/changelog.md` — 更新日志

## 测试策略

- 单元测试：token 获取缓存、发送成功/失败路径（httptest 模拟钉钉 API）
- 渠道连接测试：通过测试按钮验证 ClientId/ClientSecret 能否成功获取 token

## 自检清单

- [x] 常量命名无歧义（DtalkRobot vs Dtalk / DtalkWork / DtalkDing）
- [x] Token 缓存复用 DtalkDing 的凭据指纹机制
- [x] 代理逻辑复用现有 SOCKS5/HTTP 代理
- [x] 动态接收者列表在 send_message.go 中注册
- [x] 前端 UI 配置完整
