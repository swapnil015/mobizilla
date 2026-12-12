package httpx

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"strings"
)

// DefaultMaxBody is the default request body limit (64 KB).
const DefaultMaxBody = 64 << 10

// WriteJSON encodes v with the given status. Encoding happens into a buffer first
// so an encoding failure can still produce a clean 500.
func WriteJSON(w http.ResponseWriter, status int, v any) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(true)
	if err := enc.Encode(v); err != nil {
		slog.Error("encode response", "err", err.Error())
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = io.WriteString(w, `{"error":{"code":"internal_error","message":"Something went wrong on our side. Please try again."}}`+"\n")
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(buf.Bytes())
}

// NoContent writes 204.
func NoContent(w http.ResponseWriter) { w.WriteHeader(http.StatusNoContent) }

// Decode reads a JSON body strictly into dst:
//   - Content-Type must be application/json
//   - body is capped with http.MaxBytesReader (maxBytes, default 64 KB) -> 413
//   - unknown fields are rejected -> 400
//   - trailing data after the first JSON value is rejected -> 400
func Decode(w http.ResponseWriter, r *http.Request, dst any, maxBytes int64) error {
	if maxBytes <= 0 {
		maxBytes = DefaultMaxBody
	}
	ct := r.Header.Get("Content-Type")
	mt, _, err := mime.ParseMediaType(ct)
	if err != nil || mt != "application/json" {
		return NewError(http.StatusUnsupportedMediaType, "unsupported_media_type", "Content-Type must be application/json")
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return translateDecodeError(err)
	}
	// Reject anything after the first value (including a second object).
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			return tooLarge()
		}
		return NewError(http.StatusBadRequest, "invalid_json", "Request body must contain a single JSON object")
	}
	return nil
}

func tooLarge() *Error {
	return NewError(http.StatusRequestEntityTooLarge, "payload_too_large", "Request body is too large")
}

func translateDecodeError(err error) *Error {
	var (
		syntaxErr *json.SyntaxError
		typeErr   *json.UnmarshalTypeError
		mbe       *http.MaxBytesError
	)
	switch {
	case errors.As(err, &mbe):
		return tooLarge()
	case errors.Is(err, io.EOF):
		return NewError(http.StatusBadRequest, "invalid_json", "Request body must not be empty")
	case errors.Is(err, io.ErrUnexpectedEOF), errors.As(err, &syntaxErr):
		return NewError(http.StatusBadRequest, "invalid_json", "Request body is not valid JSON")
	case errors.As(err, &typeErr):
		field := typeErr.Field
		if field == "" {
			return NewError(http.StatusBadRequest, "invalid_json", "Request body has the wrong shape")
		}
		e := Validation(fmt.Sprintf("Field %q has the wrong type", field), map[string]string{field: "wrong_type"})
		return e
	case strings.HasPrefix(err.Error(), "json: unknown field "):
		name := strings.Trim(strings.TrimPrefix(err.Error(), "json: unknown field "), `"`)
		if len(name) > 40 {
			name = name[:40]
		}
		return &Error{Status: http.StatusBadRequest, Code: "unknown_field", Message: fmt.Sprintf("Unknown field %q", name), Fields: map[string]string{name: "unknown"}}
	default:
		return NewError(http.StatusBadRequest, "invalid_json", "Request body is not valid JSON")
	}
}
