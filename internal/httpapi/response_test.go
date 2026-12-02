package httpapi

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestReadJSON(t *testing.T) {
	type payload struct {
		Name string `json:"name"`
	}

	tests := []struct {
		name       string
		body       string
		limit      int64
		wantStatus int
		wantCode   string
	}{
		{"корректный JSON", `{"name":"кофейня"}`, 0, http.StatusOK, ""},
		{"пустое тело", ``, 0, http.StatusBadRequest, "BAD_REQUEST"},
		{"оборванный JSON", `{"name":`, 0, http.StatusBadRequest, "BAD_REQUEST"},
		{"неизвестное поле", `{"name":"a","extra":1}`, 0, http.StatusBadRequest, "BAD_REQUEST"},
		{"неверный тип поля", `{"name":1}`, 0, http.StatusBadRequest, "BAD_REQUEST"},
		{"лишние данные", `{"name":"a"}{"name":"b"}`, 0, http.StatusBadRequest, "BAD_REQUEST"},
		{"слишком большое тело", `{"name":"aaaaaaaaaa"}`, 5, http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tc.body))
			if tc.limit > 0 {
				req.Body = http.MaxBytesReader(rec, req.Body, tc.limit)
			}

			var got payload
			ok := readJSON(slog.New(slog.DiscardHandler), rec, req, &got)

			if rec.Code != tc.wantStatus {
				t.Fatalf("код ответа: получили %d, ожидали %d", rec.Code, tc.wantStatus)
			}
			if ok != (tc.wantCode == "") {
				t.Fatalf("результат readJSON: получили %t", ok)
			}
			if ok && got.Name != "кофейня" {
				t.Errorf("поле name: получили %q", got.Name)
			}
			if !ok {
				if code := decodeError(t, rec).Code; code != tc.wantCode {
					t.Errorf("code: получили %s, ожидали %s", code, tc.wantCode)
				}
			}
		})
	}
}

func TestWriteErrorUnknownStatus(t *testing.T) {
	rec := httptest.NewRecorder()

	writeError(slog.New(slog.DiscardHandler), rec, http.StatusTeapot, "")

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("код ответа: получили %d, ожидали %d", rec.Code, http.StatusInternalServerError)
	}
	if got := decodeError(t, rec).Code; got != "INTERNAL_ERROR" {
		t.Errorf("code: получили %s, ожидали INTERNAL_ERROR", got)
	}
}
