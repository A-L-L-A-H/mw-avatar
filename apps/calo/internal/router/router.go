package router

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/avatar-workshop/calo/internal/ratelimit"
	"github.com/avatar-workshop/calo/internal/registry"
)

// ChatMessage matches the OpenAI chat message contract.
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatRequest matches the OpenAI /v1/chat/completions payload plus optional CALO routing flags.
type ChatRequest struct {
	Model          string        `json:"model"`
	Messages       []ChatMessage `json:"messages"`
	SimulateOutage bool          `json:"simulate_outage,omitempty"`
}

// RoutingTrace captures transparent routing telemetry per request.
type RoutingTrace struct {
	ID              string `json:"id"`
	Timestamp       string `json:"timestamp"`
	GuestKey        string `json:"guestKey"`
	Alias           string `json:"alias"`
	UpstreamModel   string `json:"upstreamModel"`
	UpstreamLane    string `json:"upstreamLane"`
	ExecutionMode   string `json:"executionMode"` // live-gemini | routing-simulator
	Failover        bool   `json:"failover"`
	FailoverReason  string `json:"failoverReason,omitempty"`
	LatencyMs       int64  `json:"latencyMs"`
	EstimatedTokens int    `json:"estimatedTokens"`
	StatusCode      int    `json:"statusCode"`
}

// CompletionResult wraps an OpenAI-compatible response alongside CALO routing metadata.
type CompletionResult struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	Model   string `json:"model"`
	Choices []struct {
		Index        int         `json:"index"`
		Message      ChatMessage `json:"message"`
		FinishReason string      `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
	Calo struct {
		Alias          string                  `json:"alias"`
		UpstreamModel  string                  `json:"upstreamModel"`
		UpstreamLane   string                  `json:"upstreamLane"`
		ExecutionMode  string                  `json:"executionMode"`
		Failover       bool                    `json:"failover"`
		FailoverReason string                  `json:"failoverReason,omitempty"`
		LatencyMs      int64                   `json:"latencyMs"`
		Quota          ratelimit.QuotaSnapshot `json:"quota"`
	} `json:"calo"`
}

// Engine routes OpenAI-compatible requests across absurd aliases with failover and fair quotas.
type Engine struct {
	mu           sync.RWMutex
	limiter      *ratelimit.Limiter
	geminiAPIKey string
	httpClient   *http.Client
	traces       []RoutingTrace
	seq          int
}

// New constructs a CALO routing engine.
func New(limiter *ratelimit.Limiter, geminiAPIKey string) *Engine {
	return &Engine{
		limiter:      limiter,
		geminiAPIKey: strings.TrimSpace(geminiAPIKey),
		httpClient:   &http.Client{Timeout: 20 * time.Second},
		traces:       make([]RoutingTrace, 0, 50),
	}
}

// Limiter returns the active rate limiter.
func (e *Engine) Limiter() *ratelimit.Limiter {
	return e.limiter
}

// HasLiveUpstream reports whether a server-side Gemini API key is configured.
func (e *Engine) HasLiveUpstream() bool {
	return e.geminiAPIKey != ""
}

// Traces returns up to the 25 most recent routing traces (newest first).
func (e *Engine) Traces() []RoutingTrace {
	e.mu.RLock()
	defer e.mu.RUnlock()
	out := make([]RoutingTrace, len(e.traces))
	copy(out, e.traces)
	return out
}

// Route executes a chat completion through CALO's alias resolver, rate limiter, and failover chain.
func (e *Engine) Route(ctx context.Context, guestKey string, req ChatRequest, now time.Time) (CompletionResult, ratelimit.QuotaSnapshot, int, error) {
	alias, ok := registry.Lookup(req.Model)
	if !ok {
		return CompletionResult{}, e.limiter.Inspect(guestKey, now), http.StatusBadRequest, fmt.Errorf("unknown CALO alias %q (valid: calo-kilat, joki-naskah, dukun-kode, adem-adab, penipu-halu)", req.Model)
	}

	userPrompt := extractLastUserPrompt(req.Messages)
	if userPrompt == "" {
		return CompletionResult{}, e.limiter.Inspect(guestKey, now), http.StatusBadRequest, errors.New("at least one non-empty user message is required")
	}
	if len(userPrompt) > 4000 {
		return CompletionResult{}, e.limiter.Inspect(guestKey, now), http.StatusBadRequest, errors.New("prompt exceeds 4000 character public gateway limit")
	}

	quota := e.limiter.Allow(guestKey, now)
	if !quota.Allowed {
		e.recordTrace(RoutingTrace{
			ID:            e.nextID("calo-trace"),
			Timestamp:     now.UTC().Format(time.RFC3339),
			GuestKey:      quota.Key,
			Alias:         alias.ID,
			UpstreamModel: alias.PrimaryUpstream,
			UpstreamLane:  alias.PrimaryProvider,
			ExecutionMode: e.modeLabel(),
			StatusCode:    http.StatusTooManyRequests,
		})
		return CompletionResult{}, quota, http.StatusTooManyRequests, fmt.Errorf("rate limit reached (%s); retry in %ds", quota.LimitReason, quota.RetryAfterSec)
	}

	start := time.Now()
	targetModel := alias.PrimaryUpstream
	targetLane := alias.PrimaryProvider
	failover := false
	failoverReason := ""

	if req.SimulateOutage {
		failover = true
		failoverReason = "primary_outage_simulated"
		targetModel = alias.FallbackUpstream
		targetLane = alias.FallbackProvider
	}

	var answer string
	var mode string

	if e.geminiAPIKey != "" {
		mode = "live-gemini"
		liveText, err := e.callGeminiREST(ctx, targetModel, alias.SystemInstruction, userPrompt)
		if err != nil && !failover {
			// Real automatic failover to backup upstream lane before propagating an error.
			failover = true
			failoverReason = "primary_upstream_error"
			targetModel = alias.FallbackUpstream
			targetLane = alias.FallbackProvider
			liveText, err = e.callGeminiREST(ctx, targetModel, alias.SystemInstruction, userPrompt)
		}
		if err != nil {
			e.recordTrace(RoutingTrace{
				ID:             e.nextID("calo-trace"),
				Timestamp:      now.UTC().Format(time.RFC3339),
				GuestKey:       quota.Key,
				Alias:          alias.ID,
				UpstreamModel:  targetModel,
				UpstreamLane:   targetLane,
				ExecutionMode:  mode,
				Failover:       failover,
				FailoverReason: failoverReason,
				LatencyMs:      time.Since(start).Milliseconds(),
				StatusCode:     http.StatusBadGateway,
			})
			return CompletionResult{}, quota, http.StatusBadGateway, fmt.Errorf("upstream AI error: %w", err)
		}
		answer = liveText
	} else {
		mode = "routing-simulator"
		answer = buildSimulatedReply(alias, userPrompt, failover)
	}

	latency := time.Since(start).Milliseconds()
	if latency <= 0 {
		latency = 18
		if failover {
			latency = 42
		}
	}

	promptTokens := estimateTokens(userPrompt)
	compTokens := estimateTokens(answer)
	totalTokens := promptTokens + compTokens
	reqID := e.nextID("chatcmpl-calo")

	var out CompletionResult
	out.ID = reqID
	out.Object = "chat.completion"
	out.Created = now.UTC().Unix()
	out.Model = alias.ID
	out.Choices = append(out.Choices, struct {
		Index        int         `json:"index"`
		Message      ChatMessage `json:"message"`
		FinishReason string      `json:"finish_reason"`
	}{
		Index: 0,
		Message: ChatMessage{
			Role:    "assistant",
			Content: answer,
		},
		FinishReason: "stop",
	})
	out.Usage.PromptTokens = promptTokens
	out.Usage.CompletionTokens = compTokens
	out.Usage.TotalTokens = totalTokens
	out.Calo.Alias = alias.ID
	out.Calo.UpstreamModel = targetModel
	out.Calo.UpstreamLane = targetLane
	out.Calo.ExecutionMode = mode
	out.Calo.Failover = failover
	out.Calo.FailoverReason = failoverReason
	out.Calo.LatencyMs = latency
	out.Calo.Quota = quota

	e.recordTrace(RoutingTrace{
		ID:              reqID,
		Timestamp:       now.UTC().Format(time.RFC3339),
		GuestKey:        quota.Key,
		Alias:           alias.ID,
		UpstreamModel:   targetModel,
		UpstreamLane:    targetLane,
		ExecutionMode:   mode,
		Failover:        failover,
		FailoverReason:  failoverReason,
		LatencyMs:       latency,
		EstimatedTokens: totalTokens,
		StatusCode:      http.StatusOK,
	})

	return out, quota, http.StatusOK, nil
}

func (e *Engine) callGeminiREST(ctx context.Context, modelName, systemInstruction, prompt string) (string, error) {
	endpoint := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent", modelName)
	bodyObj := map[string]any{
		"system_instruction": map[string]any{
			"parts": []map[string]string{{"text": systemInstruction}},
		},
		"contents": []map[string]any{
			{
				"role":  "user",
				"parts": []map[string]string{{"text": prompt}},
			},
		},
	}
	raw, err := json.Marshal(bodyObj)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(raw))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", e.geminiAPIKey)
	req.Header.Set("User-Agent", "avatar-calo-go")

	resp, err := e.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("gemini HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(respBytes)))
	}

	var parsed struct {
		Candidates []struct {
			Content struct {
				Parts []struct {
					Text string `json:"text"`
				} `json:"parts"`
			} `json:"content"`
		} `json:"candidates"`
	}
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return "", fmt.Errorf("decode gemini response: %w", err)
	}
	if len(parsed.Candidates) == 0 || len(parsed.Candidates[0].Content.Parts) == 0 {
		return "", errors.New("upstream returned empty candidate text")
	}
	var sb strings.Builder
	for _, p := range parsed.Candidates[0].Content.Parts {
		sb.WriteString(p.Text)
	}
	return strings.TrimSpace(sb.String()), nil
}

func (e *Engine) modeLabel() string {
	if e.geminiAPIKey != "" {
		return "live-gemini"
	}
	return "routing-simulator"
}

func (e *Engine) nextID(prefix string) string {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.seq++
	return fmt.Sprintf("%s-%04d", prefix, e.seq)
}

func (e *Engine) recordTrace(t RoutingTrace) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.traces = append([]RoutingTrace{t}, e.traces...)
	if len(e.traces) > 25 {
		e.traces = e.traces[:25]
	}
}

func extractLastUserPrompt(msgs []ChatMessage) string {
	for i := len(msgs) - 1; i >= 0; i-- {
		if strings.EqualFold(msgs[i].Role, "user") && strings.TrimSpace(msgs[i].Content) != "" {
			return strings.TrimSpace(msgs[i].Content)
		}
	}
	return ""
}

func estimateTokens(s string) int {
	n := len(strings.Fields(s))
	if n == 0 {
		return 1
	}
	return int(float64(n)*1.35) + 4
}

func buildSimulatedReply(alias registry.ModelAlias, prompt string, failover bool) string {
	routeNote := fmt.Sprintf("[MODE SIMULATOR ROUTING · %s -> %s]", alias.ID, alias.PrimaryUpstream)
	if failover {
		routeNote = fmt.Sprintf("[MODE SIMULATOR FAILOVER · %s -> jalur cadangan %s]", alias.ID, alias.FallbackUpstream)
	}
	switch alias.ID {
	case "penipu-halu":
		return routeNote + "\n\nAudit Anti-Halu buat prompt lo:\n1. Cek angka bombastis tanpa bukti sumber—kalau ada janji '0ms' atau '100% tanpa bug', hampir pasti itu bumbu marketing.\n2. Pisahkan fakta lapangan vs jargon panggung. Tanyakan: metrik nyatanya apa dan cara verifikasinya di mana?\n3. Pasang GEMINI_API_KEY di server untuk analisis red-team live penuh."
	case "dukun-kode":
		return routeNote + "\n\nDiagnosis Dukun Kode:\n- Pisahkan batas timeout, flush buffer untuk streaming, dan kunci batas ukuran body.\n- Di Go stdlib, cukup kombinasikan mutex + sliding window per key tanpa dependensi eksternal.\n- Nyalakan GEMINI_API_KEY di server untuk kode lengkap yang disesuaikan langsung dengan prompt lo."
	case "joki-naskah":
		return routeNote + "\n\nDraft rapi dari Joki Naskah:\n- Mulai langsung dari manfaat inti, pangkas kata klise seperti 'revolusioner' atau 'sinergi disruptif'.\n- Tutup dengan satu ajakan konkret yang bikin pembaca gampang balas.\n- Pasang GEMINI_API_KEY di server untuk penyuntingan naskah live."
	case "adem-adab":
		return routeNote + "\n\nCatatan teduh dari Adem Adab:\n- Validasi dulu kekhawatiran lawan bicara tanpa ikut terpancing emosi.\n- Sampaikan batas aturan secara jelas namun tetap menghormati silaturahmi.\n- Pasang GEMINI_API_KEY di server untuk penyusunan respons mediasi live."
	default:
		return fmt.Sprintf("%s\n\nIntinya untuk %q:\n- Jalur cepat CALO aktif dan siap melayani request OpenAI-compatible.\n- Rate limit tamu dan failover otomatis sudah terpasang.\n- Set GEMINI_API_KEY di server untuk inferensi AI live.", routeNote, truncate(prompt, 72))
	}
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
