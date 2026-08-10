package tool

import (
	"testing"
)

func TestRegistryGet(t *testing.T) {
	reg := NewRegistry()

	tTool, err := reg.Get("node")
	if err != nil {
		t.Fatalf("unexpected error getting node tool: %v", err)
	}

	if tTool.Name() != "node" {
		t.Errorf("expected node, got %s", tTool.Name())
	}

	aliasTool, err := reg.Get("npm")
	if err != nil {
		t.Fatalf("unexpected error getting npm alias: %v", err)
	}

	if aliasTool.Name() != "node" {
		t.Errorf("expected alias npm to resolve to node tool, got %s", aliasTool.Name())
	}
}

func TestRegistryUnsupported(t *testing.T) {
	reg := NewRegistry()
	_, err := reg.Get("unknown_tool")
	if err == nil {
		t.Error("expected error for unsupported tool, got nil")
	}
}
