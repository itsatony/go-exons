package exons

import "time"

// File extension for exons specification files.
const FileExtensionExons = ".exons"

// Delimiter constants — the {~ ~} syntax chosen for minimal collision with prompt content
const (
	DefaultOpenDelim  = "{~"
	DefaultCloseDelim = "~}"
	DefaultSelfClose  = "/~}"
	DefaultBlockClose = "{~/"
)

// Built-in tag names — all use exons. namespace prefix
const (
	TagNameVar         = "exons.var"
	TagNameRaw         = "exons.raw"
	TagNameInclude     = "exons.include"     // Nested template inclusion
	TagNameIf          = "exons.if"          // Conditional
	TagNameElseIf      = "exons.elseif"      // Conditional branch
	TagNameElse        = "exons.else"        // Conditional fallback
	TagNameFor         = "exons.for"         // Loop
	TagNameComment     = "exons.comment"     // Comment (removed from output)
	TagNameDefault     = "exons.default"     // Default value
	TagNameSwitch      = "exons.switch"      // Switch/case
	TagNameCase        = "exons.case"        // Switch case
	TagNameCaseDefault = "exons.casedefault" // Default case in switch
	TagNameEnv         = "exons.env"         // Environment variable resolver
	TagNameConfig      = "exons.config"      // Legacy configuration block (JSON)
	TagNameExtends     = "exons.extends"     // Template inheritance — extends parent
	TagNameBlock       = "exons.block"       // Template inheritance — overridable block
	TagNameParent      = "exons.parent"      // Template inheritance — call parent block content
	TagNameMessage     = "exons.message"     // Conversation message for chat API
	TagNameRef         = "exons.ref"         // Spec reference resolver
	TagNameNow         = "exons.now"         // Built-in date/time OUTPUT tag
	TagNameInput       = "exons.input"       // Declared-input reference (frontmatter `inputs:`)
)

// YAML frontmatter constants
const (
	// YAMLFrontmatterDelimiter is the standard YAML frontmatter delimiter
	YAMLFrontmatterDelimiter = "---"
)

// Message role constants for exons.message tag
const (
	RoleSystem    = "system"
	RoleUser      = "user"
	RoleAssistant = "assistant"
	RoleTool      = "tool"
)

// Message attribute constants
const (
	AttrRole  = "role"
	AttrCache = "cache"
)

// Reserved namespace prefix for built-in tags
const (
	TagNamespacePrefix = "exons."
)

// Attribute name constants
const (
	AttrName     = "name"
	AttrDefault  = "default"
	AttrEval     = "eval"
	AttrOnError  = "onerror"
	AttrFormat   = "format"
	AttrEscape   = "escape"
	AttrItem     = "item"
	AttrIndex    = "index"
	AttrIn       = "in"
	AttrLimit    = "limit"
	AttrValue    = "value"
	AttrText     = "text"
	AttrTemplate = "template" // Template name for include
	AttrWith     = "with"     // Context path for include
	AttrIsolate  = "isolate"  // Isolated context flag for include
	AttrRequired = "required" // Required flag for env resolver
	AttrSlug     = "slug"     // Spec slug for reference
	AttrVersion  = "version"  // Spec version for reference
	// The three below shipped internally in v0.18.0/v0.20.0 and were never mirrored here.
	// Two divergent attribute vocabularies is the failure mode: a caller reading the public
	// package cannot spell an attribute the executor accepts. MUST match internal.
	AttrTz     = "tz"     // {~exons.now~} IANA timezone
	AttrLayout = "layout" // {~exons.now~} raw Go layout escape hatch
	AttrJoin   = "join"   // Separator between the elements of a list value
)

// Boolean attribute values
const (
	AttrValueTrue  = "true"
	AttrValueFalse = "false"
)

// ErrorStrategy defines how to handle errors during execution
type ErrorStrategy int

const (
	// ErrorStrategyThrow stops execution and returns the error
	ErrorStrategyThrow ErrorStrategy = iota
	// ErrorStrategyDefault replaces failed content with a default value
	ErrorStrategyDefault
	// ErrorStrategyRemove removes the tag entirely from output
	ErrorStrategyRemove
	// ErrorStrategyKeepRaw keeps the original tag text in output
	ErrorStrategyKeepRaw
	// ErrorStrategyLog logs the error and continues with empty string
	ErrorStrategyLog
)

// ErrorStrategyNotSet is a sentinel value indicating no strategy override
const ErrorStrategyNotSet ErrorStrategy = -1

// Error strategy string values for attribute parsing
const (
	ErrorStrategyNameThrow   = "throw"
	ErrorStrategyNameDefault = "default"
	ErrorStrategyNameRemove  = "remove"
	ErrorStrategyNameKeepRaw = "keepraw"
	ErrorStrategyNameLog     = "log"
)

// String returns the string representation of the error strategy
func (s ErrorStrategy) String() string {
	switch s {
	case ErrorStrategyThrow:
		return ErrorStrategyNameThrow
	case ErrorStrategyDefault:
		return ErrorStrategyNameDefault
	case ErrorStrategyRemove:
		return ErrorStrategyNameRemove
	case ErrorStrategyKeepRaw:
		return ErrorStrategyNameKeepRaw
	case ErrorStrategyLog:
		return ErrorStrategyNameLog
	default:
		return ErrorStrategyNameThrow
	}
}

// ParseErrorStrategy parses a string into an ErrorStrategy.
// Returns ErrorStrategyThrow for unknown values.
func ParseErrorStrategy(s string) ErrorStrategy {
	switch s {
	case ErrorStrategyNameDefault:
		return ErrorStrategyDefault
	case ErrorStrategyNameRemove:
		return ErrorStrategyRemove
	case ErrorStrategyNameKeepRaw:
		return ErrorStrategyKeepRaw
	case ErrorStrategyNameLog:
		return ErrorStrategyLog
	case ErrorStrategyNameThrow:
		return ErrorStrategyThrow
	default:
		return ErrorStrategyThrow
	}
}

// IsValidErrorStrategy checks if a string is a valid error strategy name.
func IsValidErrorStrategy(s string) bool {
	switch s {
	case ErrorStrategyNameThrow, ErrorStrategyNameDefault,
		ErrorStrategyNameRemove, ErrorStrategyNameKeepRaw, ErrorStrategyNameLog:
		return true
	default:
		return false
	}
}

// ValidationSeverity indicates the severity of a validation issue.
type ValidationSeverity int

const (
	// SeverityError indicates a critical issue that prevents execution
	SeverityError ValidationSeverity = iota
	// SeverityWarning indicates a potential issue that may cause problems
	SeverityWarning
	// SeverityInfo indicates informational feedback
	SeverityInfo
)

// Validation severity string names
const (
	SeverityNameError   = "error"
	SeverityNameWarning = "warning"
	SeverityNameInfo    = "info"
)

// String returns the string representation of the validation severity
func (s ValidationSeverity) String() string {
	switch s {
	case SeverityError:
		return SeverityNameError
	case SeverityWarning:
		return SeverityNameWarning
	case SeverityInfo:
		return SeverityNameInfo
	default:
		return SeverityNameError
	}
}

// Path separator for dot-notation
const PathSeparator = "."

// Default configuration values
const (
	DefaultExecutionTimeout   = 30 * time.Second
	DefaultResolverTimeout    = 5 * time.Second
	DefaultFunctionTimeout    = 1 * time.Second
	DefaultMaxLoopIterations  = 10000
	DefaultMaxDepth           = 10
	DefaultMaxOutputSize      = 10 * 1024 * 1024 // 10MB
	DefaultMaxFrontmatterSize = 64 * 1024        // 64KB — DoS protection for YAML frontmatter
)

// Metadata keys for cuserr.WithMetadata
const (
	MetaKeyLine         = "line"
	MetaKeyColumn       = "column"
	MetaKeyOffset       = "offset"
	MetaKeyTag          = "tag"
	MetaKeyResolver     = "resolver"
	MetaKeyVariable     = "variable"
	MetaKeyAttribute    = "attribute"
	MetaKeyExpected     = "expected"
	MetaKeyActual       = "actual"
	MetaKeyPath         = "path"
	MetaKeyValue        = "value"
	MetaKeyTemplateName = "template_name"
	MetaKeyCurrentDepth = "current_depth"
	MetaKeyMaxDepth     = "max_depth"
	MetaKeyFuncName     = "func_name"
	MetaKeyReason       = "reason"
	MetaKeyFromType     = "from_type"
	MetaKeyToType       = "to_type"
	MetaKeyEnvVar       = "env_var"
	MetaKeyInputName    = "input_name"
	MetaKeySpecSlug     = "spec_slug"       // Spec slug for reference errors
	MetaKeySpecName     = "spec_name"       // Spec name for validation errors
	MetaKeyRefChain     = "reference_chain" // Reference chain for circular detection
	MetaKeyLabel        = "label"           // Label name for label operations
	MetaKeyFromStatus   = "from_status"     // Source status in transitions
	MetaKeyToStatus     = "to_status"       // Target status in transitions
	MetaKeyVersion      = "version"         // Version number
	MetaKeyStatus       = "status"          // Deployment status value
	MetaKeyProvider     = "provider"        // LLM provider name
	MetaKeyMaxLength    = "max_length"      // Maximum allowed length for field validation
	// MetaKeyFrontmatterKey is the dotted path of the frontmatter key nearest at or above
	// a YAML parse error's line, e.g. "inputs.ton.options" (v0.44.0).
	MetaKeyFrontmatterKey = "frontmatter_key"
	// MetaKeyFrontmatterLine is the line yaml.v3 reported, relative to the frontmatter
	// text; MetaKeyLine on the same error is the DOCUMENT line (v0.44.0).
	MetaKeyFrontmatterLine = "frontmatter_line"
)

// Escape sequence constants
const (
	EscapeOpenDelim  = "\\{~"
	LiteralOpenDelim = "{~"
)

// Content format constants for Spec.ContentFormat
const (
	// ContentFormatMarkdown marks a Spec body as markdown; render such
	// bodies with WithMarkdownFences so fenced code examples stay inert.
	ContentFormatMarkdown = "markdown"
)

// Internal meta keys for nested template data passing.
// These are used internally and prefixed with underscore to avoid collision.
const (
	MetaKeyParentDepth = "_parentDepth" // Used to pass depth between nested template executions
	MetaKeyValueData   = "_value"       // Used to pass non-map values in with attribute
	MetaKeyRawSource   = "_rawSource"   // Original tag source for keepRaw strategy
	MetaKeyStrategy    = "strategy"     // Applied error strategy for logging
)

// Input/Output schema types
const (
	SchemaTypeString  = "string"
	SchemaTypeNumber  = "number"
	SchemaTypeBoolean = "boolean"
	SchemaTypeArray   = "array"
	SchemaTypeObject  = "object"
)

// InputDef.Type vocabulary — the input kinds a consumer can render a form control
// for. This is a DOCUMENTED, ADVISORY vocabulary, deliberately NOT an enforced enum:
// go-exons declares, the executing system validates. Spec.Validate does not inspect
// InputDef at all, so an unrecognised Type is legal and forward-compatible — a
// consumer that does not know a kind degrades it to a plain text control rather than
// rejecting the document. The SchemaType* vocabulary above remains valid here too.
//
// Options-consuming kinds: Select, Multiselect, Sort, Associate. The rest ignore it.
const (
	// InputTypeText is a free-form single-line or multi-line string.
	InputTypeText = "text"
	// InputTypeNumber is a numeric value. Same value as SchemaTypeNumber, spelled
	// here so the input vocabulary reads without cross-referencing.
	InputTypeNumber = "number"
	// InputTypeBoolean is a true/false toggle. Same value as SchemaTypeBoolean.
	InputTypeBoolean = "boolean"
	// InputTypeSelect picks exactly one of Options.
	InputTypeSelect = "select"
	// InputTypeMultiselect picks zero or more of Options.
	InputTypeMultiselect = "multiselect"
	// InputTypeFileUpload accepts one or more uploaded files, constrained by
	// InputDef.Accept, MaxSizeBytes (per file) and MaxFiles (count). go-exons never
	// holds a file — only the declaration of what may be sent.
	InputTypeFileUpload = "file-upload"
	// InputTypeSort presents Options for the user to ORDER. Options order is the
	// declared initial ordering and is significant; the bound value is the reordered
	// list of option values.
	InputTypeSort = "sort"
	// InputTypeAssociate relates two lists many-to-many: Options is the left-hand
	// set, AssociateWith the right-hand set. The bound value is a set of
	// (left value, right value) pairs; neither side is limited to a single match.
	InputTypeAssociate = "associate"
)

// Prompt subtype vocabulary — the discriminator separating a composable FRAGMENT
// (exists to be referenced by something larger) from an executable TEMPLATE
// (carries runtime inputs, rendered per-run). Meaningful only on
// DocumentTypePrompt. Advisory here for the same reason as the input kinds above:
// the consumer enforces it (aigentverse constrains it at its publish gate). An
// empty Subtype means "unspecified" and every consumer must tolerate it.
const (
	// SubtypePromptFragment is a small composable piece meant to be referenced.
	SubtypePromptFragment = "fragment"
	// SubtypePromptTemplate is a pre-written prompt carrying runtime inputs.
	SubtypePromptTemplate = "template"
)

// Model parameter map keys (for ToMap conversion)
const (
	ParamKeyTemperature       = "temperature"
	ParamKeyMaxTokens         = "max_tokens"
	ParamKeyTopP              = "top_p"
	ParamKeyFrequencyPenalty  = "frequency_penalty"
	ParamKeyPresencePenalty   = "presence_penalty"
	ParamKeyStop              = "stop"
	ParamKeySeed              = "seed"
	ParamKeyMinP              = "min_p"
	ParamKeyRepetitionPenalty = "repetition_penalty"
	ParamKeyLogprobs          = "logprobs"
	ParamKeyTopLogprobs       = "top_logprobs"
	ParamKeyStopTokenIDs      = "stop_token_ids"
	ParamKeyLogitBias         = "logit_bias"
	ParamKeyModel             = "model"
	ParamKeyTopK              = "top_k"
	ParamKeyStopSequences     = "stop_sequences"

	// LLM parameter alignment keys
	ParamKeyN                   = "n"
	ParamKeyMaxCompletionTokens = "max_completion_tokens"
	ParamKeyReasoningEffort     = "reasoning_effort"
	ParamKeyTopA                = "top_a"
	ParamKeyUser                = "user"
	ParamKeyServiceTier         = "service_tier"
	ParamKeyStore               = "store"
	ParamKeyParallelToolCalls   = "parallel_tool_calls"
)

// Anthropic-specific parameter keys
const (
	ParamKeyAnthropicThinking     = "thinking"
	ParamKeyAnthropicOutputFormat = "output_format"
	ParamKeyThinkingType          = "type"
	ParamKeyThinkingTypeEnabled   = "enabled"
	ParamKeyBudgetTokens          = "budget_tokens"
)

// Gemini-specific parameter keys
const (
	ParamKeyGenerationConfig     = "generationConfig"
	ParamKeyGeminiMaxTokens      = "maxOutputTokens"
	ParamKeyGeminiTopP           = "topP"
	ParamKeyGeminiTopK           = "topK"
	ParamKeyGeminiStopSeqs       = "stopSequences"
	ParamKeyGeminiResponseMime   = "responseMimeType"
	ParamKeyGeminiResponseSchema = "responseSchema"
	GeminiResponseMimeJSON       = "application/json"
)

// Error format strings for type validation
const (
	ErrFmtTypeMismatch = "expected %s, got %s"

	// Input-binding violations reported by Spec.ValidateInputBinding.
	ErrFmtInputRequired     = "input %q is required but no value was bound"
	ErrFmtInputNotAnOption  = "input %q: %q is not one of the declared options"
	ErrFmtInputTooManyFiles = "input %q: %d files bound but at most %d are allowed"
)

// Error format string constants
const (
	FmtPosition       = "line %d, column %d"
	RefChainSeparator = " -> "
)

// LLM Provider names for structured output handling
const (
	ProviderOpenAI    = "openai"
	ProviderAnthropic = "anthropic"
	ProviderGoogle    = "google"
	ProviderGemini    = "gemini"
	ProviderVertex    = "vertex"
	ProviderVLLM      = "vllm"
	ProviderAzure     = "azure"
	ProviderMistral   = "mistral"
	ProviderCohere    = "cohere"
)

// Response format types for structured outputs
const (
	ResponseFormatText       = "text"
	ResponseFormatJSONObject = "json_object"
	ResponseFormatJSONSchema = "json_schema"
	ResponseFormatEnum       = "enum"
)

// vLLM guided decoding backends
const (
	GuidedBackendXGrammar         = "xgrammar"
	GuidedBackendOutlines         = "outlines"
	GuidedBackendLMFormatEnforcer = "lm_format_enforcer"
	GuidedBackendAuto             = "auto"
)

// JSON Schema property keys
const (
	SchemaKeyType                 = "type"
	SchemaKeyProperties           = "properties"
	SchemaKeyRequired             = "required"
	SchemaKeyAdditionalProperties = "additionalProperties"
	SchemaKeyEnum                 = "enum"
	SchemaKeyItems                = "items"
	SchemaKeyPropertyOrdering     = "propertyOrdering"
	SchemaKeyDescription          = "description"
	SchemaKeySchema               = "schema"
	SchemaKeyStrict               = "strict"
	SchemaKeyFormat               = "format"
	SchemaKeyJSONSchema           = "json_schema"
)

// Tool format keys
const (
	ToolKeyFunction    = "function"
	ToolKeyParameters  = "parameters"
	ToolKeyInputSchema = "input_schema"
)

// vLLM guided decoding parameter keys
const (
	GuidedKeyDecodingBackend   = "guided_decoding_backend"
	GuidedKeyJSON              = "guided_json"
	GuidedKeyRegex             = "guided_regex"
	GuidedKeyChoice            = "guided_choice"
	GuidedKeyGrammar           = "guided_grammar"
	GuidedKeyWhitespacePattern = "guided_whitespace_pattern"
)

// Spec validation constraints
const (
	// SpecNameMaxLength is the maximum length for spec names (slug format)
	SpecNameMaxLength = 64
	// SpecDescriptionMaxLength is the maximum length for spec descriptions, in
	// CHARACTERS (runes) since v0.31.0 — bytes before, which refused non-ASCII
	// descriptions the schema and the Agent Skills spec accept.
	SpecDescriptionMaxLength = 1024
	// SpecDisplayNameMaxLength is the maximum length of the optional display_name,
	// in CHARACTERS (runes). Sized for a heading, a picker row or a card title —
	// long enough for "Senior Customer Success Escalation Analyst (DACH)", short
	// enough that no consumer has to truncate a list row mid-word.
	SpecDisplayNameMaxLength = 80
	// SpecSlugPattern is the regex pattern for valid spec names/slugs.
	// Must start with lowercase letter, followed by lowercase letters, digits, or hyphens.
	SpecSlugPattern = `^[a-z][a-z0-9-]*$`
)

// Spec field name constants for YAML/JSON serialization keys.
// Used in buildSerializeMap and extension key filtering.
const (
	// Standard fields
	SpecFieldName        = "name"
	SpecFieldDescription = "description"
	// SpecFieldDisplayName is the frontmatter key for Spec.DisplayName.
	SpecFieldDisplayName   = "display_name"
	SpecFieldInputs        = "inputs"
	SpecFieldInputOrder    = "input_order" // authored order of `inputs` (Spec.InputOrder)
	SpecFieldOutputs       = "outputs"
	SpecFieldSample        = "sample"
	SpecFieldContentFormat = "content_format"

	// SpecFieldRecommendedAgents is the frontmatter key for a prompt's (or a
	// mosaic's) authored agent association (Spec.RecommendedAgents).
	SpecFieldRecommendedAgents = "recommended_agents"

	// go-exons extension fields
	SpecFieldType = "type"
	// SpecFieldSubtype is the frontmatter key for Spec.Subtype. It rides with
	// SpecFieldType on every serialization path — a subtype without its type is
	// meaningless, so the two are never emitted independently.
	SpecFieldSubtype     = "subtype"
	SpecFieldExecution   = "execution"
	SpecFieldExtensions  = "extensions"
	SpecFieldSkills      = "skills"
	SpecFieldTools       = "tools"
	SpecFieldContext     = "context"
	SpecFieldConstraints = "constraints"
	SpecFieldMessages    = "messages"

	// Credential fields
	SpecFieldCredentials = "credentials"
	SpecFieldCredential  = "credential"

	// Metadata fields (flattened from genspec/)
	SpecFieldMemory        = "memory"
	SpecFieldDispatch      = "dispatch"
	SpecFieldVerifications = "verifications"
	SpecFieldRegistry      = "registry"
	SpecFieldSafety        = "safety"
	SpecFieldSpeech        = "speech"
	// SpecFieldMedia and SpecFieldRealtime (v0.42.0, go-exons#20) name the default
	// media-generation and realtime-voice engine blocks. Both are in knownSpecFields
	// AND emitted by buildSerializeMap — the SpecFieldRequirements trap below.
	SpecFieldMedia    = "media"
	SpecFieldRealtime = "realtime"
	// SpecFieldDefaults names what an agent uses when a request names nothing (v0.48.0, aigentverse#670).
	SpecFieldDefaults = "defaults"
	// DefaultsFieldMosaic is the default mosaic's key inside defaults:.
	DefaultsFieldMosaic = "mosaic"
	// MemoryFieldEnabled is memory.enabled, the author's off switch (v0.48.0, go-exons#24).
	MemoryFieldEnabled = "enabled"

	// SpecFieldRequirements names the block Spec.Requirements decodes.
	//
	// ⚠ IT WAS MISSING UNTIL v0.27.0, AND ITS ABSENCE WAS SILENT DATA LOSS. A
	// typed Spec field consumes its key from the inline Extensions map; if the
	// field is then not listed in knownSpecFields AND emitted by
	// buildSerializeMap, every Serialize/ExportFull drops it — the value is
	// neither in Extensions (the field ate it) nor in the output (nothing wrote
	// it). `requirements:` had been round-tripping to nothing since it was
	// introduced. This is the trap SpecFieldSpeech had to avoid, found on the
	// exact lines that had to change to avoid it.
	SpecFieldRequirements = "requirements"
)

// Nested frontmatter keys named by validation messages and by PatchSource's
// typed edit paths (v0.40.0). Each is the yaml tag of the field it names.
const (
	// RequirementsFieldResourceModes is the key of SpecRequirements.ResourceModes.
	RequirementsFieldResourceModes = "resource_modes"
	// RequirementsFieldResources is the key of SpecRequirements.Resources.
	RequirementsFieldResources = "resources"
	// ToolsFieldAllow is the key of ToolsConfig.Allow.
	ToolsFieldAllow = "allow"
	// ToolsFieldMCPServers is the key of ToolsConfig.MCPServers.
	ToolsFieldMCPServers = "mcp_servers"
	// ToolsFieldMCPServerTools is the key of MCPServer.Tools.
	ToolsFieldMCPServerTools = "tools"
	// ExecutionFieldProvider, ExecutionFieldModel and
	// ExecutionFieldReasoningEffort are keys of execution.Config.
	ExecutionFieldProvider        = "provider"
	ExecutionFieldModel           = "model"
	ExecutionFieldReasoningEffort = "reasoning_effort"
	// ExecutionFieldFallbacks is execution.fallbacks (v0.46.1, aigentverse#580).
	ExecutionFieldFallbacks = "fallbacks"
	// MediaFieldImage, MediaFieldVideo and MediaFieldAudio are the keys of
	// MediaConfig (v0.42.0).
	MediaFieldImage = "image"
	MediaFieldVideo = "video"
	MediaFieldAudio = "audio"
)

// DocumentType identifies the kind of document (prompt, skill, agent).
type DocumentType string

const (
	// DocumentTypePrompt is a simple prompt template (no skills/tools/constraints)
	DocumentTypePrompt DocumentType = "prompt"
	// DocumentTypeSkill is a reusable skill document (default type)
	DocumentTypeSkill DocumentType = "skill"
	// DocumentTypeAgent is a full agent definition with skills, tools, and constraints
	DocumentTypeAgent DocumentType = "agent"
)

// CatalogFormat defines the output format for catalog generation.
type CatalogFormat string

const (
	// CatalogFormatDefault uses markdown format
	CatalogFormatDefault CatalogFormat = ""
	// CatalogFormatDetailed includes full descriptions and parameters
	CatalogFormatDetailed CatalogFormat = "detailed"
	// CatalogFormatCompact uses minimal single-line format
	CatalogFormatCompact CatalogFormat = "compact"
	// CatalogFormatFunctionCalling generates JSON schema for function calling
	CatalogFormatFunctionCalling CatalogFormat = "function_calling"
)

// Catalog resolver tag names
const (
	TagNameSkillsCatalog = "exons.skills_catalog"
	TagNameToolsCatalog  = "exons.tools_catalog"
)

// SkillInjection defines how a skill is injected into an agent's context.
type SkillInjection string

const (
	// SkillInjectionNone does not inject skill content into the agent
	SkillInjectionNone SkillInjection = "none"
	// SkillInjectionSystemPrompt appends skill content to the system prompt
	SkillInjectionSystemPrompt SkillInjection = "system_prompt"
	// SkillInjectionUserContext injects skill content into user context
	SkillInjectionUserContext SkillInjection = "user_context"
)

// DeploymentStatus represents the lifecycle status of a template version.
type DeploymentStatus string

// Deployment status values — lifecycle of a template version.
const (
	// DeploymentStatusDraft is the initial status for new versions not yet ready for use.
	DeploymentStatusDraft DeploymentStatus = "draft"
	// DeploymentStatusActive indicates the version is ready for production use.
	DeploymentStatusActive DeploymentStatus = "active"
	// DeploymentStatusDeprecated marks the version as still functional but discouraged.
	DeploymentStatusDeprecated DeploymentStatus = "deprecated"
	// DeploymentStatusArchived is a terminal state — version is read-only and preserved for history.
	DeploymentStatusArchived DeploymentStatus = "archived"
)

// Reserved label names — commonly used deployment targets.
const (
	LabelProduction = "production"
	LabelStaging    = "staging"
	LabelCanary     = "canary"
)

// Label validation constraints.
const (
	// LabelMaxLength is the maximum length of a label name.
	LabelMaxLength = 64
	// LabelNamePattern is the regex pattern for valid label names.
	// Must start with lowercase letter, followed by lowercase letters, digits, underscores, or hyphens.
	LabelNamePattern = `^[a-z][a-z0-9_-]*$`
)

// Metadata keys for deployment audit trail.
const (
	// MetaKeyLabelPrefix prefixes label-related metadata entries.
	MetaKeyLabelPrefix = "label:"
	// MetaKeyStatusChangedAt records when status was last changed.
	MetaKeyStatusChangedAt = "status_changed_at"
	// MetaKeyStatusChangedBy records who changed the status.
	MetaKeyStatusChangedBy = "status_changed_by"
	// MetaKeyLabelAssignedAt records when a label was assigned.
	MetaKeyLabelAssignedAt = "label_assigned_at"
	// MetaKeyLabelAssignedBy records who assigned a label.
	MetaKeyLabelAssignedBy = "label_assigned_by"
	// MetaKeyRollbackFromVersion records the version that was rolled back to.
	MetaKeyRollbackFromVersion = "rollback_from_version"
	// MetaKeyClonedFrom records the template name that was cloned from.
	MetaKeyClonedFrom = "cloned_from"
	// MetaKeyClonedFromVersion records the version that was cloned from.
	MetaKeyClonedFromVersion = "cloned_from_version"
)

// Reference resolution constants
const (
	// RefMaxDepth is the maximum depth for nested spec references
	RefMaxDepth = 10
	// RefVersionLatest is the default version when not specified
	RefVersionLatest = "latest"
)

// Special template name for self-reference
const (
	TemplateNameSelf = "self"
)

// Context keys used by template execution and catalog resolvers
const (
	ContextKeyInput       = "input"
	ContextKeyMeta        = "meta"
	ContextKeyContext     = "context"
	ContextKeyConstraints = "constraints"
	ContextKeySkills      = "skills"
	ContextKeyTools       = "tools"
	// ContextKeyReferenceTime is the reserved Execute-data key under which a caller
	// seeds the {~exons.now~} reference time (a time.Time value) so every now-tag in
	// one render agrees. MUST match internal.ContextKeyReferenceTime.
	ContextKeyReferenceTime = "_refTime"
)

// Field constraints
const (
	MaxLicenseLength       = 100
	MaxCompatibilityLength = 500
)

// Storage ID prefixes
const (
	TemplateIDPrefix = "tmpl_"
)

// Model API types
const (
	ModelAPIChat       = "chat"
	ModelAPICompletion = "completion"
)

// Modality constants — execution intent signal
const (
	ModalityText               = "text"
	ModalityImage              = "image"
	ModalityAudioSpeech        = "audio_speech"
	ModalityAudioTranscription = "audio_transcription"
	ModalityMusic              = "music"
	ModalitySoundEffects       = "sound_effects"
	ModalityEmbedding          = "embedding"
	ModalityVideo              = "video"
	ModalityImageEdit          = "image_edit"
)

// Streaming method constants
const (
	StreamMethodSSE       = "sse"
	StreamMethodWebSocket = "websocket"
)

// Image quality constants
const (
	ImageQualityStandard = "standard"
	ImageQualityHD       = "hd"
	ImageQualityLow      = "low"
	ImageQualityMedium   = "medium"
	ImageQualityHigh     = "high"
)

// Image style constants
const (
	ImageStyleNatural = "natural"
	ImageStyleVivid   = "vivid"
)

// Audio format constants
const (
	AudioFormatMP3  = "mp3"
	AudioFormatOpus = "opus"
	AudioFormatAAC  = "aac"
	AudioFormatFLAC = "flac"
	AudioFormatWAV  = "wav"
	AudioFormatPCM  = "pcm"
)

// Embedding format constants (wire encoding)
const (
	EmbeddingFormatFloat  = "float"
	EmbeddingFormatBase64 = "base64"
)

// Embedding input type constants
const (
	EmbeddingInputTypeSearchQuery        = "search_query"
	EmbeddingInputTypeSearchDocument     = "search_document"
	EmbeddingInputTypeClassification     = "classification"
	EmbeddingInputTypeClustering         = "clustering"
	EmbeddingInputTypeSemanticSimilarity = "semantic_similarity"
)

// Embedding output dtype constants (quantization data type)
const (
	EmbeddingDtypeFloat32 = "float32"
	EmbeddingDtypeInt8    = "int8"
	EmbeddingDtypeUint8   = "uint8"
	EmbeddingDtypeBinary  = "binary"
	EmbeddingDtypeUbinary = "ubinary"
)

// Embedding truncation strategy constants
const (
	EmbeddingTruncationNone  = "none"
	EmbeddingTruncationStart = "start"
	EmbeddingTruncationEnd   = "end"
)

// Embedding pooling type constants (vLLM)
const (
	EmbeddingPoolingMean = "mean"
	EmbeddingPoolingCLS  = "cls"
	EmbeddingPoolingLast = "last"
)

// Gemini task type mappings (UPPER_CASE values for Gemini API)
const (
	GeminiTaskRetrievalQuery     = "RETRIEVAL_QUERY"
	GeminiTaskRetrievalDocument  = "RETRIEVAL_DOCUMENT"
	GeminiTaskSemanticSimilarity = "SEMANTIC_SIMILARITY"
	GeminiTaskClassification     = "CLASSIFICATION"
	GeminiTaskClustering         = "CLUSTERING"
)

// Media parameter map keys (for serialization)
const (
	ParamKeyModality        = "modality"
	ParamKeyImage           = "image"
	ParamKeyAudio           = "audio"
	ParamKeyEmbedding       = "embedding"
	ParamKeyStreaming       = "streaming"
	ParamKeyAsync           = "async"
	ParamKeyStream          = "stream"
	ParamKeyImageSize       = "size"
	ParamKeyImageQuality    = "quality"
	ParamKeyImageStyle      = "style"
	ParamKeyImageN          = "n"
	ParamKeyVoice           = "voice"
	ParamKeySpeed           = "speed"
	ParamKeyDimensions      = "dimensions"
	ParamKeyEncodingFormat  = "encoding_format"
	ParamKeyAspectRatio     = "aspect_ratio"
	ParamKeyNegativePrompt  = "negative_prompt"
	ParamKeyNumImages       = "num_images"
	ParamKeyGuidanceScale   = "guidance_scale"
	ParamKeySteps           = "steps"
	ParamKeyStrength        = "strength"
	ParamKeyVoiceID         = "voice_id"
	ParamKeyOutputFormat    = "output_format"
	ParamKeyDuration        = "duration"
	ParamKeyLanguage        = "language"
	ParamKeyPollInterval    = "poll_interval_seconds"
	ParamKeyPollTimeout     = "poll_timeout_seconds"
	ParamKeyStreamMethod    = "method"
	ParamKeyWidth           = "width"
	ParamKeyHeight          = "height"
	ParamKeyEnabled         = "enabled"
	ParamKeyResponseFormat  = "response_format"
	ParamKeyGeminiNumImages = "numberOfImages"

	// Embedding parameter keys
	ParamKeyInputType   = "input_type"
	ParamKeyOutputDtype = "output_dtype"
	ParamKeyTruncation  = "truncation"
	ParamKeyNormalize   = "normalize"
	ParamKeyPoolingType = "pooling_type"

	// Provider-specific embedding parameter keys
	ParamKeyOutputDimension      = "output_dimension"
	ParamKeyOutputDimensionality = "output_dimensionality"
	ParamKeyTaskType             = "task_type"
	ParamKeyEmbeddingTypes       = "embedding_types"
	ParamKeyTruncate             = "truncate"

	// Cohere-specific parameter keys
	ParamKeyCohereTopP          = "p"
	ParamKeyCohereTopK          = "k"
	ParamKeyCohereStopSequences = "stop_sequences"
)

// Cohere truncation UPPER_CASE constants
const (
	CohereTruncateNone  = "NONE"
	CohereTruncateStart = "START"
	CohereTruncateEnd   = "END"
)

// Provider binding modes for ExecutionRequirements
const (
	ProviderBindingRequired  = "required"
	ProviderBindingPreferred = "preferred"
	ProviderBindingAny       = "any"
)

// Metadata keys for credential context
const (
	MetaKeyCredentialLabel = "credential_label"
)

// A2A (Agent-to-Agent) protocol constants. Cards are compiled to the A2A v1.0.1
// shape (see the a2a package). protocol_version is per-interface in v1.0.1, so
// A2AProtocolVersionDefault is the default value for AgentInterface.ProtocolVersion.
const (
	// A2AProtocolVersionDefault is the default A2A protocol version an interface
	// exposes (the "latest supported minor per major" per the spec).
	A2AProtocolVersionDefault = "1.0"
	// A2AVersionDefault is the default agent version when the spec declares none.
	A2AVersionDefault = "1.0.0"
	// A2AProtocolBindingJSONRPC / GRPC / HTTPJSON are the core protocol bindings.
	A2AProtocolBindingJSONRPC = "JSONRPC"
	A2AProtocolBindingGRPC    = "GRPC"
	A2AProtocolBindingHTTPS   = "HTTP+JSON"
)

// A2AExtensionURIGoExonsMetadata is the extension URI under which go-exons carries
// its safety/dispatch/a2a-prefixed enrichment on a v1.0.1 card. v1.0.1 has no
// top-level metadata field; capabilities.extensions[] is the spec's extension point,
// so this enrichment rides as one AgentExtension with the map under `params`.
const A2AExtensionURIGoExonsMetadata = "https://go-exons.dev/a2a/ext/metadata"

// A2A MIME type constants for input/output modes
const (
	A2AMIMETextPlain       = "text/plain"
	A2AMIMEApplicationJSON = "application/json"
	A2AMIMEImagePNG        = "image/png"
	A2AMIMEAudioMPEG       = "audio/mpeg"
	A2AMIMETextMarkdown    = "text/markdown"
	// A2AMIMEApplicationOctetStream is the fallback for an input whose bound value
	// is opaque binary — an uploaded file whose Accept list is unset or mixed.
	A2AMIMEApplicationOctetStream = "application/octet-stream"
)

// A2A extension key prefix
const (
	ExtensionPrefixA2A = "a2a."
)

// A2A metadata keys for safety/dispatch enrichment are defined in exons.a2a.go.

// JSON formatting constants
const (
	JSONIndentDefault = "  "
)

// ReasoningEffort enum constants
const (
	ReasoningEffortLow    = "low"
	ReasoningEffortMedium = "medium"
	ReasoningEffortHigh   = "high"
	ReasoningEffortMax    = "max"
)

// ServiceTier enum constants
const (
	ServiceTierAuto    = "auto"
	ServiceTierDefault = "default"
)

// NMax is the maximum number of completions
const NMax = 128

// Media validation limits
const (
	ImageMaxWidth          = 8192
	ImageMaxHeight         = 8192
	ImageMaxNumImages      = 10
	ImageMaxGuidanceScale  = 30.0
	ImageMaxSteps          = 200
	AudioMinSpeed          = 0.25
	AudioMaxSpeed          = 4.0
	AudioMaxDuration       = 600.0
	EmbeddingMaxDimensions = 65536
)

// Document export/import constants
const (
	DocumentFilenameAgent  = "AGENT.md"
	DocumentFilenamePrompt = "PROMPT.md"
	DocumentFilenameSkill  = "SKILL.md"
	FileExtensionMarkdown  = ".md"
	FileExtensionZip       = ".zip"
)

// Metadata keys for agent context
const (
	MetaKeyDocumentType  = "document_type"
	MetaKeySkillSlug     = "skill_slug"
	MetaKeyInjectionMode = "injection_mode"
	MetaKeySkillVersion  = "skill_version"
)

// Versioning error messages
const (
	ErrMsgVersionGetFailed       = "failed to get version"
	ErrMsgVersionSaveRollback    = "failed to save rollback"
	ErrMsgVersionGetSource       = "failed to get source version"
	ErrMsgVersionTemplateExists  = "template already exists"
	ErrMsgVersionSaveClone       = "failed to save clone"
	ErrMsgVersionMinimumRequired = "must keep at least 1 version"
	ErrMsgVersionNoPrevious      = "no previous version for version 1"
)

// Catalog-specific error detail messages
const (
	ErrMsgCatalogFuncCallingSkills = "function_calling not supported for skills catalog"
	ErrMsgCatalogUnknownFormat     = "unknown catalog format"
)

// CatalogCompactDescriptionMaxLen is the max description length in compact format.
const CatalogCompactDescriptionMaxLen = 80

// Catalog formatting constants for markdown output generation.
const (
	CatalogHeaderSkills    = "## Skills\n\n"
	CatalogHeaderTools     = "## Tools\n\n"
	CatalogMDHeading3      = "### "
	CatalogMDListItem      = "- **"
	CatalogMDBoldClose     = "**"
	CatalogMDColonSep      = ": "
	CatalogMDDashSep       = " - "
	CatalogMDInjectionPfx  = "- Injection: "
	CatalogMDURLPfx        = "- URL: "
	CatalogMDMCPPfx        = "[MCP] "
	CatalogMDMCPListPfx    = "- **[MCP] "
	CatalogMDMCPDetailPfx  = "### [MCP] "
	CatalogMDCodeBlockOpen = "```json\n"
	CatalogMDCodeBlockEnd  = "\n```\n"
	CatalogMDParenOpen     = " ("
	CatalogMDParenClose    = ")"
	CatalogCompactSep      = "; "
	TruncationSuffix       = "..."
)

// Tool definition map key constants for provider-specific tool export.
const (
	ToolKeyType                 = "type"
	ToolKeyName                 = "name"
	ToolKeyDescription          = "description"
	ToolKeyInputSchemaCamel     = "inputSchema"           // MCP
	ToolKeyParameterDefinitions = "parameter_definitions" // Cohere
	ToolKeyRequired             = "required"
)

// Import size limits for zip bomb protection.
const (
	MaxImportResourceSize = 50 * 1024 * 1024 // 50MB per resource file
	MaxImportDocumentSize = 10 * 1024 * 1024 // 10MB per document file (SKILL.md, AGENT.md, PROMPT.md)
)

// Import error messages.
const (
	ErrMsgImportMultipleDocuments = "multiple document files found in archive"
	ErrMsgInvalidResourcePath     = "resource path contains traversal or absolute path"
	ErrMsgImportFileTooLarge      = "file exceeds maximum allowed size"
)

// Credential validation error messages
const (
	ErrMsgCredentialMissingRef = "credential default label not found in credentials map"
)

// DefaultEnvDenyPatterns returns the default glob patterns for environment variable
// names that are blocked to prevent accidental secret exfiltration.
// Returns a fresh slice each call — callers cannot mutate the defaults.
// They apply only once {~exons.env~} is opted in (WithEnvEnabled or WithEnvAllowlist); the tag
// is disabled by default. Override with WithEnvDenylist(nil) to remove deny filtering.
func DefaultEnvDenyPatterns() []string {
	return []string{
		"*_KEY",
		"*_SECRET",
		"*_TOKEN",
		"*_PASSWORD",
		"*_PASS",
		"*_CREDENTIAL",
		"*_CREDENTIALS",
		"*_PRIVATE_KEY",
		"*_API_KEY",
		"*_PASSPHRASE",
		"*_CONN_STRING",
		"*_CONNECTION_STRING",
		"*_DSN",
	}
}

// Log message and fields for the {~exons.ref~} renderer (v0.34.0).
const (
	// LogMsgRefVerbatimNoEngine is emitted when a reference degrades to the pre-v0.34.0
	// verbatim splice because the execution context carries no *Engine to render through.
	// ⚠ It is a WARN and not silent on purpose: the output is literal {~…~} tags, which read
	// as an authoring mistake rather than as the wiring fault they are.
	LogMsgRefVerbatimNoEngine = "exons.ref: no engine on the context, splicing the referenced body verbatim"

	// LogFieldSpecSlug and LogFieldSpecVersion mirror the internal package's field names so a
	// log line and the error metadata for the same reference use one vocabulary.
	LogFieldSpecSlug    = "spec_slug"
	LogFieldSpecVersion = "spec_version"
)
