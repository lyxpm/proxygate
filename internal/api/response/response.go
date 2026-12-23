// Package response defines the uniform API envelope and error translation.
package response

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"unicode"

	"github.com/proxygate/proxygate/internal/apperr"
)

// Envelope is the uniform response body.
type Envelope struct {
	Code      int    `json:"code"`
	ErrorCode string `json:"error_code,omitempty"`
	Message   string `json:"message"`
	Data      any    `json:"data,omitempty"`
}

// Page is the uniform paginated payload.
type Page struct {
	Items    any   `json:"items"`
	Total    int64 `json:"total"`
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
}

// JSON writes an envelope with the given status.
func JSON(w http.ResponseWriter, status, code int, message string, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(Envelope{Code: code, Message: message, Data: data})
}

// OK writes a successful response.
func OK(w http.ResponseWriter, data any) {
	JSON(w, http.StatusOK, 0, "success", data)
}

// Created writes a 201 response.
func Created(w http.ResponseWriter, data any) {
	JSON(w, http.StatusCreated, 0, "success", data)
}

// Error maps a service error to HTTP status and envelope.
func Error(w http.ResponseWriter, err error) {
	status, code := statusFor(err)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(Envelope{
		Code: code, ErrorCode: errorCodeFor(err), Message: userMessage(err),
	})
}

func errorCodeFor(err error) string {
	if code := apperr.CodeOf(err); code != "" {
		return code
	}
	if field := apperr.FieldOf(err); field != "" {
		return "invalid." + field
	}
	return string(apperr.KindOf(err))
}

func hasHan(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}

// userMessage keeps technical diagnostics in the server log. Clients only
// receive Chinese messages, with a generic fallback for untranslated errors.
func userMessage(err error) string {
	msg := apperr.MessageOf(err)
	if hasHan(msg) {
		return msg
	}
	switch apperr.KindOf(err) {
	case apperr.Invalid:
		return "请求参数不正确，请检查后重试"
	case apperr.NotFound:
		return "请求的资源不存在"
	case apperr.Conflict:
		return "当前操作与现有配置冲突"
	case apperr.Unauthorized:
		return "请先登录"
	case apperr.Forbidden:
		return "没有权限执行此操作"
	case apperr.TooMany:
		return "操作过于频繁，请稍后重试"
	case apperr.Unavailable:
		return "服务暂时不可用，请稍后重试"
	default:
		return "操作失败，请稍后重试"
	}
}

func statusFor(err error) (int, int) {
	switch apperr.KindOf(err) {
	case apperr.Invalid:
		return http.StatusBadRequest, 400
	case apperr.NotFound:
		return http.StatusNotFound, 404
	case apperr.Conflict:
		return http.StatusConflict, 409
	case apperr.Unauthorized:
		return http.StatusUnauthorized, 401
	case apperr.Forbidden:
		return http.StatusForbidden, 403
	case apperr.TooMany:
		return http.StatusTooManyRequests, 429
	case apperr.Unavailable:
		return http.StatusServiceUnavailable, 503
	default:
		return http.StatusInternalServerError, 500
	}
}

// Decode reads a JSON body with a size limit.
func Decode(r *http.Request, v any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(io.LimitReader(r.Body, 2<<20))
	if err := dec.Decode(v); err != nil {
		if errors.Is(err, io.EOF) {
			return apperr.Invalidf("请求体不能为空")
		}
		return apperr.Invalidf("请求体不是有效的 JSON")
	}
	return nil
}

// PageQuery normalises page/page_size query parameters.
func PageQuery(r *http.Request) (page, pageSize int) {
	page, pageSize = 1, 20
	if v := r.URL.Query().Get("page"); v != "" {
		if n, err := parseInt(v); err == nil && n > 0 {
			page = n
		}
	}
	if page > 1000 {
		page = 1000
	}
	if v := r.URL.Query().Get("page_size"); v != "" {
		if n, err := parseInt(v); err == nil && n > 0 && n <= 500 {
			pageSize = n
		}
	}
	return page, pageSize
}

func parseInt(v string) (int, error) {
	var n int
	for _, c := range v {
		if c < '0' || c > '9' {
			return 0, errors.New("not a number")
		}
		n = n*10 + int(c-'0')
	}
	return n, nil
}
