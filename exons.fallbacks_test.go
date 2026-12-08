package exons

import (
	"errors"
	"testing"

	"github.com/itsatony/go-exons/execution"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fallbacksDoc is aigentverse#580's own case: the platform guide pins a Bedrock model and falls back
// to vAI-operated models every data-protection setting admits.
const fallbacksDoc = `---
name: atlas-the-guide
description: the guide
type: agent
execution:
  provider: bedrock
  model: eu.anthropic.claude-haiku-5-5
  fallbacks:
    - provider: vllm
      model: qwen36-nvfp4
    - { provider: vllm, model: Qwen3.5-35B-A3B-FP8 }
---
body
`

func TestFallbacksParseIntoThePreference(t *testing.T) {
	spec, err := Parse([]byte(fallbacksDoc))
	require.NoError(t, err)
	require.NoError(t, spec.ValidateStrict())
	assert.Equal(t, []execution.ModelRef{
		{Provider: "bedrock", Model: "eu.anthropic.claude-haiku-5-5"},
		{Provider: "vllm", Model: "qwen36-nvfp4"},
		{Provider: "vllm", Model: "Qwen3.5-35B-A3B-FP8"},
	}, spec.Execution.ModelPreference())
	_, inExtensions := spec.Extensions[ExecutionFieldFallbacks]
	assert.False(t, inExtensions, "a nested key never lands in the top-level Extensions")

	// The key survives a serialize round trip (a re-serializing writer must not drop it).
	out, err := spec.Serialize(nil)
	require.NoError(t, err)
	again, err := Parse(out)
	require.NoError(t, err)
	assert.Equal(t, spec.Execution.Fallbacks, again.Execution.Fallbacks)
}

// TestFallbacksWriterRuleIsStrictOnly: Parse loads a stored half-written list (a library bump must
// not lose a definition); ValidateStrict, the writer's gate, refuses it.
func TestFallbacksWriterRuleIsStrictOnly(t *testing.T) {
	doc := "---\nname: a\ndescription: d\ntype: agent\nexecution:\n  provider: vllm\n  model: q\n  fallbacks:\n    - {provider: vllm, model: q}\n---\nbody\n"
	spec, err := Parse([]byte(doc))
	require.NoError(t, err)
	err = spec.ValidateStrict()
	require.Error(t, err)
	assert.Contains(t, err.Error(), execution.ErrMsgFallbackDuplicate)
}

func TestPatchSource_ExecutionFallbacks(t *testing.T) {
	base := "---\nname: a\ndescription: d\ntype: agent\n# keep me\nexecution:\n  provider: bedrock\n  model: m\n---\nbody\n"

	got := mustPatch(t, base, SetExecutionFallbacks([]execution.ModelRef{
		{Provider: "vllm", Model: "qwen36-nvfp4"}, {Provider: "vllm", Model: "Qwen3.5-35B-A3B-FP8"},
	}))
	assert.Equal(t, "---\nname: a\ndescription: d\ntype: agent\n# keep me\nexecution:\n  provider: bedrock\n  model: m\n"+
		"  fallbacks:\n    - provider: vllm\n      model: qwen36-nvfp4\n    - provider: vllm\n      model: Qwen3.5-35B-A3B-FP8\n---\nbody\n", got)

	// Replace with a shorter list, then remove: nil and empty both remove the key.
	spec, err := Parse([]byte(mustPatch(t, got, SetExecutionFallbacks([]execution.ModelRef{{Provider: "vllm", Model: "x"}}))))
	require.NoError(t, err)
	assert.Equal(t, []execution.ModelRef{{Provider: "vllm", Model: "x"}}, spec.Execution.Fallbacks)
	assert.Equal(t, base, mustPatch(t, got, SetExecutionFallbacks(nil)))
	assert.Equal(t, base, mustPatch(t, got, SetExecutionFallbacks([]execution.ModelRef{})))
	assert.Equal(t, base, mustPatch(t, base, SetExecutionFallbacks(nil)), "removing an absent list is a no-op")
}

func TestPatchSource_ExecutionFallbacksRefusals(t *testing.T) {
	pinned := "---\nname: a\ndescription: d\ntype: agent\nexecution:\n  provider: vllm\n  model: q\n---\nbody\n"
	unpinned := "---\nname: a\ndescription: d\ntype: agent\n---\nbody\n"
	cases := map[string]struct {
		src  string
		refs []execution.ModelRef
	}{
		"no primary model":    {unpinned, []execution.ModelRef{{Provider: "vllm", Model: "x"}}},
		"no primary provider": {"---\nname: a\ndescription: d\ntype: agent\nexecution:\n  model: q\n---\nbody\n", []execution.ModelRef{{Provider: "vllm", Model: "x"}}},
		"blank entry":         {pinned, []execution.ModelRef{{Provider: "vllm"}}},
		"repeats primary":     {pinned, []execution.ModelRef{{Provider: "vllm", Model: "q"}}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			out, err := PatchSource([]byte(tc.src), SetExecutionFallbacks(tc.refs))
			require.Error(t, err)
			assert.Nil(t, out)
			assert.True(t, errors.Is(err, ErrPatchResultInvalid), "%v", err)
		})
	}
}
