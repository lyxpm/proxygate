// Package site implements virtual-host business rules: validation, domain
// conflict detection, certificate coverage and persistence.
package site

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"regexp"
	"strings"
	"time"

	"github.com/proxygate/proxygate/internal/apperr"
	"github.com/proxygate/proxygate/internal/storage"
)

// Header is one header rule.
type Header struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// Options is stored as JSON in sites.extra_config.
type Options struct {
	StripPrefix            string   `json:"stripPrefix"`
	AddPrefix              string   `json:"addPrefix"`
	RequestHeaders         []Header `json:"requestHeaders"`
	ResponseHeaders        []Header `json:"responseHeaders"`
	UpstreamSNI            string   `json:"upstreamSni"`
	UpstreamTLSVerify      *bool    `json:"upstreamTlsVerify,omitempty"`
	KeepAlive              *bool    `json:"keepAlive,omitempty"`
	UseUpstreamHost        bool     `json:"useUpstreamHost"`
	ForwardClientIP        *bool    `json:"forwardClientIp,omitempty"`
	BufferSize             int      `json:"bufferSize"`
	IPMode                 string   `json:"ipMode"`
	IPList                 []string `json:"ipList"`
	ConnectionLimitEnabled bool     `json:"connectionLimitEnabled"`
	ConnectionLimit        int      `json:"connectionLimit"`
	RateLimitEnabled       bool     `json:"rateLimitEnabled"`
	RateLimitPerSecond     int      `json:"rateLimitPerSecond"`
	RateLimitBurst         int      `json:"rateLimitBurst"`
}

// DefaultOptions returns the defaults applied to new sites.
func DefaultOptions() Options {
	t := true
	return Options{UpstreamTLSVerify: &t, KeepAlive: &t, ForwardClientIP: &t, BufferSize: 32 * 1024}
}

// Input is the create/update payload.
type Input struct {
	Name            string   `json:"name"`
	Enabled         *bool    `json:"enabled"`
	ListenPort      int      `json:"listen_port"`
	Domains         []string `json:"domains"`
	Protocol        string   `json:"protocol"`
	ApplicationID   uint     `json:"application_id"`
	ApplicationCode string   `json:"application_code"`
	CertificateID   *uint    `json:"certificate_id"`
	CertificateCode *string  `json:"certificate_code"`
	RedirectHTTPS   bool     `json:"redirect_https"`
	ProxyTimeout    int      `json:"proxy_timeout"`
	MaxBodySize     int64    `json:"max_body_size"`
	Remark          string   `json:"remark"`
	Options         Options  `json:"options"`
}

// Service applies site rules.
type Service struct {
	store        *storage.Store
	reload       func(context.Context) error
	mutationLock func() func()
}

// NewService creates a site service.
func NewService(store *storage.Store, reload func(context.Context) error) *Service {
	return &Service{store: store, reload: reload}
}

// List returns all sites with associations.
func (s *Service) List(ctx context.Context) ([]storage.Site, error) {
	return s.store.ListSites(ctx)
}

func (s *Service) SetMutationLocker(lock func() func()) { s.mutationLock = lock }

func (s *Service) lockMutation() func() {
	if s.mutationLock != nil {
		return s.mutationLock()
	}
	return func() {}
}

// Get returns one site.
func (s *Service) Get(ctx context.Context, id uint) (*storage.Site, error) {
	site, err := s.store.GetSite(ctx, id)
	if errors.Is(err, storage.ErrNotFound) {
		return nil, apperr.NotFoundf("site %d not found", id)
	}
	return site, err
}

// GetByCode returns one site by its immutable business code.
func (s *Service) GetByCode(ctx context.Context, code string) (*storage.Site, error) {
	site, err := s.store.GetSiteByCode(ctx, code)
	if errors.Is(err, storage.ErrNotFound) {
		return nil, apperr.NotFoundf("site %s not found", code)
	}
	return site, err
}

// Create validates and inserts a site.
func (s *Service) Create(ctx context.Context, in Input) (*storage.Site, error) {
	unlock := s.lockMutation()
	defer unlock()
	sites, err := s.store.ListSites(ctx)
	if err != nil {
		return nil, err
	}
	site, err := s.build(ctx, in, nil, sites)
	if err != nil {
		return nil, err
	}
	if err := s.store.CreateSite(ctx, site); err != nil {
		return nil, mapDBError(err)
	}
	if err := s.reload(ctx); err != nil {
		_ = s.store.DeleteSite(ctx, site.ID)
		_ = s.reload(ctx)
		return nil, apperr.Internalf(err, "配置应用失败，已撤销新建站点")
	}
	return s.store.GetSite(ctx, site.ID)
}

// Update validates and saves a site.
func (s *Service) Update(ctx context.Context, id uint, in Input) (*storage.Site, error) {
	unlock := s.lockMutation()
	defer unlock()
	current, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	sites, err := s.store.ListSites(ctx)
	if err != nil {
		return nil, err
	}
	site, err := s.build(ctx, in, current, sites)
	if err != nil {
		return nil, err
	}
	site.ID = current.ID
	site.CreatedAt = current.CreatedAt
	if err := s.store.UpdateSite(ctx, site); err != nil {
		return nil, mapDBError(err)
	}
	if err := s.reload(ctx); err != nil {
		// Do not leave the database ahead of the serving runtime.
		if rollbackErr := s.store.UpdateSite(ctx, current); rollbackErr != nil {
			_ = s.reload(ctx)
			return nil, apperr.Internalf(fmt.Errorf("%w; rollback: %v", err, rollbackErr), "配置应用失败，且回滚数据库失败；请刷新确认当前配置")
		}
		_ = s.reload(ctx)
		return nil, apperr.Internalf(err, "配置应用失败，已回滚到之前的配置")
	}
	return s.store.GetSite(ctx, id)
}

// Delete removes a site.
func (s *Service) Delete(ctx context.Context, id uint) error {
	unlock := s.lockMutation()
	defer unlock()
	site, err := s.Get(ctx, id)
	if err != nil {
		return err
	}
	if err := s.store.DeleteSite(ctx, id); err != nil {
		return err
	}
	if err := s.reload(ctx); err != nil {
		if restoreErr := s.store.CreateSite(ctx, site); restoreErr != nil {
			return apperr.Internalf(err, "配置应用失败，且恢复被删除的站点失败；请刷新确认当前配置: %s", restoreErr)
		}
		_ = s.reload(ctx)
		return apperr.Internalf(err, "配置应用失败，已恢复被删除的站点")
	}
	return nil
}

// SetEnabled toggles a site and reapplies the runtime.
func (s *Service) SetEnabled(ctx context.Context, id uint, enabled bool) (*storage.Site, error) {
	unlock := s.lockMutation()
	defer unlock()
	site, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if enabled {
		if err := s.validateEnabledSite(ctx, site); err != nil {
			return nil, err
		}
	}
	previous := site.Enabled
	site.Enabled = enabled
	if err := s.store.UpdateSite(ctx, site); err != nil {
		return nil, err
	}
	if err := s.reload(ctx); err != nil {
		site.Enabled = previous
		if rollbackErr := s.store.UpdateSite(ctx, site); rollbackErr != nil {
			_ = s.reload(ctx)
			return nil, apperr.Internalf(fmt.Errorf("%w; rollback: %v", err, rollbackErr), "配置应用失败，且回滚数据库失败；请刷新确认当前配置")
		}
		_ = s.reload(ctx)
		return nil, apperr.Internalf(err, "配置应用失败，已回滚到之前的配置")
	}
	return s.store.GetSite(ctx, id)
}

func (s *Service) validateEnabledSite(ctx context.Context, site *storage.Site) error {
	up, err := s.store.GetApplication(ctx, site.ApplicationID)
	if errors.Is(err, storage.ErrNotFound) {
		return apperr.WithCode(apperr.Conflictf("无法启用站点“%s”：关联的应用服务不存在，请重新选择应用服务。", site.Name), "site_application_missing")
	}
	if err != nil {
		return err
	}
	if !up.Enabled {
		return apperr.WithCode(apperr.Conflictf("无法启用站点“%s”：关联的应用服务“%s”已禁用，请先启用应用服务。", site.Name, up.Name), "site_application_disabled")
	}
	usable := 0
	for _, n := range up.Nodes {
		if n.Enabled {
			usable++
		}
	}
	if usable == 0 {
		return apperr.WithCode(apperr.Conflictf("无法启用站点“%s”：关联的应用服务“%s”没有启用的后端节点。", site.Name, up.Name), "site_application_no_nodes")
	}
	if all, err := s.store.ListSites(ctx); err != nil {
		return err
	} else if err := checkConflicts(all, site, site.Domains, site.ListenPort, site.Protocol); err != nil {
		return err
	}
	if site.Protocol != "https" {
		return nil
	}
	if site.CertificateID == nil {
		return apperr.InvalidField("certificate_code", "HTTPS 站点必须先选择证书")
	}
	cert, err := s.store.GetCertificate(ctx, *site.CertificateID)
	if errors.Is(err, storage.ErrNotFound) {
		return apperr.WithCode(apperr.Conflictf("无法启用站点“%s”：关联的 HTTPS 证书不存在，请重新选择证书。", site.Name), "site_certificate_missing")
	}
	if err != nil {
		return err
	}
	if cert.Status != "valid" {
		return apperr.WithCode(apperr.Conflictf("无法启用站点“%s”：关联的证书尚未生效或状态无效。", site.Name), "site_certificate_invalid")
	}
	if cert.ExpiresAt != nil && cert.ExpiresAt.Before(time.Now()) {
		return apperr.WithCode(apperr.Conflictf("无法启用站点“%s”：关联的证书已过期，请先续期或重新选择证书。", site.Name), "site_certificate_expired")
	}
	for _, d := range site.Domains {
		if !certificateCovers(cert.Domains, d) {
			return apperr.WithCode(apperr.Conflictf("无法启用站点“%s”：证书不覆盖域名“%s”。", site.Name, d), "site_certificate_domain_mismatch")
		}
	}
	return nil
}

func (s *Service) build(ctx context.Context, in Input, current *storage.Site, all []storage.Site) (*storage.Site, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, apperr.InvalidField("name", "站点名称不能为空")
	}
	if len(name) > 128 {
		return nil, apperr.InvalidField("name", "站点名称过长")
	}
	protocol := strings.ToLower(strings.TrimSpace(in.Protocol))
	if protocol == "" {
		protocol = "http"
	}
	if protocol != "http" && protocol != "https" {
		return nil, apperr.InvalidField("protocol", "协议必须是 HTTP 或 HTTPS")
	}
	port := in.ListenPort
	if port == 0 {
		if protocol == "https" {
			port = 443
		} else {
			port = 80
		}
	}
	if port < 1 || port > 65535 {
		return nil, apperr.InvalidField("listen_port", "监听端口必须在 1 到 65535 之间")
	}
	if in.RedirectHTTPS && protocol != "https" {
		return nil, apperr.InvalidField("redirect_https", "只有 HTTPS 站点可以启用强制跳转 HTTPS")
	}
	if in.RedirectHTTPS && port != 443 {
		return nil, apperr.InvalidField("redirect_https", "强制跳转 HTTPS 仅支持 443 端口")
	}
	domains, err := normalizeDomains(in.Domains)
	if err != nil {
		return nil, err
	}
	if len(domains) == 0 {
		return nil, apperr.InvalidField("domains", "至少需要填写一个域名")
	}
	if code := strings.TrimSpace(in.ApplicationCode); code != "" {
		up, err := s.store.GetApplicationByCode(ctx, code)
		if errors.Is(err, storage.ErrNotFound) {
			return nil, apperr.InvalidField("application_code", "所选应用服务不存在")
		}
		if err != nil {
			return nil, err
		}
		in.ApplicationID = up.ID
	}
	if in.ApplicationID == 0 {
		return nil, apperr.InvalidField("application_id", "必须选择应用服务")
	}
	up, err := s.store.GetApplication(ctx, in.ApplicationID)
	if errors.Is(err, storage.ErrNotFound) {
		return nil, apperr.InvalidField("application_id", "所选应用服务不存在")
	}
	if err != nil {
		return nil, err
	}
	if !up.Enabled {
		return nil, apperr.InvalidField("application_id", "所选应用服务已禁用")
	}
	usable := 0
	for _, n := range up.Nodes {
		if n.Enabled {
			usable++
		}
	}
	if usable == 0 {
		return nil, apperr.InvalidField("application_id", "所选应用服务没有启用的后端节点")
	}
	var cert *storage.Certificate
	if in.CertificateCode != nil && strings.TrimSpace(*in.CertificateCode) != "" {
		cert, err = s.store.GetCertificateByCode(ctx, strings.TrimSpace(*in.CertificateCode))
		if errors.Is(err, storage.ErrNotFound) {
			return nil, apperr.InvalidField("certificate_code", "所选证书不存在")
		}
		if err != nil {
			return nil, err
		}
		in.CertificateID = &cert.ID
	}
	if cert == nil && in.CertificateID != nil && *in.CertificateID != 0 {
		cert, err = s.store.GetCertificate(ctx, *in.CertificateID)
		if errors.Is(err, storage.ErrNotFound) {
			return nil, apperr.InvalidField("certificate_id", "所选证书不存在")
		}
		if err != nil {
			return nil, err
		}
	}
	if protocol == "https" {
		if cert == nil {
			return nil, apperr.InvalidField("certificate_id", "HTTPS 站点必须选择证书")
		}
		if cert.Status != "valid" {
			return nil, apperr.InvalidField("certificate_id", "证书尚未生效或状态无效")
		}
		if cert.ExpiresAt != nil && cert.ExpiresAt.Before(time.Now()) {
			return nil, apperr.InvalidField("certificate_id", "证书已过期，请先续期或重新选择证书")
		}
		for _, d := range domains {
			if !certificateCovers(cert.Domains, d) {
				return nil, apperr.InvalidField("certificate_id", fmt.Sprintf("证书不覆盖域名 %s", d))
			}
		}
	} else if cert != nil {
		return nil, apperr.InvalidField("certificate_id", "HTTP 站点不能选择证书")
	}
	timeout := in.ProxyTimeout
	if timeout < 0 || timeout > 3600 {
		return nil, apperr.InvalidField("proxy_timeout", "请求超时必须在 0 到 3600 秒之间")
	}
	if in.MaxBodySize < 0 || in.MaxBodySize > 1<<40 {
		return nil, apperr.InvalidField("max_body_size", "最大请求体必须在 0 到 1 TiB 之间")
	}
	opts, err := normalizeOptions(in.Options)
	if err != nil {
		return nil, err
	}
	extra, err := json.Marshal(opts)
	if err != nil {
		return nil, err
	}
	if err := checkConflicts(all, current, domains, port, protocol); err != nil {
		return nil, err
	}
	site := &storage.Site{
		Name: name, Enabled: boolOr(in.Enabled, true), ListenPort: port,
		Domains: domains, Protocol: protocol, ApplicationID: in.ApplicationID,
		CertificateID: in.CertificateID, RedirectHTTPS: in.RedirectHTTPS,
		ProxyTimeout: timeout, MaxBodySize: in.MaxBodySize,
		ExtraConfig: string(extra), Remark: strings.TrimSpace(in.Remark),
	}
	if current != nil {
		site.Code = current.Code
		site.CreatedAt = current.CreatedAt
	}
	return site, nil
}

// DecodeOptions reads options with defaults for missing fields.
func DecodeOptions(raw string) (Options, error) {
	opts := DefaultOptions()
	if strings.TrimSpace(raw) == "" {
		return opts, nil
	}
	if err := json.Unmarshal([]byte(raw), &opts); err != nil {
		return opts, err
	}
	if opts.BufferSize == 0 {
		opts.BufferSize = 32 * 1024
	}
	if opts.UpstreamTLSVerify == nil {
		t := true
		opts.UpstreamTLSVerify = &t
	}
	if opts.KeepAlive == nil {
		t := true
		opts.KeepAlive = &t
	}
	if opts.ForwardClientIP == nil {
		t := true
		opts.ForwardClientIP = &t
	}
	return opts, nil
}

func normalizeOptions(in Options) (Options, error) {
	out := DefaultOptions()
	out.StripPrefix = strings.TrimSpace(in.StripPrefix)
	out.AddPrefix = strings.TrimSpace(in.AddPrefix)
	out.UpstreamSNI = strings.TrimSpace(in.UpstreamSNI)
	out.UseUpstreamHost = in.UseUpstreamHost
	out.BufferSize = in.BufferSize
	if out.BufferSize == 0 {
		out.BufferSize = 32 * 1024
	}
	if out.BufferSize < 1024 || out.BufferSize > 1<<20 {
		return out, apperr.InvalidField("options.bufferSize", "缓冲区大小必须在 1 KiB 到 1 MiB 之间")
	}
	if out.StripPrefix != "" && !strings.HasPrefix(out.StripPrefix, "/") {
		return out, apperr.InvalidField("options.stripPrefix", "剥离路径前缀必须以 / 开头")
	}
	if out.AddPrefix != "" && !strings.HasPrefix(out.AddPrefix, "/") {
		return out, apperr.InvalidField("options.addPrefix", "追加路径前缀必须以 / 开头")
	}
	if in.UpstreamTLSVerify != nil {
		out.UpstreamTLSVerify = in.UpstreamTLSVerify
	}
	if in.KeepAlive != nil {
		out.KeepAlive = in.KeepAlive
	}
	if in.ForwardClientIP != nil {
		out.ForwardClientIP = in.ForwardClientIP
	}
	for _, h := range append(append([]Header{}, in.RequestHeaders...), in.ResponseHeaders...) {
		if !validHeaderName(h.Name) {
			return out, apperr.InvalidField("options", fmt.Sprintf("Header 名称无效：%q", h.Name))
		}
		if strings.ContainsAny(h.Value, "\r\n") {
			return out, apperr.InvalidField("options", "Header 值不能包含换行符")
		}
	}
	out.RequestHeaders = in.RequestHeaders
	out.ResponseHeaders = in.ResponseHeaders
	mode := strings.ToLower(strings.TrimSpace(in.IPMode))
	if mode != "" && mode != "allow" && mode != "deny" {
		return out, apperr.InvalidField("options.ipMode", "IP 模式必须是允许列表或拒绝列表")
	}
	out.IPMode = mode
	out.IPList = nil
	seen := make(map[string]bool)
	for _, raw := range in.IPList {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			continue
		}
		cidr, err := normalizeCIDR(raw)
		if err != nil {
			return out, apperr.InvalidField("options.ipList", fmt.Sprintf("IP 或 CIDR 格式无效：%q", raw))
		}
		if !seen[cidr] {
			seen[cidr] = true
			out.IPList = append(out.IPList, cidr)
		}
	}
	if mode != "" && len(out.IPList) == 0 {
		return out, apperr.InvalidField("options.ipList", "启用 IP 访问控制时至少需要一个 IP 或 CIDR")
	}
	out.ConnectionLimitEnabled = in.ConnectionLimitEnabled
	out.ConnectionLimit = 0
	if out.ConnectionLimitEnabled {
		if in.ConnectionLimit < 1 || in.ConnectionLimit > 100000 {
			return out, apperr.InvalidField("options.connectionLimit", "最大并发连接数必须在 1 到 100000 之间")
		}
		out.ConnectionLimit = in.ConnectionLimit
	}
	out.RateLimitEnabled = in.RateLimitEnabled
	out.RateLimitPerSecond = 0
	out.RateLimitBurst = 0
	if out.RateLimitEnabled {
		if in.RateLimitPerSecond < 1 || in.RateLimitPerSecond > 100000 {
			return out, apperr.InvalidField("options.rateLimitPerSecond", "每秒请求数必须在 1 到 100000 之间")
		}
		if in.RateLimitBurst < 1 || in.RateLimitBurst > 100000 {
			return out, apperr.InvalidField("options.rateLimitBurst", "突发量必须在 1 到 100000 之间")
		}
		out.RateLimitPerSecond = in.RateLimitPerSecond
		out.RateLimitBurst = in.RateLimitBurst
	}
	return out, nil
}

func normalizeCIDR(raw string) (string, error) {
	if strings.Contains(raw, "/") {
		_, network, err := net.ParseCIDR(raw)
		if err != nil {
			return "", err
		}
		return network.String(), nil
	}
	ip := net.ParseIP(raw)
	if ip == nil {
		return "", fmt.Errorf("invalid IP")
	}
	if ip.To4() != nil {
		return ip.String() + "/32", nil
	}
	return ip.String() + "/128", nil
}

var headerName = regexp.MustCompile(`^[!#$%&'*+\-.^_` + "`" + `|~0-9A-Za-z]+$`)

func validHeaderName(name string) bool { return headerName.MatchString(strings.TrimSpace(name)) }

var domainRE = regexp.MustCompile(`^(\*\.)?([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)(\.[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?)*$`)

func normalizeDomains(in []string) ([]string, error) {
	out := make([]string, 0, len(in))
	seen := make(map[string]bool)
	for _, raw := range in {
		d := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), ".")
		if d == "" {
			continue
		}
		if d != "*" && net.ParseIP(d) == nil && (len(d) > 253 || !domainRE.MatchString(d)) {
			return nil, apperr.InvalidField("domains", fmt.Sprintf("域名格式无效：%q", raw))
		}
		if seen[d] {
			continue
		}
		seen[d] = true
		out = append(out, d)
	}
	return out, nil
}

func checkConflicts(all []storage.Site, current *storage.Site, domains []string, port int, protocol string) error {
	for _, other := range all {
		if current != nil && other.ID == current.ID {
			continue
		}
		if other.ListenPort != port {
			continue
		}
		if other.Protocol != protocol && other.Enabled {
			return apperr.WithCode(apperr.Conflictf("端口 %d 已被 %s 站点使用", port, other.Protocol), "site_conflict")
		}
		if !other.Enabled {
			continue
		}
		for _, a := range domains {
			for _, b := range other.Domains {
				if domainsConflict(a, b) {
					return apperr.WithCode(apperr.Conflictf("域名 %s 与站点 %q 冲突", a, other.Name), "site_conflict")
				}
			}
		}
	}
	return nil
}

// domainsConflict reports whether two patterns cannot coexist unambiguously.
// Exact and wildcard overlap is allowed because exact matches win at runtime.
func domainsConflict(a, b string) bool {
	if a == b {
		return true
	}
	if a == "*" || b == "*" {
		return true
	}
	return false
}

// CertificateCovers reports whether a certificate's DNS names cover host.
func CertificateCovers(patterns []string, host string) bool {
	return certificateCovers(patterns, host)
}

func certificateCovers(patterns []string, host string) bool {
	host = strings.ToLower(host)
	for _, raw := range patterns {
		p := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(raw), "."))
		if p == host {
			return true
		}
		if strings.HasPrefix(p, "*.") {
			root := strings.TrimPrefix(p, "*.")
			if i := strings.IndexByte(host, '.'); i > 0 && host[i+1:] == root {
				return true
			}
		}
	}
	return false
}

func boolOr(p *bool, def bool) bool {
	if p == nil {
		return def
	}
	return *p
}

func mapDBError(err error) error {
	msg := strings.ToLower(err.Error())
	if strings.Contains(msg, "unique constraint") {
		return apperr.Conflictf("已存在同名站点")
	}
	if strings.Contains(msg, "foreign key") {
		return apperr.Conflictf("站点仍被其他资源引用，暂时无法修改")
	}
	return err
}
