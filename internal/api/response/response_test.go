package response

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/proxygate/proxygate/internal/apperr"
)

func TestErrorIncludesStableCode(t *testing.T) {
	rec := httptest.NewRecorder()
	Error(rec, apperr.WithCode(apperr.Conflictf("无法启用站点"), "site_application_disabled"))
	if rec.Code != http.StatusConflict {
		t.Fatalf("status=%d", rec.Code)
	}
	var body Envelope
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.ErrorCode != "site_application_disabled" {
		t.Fatalf("error_code=%q body=%s", body.ErrorCode, rec.Body.String())
	}
}

func TestErrorFieldCode(t *testing.T) {
	rec := httptest.NewRecorder()
	Error(rec, apperr.InvalidField("name", "站点名称不能为空"))
	var body Envelope
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.ErrorCode != "invalid.name" || body.Code != 400 {
		t.Fatalf("unexpected envelope: %+v", body)
	}
}
