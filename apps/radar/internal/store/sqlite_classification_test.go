package store

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/avatar-workshop/radar/internal/model"
)

// AV-025 — classification sources and rules persist with provenance, and the active-rule query
// withholds disabled or expired sources so the classifier cannot silently trust stale evidence.

func newClassificationTestStore(t *testing.T) *SQLiteStore {
	t.Helper()
	t.Setenv(EncryptionKeyEnv, "")
	st, err := NewSQLiteStore(filepath.Join(t.TempDir(), "radar.db"), false)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}

func TestClassificationSourceAndRulesRoundTrip(t *testing.T) {
	st := newClassificationTestStore(t)

	src := model.ClassificationSource{
		ID: "src-lab", Name: "Lab List", Version: "2026.12", Kind: "custom",
		Authority: "operator-supplied", Enabled: true,
	}
	if err := st.UpsertClassificationSource(src); err != nil {
		t.Fatalf("save source: %v", err)
	}
	if err := st.UpsertClassificationRule(model.ClassificationRule{
		ID: "r1", SourceID: "src-lab", Suffix: " Example.TEST ", Category: "Testing", Confidence: "HIGH",
	}); err != nil {
		t.Fatalf("save rule: %v", err)
	}

	got, err := st.GetClassificationSource("src-lab")
	if err != nil || got == nil {
		t.Fatalf("get source: %v %v", got, err)
	}
	if got.Name != "Lab List" || got.Version != "2026.12" {
		t.Fatalf("source fields lost: %+v", got)
	}
	if len(got.Rules) != 1 {
		t.Fatalf("rules = %d, want 1", len(got.Rules))
	}
	// Suffix is normalized and confidence lowercased on the way in.
	if got.Rules[0].Suffix != "example.test" || got.Rules[0].Confidence != "high" {
		t.Fatalf("rule not normalized: %+v", got.Rules[0])
	}

	// Same (source, suffix) must conflict on the unique key rather than duplicate.
	if err := st.UpsertClassificationRule(model.ClassificationRule{
		ID: "r1", SourceID: "src-lab", Suffix: "example.test", Category: "Changed",
	}); err != nil {
		t.Fatalf("update rule: %v", err)
	}
	rules, err := st.ActiveClassificationRules(time.Now().UTC())
	if err != nil {
		t.Fatalf("active rules: %v", err)
	}
	if len(rules) != 1 || rules[0].Category != "Changed" {
		t.Fatalf("active rules = %+v", rules)
	}
}

func TestActiveClassificationRulesWithholdsDisabledAndExpired(t *testing.T) {
	st := newClassificationTestStore(t)
	past := time.Now().UTC().Add(-time.Hour)

	if err := st.UpsertClassificationSource(model.ClassificationSource{
		ID: "src-live", Name: "Live", Version: "1", Kind: "custom", Authority: "test", Enabled: true,
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertClassificationSource(model.ClassificationSource{
		ID: "src-off", Name: "Off", Version: "1", Kind: "custom", Authority: "test", Enabled: false,
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertClassificationSource(model.ClassificationSource{
		ID: "src-old", Name: "Old", Version: "1", Kind: "custom", Authority: "test",
		Enabled: true, ExpiresAt: &past,
	}); err != nil {
		t.Fatal(err)
	}
	for _, r := range []model.ClassificationRule{
		{ID: "r-live", SourceID: "src-live", Suffix: "live.test", Category: "Live"},
		{ID: "r-off", SourceID: "src-off", Suffix: "off.test", Category: "Off"},
		{ID: "r-old", SourceID: "src-old", Suffix: "old.test", Category: "Old"},
	} {
		if err := st.UpsertClassificationRule(r); err != nil {
			t.Fatalf("save rule %s: %v", r.ID, err)
		}
	}

	active, err := st.ActiveClassificationRules(time.Now().UTC())
	if err != nil {
		t.Fatalf("active: %v", err)
	}
	if len(active) != 1 || active[0].ID != "r-live" {
		t.Fatalf("active rules = %+v, want only r-live", active)
	}

	// Listing with includeDisabled still shows all three for administration.
	all, err := st.ListClassificationSources(true)
	if err != nil {
		t.Fatalf("list all: %v", err)
	}
	if len(all) != 3 {
		t.Fatalf("sources = %d, want 3", len(all))
	}
	enabledOnly, err := st.ListClassificationSources(false)
	if err != nil {
		t.Fatalf("list enabled: %v", err)
	}
	if len(enabledOnly) != 2 {
		t.Fatalf("enabled sources = %d, want 2", len(enabledOnly))
	}
}

func TestDeleteClassificationSourceRemovesRules(t *testing.T) {
	st := newClassificationTestStore(t)
	if err := st.UpsertClassificationSource(model.ClassificationSource{
		ID: "src-x", Name: "X", Version: "1", Kind: "custom", Authority: "test", Enabled: true,
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.UpsertClassificationRule(model.ClassificationRule{
		ID: "r-x", SourceID: "src-x", Suffix: "x.test", Category: "X",
	}); err != nil {
		t.Fatal(err)
	}
	deleted, err := st.DeleteClassificationSource("src-x")
	if err != nil || !deleted {
		t.Fatalf("delete = %v %v", deleted, err)
	}
	if rules, _ := st.ActiveClassificationRules(time.Now().UTC()); len(rules) != 0 {
		t.Fatalf("orphan rules remain: %+v", rules)
	}
	if _, err := st.GetClassificationSource("src-x"); err != nil {
		t.Fatalf("get deleted source: %v", err)
	}
}
