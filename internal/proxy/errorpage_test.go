package proxy

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestProxyErrorHTMLEscaped(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Accept", "text/html")
	req = req.WithContext(context.WithValue(req.Context(), requestIDCtxKey{}, "<script>alert(1)</script>"))
	rec := httptest.NewRecorder()
	writeProxyError(rec, req, errNoHealthy)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status=%d", rec.Code)
	}
	if rec.Header().Get("Retry-After") == "" || rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("missing proxy error headers: %v", rec.Header())
	}
	body := rec.Body.String()
	if !strings.Contains(body, "后端服务暂时不可用") || strings.Contains(body, "<script>") {
		t.Fatalf("unexpected HTML: %s", body)
	}
	if strings.Contains(body, "no healthy") {
		t.Fatalf("internal error leaked: %s", body)
	}
}

func TestProxyErrorJSONAndHead(t *testing.T) {
	req := httptest.NewRequest(http.MethodHead, "/", nil)
	req.Header.Set("Accept", "application/json")
	rec := httptest.NewRecorder()
	writeProxyError(rec, req, errSiteNotFound)
	if rec.Code != http.StatusNotFound || rec.Body.Len() != 0 {
		t.Fatalf("HEAD status=%d body=%q", rec.Code, rec.Body.String())
	}
	req.Method = http.MethodGet
	rec = httptest.NewRecorder()
	writeProxyError(rec, req, errSiteNotFound)
	var got struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || got.Error.Code != "SITE_NOT_FOUND" {
		t.Fatalf("JSON error: %s %v", rec.Body.String(), err)
	}
}
