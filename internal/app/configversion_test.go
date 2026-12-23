package app

import (
	"context"
	"testing"
	"time"

	"github.com/proxygate/proxygate/internal/config"
	"github.com/proxygate/proxygate/internal/storage"
)

func TestReloadSkipsUnchangedConfigVersion(t *testing.T) {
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
	before, err := a.store.LatestConfigVersion(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Reload(ctx); err != nil {
		t.Fatal(err)
	}
	if err := a.Reload(ctx); err != nil {
		t.Fatal(err)
	}
	after, err := a.store.LatestConfigVersion(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if after.Version != before.Version {
		t.Fatalf("reload created version %d -> %d", before.Version, after.Version)
	}
}

func TestConfigChecksumIgnoresRuntimeFields(t *testing.T) {
	sites := []storage.Site{{ID: 1, Code: "SITE-A", Name: "site", Enabled: true, ListenPort: 80, Domains: storage.StringList{"example.test"}, Protocol: "http", ExtraConfig: "{}"}}
	apps := []storage.Application{{ID: 1, Code: "APP-A", Name: "app", Strategy: "round_robin"}}
	apps[0].Nodes = []storage.ApplicationNode{{ID: 1, Address: "http://192.0.2.1:8080", Weight: 1, Priority: 0, Enabled: true, Healthy: true}}
	first, err := configChecksum(sites, apps)
	if err != nil {
		t.Fatal(err)
	}
	apps[0].UpdatedAt = time.Now()
	apps[0].Nodes[0].Healthy = false
	apps[0].Nodes[0].UpdatedAt = time.Now()
	second, err := configChecksum(sites, apps)
	if err != nil {
		t.Fatal(err)
	}
	if first != second {
		t.Fatal("runtime fields changed config checksum")
	}
	apps[0].Nodes[0].Weight = 2
	third, err := configChecksum(sites, apps)
	if err != nil {
		t.Fatal(err)
	}
	if third == first {
		t.Fatal("configuration change did not change checksum")
	}
}
