package permissions

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestSpurManifestMatchesPermissionCatalog(t *testing.T) {
	manifest := readManifest(t)
	if len(manifest.Permissions) != len(Catalog) {
		t.Fatalf("spur.json permissions count = %d, catalog count = %d", len(manifest.Permissions), len(Catalog))
	}
	for i, permission := range Catalog {
		if manifest.Permissions[i].Key != permission.Key {
			t.Fatalf("permission %d key = %q, want %q", i, manifest.Permissions[i].Key, permission.Key)
		}
		if manifest.Permissions[i].Description != permission.Description {
			t.Fatalf("permission %s description mismatch", permission.Key)
		}
	}
	if len(manifest.RoleTemplates) != len(RoleTemplates) {
		t.Fatalf("spur.json role_templates count = %d, catalog count = %d", len(manifest.RoleTemplates), len(RoleTemplates))
	}
	for i, template := range RoleTemplates {
		got := manifest.RoleTemplates[i]
		if got.Code != template.Code || got.Name != template.Name || got.Description != template.Description {
			t.Fatalf("role template %d metadata mismatch", i)
		}
		if len(got.Permissions) != len(template.Permissions) {
			t.Fatalf("role template %s permissions count = %d, want %d", template.Code, len(got.Permissions), len(template.Permissions))
		}
		for j, permission := range template.Permissions {
			if got.Permissions[j] != permission {
				t.Fatalf("role template %s permission %d = %q, want %q", template.Code, j, got.Permissions[j], permission)
			}
		}
	}
}

type manifest struct {
	Permissions []struct {
		Key         string `json:"key"`
		Description string `json:"description"`
	} `json:"permissions"`
	RoleTemplates []struct {
		Code        string   `json:"code"`
		Name        string   `json:"name"`
		Description string   `json:"description"`
		Permissions []string `json:"permissions"`
	} `json:"role_templates"`
}

func readManifest(t *testing.T) manifest {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "spur.json"))
	if err != nil {
		t.Fatalf("read spur.json: %v", err)
	}
	var out manifest
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("parse spur.json: %v", err)
	}
	return out
}
