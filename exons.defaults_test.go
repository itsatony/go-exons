package exons

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const defaultsDoc = `---
name: notetaker
description: an agent with a default mosaic
type: agent
memory: { enabled: false, scope: notes }
defaults: { mosaic: "@acme/meeting-notes" }
---
body
`

// The value proves the tag; the absence from Extensions proves the key moved, which is what a consumer notices.
func TestDefaultsDecodeCloneAndRoundTrip(t *testing.T) {
	spec, err := Parse([]byte(defaultsDoc))
	require.NoError(t, err)
	require.NoError(t, spec.ValidateStrict())
	assert.Equal(t, "@acme/meeting-notes", spec.DefaultMosaic())
	assert.True(t, spec.Memory.IsDisabled())
	assert.NotContains(t, spec.Extensions, SpecFieldDefaults)

	clone := spec.Clone()
	clone.Defaults.Mosaic = "@acme/other"
	*clone.Memory.Enabled = true
	assert.Equal(t, "@acme/meeting-notes", spec.DefaultMosaic(), "Clone must not alias")
	assert.True(t, spec.Memory.IsDisabled(), "Clone must not alias")

	first, err := spec.ExportFull()
	require.NoError(t, err)
	again, err := Parse(first)
	require.NoError(t, err)
	assert.Equal(t, spec.Defaults, again.Defaults)
	assert.True(t, again.Memory.IsDisabled())
	second, err := again.ExportFull()
	require.NoError(t, err)
	assert.Equal(t, string(first), string(second))

	assert.Empty(t, (*Spec)(nil).DefaultMosaic())
	assert.Empty(t, (&Spec{}).DefaultMosaic())
	assert.False(t, (*MemorySpec)(nil).IsDisabled())
	assert.False(t, (&MemorySpec{}).IsDisabled())
}

func TestDefaultsAreAWritersRule(t *testing.T) {
	long := "@acme/" + strings.Repeat("a", MaxDefaultMosaicLen)
	for name, tc := range map[string]struct{ kind, block, msg string }{
		"empty block":    {"agent", "defaults: {}", ErrMsgDefaultMosaicInvalid},
		"blank":          {"agent", `defaults: {mosaic: ""}`, ErrMsgDefaultMosaicInvalid},
		"bare name":      {"agent", "defaults: {mosaic: notes}", ErrMsgDefaultMosaicInvalid},
		"with a version": {"agent", `defaults: {mosaic: "@acme/notes@1.2.0"}`, ErrMsgDefaultMosaicInvalid},
		"outer space":    {"agent", `defaults: {mosaic: " @acme/notes"}`, ErrMsgDefaultMosaicInvalid},
		"trailing line":  {"agent", `defaults: {mosaic: "@acme/notes\n"}`, ErrMsgDefaultMosaicInvalid},
		"too long":       {"agent", `defaults: {mosaic: "` + long + `"}`, ErrMsgDefaultMosaicInvalid},
		"no-break space": {"agent", "defaults: {mosaic: \"@a\u00a0b/c\"}", ErrMsgDefaultMosaicInvalid},
		"vertical tab":   {"agent", `defaults: {mosaic: "@a\vb/c"}`, ErrMsgDefaultMosaicInvalid},
		"unknown key":    {"agent", `defaults: {mosaic: "@acme/notes", tone: x}`, ErrMsgDefaultsUnknownKey},
		"on a skill":     {"skill", `defaults: {mosaic: "@acme/notes"}`, ErrMsgDefaultsAgentOnly},
		"on a prompt":    {"prompt", `defaults: {mosaic: "@acme/notes"}`, ErrMsgDefaultsAgentOnly},
		"memory enabled": {"agent", "memory: {enabled: true}", ErrMsgMemoryEnabledOffOnly},
	} {
		t.Run(name, func(t *testing.T) {
			src := "---\nname: doc\ndescription: d\ntype: " + tc.kind + "\n" + tc.block + "\n---\nb\n"
			spec, err := Parse([]byte(src))
			require.NoError(t, err, "a stored document must still load")
			assert.ErrorContains(t, spec.ValidateStrict(), tc.msg)
			assert.False(t, spec.Memory.IsDisabled())
		})
	}
}

func TestPatchDefaultsAndMemory(t *testing.T) {
	src := []byte("---\nname: doc\ndescription: d # keep\ntype: agent\n---\nb\n")
	off, on := false, true

	set, err := PatchSource(src, SetDefaultMosaic("@acme/notes"), SetMemoryEnabled(&off))
	require.NoError(t, err)
	assert.Contains(t, string(set), "d # keep")
	spec, err := Parse(set)
	require.NoError(t, err)
	assert.Equal(t, "@acme/notes", spec.DefaultMosaic())
	assert.True(t, spec.Memory.IsDisabled())

	cleared, err := PatchSource(set, SetDefaultMosaic(""), SetMemoryEnabled(nil))
	require.NoError(t, err)
	assert.Equal(t, string(src), string(cleared), "removing the last key removes its block")

	kept, err := PatchSource([]byte("---\nname: doc\ndescription: d\ntype: agent\nmemory:\n  scope: notes\n  enabled: false\n---\nb\n"), SetMemoryEnabled(nil))
	require.NoError(t, err)
	assert.Contains(t, string(kept), "scope: notes")

	// Flow style, the shape the README shows: set, replace, and remove with the emptied block.
	flow := []byte("---\nname: doc\ndescription: d\ntype: agent\nmemory: {enabled: false}\ndefaults: {mosaic: \"@acme/notes\"}\n---\nb\n")
	moved, err := PatchSource(flow, SetDefaultMosaic("@acme/other"))
	require.NoError(t, err)
	assert.Contains(t, string(moved), "defaults: {mosaic: '@acme/other'}")
	bare, err := PatchSource(flow, SetDefaultMosaic(""), SetMemoryEnabled(nil))
	require.NoError(t, err)
	assert.Equal(t, "---\nname: doc\ndescription: d\ntype: agent\n---\nb\n", string(bare))
	// A block the writer refuses can be repaired, and nothing else is lost on export.
	odd := []byte("---\nname: doc\ndescription: d\ntype: agent\ndefaults: {tone: x}\n---\nb\n")
	oddSpec, err := Parse(odd)
	require.NoError(t, err)
	exported, err := oddSpec.ExportFull()
	require.NoError(t, err)
	assert.Contains(t, string(exported), "tone: x")
	repaired, err := PatchSource(odd, SetDefaultMosaic(""))
	require.NoError(t, err)
	assert.NotContains(t, string(repaired), "defaults")
	engine, err := PatchSource([]byte("---\nname: doc\ndescription: d\ntype: agent\nmedia: {image: {provider: p, model: m}}\n---\nb\n"), SetMediaModel(MediaFieldImage, &MediaModelRef{Provider: "y", Model: "m"}))
	require.NoError(t, err)
	assert.Contains(t, string(engine), `"y"`)

	_, err = PatchSource(src, SetMemoryEnabled(&on))
	require.ErrorContains(t, err, ErrMsgMemoryEnabledOffOnly)
	_, err = PatchSource(src, SetDefaultMosaic("notes"))
	require.ErrorContains(t, err, ErrMsgDefaultMosaicInvalid)
}
