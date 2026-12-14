package httpapi

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func decodeError(t *testing.T, rec *httptest.ResponseRecorder) errorBody {
	t.Helper()

	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type: получили %q, ожидали application/json", got)
	}
	var body errorBody
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("тело ответа не является JSON ошибки: %s", rec.Body.String())
	}
	return body
}

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)

	newTestRouter(discardLogger, testConfig()).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("код ответа: получили %d, ожидали %d", rec.Code, http.StatusOK)
	}
	if got, want := rec.Body.String(), `{"status":"ok"}`; got != want {
		t.Errorf("тело ответа: получили %s, ожидали %s", got, want)
	}
}

func TestRoutingErrors(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
		wantCode   string
	}{
		{"неизвестный адрес", http.MethodGet, "/unknown", http.StatusNotFound, "NOT_FOUND"},
		{"неверный метод", http.MethodPost, "/health", http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(tc.method, tc.path, nil)

			newTestRouter(discardLogger, testConfig()).ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("код ответа: получили %d, ожидали %d", rec.Code, tc.wantStatus)
			}
			if got := decodeError(t, rec).Code; got != tc.wantCode {
				t.Errorf("code: получили %s, ожидали %s", got, tc.wantCode)
			}
			if tc.wantStatus == http.StatusMethodNotAllowed && !strings.Contains(rec.Header().Get("Allow"), "GET") {
				t.Errorf("заголовок Allow: получили %q, ожидали GET", rec.Header().Get("Allow"))
			}
		})
	}
}

func TestRequestLog(t *testing.T) {
	var logs bytes.Buffer
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/unknown?token=secret", nil)

	newTestRouter(slog.New(slog.NewTextHandler(&logs, nil)), testConfig()).ServeHTTP(rec, req)

	for _, want := range []string{"method=GET", "path=/unknown", "status=404"} {
		if !strings.Contains(logs.String(), want) {
			t.Errorf("в логе нет %q: %s", want, logs.String())
		}
	}
	if strings.Contains(logs.String(), "secret") {
		t.Errorf("в лог попали параметры запроса: %s", logs.String())
	}
}

func TestRecoverPanics(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logs, nil))
	broken := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("подробности сбоя")
	})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)

	logRequests(logger, recoverPanics(logger, broken)).ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("код ответа: получили %d, ожидали %d", rec.Code, http.StatusInternalServerError)
	}
	if got := decodeError(t, rec).Code; got != "INTERNAL_ERROR" {
		t.Errorf("code: получили %s, ожидали INTERNAL_ERROR", got)
	}
	if strings.Contains(rec.Body.String(), "подробности сбоя") {
		t.Errorf("подробности сбоя попали в ответ: %s", rec.Body.String())
	}
	for _, want := range []string{"подробности сбоя", "status=500"} {
		if !strings.Contains(logs.String(), want) {
			t.Errorf("в логе нет %q: %s", want, logs.String())
		}
	}
}
