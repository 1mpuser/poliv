package telegram

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTelegramAcceptsOnlyMatchingPrivateStart(t *testing.T) {
	const token = "123:example_token_for_testing"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/bot"+token+"/getUpdates" || r.Method != http.MethodPost {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, `{"ok":true,"result":[
			{"message":{"text":"/start code","chat":{"id":1,"type":"group"}}},
			{"message":{"text":"/start other","chat":{"id":2,"type":"private"}}},
			{"message":{"text":"/start code","chat":{"id":4294967300,"type":"private"}}}
		]}`)
	}))
	defer server.Close()
	client := &Client{baseURL: server.URL, http: server.Client()}
	for _, test := range []struct {
		code string
		chat int64
	}{{"code", 4294967300}, {"unmatched", 0}} {
		got, err := client.findChat(context.Background(), token, "poliv_bot", test.code)
		if err != nil || got != test.chat {
			t.Fatalf("findChat(%s) = %d, %v", test.code, got, err)
		}
	}
}
