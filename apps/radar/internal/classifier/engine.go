package classifier

import (
	"strings"
	"sync"
	"time"

	"github.com/avatar-workshop/radar/internal/model"
)

// builtinSource is the provenance label reported for the compiled default table. It carries
// no authority claim: it is simply the rules that ship with the binary.
const builtinSource = "builtin"
const builtinVersion = "1"

// compiledRule is one suffix mapping together with the provenance needed to explain a match.
type compiledRule struct {
	suffix        string
	category      string
	source        string
	sourceVersion string
	confidence    string
	expiresAt     *time.Time
}

// Engine classifies domains against configured sources layered over the built-in table.
// Configured rules are versioned rows from the store; the engine only decides precedence and
// keeps the explanation of which source produced a match.
type Engine struct {
	mu    sync.RWMutex
	rules []compiledRule
}

// NewEngine builds an engine from active configured rules. Configured rules are consulted
// newest-suffix-first ahead of the built-in table so an operator can override a default
// without editing the binary. A nil slice means "built-in rules only".
func NewEngine(sources []model.ClassificationSource, rules []model.ClassificationRule) *Engine {
	e := &Engine{}
	e.reload(sources, rules)
	return e
}

// Reload replaces the active rule set, e.g. after a source or rule is edited.
func (e *Engine) Reload(sources []model.ClassificationSource, rules []model.ClassificationRule) {
	e.reload(sources, rules)
}

func (e *Engine) reload(sources []model.ClassificationSource, rules []model.ClassificationRule) {
	byID := make(map[string]model.ClassificationSource, len(sources))
	for _, src := range sources {
		byID[src.ID] = src
	}
	// Longer suffixes win, so "docs.google.com" beats "google.com" regardless of insertion
	// order. The store already filters disabled and expired rows; re-checking expiry here keeps
	// a long-lived engine from trusting a source that lapsed since it was loaded.
	now := time.Now().UTC()
	compiled := make([]compiledRule, 0, len(rules))
	for _, rule := range rules {
		src, ok := byID[rule.SourceID]
		if !ok || !src.Enabled {
			continue
		}
		if src.ExpiresAt != nil && !src.ExpiresAt.After(now) {
			continue
		}
		if rule.ExpiresAt != nil && !rule.ExpiresAt.After(now) {
			continue
		}
		confidence := strings.ToLower(strings.TrimSpace(rule.Confidence))
		if confidence == "" {
			confidence = "medium"
		}
		expires := rule.ExpiresAt
		if expires == nil {
			expires = src.ExpiresAt
		}
		compiled = append(compiled, compiledRule{
			suffix:        strings.Trim(strings.ToLower(strings.TrimSpace(rule.Suffix)), "."),
			category:      strings.TrimSpace(rule.Category),
			source:        src.Name,
			sourceVersion: src.Version,
			confidence:    confidence,
			expiresAt:     expires,
		})
	}
	sortBySuffixLength(compiled)
	e.mu.Lock()
	e.rules = compiled
	e.mu.Unlock()
}

func sortBySuffixLength(rules []compiledRule) {
	// Insertion sort keeps this dependency-free and the rule set is small.
	for i := 1; i < len(rules); i++ {
		for j := i; j > 0 && len(rules[j].suffix) > len(rules[j-1].suffix); j-- {
			rules[j], rules[j-1] = rules[j-1], rules[j]
		}
	}
}

// Classify categorizes a domain using configured rules first, then the built-in table.
func (e *Engine) Classify(rawDomain string) model.ClassificationResult {
	norm := NormalizeDomain(rawDomain)
	if norm == "" {
		return model.ClassificationResult{
			Domain:      rawDomain,
			Category:    "Unclassified",
			MatchedRule: "none",
			Confidence:  "low",
			Note:        "Empty domain signal.",
		}
	}

	if isLocalName(norm) {
		return model.ClassificationResult{
			Domain:      rawDomain,
			Normalized:  norm,
			Category:    "Local Network",
			MatchedRule: "*.local / *.lan",
			Confidence:  "high",
			Source:      builtinSource,
			Note:        "Local LAN hostname observed via DNS/DHCP metadata.",
		}
	}

	if e != nil {
		e.mu.RLock()
		rules := e.rules
		e.mu.RUnlock()
		for _, r := range rules {
			if r.suffix == "" {
				continue
			}
			if norm == r.suffix || strings.HasSuffix(norm, "."+r.suffix) {
				return model.ClassificationResult{
					Domain:        rawDomain,
					Normalized:    norm,
					Category:      r.category,
					MatchedRule:   "*." + r.suffix,
					Confidence:    r.confidence,
					Source:        r.source,
					SourceVersion: r.sourceVersion,
					ExpiresAt:     r.expiresAt,
					Note:          "Classified from a configured rule source using observable domain metadata only; HTTPS traffic is never decrypted.",
				}
			}
		}
	}

	// Built-in fallback must not go through Classify: when this engine is installed as the
	// process-wide default, Classify would call back into here and recurse forever.
	result := classifyBuiltin(rawDomain)
	result.Source = builtinSource
	if result.Category == "Unclassified" {
		result.SourceVersion = builtinVersion
	}
	return result
}
