package execution

import "strings"

// ⭐ WHY `fallbacks` EXISTS (v0.46.1, vAudience/aigentverse#580, vAudience/atlas#1294).
//
// A definition used to name ONE model. An organisation whose data-protection setting does not admit
// that model (a winery set "EU member states only" + "only vAI-operated models", and the platform's
// default agent pins a Bedrock model) got every chat refused, although the organisation admitted a
// perfectly usable model. `fallbacks` makes the pin an ordered PREFERENCE: provider/model first, then
// each entry in order. The RUNTIME decides which entry runs — the first one the organisation admits
// and the fleet serves — so the document declares and never resolves.
//
// ⛔ ADDITIVE FOR GO READERS. A Go reader built before v0.46.1 decodes execution: non-strictly, so it
// drops the unknown key and keeps running the single pin exactly as before. Two consumers are NOT
// covered, so a writer emits the key only after they repin: a validator of the v0.45 published schema
// (ExecutionConfig is closed, so it refuses the key) and an older consumer that REWRITES a document
// through the struct (Parse → Serialize), which silently drops the list. ⛔ The inference parameters (temperature, reasoning_effort, …) belong to the BLOCK and apply to
// whichever entry runs; a provider ignores one it does not support, as it always has.

// MaxFallbacks bounds execution.fallbacks. A preference longer than this is a catalogue, not a
// preference; the bound keeps a runtime's per-run walk (one policy verdict per entry) small.
const MaxFallbacks = 8

// ModelRef names one model in a provider's namespace: an entry of execution.fallbacks and of
// Config.ModelPreference. Both fields are compared VERBATIM — never trimmed or case-folded — because
// model ids are matched exactly by every catalogue that reads them.
type ModelRef struct {
	// Provider is the provider identifier (e.g. "vllm", "bedrock").
	Provider string `yaml:"provider" json:"provider"`
	// Model is the model in the provider's namespace (e.g. "qwen36-nvfp4").
	Model string `yaml:"model" json:"model"`
}

// key is the pair's identity for duplicate detection.
func (r ModelRef) key() string { return r.Provider + "\x00" + r.Model }

// blank reports whether either half is empty or whitespace only.
func (r ModelRef) blank() bool {
	return strings.TrimSpace(r.Provider) == "" || strings.TrimSpace(r.Model) == ""
}

// ModelPreference returns the models this block names, in the order a runtime should try them: the
// primary first, then each fallbacks entry. The primary is kept whenever `model` is written: its provider
// is the WRITTEN one, else GetEffectiveProvider's inference, else "" — never dropped for an unknown
// provider (a vLLM or Bedrock id infers nothing, and dropping it would run the first fallback as if it
// were the pin). A fallbacks entry needs both halves; a blank entry is skipped, and a repeated pair is
// kept only at its first position. nil when the block names no model at all. The runtime decides which
// entry RUNS (the first one the organisation admits and the fleet serves); this function only orders them.
func (e *Config) ModelPreference() []ModelRef {
	if e == nil {
		return nil
	}
	out := make([]ModelRef, 0, 1+len(e.Fallbacks))
	seen := make(map[string]struct{}, 1+len(e.Fallbacks))
	if strings.TrimSpace(e.Model) != "" {
		provider := e.Provider
		if provider == "" {
			provider = e.GetEffectiveProvider()
		}
		primary := ModelRef{Provider: provider, Model: e.Model}
		seen[primary.key()] = struct{}{}
		out = append(out, primary)
	}
	for _, f := range e.Fallbacks {
		if f.blank() {
			continue
		}
		if _, dup := seen[f.key()]; dup {
			continue
		}
		seen[f.key()] = struct{}{}
		out = append(out, f)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// ValidateFallbacks is the WRITER's rule for execution.fallbacks, run by exons.Spec.ValidateStrict
// (never by Parse, so a stored document with a half-written list still loads): a list needs a primary
// to fall back FROM, written in full — `provider` AND `model`, never an inferred provider, so the rule
// and the runtime's order never depend on a heuristic over unrelated parameters; each entry names a
// non-blank provider and model; no pair appears twice, the primary included, compared as WRITTEN; at
// most MaxFallbacks entries. A nil block or an empty list is valid.
//
// ⚠ PatchSource runs ValidateStrict on its RESULT, so a stored document whose list breaks a rule blocks
// every PatchSource edit until the list is repaired — the same contract as tools.allow.
func (e *Config) ValidateFallbacks() error {
	if e == nil || len(e.Fallbacks) == 0 {
		return nil
	}
	if strings.TrimSpace(e.Provider) == "" || strings.TrimSpace(e.Model) == "" {
		return NewConfigValidationError(ErrMsgFallbacksWithoutPrimary)
	}
	if len(e.Fallbacks) > MaxFallbacks {
		return NewConfigValidationError(ErrMsgFallbacksTooMany)
	}
	seen := map[string]struct{}{ModelRef{Provider: e.Provider, Model: e.Model}.key(): {}}
	for _, f := range e.Fallbacks {
		if f.blank() {
			return NewConfigValidationError(ErrMsgFallbackBlank)
		}
		if _, dup := seen[f.key()]; dup {
			return NewConfigValidationError(ErrMsgFallbackDuplicate)
		}
		seen[f.key()] = struct{}{}
	}
	return nil
}

// cloneFallbacks copies a fallbacks list, keeping nil as nil.
func cloneFallbacks(in []ModelRef) []ModelRef {
	if in == nil {
		return nil
	}
	out := make([]ModelRef, len(in))
	copy(out, in)
	return out
}
