package exons

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/itsatony/go-exons/execution"
	"gopkg.in/yaml.v3"
)

// Spec is the core configuration type parsed from .exons file frontmatter.
// It describes what an agent is: identity, execution parameters, tools,
// skills, constraints, and metadata (memory, dispatch, verification, registry, safety).
//
// Thread safety: Spec instances are safe for concurrent read access once constructed.
// Concurrent mutation requires external synchronization.
// Use Clone() to create independent copies when concurrent modification is needed.
//
// The Type field determines validation rules:
//   - "prompt": Simple template, no skills/tools/metadata
//   - "skill":  Reusable capability, may have memory/registry/verification
//   - "agent":  Full agent with all fields available
type Spec struct {
	// Identity
	Name        string       `yaml:"name" json:"name"`
	Description string       `yaml:"description,omitempty" json:"description,omitempty"`
	Type        DocumentType `yaml:"type,omitempty" json:"type,omitempty"`

	// DisplayName is the optional human-friendly name a consumer SHOWS — "Churn
	// Analyst" beside the slug `churn-analyst`. Name stays the identity and the
	// address; DisplayName is free-form text, not unique, never used to resolve
	// anything, and at most SpecDisplayNameMaxLength characters. Read it through
	// EffectiveDisplayName, which falls back to Name when it is blank.
	//
	// ⚠ It is a go-exons key, not an Agent Skills one: the stripped Agent Skills
	// export (AgentSkillsExportOptions) leaves it out, exactly like
	// recommended_agents, because that spec allows a closed set of top-level keys.
	DisplayName string `yaml:"display_name,omitempty" json:"display_name,omitempty"`

	// Subtype refines Type. Today it is meaningful only for DocumentTypePrompt,
	// where SubtypePromptFragment marks a composable piece meant to be referenced
	// and SubtypePromptTemplate marks a prompt carrying runtime Inputs. Empty means
	// unspecified. Advisory — go-exons does not reject an unknown value; the
	// consumer that stores or executes the document enforces its own vocabulary.
	Subtype string `yaml:"subtype,omitempty" json:"subtype,omitempty"`

	// Execution
	Execution *execution.Config `yaml:"execution,omitempty" json:"execution,omitempty"`

	// Schema
	Inputs  map[string]*InputDef  `yaml:"inputs,omitempty" json:"inputs,omitempty"`
	Outputs map[string]*OutputDef `yaml:"outputs,omitempty" json:"outputs,omitempty"`
	Sample  map[string]any        `yaml:"sample,omitempty" json:"sample,omitempty"`

	// InputOrder is the order the author DECLARED the Inputs in — the thing a Go map
	// destroys before any consumer sees the document.
	//
	// ⚠ IT IS NOT DECORATION. A form is a sequence of questions, and an author writes
	// them in the order they want them asked; rendering them alphabetically reorders
	// the interview ("Zip code" before "Address") and no consumer can recover the
	// intent, because by the time it holds a Spec the order is already gone. Consumers
	// that projected a form from Inputs therefore had to sort by key and say so — the
	// only stable order available to them.
	//
	// Populated automatically from the YAML mapping's key order by UnmarshalYAML, so
	// an existing document gains it with no authoring change. An explicitly declared
	// `input_order:` wins over the derived one — that is the escape hatch for a Spec
	// rebuilt from JSON, where no key order ever existed. Validate rejects a declared
	// entry that names no input, and a duplicate; an input MISSING from a declared
	// order is not an error, it simply sorts after the named ones.
	//
	// Read it through OrderedInputKeys, never directly: that method is total (it
	// covers every declared input exactly once, ordered or not) and this field is not.
	InputOrder []string `yaml:"input_order,omitempty" json:"input_order,omitempty"`

	// RecommendedAgents lists the agent slugs a prompt (or an aigentverse mosaic
	// recipe) is authored for ("made for @org/name"). A curatorial association surfaced by consumers (e.g. a chat UI
	// filtering prompts by the active coworker); never resolved or validated here —
	// the slugs are verbatim author-declared strings. Empty for unassociated prompts.
	RecommendedAgents []string `yaml:"recommended_agents,omitempty" json:"recommended_agents,omitempty"`

	// Agent composition
	Skills      []SkillRef                `yaml:"skills,omitempty" json:"skills,omitempty"`
	Tools       *ToolsConfig              `yaml:"tools,omitempty" json:"tools,omitempty"`
	Constraints *ConstraintsConfig        `yaml:"constraints,omitempty" json:"constraints,omitempty"`
	Messages    []MessageTemplate         `yaml:"messages,omitempty" json:"messages,omitempty"`
	Context     map[string]any            `yaml:"context,omitempty" json:"context,omitempty"`
	Credentials map[string]*CredentialRef `yaml:"credentials,omitempty" json:"credentials,omitempty"`
	Credential  string                    `yaml:"credential,omitempty" json:"credential,omitempty"`

	// Requirements declares abstract capability/credential needs without binding
	// them (portable seam for governance + authoring-time preflight).
	Requirements *SpecRequirements `yaml:"requirements,omitempty" json:"requirements,omitempty"`

	// Metadata — agent specification metadata (flattened from genspec/)
	Memory        *MemorySpec        `yaml:"memory,omitempty" json:"memory,omitempty"`
	Dispatch      *DispatchSpec      `yaml:"dispatch,omitempty" json:"dispatch,omitempty"`
	Verifications []VerificationCase `yaml:"verifications,omitempty" json:"verifications,omitempty"`
	Registry      *RegistrySpec      `yaml:"registry,omitempty" json:"registry,omitempty"`
	Safety        *SafetyConfig      `yaml:"safety,omitempty" json:"safety,omitempty"`

	// Speech declares how this document should SOUND when it is read aloud.
	// See SpeechConfig: it is NOT execution.audio, and there is no fallback
	// between the two.
	//
	// ⚠ THE SIBLING `transcription:` BLOCK IS DELIBERATELY *NOT* A FIELD HERE.
	// It is a live convention — go-vaibstract reads it via
	// Spec.Extensions["transcription"] — and typing it would remove the key from
	// the inline Extensions map below, so every transcription-configured document
	// would silently lose its provider, model and region at the consumer's next
	// pin bump, with nothing failing anywhere. It is declared in
	// schema/exons.schema.json instead, where it documents and validates without
	// moving the value. TestTranscriptionStaysInExtensions pins that.
	Speech *SpeechConfig `yaml:"speech,omitempty" json:"speech,omitempty"`

	// Media declares the default media-generation engines (image, video,
	// audio/music) — the model a consumer uses when a media call names none.
	// See MediaConfig. v0.42.0 (go-exons#20).
	Media *MediaConfig `yaml:"media,omitempty" json:"media,omitempty"`

	// Realtime declares the default realtime (live voice call) engine and voice.
	// See RealtimeConfig: it is not `speech:`, and there is no fallback between
	// the two. v0.42.0 (go-exons#20).
	Realtime *RealtimeConfig `yaml:"realtime,omitempty" json:"realtime,omitempty"`

	// Defaults names what a consumer uses with this agent when a request names
	// nothing itself: today its default mosaic. See DefaultsConfig. v0.48.0
	// (vAudience/aigentverse#670).
	Defaults *DefaultsConfig `yaml:"defaults,omitempty" json:"defaults,omitempty"`

	// Extensions — catch-all for unknown YAML keys
	Extensions map[string]any `yaml:",inline" json:"extensions,omitempty"`

	// ContentFormat hints how Body should be interpreted (e.g. "markdown").
	// Set by ImportFromSkillMD; consumers rendering markdown bodies should
	// enable WithMarkdownFences so fenced code examples stay inert.
	ContentFormat string `yaml:"content_format,omitempty" json:"content_format,omitempty"`

	// Body — template content after frontmatter
	Body string `yaml:"-" json:"body,omitempty"`
}

// InputDef defines an input parameter for the spec.
type InputDef struct {
	Type        string `yaml:"type,omitempty" json:"type,omitempty"`
	Description string `yaml:"description,omitempty" json:"description,omitempty"`
	Required    bool   `yaml:"required,omitempty" json:"required,omitempty"`
	Default     any    `yaml:"default,omitempty" json:"default,omitempty"`
	// Label is an optional human-facing field label for form rendering; when empty,
	// consumers fall back to the input key. Presentation only — not used at execution.
	Label string `yaml:"label,omitempty" json:"label,omitempty"`
	// Options enumerates the selectable values for the Options-consuming kinds:
	// InputTypeSelect and InputTypeMultiselect (allowed values), InputTypeSort (the
	// declared INITIAL ORDER, which is significant), and InputTypeAssociate (the
	// left-hand set). Empty for free-form kinds; a consumer building a typed form
	// degrades an Options-consuming kind with no options to a text input.
	Options []InputOption `yaml:"options,omitempty" json:"options,omitempty"`

	// AssociateWith is the right-hand set for InputTypeAssociate, whose bound value
	// is a MANY-TO-MANY set of (Options value, AssociateWith value) pairs — neither
	// side is limited to a single match. Ignored by every other kind.
	AssociateWith []InputOption `yaml:"associate_with,omitempty" json:"associate_with,omitempty"`

	// Accept constrains InputTypeFileUpload to these media types or extensions
	// (e.g. "application/pdf", ".csv"), verbatim author-declared strings in the
	// spirit of the HTML accept attribute. Empty means the author declared no
	// restriction — NOT that any file is safe; the executing system decides.
	Accept []string `yaml:"accept,omitempty" json:"accept,omitempty"`

	// MaxSizeBytes caps an individual uploaded file for InputTypeFileUpload.
	// Zero means unspecified.
	MaxSizeBytes int64 `yaml:"max_size_bytes,omitempty" json:"max_size_bytes,omitempty"`

	// MaxFiles caps HOW MANY files may be uploaded for InputTypeFileUpload — a
	// distinct limit from MaxSizeBytes, which bounds each file individually. Zero
	// means unspecified.
	MaxFiles int `yaml:"max_files,omitempty" json:"max_files,omitempty"`

	// Untrusted declares that this input carries data from OUTSIDE — a webhook body, an inbound
	// mail — rather than text the author or the user wrote. Its value is sealed before the
	// render (NewUntrustedValue): {~exons.input~} places it inside the fixed data fence
	// (UntrustedNotice, ⟦Daten von außen · … ⟧ … ⟦Ende⟧), {~exons.var~} refuses to read it, and
	// every other path sees an opaque placeholder. A caller can seal a value the document did
	// NOT declare untrusted by binding NewUntrustedValue itself; this flag is for the document
	// that knows its own input is external.
	Untrusted bool `yaml:"untrusted,omitempty" json:"untrusted,omitempty"`
}

// InputOption is a single selectable value for a select/multiselect InputDef,
// carrying the stored Value and its human-facing Label (Label falls back to Value
// when empty).
type InputOption struct {
	Value string `yaml:"value" json:"value"`
	Label string `yaml:"label,omitempty" json:"label,omitempty"`
}

// OutputDef defines an output parameter for the spec.
type OutputDef struct {
	Type        string `yaml:"type,omitempty" json:"type,omitempty"`
	Description string `yaml:"description,omitempty" json:"description,omitempty"`
}

// MessageTemplate defines a message in the spec frontmatter.
type MessageTemplate struct {
	Role    string `yaml:"role" json:"role"`
	Content string `yaml:"content" json:"content"`
	Cache   bool   `yaml:"cache,omitempty" json:"cache,omitempty"`
}

// specSlugRegex is the compiled regex for slug validation.
var specSlugRegex = regexp.MustCompile(SpecSlugPattern)

// isValidDocumentType checks if a DocumentType value is valid.
func isValidDocumentType(dt DocumentType) bool {
	switch dt {
	case DocumentTypePrompt, DocumentTypeSkill, DocumentTypeAgent:
		return true
	default:
		return false
	}
}

// ParseYAMLSpec parses YAML data into a Spec.
// Returns an error if the YAML data exceeds DefaultMaxFrontmatterSize (DoS protection).
func ParseYAMLSpec(yamlData string) (*Spec, error) {
	if yamlData == "" {
		return nil, NewFrontmatterError(ErrMsgFrontmatterEmpty, Position{}, nil)
	}

	// Check size limit to prevent DoS via large YAML
	if len(yamlData) > int(DefaultMaxFrontmatterSize) {
		return nil, NewFrontmatterError(ErrMsgFrontmatterTooLarge, Position{Line: 1, Column: 1}, nil)
	}

	var spec Spec
	if err := yaml.Unmarshal([]byte(yamlData), &spec); err != nil {
		return nil, NewFrontmatterParseErrorAt(err, yamlData, 1)
	}
	return &spec, nil
}

// Validate checks the spec configuration for required fields and constraints.
// Returns an error if validation fails, nil if valid.
func (s *Spec) Validate() error {
	if s == nil {
		return NewSpecNameRequiredError()
	}

	// Validate name (required, max length, slug format)
	if s.Name == "" {
		return NewSpecNameRequiredError()
	}
	if len(s.Name) > SpecNameMaxLength {
		return NewSpecNameTooLongError(s.Name, SpecNameMaxLength)
	}
	if !specSlugRegex.MatchString(s.Name) {
		return NewSpecNameInvalidFormatError(s.Name)
	}

	// Validate description (required, max length)
	if s.Description == "" {
		return NewSpecDescriptionRequiredError()
	}
	// Counted in CHARACTERS since v0.31.0: the Agent Skills spec says "max 1024
	// characters" and so does the schema's maxLength, while a byte count refused
	// a 1024-character German description the schema accepted (aigentverse#72).
	if utf8.RuneCountInString(s.Description) > SpecDescriptionMaxLength {
		return NewSpecDescriptionTooLongError(SpecDescriptionMaxLength)
	}

	// Validate display name (optional, max length in CHARACTERS, like description).
	if utf8.RuneCountInString(s.DisplayName) > SpecDisplayNameMaxLength {
		return NewSpecDisplayNameTooLongError(SpecDisplayNameMaxLength)
	}

	// Validate document type if set
	if s.Type != "" && !isValidDocumentType(s.Type) {
		return NewSpecValidationError(ErrMsgInvalidDocumentType, string(s.Type))
	}

	// Type-specific validation
	effectiveType := s.EffectiveType()
	switch effectiveType {
	case DocumentTypePrompt:
		if len(s.Skills) > 0 {
			return NewSpecValidationError(ErrMsgPromptNoSkillsAllowed, s.Name)
		}
		if s.Tools != nil && len(s.Tools.Functions) > 0 {
			return NewSpecValidationError(ErrMsgPromptNoToolsAllowed, s.Name)
		}
		if s.Constraints != nil {
			return NewSpecValidationError(ErrMsgPromptNoConstraints, s.Name)
		}
		// Prompt type does not support memory, dispatch, or registry
		if s.Memory != nil {
			return NewSpecValidationError(ErrMsgPromptNoMemory, s.Name)
		}
		if s.Dispatch != nil {
			return NewSpecValidationError(ErrMsgPromptNoDispatch, s.Name)
		}
		if s.Registry != nil {
			return NewSpecValidationError(ErrMsgPromptNoRegistry, s.Name)
		}
		if s.Requirements != nil && s.Requirements.Environment != nil {
			return NewSpecValidationError(ErrMsgPromptNoEnvironment, s.Name)
		}
		// A key present with an empty mapping (`resource_modes: {}`) is refused too,
		// as an empty environment block is: the prohibition is on the KEY.
		if s.Requirements != nil && s.Requirements.ResourceModes != nil {
			return NewSpecValidationError(ErrMsgPromptNoResourceModes, s.Name)
		}

	case DocumentTypeSkill:
		if len(s.Skills) > 0 {
			return NewSpecValidationError(ErrMsgSkillNoSkillsAllowed, s.Name)
		}
		// Skill type does not support dispatch
		if s.Dispatch != nil {
			return NewSpecValidationError(ErrMsgSkillNoDispatch, s.Name)
		}

	case DocumentTypeAgent:
		// Agent supports all fields
	}

	// Validate execution config if present
	if s.Execution != nil {
		if err := s.Execution.Validate(); err != nil {
			return err
		}
	}

	// Validate metadata types if present
	if s.Memory != nil {
		if err := s.Memory.Validate(); err != nil {
			return err
		}
	}
	if s.Dispatch != nil {
		if err := s.Dispatch.Validate(); err != nil {
			return err
		}
	}
	for i := range s.Verifications {
		if err := s.Verifications[i].Validate(); err != nil {
			return err
		}
	}
	if s.Registry != nil {
		if err := s.Registry.Validate(); err != nil {
			return err
		}
	}
	if s.Safety != nil {
		if err := s.Safety.Validate(); err != nil {
			return err
		}
	}
	if err := s.ValidateRequirements(); err != nil {
		return err
	}
	if err := s.validateInputOrder(); err != nil {
		return err
	}

	return nil
}

// ValidateStrict runs Validate and then the checks a WRITER applies before it publishes or stores
// a document, which Parse deliberately does not: the tool allow-lists
// (ToolsConfig.Validate — non-empty, unique, at most MaxToolAllowEntries) and, since
// v0.42.0, the media/realtime engine blocks (MediaConfig.Validate, RealtimeConfig.Validate
// — a present block names a non-empty provider and model) and, since v0.43.0, the same rule for
// speech: (SpeechConfig.Validate) and, since v0.46.1, execution.fallbacks
// (execution.Config.ValidateFallbacks) and, since v0.48.0, defaults: and memory.enabled (ValidateDefaults,
// MemorySpec.ValidateEnabled).
//
// ⛔ Parse stays tolerant on purpose (v0.40.0 review H3): a reader that refused a stored document
// over a duplicate allow entry would lose an agent that works, on nothing more than a library bump.
// A registry calls ValidateStrict at publish; PatchSource calls it on its RESULT, so a patch that
// touches a bad document must also repair it. The published schema states the strict rules.
func (s *Spec) ValidateStrict() error {
	if err := s.Validate(); err != nil {
		return err
	}
	if err := s.Tools.Validate(); err != nil {
		return err
	}
	// v0.42.0: a present media/realtime engine block names a provider and a model.
	// Writer-side only, for the reason the allow-lists are: before v0.42.0 these
	// blocks were inert Extensions, and Parse refusing a half-filled one would lose
	// a stored document on nothing more than a library bump.
	if err := s.Media.Validate(); err != nil {
		return err
	}
	if err := s.Realtime.Validate(); err != nil {
		return err
	}
	// v0.43.0: the same rule for speech:, which until then was checked by nothing in Go.
	if err := s.Speech.Validate(); err != nil {
		return err
	}
	// v0.48.0: defaults: (agents only, one full @org/name) and memory.enabled (false only).
	if err := s.ValidateDefaults(); err != nil {
		return err
	}
	if err := s.Memory.ValidateEnabled(); err != nil {
		return err
	}
	// v0.46.1: execution.fallbacks — a primary to fall back from, non-blank unique entries, at
	// most execution.MaxFallbacks (aigentverse#580). Writer-side for the same reason as the above.
	return s.Execution.ValidateFallbacks()
}

// ValidateOptional performs validation only if the spec has enough fields to
// indicate it is a well-formed document. Specs with Execution, Type, or a
// Name are validated; bare frontmatter with none of these fields is silently accepted.
func (s *Spec) ValidateOptional() error {
	if s == nil {
		return nil
	}
	// If the spec has specific fields, require full validation
	if s.Execution != nil || s.Type != "" || s.Name != "" || len(s.Credentials) > 0 {
		return s.Validate()
	}
	return nil
}

// GetSlug returns the spec name as the slug identifier.
func (s *Spec) GetSlug() string {
	if s == nil {
		return ""
	}
	return s.Name
}

// EffectiveDisplayName returns the name a consumer should SHOW for this spec:
// DisplayName with surrounding whitespace trimmed, or Name when that is blank.
// Never use it as an identifier — GetSlug is the identity.
func (s *Spec) EffectiveDisplayName() string {
	if s == nil {
		return ""
	}
	if dn := strings.TrimSpace(s.DisplayName); dn != "" {
		return dn
	}
	return s.Name
}

// EffectiveType returns the document type, defaulting to "skill" if not set.
func (s *Spec) EffectiveType() DocumentType {
	if s == nil || s.Type == "" {
		return DocumentTypeSkill
	}
	return s.Type
}

// Clone creates a deep copy of the Spec.
func (s *Spec) Clone() *Spec {
	if s == nil {
		return nil
	}

	clone := &Spec{
		Name:          s.Name,
		Description:   s.Description,
		DisplayName:   s.DisplayName,
		Type:          s.Type,
		Subtype:       s.Subtype,
		Credential:    s.Credential,
		ContentFormat: s.ContentFormat,
		Body:          s.Body,
	}

	// Clone execution (delegates to Config.Clone)
	if s.Execution != nil {
		clone.Execution = s.Execution.Clone()
	}

	// Clone inputs (deep-copy Default which is type any)
	if s.Inputs != nil {
		clone.Inputs = make(map[string]*InputDef, len(s.Inputs))
		for k, v := range s.Inputs {
			// Every slice on InputDef must be copied here, not left aliased by the
			// struct copy above. InputOption and string are value types, so copy()
			// is sufficient per element.
			inputClone := *v
			inputClone.Default = deepCopyValue(v.Default)
			if v.Options != nil {
				inputClone.Options = make([]InputOption, len(v.Options))
				copy(inputClone.Options, v.Options)
			}
			if v.AssociateWith != nil {
				inputClone.AssociateWith = make([]InputOption, len(v.AssociateWith))
				copy(inputClone.AssociateWith, v.AssociateWith)
			}
			if v.Accept != nil {
				inputClone.Accept = make([]string, len(v.Accept))
				copy(inputClone.Accept, v.Accept)
			}
			clone.Inputs[k] = &inputClone
		}
	}

	// Clone the authored input order alongside the inputs it orders — a clone that
	// kept the map but dropped the order would silently re-alphabetize the form.
	if s.InputOrder != nil {
		clone.InputOrder = make([]string, len(s.InputOrder))
		copy(clone.InputOrder, s.InputOrder)
	}

	// Clone recommended agents
	if s.RecommendedAgents != nil {
		clone.RecommendedAgents = make([]string, len(s.RecommendedAgents))
		copy(clone.RecommendedAgents, s.RecommendedAgents)
	}

	// Clone outputs
	if s.Outputs != nil {
		clone.Outputs = make(map[string]*OutputDef, len(s.Outputs))
		for k, v := range s.Outputs {
			outputClone := *v
			clone.Outputs[k] = &outputClone
		}
	}

	// Clone sample
	if s.Sample != nil {
		clone.Sample = deepCopyMap(s.Sample)
	}

	// Clone skills
	if s.Skills != nil {
		clone.Skills = make([]SkillRef, len(s.Skills))
		copy(clone.Skills, s.Skills)
	}

	// Clone tools (delegates to ToolsConfig.Clone)
	clone.Tools = s.Tools.Clone()

	// Clone constraints (delegates to ConstraintsConfig.Clone)
	clone.Constraints = s.Constraints.Clone()

	// Clone messages
	if s.Messages != nil {
		clone.Messages = make([]MessageTemplate, len(s.Messages))
		copy(clone.Messages, s.Messages)
	}

	// Clone context
	if s.Context != nil {
		clone.Context = deepCopyMap(s.Context)
	}

	// Clone credentials (delegates to CredentialRef.Clone)
	if s.Credentials != nil {
		clone.Credentials = make(map[string]*CredentialRef, len(s.Credentials))
		for k, v := range s.Credentials {
			clone.Credentials[k] = v.Clone()
		}
	}

	// Clone requirements block
	clone.Requirements = s.Requirements.Clone()

	// Clone metadata fields (deep copy via per-type Clone methods)
	clone.Memory = s.Memory.Clone()
	clone.Dispatch = s.Dispatch.Clone()
	if s.Verifications != nil {
		clone.Verifications = make([]VerificationCase, len(s.Verifications))
		for i := range s.Verifications {
			clone.Verifications[i] = s.Verifications[i].Clone()
		}
	}
	clone.Registry = s.Registry.Clone()
	clone.Safety = s.Safety.Clone()
	clone.Speech = s.Speech.Clone()
	clone.Media = s.Media.Clone()
	clone.Realtime = s.Realtime.Clone()
	clone.Defaults = s.Defaults.Clone()

	// Clone extensions
	if s.Extensions != nil {
		clone.Extensions = deepCopyMap(s.Extensions)
	}

	return clone
}

// HasExecution returns true if execution config is present.
func (s *Spec) HasExecution() bool {
	return s != nil && s.Execution != nil
}

// HasTools returns true if tools config is present with at least one definition.
func (s *Spec) HasTools() bool {
	return s != nil && s.Tools != nil && (len(s.Tools.Functions) > 0 || len(s.Tools.MCPServers) > 0)
}

// HasSkills returns true if any skills are referenced.
func (s *Spec) HasSkills() bool {
	return s != nil && len(s.Skills) > 0
}

// HasConstraints returns true if constraints config is present.
func (s *Spec) HasConstraints() bool {
	return s != nil && s.Constraints != nil
}

// HasExtensions returns true if any extensions are set.
func (s *Spec) HasExtensions() bool {
	return s != nil && len(s.Extensions) > 0
}

// HasCredentials returns true if any credential references are defined.
func (s *Spec) HasCredentials() bool {
	return s != nil && len(s.Credentials) > 0
}

// IsAgentSkillsCompatible returns true if the spec contains only
// standard fields (no execution, extensions, or agent-specific config).
func (s *Spec) IsAgentSkillsCompatible() bool {
	if s == nil {
		return true
	}
	// Subtype is listed explicitly rather than leaning on `s.Type == ""` implying
	// it: a document can carry a subtype with no type, and answering "Agent Skills
	// compatible" for a field Agent Skills has never heard of would be a silent lie.
	return s.Execution == nil && len(s.Extensions) == 0 && s.Type == "" && s.Subtype == "" &&
		len(s.Skills) == 0 && s.Tools == nil && s.Constraints == nil && len(s.Messages) == 0 &&
		len(s.Credentials) == 0 && s.Credential == "" &&
		s.Memory == nil && s.Dispatch == nil && len(s.Verifications) == 0 &&
		s.Registry == nil && s.Safety == nil && s.Defaults == nil
}

// HasMetadata returns true if this Spec has any metadata fields set
// (memory, dispatch, verifications, registry, safety).
func (s *Spec) HasMetadata() bool {
	if s == nil {
		return false
	}
	return s.Memory != nil || s.Dispatch != nil || len(s.Verifications) > 0 ||
		s.Registry != nil || s.Safety != nil
}

// IsAgent returns true if this Spec is of type agent.
func (s *Spec) IsAgent() bool {
	if s == nil {
		return false
	}
	return s.Type == DocumentTypeAgent
}

// IsSkill returns true if this Spec is of type skill.
func (s *Spec) IsSkill() bool {
	if s == nil {
		return false
	}
	return s.Type == DocumentTypeSkill
}

// IsPrompt returns true if this Spec is of type prompt.
func (s *Spec) IsPrompt() bool {
	if s == nil {
		return false
	}
	return s.Type == DocumentTypePrompt
}

// ValidateCredentialRefs validates the credential map, default label, and skill credential labels.
// Returns an error if the default credential label doesn't exist in the map, or if any
// credential ref fails validation, or if any skill references a credential label not in the map.
func (s *Spec) ValidateCredentialRefs() error {
	if s == nil {
		return nil
	}

	// Validate each credential ref
	for label, cred := range s.Credentials {
		if cred == nil {
			continue
		}
		if err := cred.Validate(); err != nil {
			return NewCredentialValidationError(label, err)
		}
	}

	// Validate default credential label resolves
	if s.Credential != "" && len(s.Credentials) > 0 {
		if _, exists := s.Credentials[s.Credential]; !exists {
			return NewSpecValidationError(ErrMsgCredentialMissingRef, s.Credential)
		}
	}

	// Validate skill credential labels
	for _, skill := range s.Skills {
		if skill.Credential != "" && len(s.Credentials) > 0 {
			if _, exists := s.Credentials[skill.Credential]; !exists {
				return NewSpecValidationError(ErrMsgCredentialMissingRef, skill.Credential)
			}
		}
	}

	return nil
}

// deepCopyMap, deepCopyValue, deepCopySlice are defined in exons.context.go.
