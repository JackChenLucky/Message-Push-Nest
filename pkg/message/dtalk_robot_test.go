package message

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDtalkRobotSendTextSuccess(t *testing.T) {
	var tokenCalls, sendCalls int

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1.0/oauth2/accessToken":
			tokenCalls++
			if r.Method != http.MethodPost {
				t.Errorf("token method = %s, want POST", r.Method)
			}
			var body map[string]string
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode token body: %v", err)
			}
			if body["appKey"] != "client-id" || body["appSecret"] != "client-secret" {
				t.Errorf("unexpected token body: %#v", body)
			}
			_, _ = io.WriteString(w, `{"accessToken":"tok-123","expireIn":7200}`)
		case "/v1.0/robot/groupMessages/send":
			sendCalls++
			if got := r.Header.Get("x-acs-dingtalk-access-token"); got != "tok-123" {
				t.Errorf("access token header = %q, want tok-123", got)
			}
			var body struct {
				RobotCode          string `json:"robotCode"`
				OpenConversationId string `json:"openConversationId"`
				MsgKey             string `json:"msgKey"`
				MsgParam           string `json:"msgParam"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode group message body: %v", err)
			}
			if body.RobotCode != "robot-code" {
				t.Errorf("robotCode = %q, want robot-code", body.RobotCode)
			}
			if body.OpenConversationId != "cid-123" {
				t.Errorf("openConversationId = %q, want cid-123", body.OpenConversationId)
			}
			if body.MsgKey != "sampleText" {
				t.Errorf("msgKey = %q, want sampleText", body.MsgKey)
			}
			if body.MsgParam != `{"content":"hello"}` {
				t.Errorf("msgParam = %q, want %q", body.MsgParam, `{"content":"hello"}`)
			}
			_, _ = io.WriteString(w, `{"processQueryKey":"pqk-1"}`)
		default:
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer server.Close()

	cli := DtalkRobot{
		ClientId:     "client-id",
		ClientSecret: "client-secret",
		RobotCode:    "robot-code",
		ApiHost:      server.URL,
	}
	res, err := cli.SendTextMessage("cid-123", "hello")
	if err != nil {
		t.Fatalf("SendTextMessage returned error: %v", err)
	}
	if tokenCalls != 1 || sendCalls != 1 {
		t.Fatalf("calls: token=%d send=%d, want 1 and 1", tokenCalls, sendCalls)
	}
	if !strings.Contains(string(res), "processQueryKey") {
		t.Fatalf("response = %s, want processQueryKey", string(res))
	}
}

func TestDtalkRobotSendMarkdownSuccess(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1.0/oauth2/accessToken" {
			_, _ = io.WriteString(w, `{"accessToken":"tok-123","expireIn":7200}`)
			return
		}
		var body struct {
			MsgKey   string `json:"msgKey"`
			MsgParam string `json:"msgParam"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode group message body: %v", err)
		}
		if body.MsgKey != "sampleMarkdown" {
			t.Errorf("msgKey = %q, want sampleMarkdown", body.MsgKey)
		}
		if body.MsgParam != `{"text":"正文","title":"标题"}` {
			t.Errorf("msgParam = %q, want %q", body.MsgParam, `{"text":"正文","title":"标题"}`)
		}
		_, _ = io.WriteString(w, `{"processQueryKey":"pqk-2"}`)
	}))
	defer server.Close()

	cli := DtalkRobot{
		ClientId:     "client-id",
		ClientSecret: "client-secret",
		RobotCode:    "robot-code",
		ApiHost:      server.URL,
	}
	if _, err := cli.SendMarkdownMessage("cid-123", "标题", "正文"); err != nil {
		t.Fatalf("SendMarkdownMessage returned error: %v", err)
	}
}

func TestDtalkRobotSendAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1.0/oauth2/accessToken" {
			_, _ = io.WriteString(w, `{"accessToken":"tok-123","expireIn":7200}`)
			return
		}
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, `{"code":"invalid.param","message":"无效参数","requestid":"req-1"}`)
	}))
	defer server.Close()

	cli := DtalkRobot{
		ClientId:     "client-id",
		ClientSecret: "client-secret",
		RobotCode:    "robot-code",
		ApiHost:      server.URL,
	}
	_, err := cli.SendTextMessage("cid-123", "hello")
	if err == nil {
		t.Fatal("SendTextMessage returned nil error, want API error")
	}
	if !strings.Contains(err.Error(), "invalid.param") {
		t.Fatalf("error = %v, want code invalid.param", err)
	}
}

func TestDtalkRobotSendEmptyConversationId(t *testing.T) {
	var calls int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		_, _ = io.WriteString(w, `{}`)
	}))
	defer server.Close()

	cli := DtalkRobot{
		ClientId:     "client-id",
		ClientSecret: "client-secret",
		RobotCode:    "robot-code",
		ApiHost:      server.URL,
	}
	_, err := cli.SendTextMessage(" ", "hello")
	if err == nil {
		t.Fatal("SendTextMessage returned nil error, want empty conversation error")
	}
	if !strings.Contains(err.Error(), "群会话ID不能为空") {
		t.Fatalf("error = %v, want 群会话ID不能为空", err)
	}
	if calls != 0 {
		t.Fatalf("server called %d times, want 0", calls)
	}
}

func TestDtalkRobotSendEmptyRobotCode(t *testing.T) {
	var calls int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		_, _ = io.WriteString(w, `{}`)
	}))
	defer server.Close()

	cli := DtalkRobot{
		ClientId:     "client-id",
		ClientSecret: "client-secret",
		ApiHost:      server.URL,
	}
	_, err := cli.SendTextMessage("cid-123", "hello")
	if err == nil {
		t.Fatal("SendTextMessage returned nil error, want robotCode error")
	}
	if !strings.Contains(err.Error(), "robotCode 不能为空") {
		t.Fatalf("error = %v, want robotCode 不能为空", err)
	}
	if calls != 0 {
		t.Fatalf("server called %d times, want 0", calls)
	}
}

func TestDtalkRobotApiHostTrailingSlash(t *testing.T) {
	var sendPath string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1.0/oauth2/accessToken" {
			_, _ = io.WriteString(w, `{"accessToken":"tok-123","expireIn":7200}`)
			return
		}
		sendPath = r.URL.Path
		_, _ = io.WriteString(w, `{"processQueryKey":"pqk-3"}`)
	}))
	defer server.Close()

	cli := DtalkRobot{
		ClientId:     "client-id",
		ClientSecret: "client-secret",
		RobotCode:    "robot-code",
		ApiHost:      server.URL + "/",
	}
	if _, err := cli.SendTextMessage("cid-123", "hello"); err != nil {
		t.Fatalf("SendTextMessage returned error: %v", err)
	}
	if sendPath != "/v1.0/robot/groupMessages/send" {
		t.Fatalf("send path = %q, want /v1.0/robot/groupMessages/send", sendPath)
	}
}
