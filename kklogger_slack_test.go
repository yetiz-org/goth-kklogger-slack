package kklogger_slack

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/yetiz-org/goth-kklogger"
)

func TestKKLoggerRollbarHook(t *testing.T) {
	hook := &KKLoggerSlackHook{
		ServiceHookUrl: "",
		Level:          kklogger.DebugLevel,
		Environment:    "test_env",
		ServerRoot:     "test_server_root",
		CodeVersion:    "test_code_version",
	}

	kklogger.AsyncWrite = false
	kklogger.SetLoggerHooks([]kklogger.LoggerHook{hook})
	kklogger.SetLogLevel("DEBUG")
	kklogger.DebugJ("djsType", "jsData")
	time.Sleep(time.Second * 2)
}

func TestExtendedLoggerHookImplementation(t *testing.T) {
	payloads := make(chan string, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		payloads <- r.FormValue("payload")
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	hook := &KKLoggerSlackHook{
		ServiceHookUrl: server.URL,
		Level:          kklogger.InfoLevel,
		Environment:    "test",
		ServerRoot:     "/test",
		CodeVersion:    "v1.0.0",
	}

	var extHook kklogger.ExtendedLoggerHook = hook
	if extHook == nil {
		t.Fatal("Hook does not implement ExtendedLoggerHook interface")
	}

	testFunc := "test.function"
	testFile := "/path/to/file.go"
	testLine := 42

	message := "第 1 首歌曲：權利比例合計為 50.00%，須為 100%。"
	hook.InfoWithCaller(testFunc, testFile, testLine, "test message")
	hook.ErrorWithCaller(testFunc, testFile, testLine, `{"data":{"message":"`+message+`"}}`)

	for _, want := range []string{"test message", message} {
		select {
		case raw := <-payloads:
			var payload struct {
				Blocks []KKLoggerSlackBlock `json:"blocks"`
			}

			if err := json.Unmarshal([]byte(raw), &payload); err != nil {
				t.Fatalf("Decode Slack payload: %v", err)
			}

			if len(payload.Blocks) != 1 || payload.Blocks[0].Text == nil {
				t.Fatalf("Expected one Slack message block, got %+v", payload.Blocks)
			}

			if got := payload.Blocks[0].Text.Text; !strings.Contains(got, want) {
				t.Errorf("Slack message = %q, want it to contain %q", got, want)
			}
		default:
			t.Fatalf("No Slack payload received for %q", want)
		}
	}
}

func TestBasicHookBackwardCompatibility(t *testing.T) {
	hook := &KKLoggerSlackHook{
		ServiceHookUrl: "https://hooks.slack.com/services/test",
		Level:          kklogger.InfoLevel,
		Environment:    "test",
		ServerRoot:     "/test",
		CodeVersion:    "v1.0.0",
	}

	var basicHook kklogger.LoggerHook = hook
	if basicHook == nil {
		t.Fatal("Hook does not implement LoggerHook interface")
	}

	basicHook.Info("test message")
	basicHook.Error("error message")
}
