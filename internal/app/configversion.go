package app

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"

	"github.com/proxygate/proxygate/internal/proxy"
	"github.com/proxygate/proxygate/internal/site"
	"github.com/proxygate/proxygate/internal/storage"
)

type canonicalApplication struct {
	ID                  uint
	Code                string
	Name                string
	Strategy            string
	Enabled             bool
	HealthCheckEnabled  bool
	HealthCheckType     string
	HealthCheckPath     string
	HealthCheckInterval int
	HealthCheckTimeout  int
	HealthyThreshold    int
	UnhealthyThreshold  int
	PassiveFailureLimit int
	PassiveCooldown     int
	Nodes               []canonicalNode
}

type canonicalNode struct {
	ID        uint
	Address   string
	Weight    int
	Priority  int
	Enabled   bool
	TLSVerify bool
}

type canonicalSite struct {
	ID            uint
	Code          string
	Name          string
	Enabled       bool
	ListenPort    int
	Domains       []string
	Protocol      string
	ApplicationID uint
	CertificateID *uint
	RedirectHTTPS bool
	ProxyTimeout  int
	MaxBodySize   int64
	Remark        string
	Options       json.RawMessage
}

type canonicalConfig struct {
	Applications []canonicalApplication
	Sites        []canonicalSite
}

// configChecksum hashes only desired proxy configuration. Health, counters,
// timestamps, certificate renewal state and certificate files are deliberately
// excluded so restarts and certificate renewal do not create versions.
func configChecksum(sites []storage.Site, applications []storage.Application) (string, error) {
	cfg := canonicalConfig{
		Applications: make([]canonicalApplication, 0, len(applications)),
		Sites:        make([]canonicalSite, 0, len(sites)),
	}
	for _, up := range applications {
		item := canonicalApplication{
			ID: up.ID, Code: up.Code, Name: up.Name, Strategy: up.Strategy, Enabled: up.Enabled,
			HealthCheckEnabled: up.HealthCheckEnabled, HealthCheckType: up.HealthCheckType,
			HealthCheckPath: up.HealthCheckPath, HealthCheckInterval: up.HealthCheckInterval,
			HealthCheckTimeout: up.HealthCheckTimeout, HealthyThreshold: up.HealthyThreshold,
			UnhealthyThreshold: up.UnhealthyThreshold, PassiveFailureLimit: up.PassiveFailureLimit,
			PassiveCooldown: up.PassiveCooldown,
		}
		for _, n := range up.Nodes {
			item.Nodes = append(item.Nodes, canonicalNode{
				ID: n.ID, Address: n.Address, Weight: n.Weight, Priority: n.Priority,
				Enabled: n.Enabled, TLSVerify: n.TLSVerify,
			})
		}
		sort.Slice(item.Nodes, func(i, j int) bool { return item.Nodes[i].ID < item.Nodes[j].ID })
		cfg.Applications = append(cfg.Applications, item)
	}
	sort.Slice(cfg.Applications, func(i, j int) bool { return cfg.Applications[i].ID < cfg.Applications[j].ID })

	for _, s := range sites {
		// Disabled sites are not part of the runtime, so an invalid stored
		// ExtraConfig must not prevent unrelated sites from reloading.
		raw := []byte("null")
		if s.Enabled {
			opts, err := site.DecodeOptions(s.ExtraConfig)
			if err != nil {
				return "", err
			}
			raw, err = json.Marshal(opts)
			if err != nil {
				return "", err
			}
		}
		domains := append([]string(nil), s.Domains...)
		sort.Strings(domains)
		cfg.Sites = append(cfg.Sites, canonicalSite{
			ID: s.ID, Code: s.Code, Name: s.Name, Enabled: s.Enabled, ListenPort: s.ListenPort,
			Domains: domains, Protocol: s.Protocol, ApplicationID: s.ApplicationID,
			CertificateID: s.CertificateID, RedirectHTTPS: s.RedirectHTTPS,
			ProxyTimeout: s.ProxyTimeout, MaxBodySize: s.MaxBodySize, Remark: s.Remark,
			Options: raw,
		})
	}
	sort.Slice(cfg.Sites, func(i, j int) bool { return cfg.Sites[i].ID < cfg.Sites[j].ID })
	raw, err := json.Marshal(cfg)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

// runtimeFingerprint includes loaded TLS certificate bytes, which are
// deliberately excluded from configChecksum because certificate renewal does
// not create a config version. It lets a no-op Reload skip rebuilding the
// runtime while still picking up renewed certificates.
func runtimeFingerprint(sites []proxy.SiteConfig) string {
	h := sha256.New()
	for _, s := range sites {
		if s.TLS == nil {
			continue
		}
		for _, raw := range s.TLS.Certificate {
			fmt.Fprintf(h, "%d:", len(raw))
			_, _ = h.Write(raw)
		}
	}
	return hex.EncodeToString(h.Sum(nil))
}
