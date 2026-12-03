package classifier

import (
	"strings"
	"sync/atomic"

	"github.com/avatar-workshop/radar/internal/model"
)

type rule struct {
	suffix   string
	category string
}

// rules map observable domain suffixes to broad usage categories using DNS and
// connection metadata only. RADAR never decrypts HTTPS payloads.
var rules = []rule{
	// Streaming & Media
	{suffix: "youtube.com", category: "Streaming"},
	{suffix: "googlevideo.com", category: "Streaming"},
	{suffix: "ytimg.com", category: "Streaming"},
	{suffix: "netflix.com", category: "Streaming"},
	{suffix: "nflxvideo.net", category: "Streaming"},
	{suffix: "spotify.com", category: "Streaming"},
	{suffix: "scdn.co", category: "Streaming"},
	{suffix: "twitch.tv", category: "Streaming"},
	{suffix: "vimeo.com", category: "Streaming"},
	{suffix: "vidio.com", category: "Streaming"},

	// Social
	{suffix: "instagram.com", category: "Social"},
	{suffix: "cdninstagram.com", category: "Social"},
	{suffix: "tiktok.com", category: "Social"},
	{suffix: "tiktokcdn.com", category: "Social"},
	{suffix: "x.com", category: "Social"},
	{suffix: "twitter.com", category: "Social"},
	{suffix: "facebook.com", category: "Social"},
	{suffix: "fbcdn.net", category: "Social"},
	{suffix: "reddit.com", category: "Social"},
	{suffix: "linkedin.com", category: "Social"},

	// Messaging & Calls
	{suffix: "whatsapp.net", category: "Messaging"},
	{suffix: "whatsapp.com", category: "Messaging"},
	{suffix: "telegram.org", category: "Messaging"},
	{suffix: "discord.com", category: "Messaging"},
	{suffix: "discordapp.com", category: "Messaging"},
	{suffix: "slack.com", category: "Messaging"},
	{suffix: "zoom.us", category: "Messaging"},
	{suffix: "meet.google.com", category: "Messaging"},

	// Dev & Cloud
	{suffix: "github.com", category: "Dev & Cloud"},
	{suffix: "githubusercontent.com", category: "Dev & Cloud"},
	{suffix: "gitlab.com", category: "Dev & Cloud"},
	{suffix: "npmjs.org", category: "Dev & Cloud"},
	{suffix: "golang.org", category: "Dev & Cloud"},
	{suffix: "go.dev", category: "Dev & Cloud"},
	{suffix: "docker.io", category: "Dev & Cloud"},
	{suffix: "docker.com", category: "Dev & Cloud"},
	{suffix: "cloudflare.com", category: "Dev & Cloud"},
	{suffix: "amazonaws.com", category: "Dev & Cloud"},
	{suffix: "googleapis.com", category: "Dev & Cloud"},
	{suffix: "vercel.com", category: "Dev & Cloud"},
	{suffix: "mikrotik.com", category: "Dev & Cloud"},

	// Productivity & Workspace
	{suffix: "docs.google.com", category: "Productivity"},
	{suffix: "drive.google.com", category: "Productivity"},
	{suffix: "mail.google.com", category: "Productivity"},
	{suffix: "notion.so", category: "Productivity"},
	{suffix: "figma.com", category: "Productivity"},
	{suffix: "office.com", category: "Productivity"},
	{suffix: "linear.app", category: "Productivity"},

	// Gaming
	{suffix: "steampowered.com", category: "Gaming"},
	{suffix: "steamcontent.com", category: "Gaming"},
	{suffix: "riotgames.com", category: "Gaming"},
	{suffix: "epicgames.com", category: "Gaming"},
	{suffix: "roblox.com", category: "Gaming"},

	// Ads & Telemetry
	{suffix: "doubleclick.net", category: "Telemetry & Ads"},
	{suffix: "googlesyndication.com", category: "Telemetry & Ads"},
	{suffix: "google-analytics.com", category: "Telemetry & Ads"},
	{suffix: "telemetry.mozilla.org", category: "Telemetry & Ads"},
	{suffix: "metrics.icloud.com", category: "Telemetry & Ads"},
	{suffix: "events.data.microsoft.com", category: "Telemetry & Ads"},
	{suffix: "ads-twitter.com", category: "Telemetry & Ads"},
}

// NormalizeDomain cleans whitespace, scheme prefixes, ports, paths, and trailing dots.
func NormalizeDomain(raw string) string {
	d := strings.TrimSpace(strings.ToLower(raw))
	d = strings.TrimPrefix(d, "https://")
	d = strings.TrimPrefix(d, "http://")
	if idx := strings.IndexAny(d, "/?#"); idx >= 0 {
		d = d[:idx]
	}
	if idx := strings.IndexByte(d, ':'); idx >= 0 {
		d = d[:idx]
	}
	d = strings.Trim(d, ".")
	return d
}

// defaultEngine is the process-wide rule set used by the collection paths, which classify
// domains without holding a Handler. Sharing one engine means an operator's configured source
// takes effect for newly collected observations, not only for the classify API.
var defaultEngine atomic.Pointer[Engine]

// SetDefaultEngine installs the process-wide engine used by Classify.
func SetDefaultEngine(e *Engine) {
	defaultEngine.Store(e)
}

// Classify categorizes an observable domain using the process-wide engine when one is
// installed, and the compiled built-in table otherwise.
func Classify(rawDomain string) model.ClassificationResult {
	if e := defaultEngine.Load(); e != nil {
		return e.Classify(rawDomain)
	}
	return classifyBuiltin(rawDomain)
}

// classifyBuiltin applies only the compiled default table. Engine.Classify calls it after its
// configured rules, so it must not consult the process-wide engine.
func classifyBuiltin(rawDomain string) model.ClassificationResult {
	norm := NormalizeDomain(rawDomain)
	if norm == "" {
		return model.ClassificationResult{
			Domain:      rawDomain,
			Normalized:  "",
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
			Note:        "Local LAN hostname observed via DNS/DHCP metadata.",
		}
	}

	for _, r := range rules {
		if norm == r.suffix || strings.HasSuffix(norm, "."+r.suffix) {
			return model.ClassificationResult{
				Domain:      rawDomain,
				Normalized:  norm,
				Category:    r.category,
				MatchedRule: "*." + r.suffix,
				Confidence:  "high",
				Note:        "Classified from observable domain metadata only; HTTPS traffic is never decrypted.",
			}
		}
	}

	return model.ClassificationResult{
		Domain:      rawDomain,
		Normalized:  norm,
		Category:    "Unclassified",
		MatchedRule: "fallback",
		Confidence:  "low",
		Note:        "No built-in domain signature matched; recorded as observable metadata.",
	}
}

// isLocalName reports whether a normalized name is a local-network hostname.
func isLocalName(norm string) bool {
	return strings.HasSuffix(norm, ".local") ||
		strings.HasSuffix(norm, ".lan") ||
		strings.HasSuffix(norm, ".internal") ||
		norm == "router.lan"
}
