package channels

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"message-nest/models"
	"message-nest/pkg/constant"
	"message-nest/service/send_way_service"
)

func newDtalkRobotTestServer(t *testing.T) *httptest.Server {
	t.Helper()

	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1.0/oauth2/accessToken":
			_, _ = io.WriteString(w, `{"accessToken":"tok-123","expireIn":7200}`)
		case "/v1.0/robot/groupMessages/send":
			var body struct {
				RobotCode         string `json:"robotCode"`
				OpenConversationId string `json:"openConversationId"`
				MsgKey            string `json:"msgKey"`
				MsgParam          string `json:"msgParam"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode groupMessages body: %v", err)
			}
			if body.OpenConversationId != "cid-123" {
				t.Errorf("openConversationId = %q, want cid-123", body.OpenConversationId)
			}
			if body.RobotCode != "robot-code" {
				t.Errorf("robotCode = %q, want robot-code", body.RobotCode)
			}
			_, _ = io.WriteString(w, `{"processQueryKey":"pqk-1"}`)
		default:
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
	}))
}

func TestDtalkRobotChannelSendUnified(t *testing.T) {
	server := newDtalkRobotTestServer(t)
	defer server.Close()

	channel := NewDtalkRobotChannel()
	auth := &send_way_service.WayDetailDtalkRobot{
		ClientId:     "client-id",
		ClientSecret: "client-secret",
		RobotCode:    "robot-code",
		ApiHost:      server.URL,
	}
	ins := models.SendTasksIns{
		WayType:     constant.MessageTypeDtalkRobot,
		ContentType: constant.FormatTypeText,
		Config:      `{"open_conversation_id":"cid-123"}`,
	}
	content := &UnifiedMessageContent{Text: "正文"}

	res, errMsg := channel.SendUnified(auth, ins, content)
	if errMsg != "" {
		t.Fatalf("SendUnified() error = %q", errMsg)
	}
	if !strings.Contains(res, "processQueryKey") {
		t.Fatalf("SendUnified() response = %q, want processQueryKey", res)
	}
}

func TestDtalkRobotChannelSendUnifiedMarkdown(t *testing.T) {
	server := newDtalkRobotTestServer(t)
	defer server.Close()

	channel := NewDtalkRobotChannel()
	auth := &send_way_service.WayDetailDtalkRobot{
		ClientId:     "client-id",
		ClientSecret: "client-secret",
		RobotCode:    "robot-code",
		ApiHost:      server.URL,
	}
	ins := models.SendTasksIns{
		WayType:     constant.MessageTypeDtalkRobot,
		ContentType: constant.FormatTypeMarkdown,
		Config:      `{"open_conversation_id":"cid-123"}`,
	}
	content := &UnifiedMessageContent{Title: "标题", Markdown: "**正文**"}

	res, errMsg := channel.SendUnified(auth, ins, content)
	if errMsg != "" {
		t.Fatalf("SendUnified() error = %q", errMsg)
	}
	if !strings.Contains(res, "processQueryKey") {
		t.Fatalf("SendUnified() response = %q, want processQueryKey", res)
	}
}

func TestDtalkRobotChannelSendUnifiedMarkdownPrefersMarkdown(t *testing.T) {
	var got struct {
		MsgKey   string `json:"msgKey"`
		MsgParam string `json:"msgParam"`
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1.0/oauth2/accessToken":
			_, _ = io.WriteString(w, `{"accessToken":"tok-123","expireIn":7200}`)
		case "/v1.0/robot/groupMessages/send":
			if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
				t.Errorf("decode groupMessages body: %v", err)
			}
			_, _ = io.WriteString(w, `{"processQueryKey":"pqk-1"}`)
		default:
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer server.Close()

	channel := NewDtalkRobotChannel()
	auth := &send_way_service.WayDetailDtalkRobot{
		ClientId:     "client-id",
		ClientSecret: "client-secret",
		RobotCode:    "robot-code",
		ApiHost:      server.URL,
	}
	ins := models.SendTasksIns{
		WayType:     constant.MessageTypeDtalkRobot,
		ContentType: constant.FormatTypeMarkdown,
		Config:      `{"open_conversation_id":"cid-123"}`,
	}
	// 任务模式下 Text 与 Markdown 会同时填充，markdown 实例应优先按 markdown 发送
	content := &UnifiedMessageContent{Title: "标题", Text: "纯文本正文", Markdown: "**Markdown正文**"}

	if _, errMsg := channel.SendUnified(auth, ins, content); errMsg != "" {
		t.Fatalf("SendUnified() error = %q", errMsg)
	}
	if got.MsgKey != "sampleMarkdown" {
		t.Errorf("msgKey = %q, want sampleMarkdown", got.MsgKey)
	}
	if !strings.Contains(got.MsgParam, "**Markdown正文**") {
		t.Errorf("msgParam = %q, want it to contain markdown content", got.MsgParam)
	}
}

func TestDtalkRobotChannelSendUnifiedEmptyContent(t *testing.T) {
	channel := NewDtalkRobotChannel()
	auth := &send_way_service.WayDetailDtalkRobot{
		ClientId:     "client-id",
		ClientSecret: "client-secret",
		RobotCode:    "robot-code",
	}
	ins := models.SendTasksIns{
		WayType:     constant.MessageTypeDtalkRobot,
		ContentType: constant.FormatTypeText,
		Config:      `{"open_conversation_id":"cid-123"}`,
	}

	res, errMsg := channel.SendUnified(auth, ins, &UnifiedMessageContent{})
	if res != "" {
		t.Fatalf("SendUnified() response = %q, want empty on error", res)
	}
	if !strings.Contains(errMsg, "内容为空") {
		t.Fatalf("SendUnified() error = %q, want empty content error", errMsg)
	}
}

func TestDtalkRobotChannelSendUnifiedMissingConversationId(t *testing.T) {
	server := newDtalkRobotTestServer(t)
	defer server.Close()

	channel := NewDtalkRobotChannel()
	auth := &send_way_service.WayDetailDtalkRobot{
		ClientId:     "client-id",
		ClientSecret: "client-secret",
		RobotCode:    "robot-code",
		ApiHost:      server.URL,
	}
	ins := models.SendTasksIns{
		WayType:     constant.MessageTypeDtalkRobot,
		ContentType: constant.FormatTypeText,
		Config:      `{"open_conversation_id":""}`,
	}
	content := &UnifiedMessageContent{Text: "正文"}

	_, errMsg := channel.SendUnified(auth, ins, content)
	if !strings.Contains(errMsg, "群会话ID") {
		t.Fatalf("SendUnified() error = %q, want missing conversation id error", errMsg)
	}
}

func TestDtalkRobotChannelSendUnifiedAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1.0/oauth2/accessToken":
			_, _ = io.WriteString(w, `{"accessToken":"tok-123","expireIn":7200}`)
		case "/v1.0/robot/groupMessages/send":
			w.WriteHeader(http.StatusBadRequest)
			_, _ = io.WriteString(w, `{"code":"invalid.resource.not.found","message":"robot 不存在"}`)
		default:
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer server.Close()

	channel := NewDtalkRobotChannel()
	auth := &send_way_service.WayDetailDtalkRobot{
		ClientId:     "client-id",
		ClientSecret: "client-secret",
		RobotCode:    "robot-code",
		ApiHost:      server.URL,
	}
	ins := models.SendTasksIns{
		WayType:     constant.MessageTypeDtalkRobot,
		ContentType: constant.FormatTypeText,
		Config:      `{"open_conversation_id":"cid-123"}`,
	}

	res, errMsg := channel.SendUnified(auth, ins, &UnifiedMessageContent{Text: "正文"})
	if res != "" {
		t.Fatalf("SendUnified() response = %q, want empty so caller marks send as failed", res)
	}
	if !strings.Contains(errMsg, "invalid.resource.not.found") {
		t.Fatalf("SendUnified() error = %q, want DingTalk code", errMsg)
	}
}
