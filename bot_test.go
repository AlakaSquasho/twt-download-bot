package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func TestIsFatalAuthError(t *testing.T) {
	tests := []struct {
		name   string
		err    error
		custom bool
		want   bool
	}{
		{name: "401 cloud", err: &tgbotapi.Error{Code: http.StatusUnauthorized}, want: true},
		{name: "401 local", err: &tgbotapi.Error{Code: http.StatusUnauthorized}, custom: true, want: true},
		{name: "404 cloud", err: &tgbotapi.Error{Code: http.StatusNotFound}, want: true},
		{name: "404 local", err: &tgbotapi.Error{Code: http.StatusNotFound}, custom: true, want: false},
		{name: "500", err: &tgbotapi.Error{Code: http.StatusInternalServerError}, want: false},
		{name: "plain error", err: errors.New("boom"), want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isFatalAuthError(tt.err, tt.custom); got != tt.want {
				t.Errorf("isFatalAuthError = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestNewBotAPIUsesCustomEndpoint(t *testing.T) {
	paths := make(chan string, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths <- r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"ok":true,"result":{"id":1,"is_bot":true,"first_name":"Test","username":"test_bot"}}`)
	}))
	defer srv.Close()

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	api, err := newBotAPI(context.Background(), "123:abc", srv.URL, srv.Client(), log)
	if err != nil {
		t.Fatalf("newBotAPI: %v", err)
	}
	if api.Self.UserName != "test_bot" {
		t.Errorf("username = %q, want test_bot", api.Self.UserName)
	}

	select {
	case got := <-paths:
		if got != "/bot123:abc/getMe" {
			t.Errorf("path = %q, want /bot123:abc/getMe", got)
		}
	case <-time.After(time.Second):
		t.Fatal("server did not receive a request")
	}
}
