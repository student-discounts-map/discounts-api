package httpapi

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/student-discounts-map/discounts-api/internal/config"
	"github.com/student-discounts-map/discounts-api/internal/places"
)

const allowedOrigin = "http://localhost:3000"

var discardLogger = slog.New(slog.DiscardHandler)

func newTestRouter(logger *slog.Logger, cfg config.Config) http.Handler {
	return NewRouter(logger, cfg, places.NewMemoryStore(nil))
}

func testConfig() config.Config {
	return config.Config{
		CORSAllowedOrigins: []string{allowedOrigin},
		MaxBodyBytes:       1 << 20,
		RateLimitPerMinute: 1000,
	}
}

func TestSecurityHeaders(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)

	newTestRouter(discardLogger, testConfig()).ServeHTTP(rec, req)

	want := map[string]string{
		"X-Content-Type-Options":  "nosniff",
		"X-Frame-Options":         "DENY",
		"Referrer-Policy":         "no-referrer",
		"Content-Security-Policy": "default-src 'none'; frame-ancestors 'none'",
		"Cache-Control":           "no-store",
	}
	for name, value := range want {
		if got := rec.Header().Get(name); got != value {
			t.Errorf("заголовок %s: получили %q, ожидали %q", name, got, value)
		}
	}
}

func TestCORS(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		origin     string
		preflight  bool
		wantStatus int
		wantOrigin string
	}{
		{"разрешенный сайт", http.MethodGet, allowedOrigin, false, http.StatusOK, allowedOrigin},
		{"чужой сайт читает данные", http.MethodGet, "https://evil.example", false, http.StatusOK, ""},
		{"чужой сайт меняет данные", http.MethodPost, "https://evil.example", false, http.StatusForbidden, ""},
		{"предварительный запрос разрешенного сайта", http.MethodOptions, allowedOrigin, true, http.StatusNoContent, allowedOrigin},
		{"предварительный запрос чужого сайта", http.MethodOptions, "https://evil.example", true, http.StatusMethodNotAllowed, ""},
		{"запрос без заголовка Origin", http.MethodGet, "", false, http.StatusOK, ""},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(tc.method, "/health", nil)
			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			if tc.preflight {
				req.Header.Set("Access-Control-Request-Method", http.MethodPost)
			}

			newTestRouter(discardLogger, testConfig()).ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("код ответа: получили %d, ожидали %d", rec.Code, tc.wantStatus)
			}
			if got := rec.Header().Get("Access-Control-Allow-Origin"); got != tc.wantOrigin {
				t.Errorf("Access-Control-Allow-Origin: получили %q, ожидали %q", got, tc.wantOrigin)
			}
			if tc.wantOrigin != "" {
				if got := rec.Header().Get("Access-Control-Allow-Credentials"); got != "true" {
					t.Errorf("Access-Control-Allow-Credentials: получили %q", got)
				}
				if !strings.Contains(rec.Header().Get("Vary"), "Origin") {
					t.Errorf("Vary: получили %q, ожидали Origin", rec.Header().Get("Vary"))
				}
			}
			if tc.preflight && tc.wantOrigin != "" && rec.Header().Get("Access-Control-Allow-Methods") == "" {
				t.Error("в ответе на предварительный запрос нет Access-Control-Allow-Methods")
			}
			if tc.wantStatus == http.StatusForbidden {
				if got := decodeError(t, rec).Code; got != "FORBIDDEN" {
					t.Errorf("code: получили %s, ожидали FORBIDDEN", got)
				}
			}
		})
	}
}

func TestBodyLimit(t *testing.T) {
	handler := limitBody(discardLogger, 10, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var dst map[string]any
		if readJSON(discardLogger, w, r, &dst) {
			w.WriteHeader(http.StatusNoContent)
		}
	}))

	tests := []struct {
		name          string
		body          string
		unknownLength bool
		wantStatus    int
	}{
		{"тело в пределах лимита", `{"a":1}`, false, http.StatusNoContent},
		{"размер известен заранее", `{"a":"bbbbbbbbbb"}`, false, http.StatusRequestEntityTooLarge},
		{"размер неизвестен", `{"a":"bbbbbbbbbb"}`, true, http.StatusRequestEntityTooLarge},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tc.body))
			if tc.unknownLength {
				req.ContentLength = -1
			}

			handler.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("код ответа: получили %d, ожидали %d", rec.Code, tc.wantStatus)
			}
			if tc.wantStatus == http.StatusRequestEntityTooLarge {
				if got := decodeError(t, rec).Code; got != "PAYLOAD_TOO_LARGE" {
					t.Errorf("code: получили %s, ожидали PAYLOAD_TOO_LARGE", got)
				}
			}
		})
	}
}

func TestRateLimiter(t *testing.T) {
	now := time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	limiter := newRateLimiter(2, time.Minute)
	limiter.now = func() time.Time { return now }

	for i := 1; i <= 2; i++ {
		if allowed, _ := limiter.allow("a"); !allowed {
			t.Fatalf("запрос %d должен быть разрешен", i)
		}
	}

	allowed, retryAfter := limiter.allow("a")
	if allowed {
		t.Fatal("третий запрос должен быть отклонен")
	}
	if retryAfter != time.Minute {
		t.Errorf("время ожидания: получили %v, ожидали %v", retryAfter, time.Minute)
	}
	if allowed, _ := limiter.allow("b"); !allowed {
		t.Error("другой клиент не должен быть ограничен")
	}

	now = now.Add(time.Minute)
	if allowed, _ := limiter.allow("a"); !allowed {
		t.Error("после окончания окна счетчик должен сбрасываться")
	}
	if len(limiter.counters) != 1 {
		t.Errorf("устаревшие записи не удалены: осталось %d", len(limiter.counters))
	}
}

func TestRateLimitMiddleware(t *testing.T) {
	cfg := testConfig()
	cfg.RateLimitPerMinute = 1
	router := newTestRouter(discardLogger, cfg)

	send := func(remoteAddr, forwardedFor string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		req.RemoteAddr = remoteAddr
		req.Header.Set("Origin", allowedOrigin)
		if forwardedFor != "" {
			req.Header.Set("X-Forwarded-For", forwardedFor)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	if rec := send("198.51.100.7:5000", ""); rec.Code != http.StatusOK {
		t.Fatalf("первый запрос: получили %d, ожидали %d", rec.Code, http.StatusOK)
	}

	rec := send("198.51.100.7:5001", "203.0.113.9")
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("второй запрос: получили %d, ожидали %d", rec.Code, http.StatusTooManyRequests)
	}
	if got := decodeError(t, rec).Code; got != "TOO_MANY_REQUESTS" {
		t.Errorf("code: получили %s, ожидали TOO_MANY_REQUESTS", got)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Error("в ответе нет заголовка Retry-After")
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != allowedOrigin {
		t.Errorf("в ответе 429 нет заголовков CORS: %q", got)
	}

	if rec := send("198.51.100.8:5000", ""); rec.Code != http.StatusOK {
		t.Errorf("запрос с другого IP: получили %d, ожидали %d", rec.Code, http.StatusOK)
	}
}
