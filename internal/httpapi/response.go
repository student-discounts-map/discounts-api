package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
)

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

var statusErrors = map[int]errorBody{
	http.StatusBadRequest:            {Code: "BAD_REQUEST", Message: "Некорректный запрос"},
	http.StatusUnauthorized:          {Code: "UNAUTHORIZED", Message: "Требуется вход в аккаунт"},
	http.StatusForbidden:             {Code: "FORBIDDEN", Message: "Недостаточно прав для выполнения действия"},
	http.StatusNotFound:              {Code: "NOT_FOUND", Message: "Объект не найден"},
	http.StatusMethodNotAllowed:      {Code: "METHOD_NOT_ALLOWED", Message: "Метод не поддерживается"},
	http.StatusConflict:              {Code: "CONFLICT", Message: "Конфликт с текущим состоянием данных"},
	http.StatusRequestEntityTooLarge: {Code: "PAYLOAD_TOO_LARGE", Message: "Запрос слишком большой"},
	http.StatusTooManyRequests:       {Code: "TOO_MANY_REQUESTS", Message: "Слишком много запросов"},
	http.StatusInternalServerError:   {Code: "INTERNAL_ERROR", Message: "Внутренняя ошибка сервера"},
}

var errTrailingData = errors.New("после JSON-объекта есть лишние данные")

func writeJSON(logger *slog.Logger, w http.ResponseWriter, status int, payload any) {
	body, err := json.Marshal(payload)
	if err != nil {
		logger.Error("не удалось закодировать ответ", "error", err)
		writeError(logger, w, http.StatusInternalServerError, "")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := w.Write(body); err != nil {
		logger.Error("не удалось отправить ответ", "error", err)
	}
}

func writeError(logger *slog.Logger, w http.ResponseWriter, status int, message string) {
	body, ok := statusErrors[status]
	if !ok {
		status = http.StatusInternalServerError
		body = statusErrors[status]
	}
	if message != "" {
		body.Message = message
	}
	writeJSON(logger, w, status, body)
}

func readJSON(logger *slog.Logger, w http.ResponseWriter, r *http.Request, dst any) bool {
	err := decodeStrict(r.Body, dst)
	if err == nil {
		return true
	}

	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &tooLarge):
		writeError(logger, w, http.StatusRequestEntityTooLarge, "")
	case errors.Is(err, io.EOF):
		writeError(logger, w, http.StatusBadRequest, "Тело запроса пустое")
	default:
		writeError(logger, w, http.StatusBadRequest, "Некорректное тело запроса")
	}
	return false
}

func decodeStrict(body io.Reader, dst any) error {
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		return err
	}

	err := decoder.Decode(&struct{}{})
	if errors.Is(err, io.EOF) {
		return nil
	}
	if err == nil {
		return errTrailingData
	}
	return err
}
