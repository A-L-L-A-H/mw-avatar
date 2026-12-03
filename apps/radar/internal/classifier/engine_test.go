package classifier

import (
	"testing"
	"time"

	"github.com/avatar-workshop/radar/internal/model"
)

// AV-025 — configured sources layer over built-ins, longest suffix wins, and expired or
// disabled sources are withheld so stale evidence never looks current.

func testSource() model.ClassificationSource {
	return model.ClassificationSource{
		ID: "src-lab", Name: "Lab List", Version: "2026.12", Kind: "custom", Authority: "operator-supplied", Enabled: true,
	}
}

func TestEngineUsesConfiguredRuleAndAttributesSource(t *testing.T) {
	src := testSource()
	rules := []model.ClassificationRule{
		{ID: "r1", SourceID: src.ID, Suffix: "example.test", Category: "Testing", Confidence: "medium"},
	}
	e := NewEngine([]model.ClassificationSource{src}, rules)

	res := e.Classify("api.example.test")
	if res.Category != "Testing" {
		t.Fatalf("category = %q, want Testing", res.Category)
	}
	if res.Source != "Lab List" || res.SourceVersion != "2026.12" {
		t.Fatalf("provenance = %q/%q, want Lab List/2026.12", res.Source, res.SourceVersion)
	}
	if res.Confidence != "medium" {
		t.Fatalf("confidence = %q, want medium", res.Confidence)
	}
	if res.MatchedRule != "*.example.test" {
		t.Fatalf("matched rule = %q", res.MatchedRule)
	}
}

func TestEnginePrefersLongestSuffix(t *testing.T) {
	src := testSource()
	rules := []model.ClassificationRule{
		{ID: "r1", SourceID: src.ID, Suffix: "google.com", Category: "Broad", Confidence: "low"},
		{ID: "r2", SourceID: src.ID, Suffix: "docs.google.com", Category: "Productivity", Confidence: "high"},
	}
	e := NewEngine([]model.ClassificationSource{src}, rules)

	if got := e.Classify("docs.google.com").Category; got != "Productivity" {
		t.Fatalf("docs.google.com = %q, want Productivity (longest suffix)", got)
	}
	if got := e.Classify("mail.google.com").Category; got != "Broad" {
		t.Fatalf("mail.google.com = %q, want Broad", got)
	}
}

func TestEngineFallsBackToBuiltin(t *testing.T) {
	e := NewEngine(nil, nil)
	res := e.Classify("github.com")
	if res.Category != "Dev & Cloud" {
		t.Fatalf("builtin fallback = %q, want Dev & Cloud", res.Category)
	}
	if res.Source != builtinSource {
		t.Fatalf("source = %q, want %q", res.Source, builtinSource)
	}
}

func TestEngineWithholdsExpiredAndDisabledSources(t *testing.T) {
	past := time.Now().UTC().Add(-time.Hour)
	expired := testSource()
	expired.ID = "src-expired"
	expired.Name = "Expired List"
	expired.ExpiresAt = &past

	disabled := testSource()
	disabled.ID = "src-disabled"
	disabled.Name = "Disabled List"
	disabled.Enabled = false

	rules := []model.ClassificationRule{
		{ID: "r1", SourceID: expired.ID, Suffix: "expired.test", Category: "Stale"},
		{ID: "r2", SourceID: disabled.ID, Suffix: "disabled.test", Category: "Off"},
	}
	e := NewEngine([]model.ClassificationSource{expired, disabled}, rules)

	if got := e.Classify("expired.test").Category; got == "Stale" {
		t.Fatal("expired source was trusted")
	}
	if got := e.Classify("disabled.test").Category; got == "Off" {
		t.Fatal("disabled source was trusted")
	}
}

func TestEngineWithholdsExpiredRuleInsideLiveSource(t *testing.T) {
	past := time.Now().UTC().Add(-time.Minute)
	src := testSource()
	rules := []model.ClassificationRule{
		{ID: "r1", SourceID: src.ID, Suffix: "lapsed.test", Category: "Lapsed", ExpiresAt: &past},
	}
	e := NewEngine([]model.ClassificationSource{src}, rules)
	if got := e.Classify("lapsed.test").Category; got == "Lapsed" {
		t.Fatal("expired rule was trusted")
	}
}

func TestEngineReloadReplacesRules(t *testing.T) {
	src := testSource()
	e := NewEngine([]model.ClassificationSource{src}, []model.ClassificationRule{
		{ID: "r1", SourceID: src.ID, Suffix: "switch.test", Category: "First"},
	})
	if got := e.Classify("switch.test").Category; got != "First" {
		t.Fatalf("before reload = %q", got)
	}
	e.Reload([]model.ClassificationSource{src}, []model.ClassificationRule{
		{ID: "r2", SourceID: src.ID, Suffix: "switch.test", Category: "Second"},
	})
	if got := e.Classify("switch.test").Category; got != "Second" {
		t.Fatalf("after reload = %q, want Second", got)
	}
}

// SetDefaultEngine is what makes configured sources apply to the collection paths, which call
// the package-level Classify without holding a Handler.
func TestSetDefaultEngineAffectsPackageClassify(t *testing.T) {
	src := testSource()
	engine := NewEngine([]model.ClassificationSource{src}, []model.ClassificationRule{
		{ID: "r1", SourceID: src.ID, Suffix: "collector.test", Category: "Collected", Confidence: "high"},
	})
	SetDefaultEngine(engine)
	t.Cleanup(func() { SetDefaultEngine(nil) })

	res := Classify("host.collector.test")
	if res.Category != "Collected" {
		t.Fatalf("package Classify used %q, want the configured rule", res.Category)
	}
	// Terminating must restore built-in behaviour, not leave a stale rule set.
	SetDefaultEngine(nil)
	if got := Classify("host.collector.test").Category; got == "Collected" {
		t.Fatal("default engine survived reset")
	}
}

// A configured engine installed as the default must not recurse when falling back to built-ins.
func TestDefaultEngineFallsBackWithoutRecursion(t *testing.T) {
	SetDefaultEngine(NewEngine(nil, nil))
	t.Cleanup(func() { SetDefaultEngine(nil) })
	if got := Classify("github.com").Category; got != "Dev & Cloud" {
		t.Fatalf("fallback = %q, want Dev & Cloud", got)
	}
}
