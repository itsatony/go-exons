package exons

import (
	"strings"

	"gopkg.in/yaml.v3"
)

// Serialization error messages
const (
	ErrMsgSerializeFailed = "serialization failed"
	ErrMsgSerializeYAML   = "YAML marshaling failed"
)

// SerializeOptions configures spec serialization.
type SerializeOptions struct {
	// IncludeExecution includes the execution config in output
	IncludeExecution bool
	// IncludeExtensions includes extension fields (non-standard YAML keys) in output
	IncludeExtensions bool
	// IncludeAgentFields includes agent-specific fields (type, skills, tools, constraints, messages)
	IncludeAgentFields bool
	// IncludeContext includes the context map in output
	IncludeContext bool
	// IncludeCredentials includes credential references in output.
	// Default is false (safe default -- credentials are sensitive metadata).
	IncludeCredentials bool
	// IncludeMetadata includes the metadata fields (memory, dispatch, verifications, registry, safety) in output
	IncludeMetadata bool
	// RenderCompatibility emits the agentskills.io `compatibility` key composed by
	// Spec.AgentSkillsCompatibility — the author's own text plus the sentence
	// rendered from requirements.environment. Set by AgentSkillsExportOptions
	// (v0.33.0) because that card carries no requirements block, so a portable
	// consumer would otherwise never learn that a skill needs code execution.
	// When set, the composed value wins over a verbatim `compatibility` extension.
	// Off in the full exports, which keep the author's field verbatim and the
	// structured block beside it: writing the composed text there would change the
	// author's field on every round trip.
	RenderCompatibility bool
}

// DefaultSerializeOptions returns the default serialization options (all included
// except credentials).
func DefaultSerializeOptions() *SerializeOptions {
	return &SerializeOptions{
		IncludeExecution:   true,
		IncludeExtensions:  true,
		IncludeAgentFields: true,
		IncludeContext:     true,
		IncludeMetadata:    true,
	}
}

// AgentSkillsExportOptions returns options for Agent Skills compatible export.
// This strips all non-standard fields.
func AgentSkillsExportOptions() *SerializeOptions {
	return &SerializeOptions{
		IncludeExecution:   false,
		IncludeExtensions:  false,
		IncludeAgentFields: false,
		IncludeContext:     false,
		IncludeCredentials: false,
		IncludeMetadata:    false,
		// The one portable field that can carry requirements.environment.
		RenderCompatibility: true,
	}
}

// FullExportWithCredentials returns serialization options with all fields
// including credentials.
func FullExportWithCredentials() *SerializeOptions {
	return &SerializeOptions{
		IncludeExecution:   true,
		IncludeExtensions:  true,
		IncludeAgentFields: true,
		IncludeContext:     true,
		IncludeCredentials: true,
		IncludeMetadata:    true,
	}
}

// Serialize outputs the Spec as a YAML frontmatter + body document.
// If opts is nil, DefaultSerializeOptions is used.
func (s *Spec) Serialize(opts *SerializeOptions) ([]byte, error) {
	if s == nil {
		return nil, nil
	}

	if opts == nil {
		opts = DefaultSerializeOptions()
	}

	// Build a serializable map based on options
	exportData := s.buildSerializeMap(opts)

	yamlBytes, err := yaml.Marshal(exportData)
	if err != nil {
		return nil, NewSerializeError(ErrMsgSerializeYAML, err)
	}

	var sb strings.Builder
	sb.WriteString(YAMLFrontmatterDelimiter)
	sb.WriteString("\n")
	sb.Write(yamlBytes)
	sb.WriteString(YAMLFrontmatterDelimiter)
	sb.WriteString("\n")
	if s.Body != "" {
		sb.WriteString(s.Body)
	}

	return []byte(sb.String()), nil
}

// ExportAgentSkill serializes the spec with only Agent Skills compatible fields.
func (s *Spec) ExportAgentSkill() ([]byte, error) {
	return s.Serialize(AgentSkillsExportOptions())
}

// ExportFull serializes the spec with all standard fields.
// Credentials are excluded for safety; use FullExportWithCredentials() to include them.
func (s *Spec) ExportFull() ([]byte, error) {
	return s.Serialize(DefaultSerializeOptions())
}

// knownSpecFields is the set of all known Spec struct YAML field names.
// Extensions with these keys are skipped during serialization to prevent overwriting.
var knownSpecFields = map[string]bool{
	SpecFieldName:              true,
	SpecFieldDescription:       true,
	SpecFieldDisplayName:       true,
	SpecFieldContentFormat:     true,
	SpecFieldRecommendedAgents: true,
	SpecFieldInputs:            true,
	SpecFieldInputOrder:        true,
	SpecFieldOutputs:           true,
	SpecFieldSample:            true,
	SpecFieldSubtype:           true,
	SpecFieldType:              true,
	SpecFieldExecution:         true,
	SpecFieldExtensions:        true,
	SpecFieldSkills:            true,
	SpecFieldTools:             true,
	SpecFieldContext:           true,
	SpecFieldConstraints:       true,
	SpecFieldMessages:          true,
	SpecFieldCredentials:       true,
	SpecFieldCredential:        true,
	SpecFieldMemory:            true,
	SpecFieldDispatch:          true,
	SpecFieldVerifications:     true,
	SpecFieldRegistry:          true,
	SpecFieldSafety:            true,
	SpecFieldSpeech:            true,
	SpecFieldMedia:             true,
	SpecFieldRealtime:          true,
	SpecFieldDefaults:          true,
	SpecFieldRequirements:      true,
}

// buildSerializeMap creates a map for YAML serialization.
func (s *Spec) buildSerializeMap(opts *SerializeOptions) map[string]any {
	m := make(map[string]any)

	// Standard fields (always included)
	if s.Name != "" {
		m[SpecFieldName] = s.Name
	}
	if s.Description != "" {
		m[SpecFieldDescription] = s.Description
	}
	// display_name is a go-exons key, not an Agent Skills one (that spec's
	// top-level keys are a closed set), so a stripped export leaves it out.
	if opts.IncludeExtensions && s.DisplayName != "" {
		m[SpecFieldDisplayName] = s.DisplayName
	}
	// content_format is a go-exons extension key: keep it out of
	// Agent Skills compatible exports (which strip non-standard fields).
	if opts.IncludeExtensions && s.ContentFormat != "" {
		m[SpecFieldContentFormat] = s.ContentFormat
	}
	// recommended_agents is likewise a go-exons extension key (curatorial
	// association), excluded from stripped agent-skills exports.
	if opts.IncludeExtensions && len(s.RecommendedAgents) > 0 {
		m[SpecFieldRecommendedAgents] = s.RecommendedAgents
	}

	// Type (include if agent fields are included or if type is explicitly set)
	if opts.IncludeAgentFields && s.Type != "" {
		m[SpecFieldType] = string(s.Type)
	}
	// Subtype rides with Type under the SAME gate, deliberately. A subtype refines a
	// type; emitting `subtype: template` into an export that stripped `type:` would
	// produce a document refining nothing. The two travel together or not at all.
	if opts.IncludeAgentFields && s.Type != "" && s.Subtype != "" {
		m[SpecFieldSubtype] = s.Subtype
	}

	// Execution config
	if opts.IncludeExecution && s.Execution != nil {
		m[SpecFieldExecution] = s.Execution
	}

	// Extensions (non-standard YAML keys, written as top-level keys)
	// Skip keys that match known Spec fields to prevent overwriting.
	if opts.IncludeExtensions && len(s.Extensions) > 0 {
		for k, v := range s.Extensions {
			if !knownSpecFields[k] {
				m[k] = v
			}
		}
	}

	// ⚠ AFTER the extensions loop, so the composed value replaces a verbatim
	// `compatibility` extension when both are enabled.
	if opts.RenderCompatibility {
		if c := s.AgentSkillsCompatibility(); c != "" {
			m[AgentSkillsFieldCompatibility] = c
		}
	}

	// Inputs/Outputs/Sample (always included)
	if len(s.Inputs) > 0 {
		m[SpecFieldInputs] = s.Inputs
		// ⚠ WITHOUT THIS, AN EXPORT SILENTLY RE-ALPHABETIZES THE FORM. `s.Inputs` is a
		// Go map and yaml.Marshal sorts a map's keys, so an export → re-import round
		// trip through this API destroyed exactly the authored order Parse had just
		// recovered — with nothing said, on the path consumers actually use. The
		// round-trip test missed it by calling yaml.Marshal(spec) directly, where the
		// struct tag does the work; there is now one that goes through ExportFull.
		//
		// Emitted even for a single input: an export is a document someone adds to.
		if len(s.InputOrder) > 0 {
			m[SpecFieldInputOrder] = s.InputOrder
		}
	}
	if len(s.Outputs) > 0 {
		m[SpecFieldOutputs] = s.Outputs
	}
	if len(s.Sample) > 0 {
		m[SpecFieldSample] = s.Sample
	}

	// Agent-specific fields
	if opts.IncludeAgentFields {
		if len(s.Skills) > 0 {
			m[SpecFieldSkills] = s.Skills
		}
		// ⛔ Not HasTools: a block that only NARROWS (`allow:` alone, or `allow: []`)
		// has no functions or servers, and dropping it re-opened the agent to every
		// tool a runtime adds (go-exons#3).
		if !s.Tools.IsZero() {
			m[SpecFieldTools] = s.Tools
		}
		if s.Constraints != nil {
			m[SpecFieldConstraints] = s.Constraints
		}
		if len(s.Messages) > 0 {
			m[SpecFieldMessages] = s.Messages
		}
	}

	// Context
	if opts.IncludeContext && len(s.Context) > 0 {
		m[SpecFieldContext] = s.Context
	}

	// Credentials (gated by IncludeCredentials -- safe default is off)
	if opts.IncludeCredentials {
		if len(s.Credentials) > 0 {
			m[SpecFieldCredentials] = s.Credentials
		}
		if s.Credential != "" {
			m[SpecFieldCredential] = s.Credential
		}
	}

	// Metadata fields (gated by IncludeMetadata)
	if opts.IncludeMetadata {
		if s.Memory != nil {
			m[SpecFieldMemory] = s.Memory
		}
		if s.Dispatch != nil {
			m[SpecFieldDispatch] = s.Dispatch
		}
		if len(s.Verifications) > 0 {
			m[SpecFieldVerifications] = s.Verifications
		}
		if s.Registry != nil {
			m[SpecFieldRegistry] = s.Registry
		}
		if s.Safety != nil {
			m[SpecFieldSafety] = s.Safety
		}
		if s.Speech != nil {
			m[SpecFieldSpeech] = s.Speech
		}
		// v0.42.0: typed fields consume their key from Extensions, so a field no
		// export writes is a value that survives Parse and dies at Serialize.
		if s.Media != nil {
			m[SpecFieldMedia] = s.Media
		}
		if s.Realtime != nil {
			m[SpecFieldRealtime] = s.Realtime
		}
		if s.Defaults != nil {
			m[SpecFieldDefaults] = s.Defaults
		}
		// ⚠ REQUIREMENTS IS EMITTED HERE BECAUSE IT NEVER WAS. See
		// SpecFieldRequirements: a typed field that no export writes is a value
		// that survives Parse and dies at Serialize. It sits under
		// IncludeMetadata with its neighbours, which also keeps it OUT of the
		// Agent-Skills card (AgentSkillsExportOptions sets IncludeMetadata
		// false) — that card's portable fields are a closed vocabulary and an
		// extra key there is a conformance failure downstream.
		if s.Requirements != nil {
			m[SpecFieldRequirements] = s.Requirements
		}
	}

	return m
}
