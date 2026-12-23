package app

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/proxygate/proxygate/internal/config"
	"github.com/proxygate/proxygate/internal/storage"
)

func TestRollbackMissingCertificateDisablesSite(t *testing.T) {
	t.Setenv("PG_DATA_DIR", t.TempDir())
	t.Setenv("PG_ADMIN_LISTEN", "127.0.0.1:0")
	t.Setenv("PG_ADMIN_PASSWORD", "admin12345")
	t.Setenv("PG_ALLOW_LOOPBACK_UPSTREAM", "1")
	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	a, err := New(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Bootstrap(ctx); err != nil {
		t.Fatal(err)
	}
	defer a.Shutdown(context.Background())

	missing := uint(999)
	app := storage.Application{
		ID: 1, Code: "APP-ROLLBACK", Name: "app", Strategy: "round_robin", Enabled: true,
		Nodes: []storage.ApplicationNode{{ID: 1, ApplicationID: 1, Address: "http://192.0.2.10:8080", Weight: 1, Enabled: true, Healthy: true, TLSVerify: true}},
	}
	site := storage.Site{
		ID: 1, Code: "SITE-ROLLBACK", Name: "https-site", Enabled: true, ListenPort: 443,
		Domains: storage.StringList{"rollback.test"}, Protocol: "https", ApplicationID: 1,
		CertificateID: &missing, ExtraConfig: "{}",
	}
	raw, err := json.Marshal(configSnapshot{Sites: []storage.Site{site}, Applications: []storage.Application{app}})
	if err != nil {
		t.Fatal(err)
	}
	if err := a.store.CreateConfigVersion(ctx, &storage.ConfigVersion{Version: 2, Snapshot: string(raw), Checksum: "test", Description: "test"}); err != nil {
		t.Fatal(err)
	}
	warnings, err := a.RollbackPreview(ctx, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) != 1 || !warnings[0].AutoDisable || warnings[0].Reason != "missing" {
		t.Fatalf("unexpected rollback warnings: %+v", warnings)
	}
	if _, err := a.RollbackConfig(ctx, 2); err != nil {
		t.Fatal(err)
	}
	rows, err := a.store.ListSites(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].Enabled || rows[0].Code != "SITE-ROLLBACK" {
		t.Fatalf("missing-certificate site should be restored disabled: %+v", rows)
	}
}
