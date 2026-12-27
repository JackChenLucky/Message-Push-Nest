package channels

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newDtalkRobotSDKTestServer(t *testing.T) *httptest.Server {
	t.Helper()

	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1.0/oauth2/accessToken":
			_, _ = io.WriteString(w, `{"accessToken":"tok-123","expireIn":7200}`)
		case "/v1.0/robot/groupMessages/send":
			_, _ = io.WriteString(w, `{"processQueryKey":"pqk-1"}`)
		default:
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
	}))
}

func TestDtalkRobotSDKChannelSend(t *testing.T) {
	server := newDtalkRobotSDKTestServer(t)
	defer server.Close()

	channel := NewDtalkRobotSDKChannel()
	config := ChannelConfig{
		"client_id":            "a",
		"client_secret":        "b",
		"robot_code":           "r",
		"open_conversation_id": "cid-123",
		"api_host":             server.URL,
	}
	msg := &Message{Text: "hello"}

	result, err := channel.Send(config, msg)
	if err != nil {
		t.Fatalf("Send() error = %v", err)
	}
	if result.Error != "" {
		t.Fatalf("Send() result.Error = %q, want empty", result.Error)
	}
	if !result.Success {
		t.Fatalf("Send() result.Success = false, want true")
	}
}

func TestDtalkRobotSDKChannelSendMarkdown(t *testing.T) {
	server := newDtalkRobotSDKTestServer(t)
	defer server.Close()

	channel := NewDtalkRobotSDKChannel()
	config := ChannelConfig{
		"client_id":            "a",
		"client_secret":        "b",
		"robot_code":           "r",
		"open_conversation_id": "cid-123",
		"api_host":             server.URL,
	}
	msg := &Message{Title: "标题", Markdown: "**正文**"}

	result, err := channel.Send(config, msg)
	if err != nil {
		t.Fatalf("Send() error = %v", err)
	}
	if !result.Success {
		t.Fatalf("Send() result.Error = %q, want success", result.Error)
	}
}

func TestDtalkRobotSDKChannelSendMarkdownPrefersMarkdown(t *testing.T) {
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

	channel := NewDtalkRobotSDKChannel()
	config := ChannelConfig{
		"client_id":            "a",
		"client_secret":        "b",
		"robot_code":           "r",
		"open_conversation_id": "cid-123",
		"api_host":             server.URL,
	}
	// Text 与 Markdown 同时存在时，markdown 消息应优先按 markdown 发送
	msg := &Message{Title: "标题", Text: "纯文本正文", Markdown: "**Markdown正文**"}

	result, err := channel.Send(config, msg)
	if err != nil {
		t.Fatalf("Send() error = %v", err)
	}
	if !result.Success {
		t.Fatalf("Send() result.Error = %q, want success", result.Error)
	}
	if got.MsgKey != "sampleMarkdown" {
		t.Errorf("msgKey = %q, want sampleMarkdown", got.MsgKey)
	}
	if !strings.Contains(got.MsgParam, "**Markdown正文**") {
		t.Errorf("msgParam = %q, want it to contain markdown content", got.MsgParam)
	}
}

func TestDtalkRobotSDKChannelMissingConfig(t *testing.T) {
	channel := NewDtalkRobotSDKChannel()
	msg := &Message{Text: "hello"}

	base := ChannelConfig{
		"client_id":            "a",
		"client_secret":        "b",
		"robot_code":           "r",
		"open_conversation_id": "cid-123",
	}

	cases := []struct {
		name    string
		missing string
		wantErr string
	}{
		{"missing client_id", "client_id", "client_id"},
		{"missing open_conversation_id", "open_conversation_id", "open_conversation_id"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			config := ChannelConfig{}
			for k, v := range base {
				config[k] = v
			}
			delete(config, tc.missing)

			result, _ := channel.Send(config, msg)
			if !strings.Contains(result.Error, tc.wantErr) {
				t.Fatalf("Send() result.Error = %q, want it to contain %q", result.Error, tc.wantErr)
			}
		})
	}
}
