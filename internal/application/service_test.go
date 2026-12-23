package application

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/proxygate/proxygate/internal/storage"
)

func TestUpdateMergesNodes(t *testing.T) {
	ctx := context.Background()
	store, err := storage.Open(filepath.Join(t.TempDir(), "test.db"), false)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	svc := NewService(store, func(context.Context) error { return nil }, nil)
	created, err := svc.Create(ctx, Input{
		Name: "web", Strategy: "round_robin",
		Nodes: []NodeInput{
			{Address: "http://192.0.2.10:8080", Weight: 1},
			{Address: "http://192.0.2.10:8081", Weight: 2},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	firstID := created.Nodes[0].ID
	updated, err := svc.Update(ctx, created.ID, Input{
		Name: "web2", Strategy: "weighted_round_robin",
		Nodes: []NodeInput{
			{ID: firstID, Address: "http://192.0.2.10:8080", Weight: 5},
			{Address: "http://192.0.2.10:8082", Weight: 1},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if updated.Name != "web2" || len(updated.Nodes) != 2 {
		t.Fatalf("unexpected update: %+v", updated)
	}
	var kept *storage.ApplicationNode
	for i := range updated.Nodes {
		if updated.Nodes[i].ID == firstID {
			kept = &updated.Nodes[i]
		}
	}
	if kept == nil || kept.Weight != 5 {
		t.Fatalf("existing node not preserved: %+v", updated.Nodes)
	}
	if _, err := svc.Update(ctx, created.ID, Input{Name: "web", Nodes: nil}); err == nil {
		t.Fatal("expected validation error for empty nodes")
	}
	site := &storage.Site{Name: "ref-site", Enabled: true, ListenPort: 18085, Domains: storage.StringList{"ref.test"}, Protocol: "http", ApplicationID: created.ID}
	if err := store.CreateSite(ctx, site); err != nil {
		t.Fatal(err)
	}
	disabled := false
	if _, err := svc.Update(ctx, created.ID, Input{Name: "web", Enabled: &disabled, Nodes: []NodeInput{{ID: firstID, Address: "http://192.0.2.10:8080", Weight: 5}}}); err == nil {
		t.Fatal("expected conflict when disabling application referenced by enabled site")
	}
	got, err := store.GetApplication(ctx, created.ID)
	if err != nil || !got.Enabled {
		t.Fatalf("application should remain enabled after rejected disable: %v %+v", err, got)
	}
}

func TestCreatePersistsFalseBooleanConfig(t *testing.T) {
	ctx := context.Background()
	store, err := storage.Open(filepath.Join(t.TempDir(), "bool.db"), false)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	svc := NewService(store, func(context.Context) error { return nil }, nil)
	no := false
	created, err := svc.Create(ctx, Input{
		Name: "flags", Strategy: "round_robin", HealthCheckEnabled: &no,
		Nodes: []NodeInput{{Address: "http://192.0.2.10:8080", Weight: 1, Enabled: &no, TLSVerify: &no}},
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := store.GetApplication(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.HealthCheckEnabled {
		t.Fatal("health_check_enabled=false was overwritten")
	}
	if len(got.Nodes) != 1 || got.Nodes[0].Enabled || got.Nodes[0].TLSVerify {
		t.Fatalf("node false flags were overwritten: %+v", got.Nodes)
	}
}
