package main

import (
	"os"
	"testing"
	"time"
)

func unsetenv(t *testing.T, key string) {
	t.Helper()
	orig, ok := os.LookupEnv(key)
	if err := os.Unsetenv(key); err != nil {
		t.Fatalf("unset %s: %v", key, err)
	}
	t.Cleanup(func() {
		if ok {
			_ = os.Setenv(key, orig)
		} else {
			_ = os.Unsetenv(key)
		}
	})
}

func setRequiredConfigEnv(t *testing.T) {
	t.Helper()
	t.Setenv("BOT_TOKEN", "123:abc")
	t.Setenv("ALLOWED_USER_IDS", "1")
	t.Setenv("STATE_DIR", t.TempDir())
	t.Setenv("TMP_DIR", t.TempDir())
}

func TestLoadConfigTranslateLang(t *testing.T) {
	t.Setenv("BOT_TOKEN", "123:abc")
	t.Setenv("ALLOWED_USER_IDS", "1")
	t.Setenv("STATE_DIR", t.TempDir())
	t.Setenv("TMP_DIR", t.TempDir())

	tests := []struct {
		name    string
		set     string
		unset   bool
		want    string
		wantErr bool
	}{
		{name: "default", unset: true, want: "zh-Hans"},
		{name: "disabled", set: "", want: ""},
		{name: "custom", set: "ja", want: "ja"},
		{name: "regional", set: "zh-Hans", want: "zh-Hans"},
		{name: "invalid", set: "zh/Hans", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.unset {
				unsetenv(t, "TRANSLATE_LANG")
			} else {
				t.Setenv("TRANSLATE_LANG", tt.set)
			}

			cfg, err := loadConfig()
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("loadConfig: %v", err)
			}
			if cfg.translateLang != tt.want {
				t.Errorf("translateLang = %q, want %q", cfg.translateLang, tt.want)
			}
		})
	}
}

func TestLoadConfigTelegramAPIBase(t *testing.T) {
	setRequiredConfigEnv(t)

	tests := []struct {
		name    string
		set     string
		unset   bool
		want    string
		wantErr bool
	}{
		{name: "default", unset: true, want: defaultTelegramAPIBase},
		{name: "empty", set: "", want: defaultTelegramAPIBase},
		{name: "local", set: "http://telegram-bot-api:8081", want: "http://telegram-bot-api:8081"},
		{name: "trailing slash", set: "http://telegram-bot-api:8081/", want: "http://telegram-bot-api:8081"},
		{name: "path", set: "https://example.com/proxy", want: "https://example.com/proxy"},
		{name: "missing scheme", set: "telegram-bot-api:8081", wantErr: true},
		{name: "ftp", set: "ftp://host", wantErr: true},
		{name: "no host", set: "http://", wantErr: true},
		{name: "query", set: "https://host?x=1", wantErr: true},
		{name: "fragment", set: "https://host#f", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.unset {
				unsetenv(t, "TELEGRAM_API_BASE")
			} else {
				t.Setenv("TELEGRAM_API_BASE", tt.set)
			}

			cfg, err := loadConfig()
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("loadConfig: %v", err)
			}
			if cfg.telegramAPIBase != tt.want {
				t.Errorf("telegramAPIBase = %q, want %q", cfg.telegramAPIBase, tt.want)
			}
		})
	}
}

func TestLoadConfigMaxUploadMB(t *testing.T) {
	setRequiredConfigEnv(t)

	tests := []struct {
		name    string
		set     string
		unset   bool
		want    int64
		wantErr bool
	}{
		{name: "default", unset: true, want: 50 << 20},
		{name: "minimum", set: "1", want: 1 << 20},
		{name: "maximum", set: "2000", want: 2000 << 20},
		{name: "zero", set: "0", wantErr: true},
		{name: "too large", set: "2001", wantErr: true},
		{name: "not a number", set: "abc", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.unset {
				unsetenv(t, "MAX_UPLOAD_MB")
			} else {
				t.Setenv("MAX_UPLOAD_MB", tt.set)
			}

			cfg, err := loadConfig()
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("loadConfig: %v", err)
			}
			if cfg.maxUploadBytes != tt.want {
				t.Errorf("maxUploadBytes = %d, want %d", cfg.maxUploadBytes, tt.want)
			}
		})
	}
}

func TestLoadConfigUploadTimeout(t *testing.T) {
	setRequiredConfigEnv(t)

	tests := []struct {
		name    string
		set     string
		unset   bool
		want    time.Duration
		wantErr bool
	}{
		{name: "default", unset: true, want: 10 * time.Minute},
		{name: "minimum", set: "1", want: time.Minute},
		{name: "maximum", set: "1440", want: 1440 * time.Minute},
		{name: "zero", set: "0", wantErr: true},
		{name: "too large", set: "1441", wantErr: true},
		{name: "not a number", set: "abc", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.unset {
				unsetenv(t, "UPLOAD_TIMEOUT_MINUTES")
			} else {
				t.Setenv("UPLOAD_TIMEOUT_MINUTES", tt.set)
			}

			cfg, err := loadConfig()
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("loadConfig: %v", err)
			}
			if cfg.uploadTimeout != tt.want {
				t.Errorf("uploadTimeout = %s, want %s", cfg.uploadTimeout, tt.want)
			}
		})
	}
}

func TestLoadConfigDownloadTimeout(t *testing.T) {
	setRequiredConfigEnv(t)

	tests := []struct {
		name    string
		set     string
		unset   bool
		want    time.Duration
		wantErr bool
	}{
		{name: "default", unset: true, want: 120 * time.Second},
		{name: "minimum", set: "30", want: 30 * time.Second},
		{name: "maximum", set: "86400", want: 86400 * time.Second},
		{name: "too small", set: "29", wantErr: true},
		{name: "too large", set: "86401", wantErr: true},
		{name: "not a number", set: "abc", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.unset {
				unsetenv(t, "DOWNLOAD_TIMEOUT_SECONDS")
			} else {
				t.Setenv("DOWNLOAD_TIMEOUT_SECONDS", tt.set)
			}

			cfg, err := loadConfig()
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("loadConfig: %v", err)
			}
			if cfg.downloadTimeout != tt.want {
				t.Errorf("downloadTimeout = %s, want %s", cfg.downloadTimeout, tt.want)
			}
		})
	}
}
