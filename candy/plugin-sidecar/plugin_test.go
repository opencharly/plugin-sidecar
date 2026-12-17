package sidecarkind

import (
	"context"
	"encoding/json"
	"testing"

	pb "github.com/opencharly/spec/proto"
	"github.com/opencharly/spec/spec"
)

func resolveRow(t *testing.T, key string, body any) (spec.ResolveOutput, error) {
	t.Helper()
	node, err := json.Marshal(map[string]any{"identity": "sidecar", "body": body})
	if err != nil {
		t.Fatal(err)
	}
	hdr, err := json.Marshal(map[string]string{"key": key})
	if err != nil {
		t.Fatal(err)
	}
	out, rerr := server{NewMeta()}.Resolve(context.Background(), &pb.ResolveInput{Resolve: node, HeaderJson: hdr})
	if rerr != nil {
		return spec.ResolveOutput{}, rerr
	}
	var ro spec.ResolveOutput
	if err := json.Unmarshal(out.GetResolve(), &ro); err != nil {
		t.Fatalf("decode resolve output: %v", err)
	}
	return ro, nil
}

func TestResolveRowDecodesTheEntity(t *testing.T) {
	ro, err := resolveRow(t, "kind:sidecar", map[string]any{
		"description": "cache sidecar",
		"image":       "docker.io/library/redis:7",
		"env":         map[string]string{"MODE": "cache"},
	})
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if ro.Digest == "" {
		t.Error("the resolve reply carries no digest")
	}
	raw, _ := json.Marshal(ro.Value)
	var got spec.Sidecar
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("decode value as spec.Sidecar: %v", err)
	}
	if got.Description != "cache sidecar" || got.Image != "docker.io/library/redis:7" || got.Env["MODE"] != "cache" {
		t.Errorf("resolved value = %+v, want the authored sidecar fields", got)
	}
}

func TestResolveRowAnswersTheResolveRequest(t *testing.T) {
	ro, err := resolveRow(t, "kind:sidecar", map[string]any{
		"deploy_overrides": map[string]any{"cache": map[string]any{"image": "docker.io/library/redis:7"}},
		"box":              "app",
	})
	if err != nil {
		t.Fatalf("resolve de-type: %v", err)
	}
	raw, _ := json.Marshal(ro.Value)
	var got spec.SidecarResolveReply
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("decode value as spec.SidecarResolveReply: %v", err)
	}
	if len(got.Sidecars) == 0 || got.Sidecars[0].Name != "cache" {
		t.Errorf("resolved sidecars = %+v, want cache", got.Sidecars)
	}
}

func TestResolveRowRefusesForeignKey(t *testing.T) {
	if _, err := resolveRow(t, "kind:builder", map[string]any{}); err == nil {
		t.Fatal("resolve accepted a key for another word")
	}
}
