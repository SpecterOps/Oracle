package agent

import (
	"testing"
)

func TestMergeEnv_NoOverrides(t *testing.T) {
	base := []string{"PATH=/usr/bin", "HOME=/root"}
	result := mergeEnv(base, nil)
	if len(result) != 2 {
		t.Fatalf("expected 2, got %d", len(result))
	}
}

func TestMergeEnv_NewVar(t *testing.T) {
	base := []string{"PATH=/usr/bin"}
	result := mergeEnv(base, []string{"FOO=bar"})
	if len(result) != 2 {
		t.Fatalf("expected 2, got %d", len(result))
	}
	if result[0] != "PATH=/usr/bin" {
		t.Errorf("result[0] = %q", result[0])
	}
	if result[1] != "FOO=bar" {
		t.Errorf("result[1] = %q", result[1])
	}
}

func TestMergeEnv_OverrideExisting(t *testing.T) {
	base := []string{"PATH=/usr/bin", "HOME=/root"}
	result := mergeEnv(base, []string{"PATH=/custom/bin"})
	if len(result) != 2 {
		t.Fatalf("expected 2, got %d", len(result))
	}
	if result[0] != "PATH=/custom/bin" {
		t.Errorf("result[0] = %q, want PATH=/custom/bin", result[0])
	}
	if result[1] != "HOME=/root" {
		t.Errorf("result[1] = %q, want HOME=/root", result[1])
	}
}

func TestMergeEnv_CaseInsensitive(t *testing.T) {
	base := []string{"Path=C:\\Windows"}
	result := mergeEnv(base, []string{"PATH=/custom"})
	if len(result) != 1 {
		t.Fatalf("expected 1, got %d: %v", len(result), result)
	}
	if result[0] != "PATH=/custom" {
		t.Errorf("result[0] = %q, want PATH=/custom", result[0])
	}
}
