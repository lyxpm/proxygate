package proxy

import (
	"bytes"
	"encoding/json"
	"html/template"
	"net/http"
	"strings"
)

type proxyErrorSpec struct {
	Status     int
	Code       string
	Title      string
	Message    string
	RetryAfter string
}

var (
	errProxyNotReady   = proxyErrorSpec{Status: http.StatusServiceUnavailable, Code: "PROXY_NOT_READY", Title: "服务暂不可用", Message: "ProxyGate 正在准备中，请稍后重试。", RetryAfter: "5"}
	errSiteNotFound    = proxyErrorSpec{Status: http.StatusNotFound, Code: "SITE_NOT_FOUND", Title: "站点未启用或不存在", Message: "当前域名没有可用的站点。"}
	errForbidden       = proxyErrorSpec{Status: http.StatusForbidden, Code: "ACCESS_DENIED", Title: "当前网络无法访问此站点", Message: "请稍后重试，或联系站点管理员。"}
	errRequestTooLarge = proxyErrorSpec{Status: http.StatusRequestEntityTooLarge, Code: "REQUEST_TOO_LARGE", Title: "请求内容过大", Message: "请求内容超过站点允许的大小。"}
	errRateLimited     = proxyErrorSpec{Status: http.StatusTooManyRequests, Code: "RATE_LIMITED", Title: "访问过于频繁", Message: "请稍后重试。", RetryAfter: "1"}
	errSiteBusy        = proxyErrorSpec{Status: http.StatusServiceUnavailable, Code: "SITE_BUSY", Title: "当前访问人数较多", Message: "请稍后重试。", RetryAfter: "1"}
	errNoHealthy       = proxyErrorSpec{Status: http.StatusServiceUnavailable, Code: "SERVICE_UNAVAILABLE", Title: "后端服务暂时不可用", Message: "后端服务暂时无法处理请求，请稍后重试。", RetryAfter: "5"}
	errBadGateway      = proxyErrorSpec{Status: http.StatusBadGateway, Code: "BAD_GATEWAY", Title: "无法连接到后端服务", Message: "ProxyGate 暂时无法连接到后端服务，请稍后重试。"}
	errGatewayTimeout  = proxyErrorSpec{Status: http.StatusGatewayTimeout, Code: "GATEWAY_TIMEOUT", Title: "后端服务响应超时", Message: "后端服务响应超时，请稍后重试。"}
)

var proxyErrorTemplate = template.Must(template.New("proxy-error").Parse(`<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>{{.Title}} · ProxyGate</title>
<style>
:root{color-scheme:light dark}
*{box-sizing:border-box}
body{margin:0;min-height:100vh;display:grid;place-items:center;padding:28px;background:#f3f6fa;color:#172033;font-family:system-ui,-apple-system,"Segoe UI",sans-serif}
main{width:min(520px,100%);background:#fff;border:1px solid #e3e9f2;border-radius:16px;padding:34px;box-shadow:0 12px 40px rgba(21,42,79,.08)}
.brand{font-size:14px;font-weight:700;letter-spacing:.08em;color:#0f766e;margin-bottom:26px}
h1{font-size:25px;margin:0 0 12px;font-weight:650}
p{font-size:15px;line-height:1.75;margin:0;color:#526078}
.meta{margin-top:24px;padding-top:14px;border-top:1px solid #edf1f6;color:#8390a3;font-size:12px}
code{font:inherit}
@media (prefers-color-scheme:dark){body{background:#0e141d;color:#e6edf7}main{background:#151e2b;border-color:#263446}.meta{border-color:#263446}p{color:#a9b7ca}}
</style>
</head>
<body><main>
<div class="brand">ProxyGate</div>
<h1>{{.Title}}</h1>
<p>{{.Message}}</p>
<div class="meta">状态码 <code>{{.Status}}</code>{{if .RequestID}} · 请求编号 <code>{{.RequestID}}</code>{{end}}</div>
</main></body>
</html>`))

func wantsJSONError(r *http.Request) bool {
	accept := strings.ToLower(r.Header.Get("Accept"))
	return strings.Contains(accept, "application/json") && !strings.Contains(accept, "text/html")
}

func writeProxyError(w http.ResponseWriter, r *http.Request, spec proxyErrorSpec) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if spec.RetryAfter != "" {
		w.Header().Set("Retry-After", spec.RetryAfter)
	}
	requestID, _ := r.Context().Value(requestIDCtxKey{}).(string)
	if wantsJSONError(r) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(spec.Status)
		if r.Method != http.MethodHead {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"error": map[string]any{"code": spec.Code, "message": spec.Message, "request_id": requestID},
			})
		}
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; base-uri 'none'; frame-ancestors 'none'")
	var buf bytes.Buffer
	_ = proxyErrorTemplate.Execute(&buf, struct {
		proxyErrorSpec
		RequestID string
	}{spec, requestID})
	w.WriteHeader(spec.Status)
	if r.Method != http.MethodHead {
		_, _ = w.Write(buf.Bytes())
	}
}
