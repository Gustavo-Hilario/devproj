package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLoadProjects(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "projects.json")

	content := `{
  "myapp": {
    "path": "/home/user/myapp",
    "tags": ["work", "go"],
    "visits": 10,
    "last_visit": 1700000000
  },
  "dotfiles": {
    "path": "/home/user/dotfiles",
    "tags": ["personal"],
    "visits": 5,
    "last_visit": 1700100000
  },
  "empty-tags": {
    "path": "/home/user/empty",
    "tags": [],
    "visits": 0,
    "last_visit": 1700200000
  }
}`
	os.WriteFile(path, []byte(content), 0600)

	store, err := LoadProjects(path)
	if err != nil {
		t.Fatalf("LoadProjects failed: %v", err)
	}

	if len(store) != 3 {
		t.Fatalf("expected 3 projects, got %d", len(store))
	}

	myapp := store["myapp"]
	if myapp.Path != "/home/user/myapp" {
		t.Errorf("myapp.Path = %q, want %q", myapp.Path, "/home/user/myapp")
	}
	if len(myapp.Tags) != 2 || myapp.Tags[0] != "work" || myapp.Tags[1] != "go" {
		t.Errorf("myapp.Tags = %v, want [work go]", myapp.Tags)
	}
	if myapp.Visits != 10 {
		t.Errorf("myapp.Visits = %d, want 10", myapp.Visits)
	}
	if myapp.LastVisit != 1700000000 {
		t.Errorf("myapp.LastVisit = %d, want 1700000000", myapp.LastVisit)
	}
}

func TestLoadProjectsNotExist(t *testing.T) {
	store, err := LoadProjects("/nonexistent/projects.json")
	if err != nil {
		t.Fatalf("expected no error for missing file, got %v", err)
	}
	if len(store) != 0 {
		t.Errorf("expected empty store, got %d entries", len(store))
	}
}

func TestSaveAndLoadRoundtrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "projects.json")

	original := ProjectStore{
		"alpha": {Path: "/a", Tags: []string{"work"}, Visits: 3, LastVisit: 1700000000},
		"beta":  {Path: "/b", Tags: []string{"personal", "go"}, Visits: 7, LastVisit: 1700100000},
	}

	if err := SaveProjects(path, original); err != nil {
		t.Fatalf("SaveProjects failed: %v", err)
	}

	loaded, err := LoadProjects(path)
	if err != nil {
		t.Fatalf("LoadProjects failed: %v", err)
	}

	if len(loaded) != len(original) {
		t.Fatalf("roundtrip: got %d projects, want %d", len(loaded), len(original))
	}

	for name, orig := range original {
		got := loaded[name]
		if got.Path != orig.Path || got.Visits != orig.Visits || got.LastVisit != orig.LastVisit {
			t.Errorf("roundtrip mismatch for %q: got %+v, want %+v", name, got, orig)
		}
		if len(got.Tags) != len(orig.Tags) {
			t.Errorf("roundtrip tag count mismatch for %q: got %d, want %d", name, len(got.Tags), len(orig.Tags))
		}
	}
}

func TestMigrateOldFormat(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "projects.json")

	// Old format: bare string paths
	content := `{
  "oldproj": "/home/user/oldproj",
  "newproj": {
    "path": "/home/user/newproj",
    "tags": ["migrated"],
    "visits": 5,
    "last_visit": 1700000000
  }
}`
	os.WriteFile(path, []byte(content), 0600)

	store, err := LoadProjects(path)
	if err != nil {
		t.Fatalf("LoadProjects with old format failed: %v", err)
	}

	if len(store) != 2 {
		t.Fatalf("expected 2 projects, got %d", len(store))
	}

	old := store["oldproj"]
	if old.Path != "/home/user/oldproj" {
		t.Errorf("migrated path = %q, want %q", old.Path, "/home/user/oldproj")
	}
	if len(old.Tags) != 0 {
		t.Errorf("migrated tags = %v, want empty", old.Tags)
	}
	if old.Visits != 0 {
		t.Errorf("migrated visits = %d, want 0", old.Visits)
	}

	// New format should be untouched
	newp := store["newproj"]
	if newp.Visits != 5 {
		t.Errorf("new project visits = %d, want 5", newp.Visits)
	}
}

func TestCalcFrecencyRecentHighVisits(t *testing.T) {
	// 10 visits, 30 minutes ago → factor 4.0 → score 40.0
	lastVisit := time.Now().Add(-30 * time.Minute).Unix()
	score := CalcFrecency(10, lastVisit)
	if score != 40.0 {
		t.Errorf("CalcFrecency(10, 30min ago) = %.1f, want 40.0", score)
	}
}

func TestCalcFrecencyOlderLowVisits(t *testing.T) {
	// 5 visits, 3 days ago → factor 1.0 → score 5.0
	lastVisit := time.Now().Add(-72 * time.Hour).Unix()
	score := CalcFrecency(5, lastVisit)
	if score != 5.0 {
		t.Errorf("CalcFrecency(5, 3d ago) = %.1f, want 5.0", score)
	}
}

func TestSortByFrecency(t *testing.T) {
	now := time.Now().Unix()
	store := ProjectStore{
		"recent":  {Path: "/r", Visits: 5, LastVisit: now - 60},        // 5 × 4.0 = 20
		"old":     {Path: "/o", Visits: 3, LastVisit: now - 86400*30},  // 3 × 0.25 = 0.75
		"popular": {Path: "/p", Visits: 20, LastVisit: now - 86400*2},  // 20 × 1.0 = 20
	}

	entries := SortByFrecency(store)
	if len(entries) != 3 {
		t.Fatalf("expected 3 entries, got %d", len(entries))
	}

	// "recent" and "popular" both score 20, "old" scores 0.75
	// Either order for the tied ones is fine, but "old" must be last
	if entries[2].Name != "old" {
		t.Errorf("last entry should be 'old', got %q (score %.2f)", entries[2].Name, entries[2].Score)
	}
	if entries[2].Score >= entries[0].Score {
		t.Errorf("scores not sorted descending: first=%.2f last=%.2f", entries[0].Score, entries[2].Score)
	}
}

func TestRecordVisit(t *testing.T) {
	store := ProjectStore{
		"proj": {Path: "/p", Visits: 5, LastVisit: 1700000000},
	}

	before := time.Now().Unix()
	RecordVisit(store, "proj")

	proj := store["proj"]
	if proj.Visits != 6 {
		t.Errorf("visits after RecordVisit = %d, want 6", proj.Visits)
	}
	if proj.LastVisit < before {
		t.Errorf("last_visit not updated: got %d, want >= %d", proj.LastVisit, before)
	}
}

func TestAllTags(t *testing.T) {
	store := ProjectStore{
		"a": {Tags: []string{"work", "go"}},
		"b": {Tags: []string{"personal", "go"}},
		"c": {Tags: []string{}},
	}

	tags := AllTags(store)
	expected := []string{"go", "personal", "work"}
	if len(tags) != len(expected) {
		t.Fatalf("AllTags = %v, want %v", tags, expected)
	}
	for i, tag := range tags {
		if tag != expected[i] {
			t.Errorf("AllTags[%d] = %q, want %q", i, tag, expected[i])
		}
	}
}
