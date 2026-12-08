package execution

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

func refs(pairs ...string) []ModelRef {
	out := make([]ModelRef, 0, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		out = append(out, ModelRef{Provider: pairs[i], Model: pairs[i+1]})
	}
	return out
}

func TestModelPreference(t *testing.T) {
	tests := []struct {
		name string
		cfg  *Config
		want []ModelRef
	}{
		{"nil block", nil, nil},
		{"names nothing", &Config{Temperature: new(float64)}, nil},
		{"primary only", &Config{Provider: "bedrock", Model: "m"}, refs("bedrock", "m")},
		{"primary then fallbacks in order", &Config{Provider: "bedrock", Model: "m", Fallbacks: refs("vllm", "a", "vllm", "b")},
			refs("bedrock", "m", "vllm", "a", "vllm", "b")},
		{"blank entries skipped", &Config{Provider: "bedrock", Model: "m", Fallbacks: refs("", "a", "vllm", " ", "vllm", "b")},
			refs("bedrock", "m", "vllm", "b")},
		{"duplicates kept at first position", &Config{Provider: "vllm", Model: "a", Fallbacks: refs("vllm", "b", "vllm", "a", "vllm", "b")},
			refs("vllm", "a", "vllm", "b")},
		{"verbatim: case differs, both kept", &Config{Provider: "vllm", Model: "Qwen", Fallbacks: refs("vllm", "qwen")},
			refs("vllm", "Qwen", "vllm", "qwen")},
		{"primary provider inferred", &Config{Model: "gpt-4o", Fallbacks: refs("vllm", "q")},
			[]ModelRef{{Provider: (&Config{Model: "gpt-4o"}).GetEffectiveProvider(), Model: "gpt-4o"}, {Provider: "vllm", Model: "q"}}},
		{"no primary: fallbacks alone", &Config{Fallbacks: refs("vllm", "q")}, refs("vllm", "q")},
		{"un-inferable primary is KEPT with an empty provider, never dropped", &Config{Model: "qwen36-nvfp4", Fallbacks: refs("vllm", "b")},
			[]ModelRef{{Provider: "", Model: "qwen36-nvfp4"}, {Provider: "vllm", Model: "b"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.cfg.ModelPreference())
		})
	}
}

func TestValidateFallbacks(t *testing.T) {
	many := func(n int) []ModelRef {
		out := make([]ModelRef, n)
		for i := range out {
			out[i] = ModelRef{Provider: "p", Model: "m" + strings.Repeat("x", i+1)}
		}
		return out
	}
	tests := []struct {
		name string
		cfg  *Config
		want string
	}{
		{"nil block", nil, ""},
		{"no list", &Config{Model: "m"}, ""},
		{"empty list", &Config{Fallbacks: []ModelRef{}}, ""},
		{"valid", &Config{Provider: "bedrock", Model: "m", Fallbacks: refs("vllm", "a", "vllm", "b")}, ""},
		{"at the bound", &Config{Provider: "q", Model: "m", Fallbacks: many(MaxFallbacks)}, ""},
		{"over the bound", &Config{Provider: "q", Model: "m", Fallbacks: many(MaxFallbacks + 1)}, ErrMsgFallbacksTooMany},
		{"no primary model", &Config{Provider: "bedrock", Fallbacks: refs("vllm", "a")}, ErrMsgFallbacksWithoutPrimary},
		{"no written primary provider", &Config{Model: "qwen36-nvfp4", Fallbacks: refs("vllm", "a")}, ErrMsgFallbacksWithoutPrimary},
		{"an inferred provider is not written", &Config{Model: "gpt-4o", Fallbacks: refs("openai", "gpt-4o")}, ErrMsgFallbacksWithoutPrimary},
		{"duplicate judged as written, never by inference", &Config{Provider: "vllm", Model: "q", MinP: new(float64), Fallbacks: refs("scaleway", "q")}, ""},
		{"blank model", &Config{Provider: "p", Model: "m", Fallbacks: refs("vllm", " ")}, ErrMsgFallbackBlank},
		{"blank provider", &Config{Provider: "p", Model: "m", Fallbacks: refs("", "a")}, ErrMsgFallbackBlank},
		{"repeats the primary", &Config{Provider: "vllm", Model: "a", Fallbacks: refs("vllm", "a")}, ErrMsgFallbackDuplicate},
		{"repeats an entry", &Config{Provider: "p", Model: "m", Fallbacks: refs("vllm", "a", "vllm", "a")}, ErrMsgFallbackDuplicate},
		{"same model, other provider is not a repeat", &Config{Provider: "vllm", Model: "a", Fallbacks: refs("scaleway", "a")}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cfg.ValidateFallbacks()
			if tt.want == "" {
				assert.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.want)
		})
	}
}

// TestFallbacksAreNotAParseRule pins the writer/reader split: Validate (run by Parse) never looks at
// the list, so a stored document with a half-written preference still loads.
// TestMaxFallbacksIsTheSchemaBound: the schema's ExecutionConfig.fallbacks maxItems repeats this number
// (the agreement row "over eight" holds the two in step); a change here changes both.
func TestMaxFallbacksIsTheSchemaBound(t *testing.T) {
	assert.Equal(t, 8, MaxFallbacks)
}

func TestFallbacksAreNotAParseRule(t *testing.T) {
	assert.NoError(t, (&Config{Fallbacks: refs("", "")}).Validate())
}

func TestFallbacksCloneIsDeep(t *testing.T) {
	src := &Config{Model: "m", Fallbacks: refs("vllm", "a")}
	c := src.Clone()
	c.Fallbacks[0].Model = "changed"
	assert.Equal(t, "a", src.Fallbacks[0].Model)
	assert.Nil(t, (&Config{Model: "m"}).Clone().Fallbacks, "nil stays nil")
}

func TestFallbacksMerge(t *testing.T) {
	base := &Config{Provider: "bedrock", Model: "m", Fallbacks: refs("vllm", "a")}
	tests := []struct {
		name  string
		other *Config
		want  []ModelRef
	}{
		{"a layer naming no model keeps the list", &Config{Temperature: new(float64)}, refs("vllm", "a")},
		{"a layer naming a model drops a list meant for another", &Config{Model: "other"}, nil},
		{"a layer naming a provider drops it too", &Config{Provider: "openai"}, nil},
		{"a layer naming a model brings its own list", &Config{Model: "other", Fallbacks: refs("vllm", "b")}, refs("vllm", "b")},
		{"a layer writing only a list replaces it", &Config{Fallbacks: refs("vllm", "c")}, refs("vllm", "c")},
		{"an explicit empty list clears it", &Config{Fallbacks: []ModelRef{}}, []ModelRef{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := base.Merge(tt.other)
			assert.Equal(t, tt.want, got.Fallbacks)
			assert.Equal(t, refs("vllm", "a"), base.Fallbacks, "the receiver is never modified")
		})
	}
}

// TestFallbacksYAMLShape pins the wire spelling and that a decoder before v0.46.0 — modelled by a
// struct without the field — drops the key rather than failing (the additive claim).
func TestFallbacksYAMLShape(t *testing.T) {
	src := "provider: bedrock\nmodel: m\nfallbacks:\n  - provider: vllm\n    model: q\n"
	var cfg Config
	require.NoError(t, yaml.Unmarshal([]byte(src), &cfg))
	assert.Equal(t, refs("vllm", "q"), cfg.Fallbacks)

	var old struct {
		Provider string `yaml:"provider"`
		Model    string `yaml:"model"`
	}
	require.NoError(t, yaml.Unmarshal([]byte(src), &old))
	assert.Equal(t, "m", old.Model)

	out, err := yaml.Marshal(&Config{Model: "m"})
	require.NoError(t, err)
	assert.NotContains(t, string(out), "fallbacks", "an absent list is never written")
}
