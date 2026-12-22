package exons

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/itsatony/go-cuserr"
)

// Error code constants for categorization
const (
	ErrCodeParse      = "EXONS_PARSE"
	ErrCodeExec       = "EXONS_EXEC"
	ErrCodeValidation = "EXONS_VALIDATION"
	ErrCodeRegistry   = "EXONS_REGISTRY"
	ErrCodeTemplate   = "EXONS_TEMPLATE"
	ErrCodeFunc       = "EXONS_FUNC"
	ErrCodeConfig     = "EXONS_CONFIG"
	ErrCodeEnv        = "EXONS_ENV"
	ErrCodeLabel      = "EXONS_LABEL"
	ErrCodeStatus     = "EXONS_STATUS"
	ErrCodeSchema     = "EXONS_SCHEMA"
	ErrCodeSpec       = "EXONS_SPEC"       // Spec validation errors
	ErrCodeRef        = "EXONS_REF"        // Reference resolution errors
	ErrCodeExecution  = "EXONS_EXECUTION"  // Execution errors
	ErrCodeStorage    = "EXONS_STORAGE"    // Storage errors
	ErrCodeCredential = "EXONS_CREDENTIAL" // Credential validation errors
	ErrCodeManifest   = "EXONS_MANIFEST"   // Execution manifest errors
	ErrCodeA2A        = "EXONS_A2A"        // A2A Agent Card errors
	ErrCodeVersioning = "EXONS_VERSIONING" // Versioning operation errors
	ErrCodeMetadata   = "EXONS_METADATA"   // Metadata errors (memory, dispatch, etc.)
	ErrCodeCatalog    = "EXONS_CATALOG"    // Catalog errors
	ErrCodeSerialize  = "EXONS_SERIALIZE"  // Serialization errors
	ErrCodePatch      = "EXONS_PATCH"      // PatchSource refusals (v0.40.0)
)

// Error message constants — ALL error messages must be constants (NO MAGIC STRINGS)
const (
	// Parse errors
	ErrMsgParseFailed     = "template parsing failed"
	ErrMsgInvalidSyntax   = "invalid template syntax"
	ErrMsgUnexpectedChar  = "unexpected character"
	ErrMsgUnterminatedTag = "unterminated tag"
	ErrMsgUnterminatedStr = "unterminated string literal"
	ErrMsgInvalidEscape   = "invalid escape sequence"
	ErrMsgUnexpectedEOF   = "unexpected end of input"
	ErrMsgMismatchedTag   = "mismatched closing tag"
	ErrMsgInvalidTagName  = "invalid tag name"
	ErrMsgEmptyTagName    = "tag name cannot be empty"

	// Execution errors
	ErrMsgUnknownTag       = "unknown tag"
	ErrMsgUnknownResolver  = "no resolver registered for tag"
	ErrMsgResolverFailed   = "resolver execution failed"
	ErrMsgVariableNotFound = "variable not found"
	ErrMsgInvalidPath      = "invalid variable path"
	ErrMsgEmptyPath        = "variable path cannot be empty"
	ErrMsgExecutionFailed  = "template execution failed"

	// Validation errors
	ErrMsgMissingAttribute = "required attribute missing"
	ErrMsgInvalidAttribute = "invalid attribute value"

	// Registry errors
	ErrMsgResolverExists = "resolver already registered"

	// Type conversion errors
	ErrMsgTypeConversion = "type conversion failed"

	// Inheritance errors (exons.extends). Both describe a document that declared a parent the
	// executor could not honour — the render that would otherwise happen is a DIFFERENT document
	// than the author wrote, reported as success.
	ErrMsgInheritanceUnreadable = "inheritance declaration could not be read"
	ErrMsgInheritanceNoEngine   = "template extends another but has no engine to resolve it"
	// ErrMsgInheritanceSpecsUnavailable — the chain can be RESOLVED (the executor hands back
	// parent source) but its declarations cannot be READ, because a TemplateExecutor returns
	// source rather than a parsed *Spec. See design decision A-1 in docs/plans/DC13-entail.md.
	ErrMsgInheritanceSpecsUnavailable = "template executor cannot supply parsed parent specs"
	// ErrMsgInheritanceUnresolvable — the parent was NAMED and the chain could not be walked: the
	// parent is not registered, the chain is circular, or it is deeper than maxDepth. The EXECUTE
	// walk used to surface the resolver's own unexported error here while its two siblings above
	// returned a typed one, so a consumer could tell two of three inheritance failures apart and
	// had to string-match the third. See NewInheritanceResolutionError.
	ErrMsgInheritanceUnresolvable = "template inheritance could not be resolved"

	// Template errors (nested template inclusion)
	ErrMsgTemplateNotFound      = "template not found"
	ErrMsgTemplateAlreadyExists = "template already registered"
	ErrMsgTemplateDepthExceeded = "template inclusion depth exceeded"
	ErrMsgInvalidTemplateName   = "invalid template name"
	ErrMsgEmptyTemplateName     = "template name cannot be empty"
	ErrMsgMissingTemplateAttr   = "missing required 'template' attribute"
	ErrMsgReservedTemplateName  = "template name uses reserved exons.* namespace"

	// Error strategy messages
	ErrMsgInvalidErrorStrategy = "invalid error strategy"
	ErrMsgErrorHandledByStrat  = "error handled by strategy"

	// Validation messages
	ErrMsgValidationFailed     = "template validation failed"
	ErrMsgUnknownTagInTemplate = "unknown tag in template"
	ErrMsgInvalidOnErrorAttr   = "invalid onerror attribute value"
	ErrMsgMissingIncludeTarget = "included template not found"
	ErrMsgStrictAttributes     = "tag attributes refused by strict parse"

	// Markdown fence mode validation warnings (WithMarkdownFences)
	WarnMsgTagLikeInInertFence   = "tag-like syntax inside inert code fence - add 'exons' info string to render"
	WarnMsgUnclosedMarkdownFence = "unclosed markdown code fence - content is inert to end of input"

	// For loop messages
	ErrMsgForMissingItem    = "missing required 'item' attribute"
	ErrMsgForMissingIn      = "missing required 'in' attribute"
	ErrMsgForInvalidLimit   = "invalid 'limit' attribute value"
	ErrMsgForCollectionPath = "collection path not found"
	ErrMsgForNotIterable    = "value is not iterable"
	ErrMsgForLimitExceeded  = "loop iteration limit exceeded"
	ErrMsgForNotClosed      = "for block not closed"

	// Switch/case messages
	ErrMsgSwitchMissingEval      = "missing required 'eval' attribute for switch"
	ErrMsgSwitchMissingValue     = "case requires 'value' or 'eval' attribute"
	ErrMsgSwitchNotClosed        = "switch block not closed"
	ErrMsgSwitchCaseNotClosed    = "case block not closed"
	ErrMsgSwitchDefaultNotLast   = "default case must be last in switch"
	ErrMsgSwitchDuplicateDefault = "only one default case allowed in switch"
	ErrMsgSwitchInvalidCaseTag   = "unexpected tag inside switch block"

	// Custom function messages
	ErrMsgFuncNilFunc       = "function cannot be nil"
	ErrMsgFuncEmptyName     = "function name cannot be empty"
	ErrMsgFuncAlreadyExists = "function already registered"

	// Context messages
	ErrMsgInvalidContextType = "invalid context type"

	// Environment variable messages
	ErrMsgEnvVarNotFound = "environment variable not found"
	ErrMsgEnvVarRequired = "required environment variable not set"

	// Config block messages (legacy JSON — kept for backward compatibility)
	ErrMsgConfigBlockExtract    = "failed to extract config block"
	ErrMsgConfigBlockParse      = "failed to parse config block JSON"
	ErrMsgConfigBlockInvalid    = "invalid config block format"
	ErrMsgConfigBlockUnclosed   = "config block not properly closed"
	ErrMsgInputValidationFailed = "input validation failed"
	ErrMsgRequiredInputMissing  = "required input missing"
	ErrMsgInputTypeMismatch     = "input type mismatch"

	// YAML frontmatter messages
	ErrMsgFrontmatterExtract       = "failed to extract YAML frontmatter"
	ErrMsgFrontmatterParse         = "failed to parse YAML frontmatter"
	ErrMsgFrontmatterInvalid       = "invalid YAML frontmatter format"
	ErrMsgFrontmatterUnclosed      = "YAML frontmatter not properly closed"
	ErrMsgFrontmatterEmpty         = "empty YAML frontmatter"
	ErrMsgLegacyJSONConfigDetected = "legacy JSON config block detected - please migrate to YAML frontmatter with --- delimiters"

	// Frontmatter parse-error enrichment (v0.44.0, vAudience/aigentverse#258). The
	// location is PREPENDED to the cause, after ErrMsgFrontmatterParse, so a consumer
	// matching "failed to parse YAML frontmatter" still matches. The fix sentence is
	// added only for the one yaml.v3 message whose cause and remedy are unambiguous.
	ErrFmtFrontmatterAtLine        = "line %d"
	ErrFmtFrontmatterYAMLLine      = " (frontmatter line %d)"
	ErrFmtFrontmatterAtKey         = ", key %q"
	ErrFmtFrontmatterUnquotedColon = "the value of %q contains \": \" — wrap it in quotes, or write it as a block scalar (%s: >-)"
	ErrFmtFrontmatterIndentHint    = "; or, if line %d starts a new key, fix its indentation"
	// yamlMsgMappingValues is yaml.v3's message for a ": " inside a plain scalar.
	yamlMsgMappingValues = "mapping values are not allowed in this context"

	// Select option shape messages (v0.44.0, vAudience/aigentverse#258). The YAML ones are
	// yaml.TypeError entries and so start with yaml.v3's own "line N: " prefix.
	ErrFmtOptionEmptyScalar = "line %d: an option written as a bare string must not be empty — write the value (- sachlich) or a mapping (- {value: sachlich, label: Sachlich})"
	ErrFmtOptionShape       = "line %d: an option must be a string or a {value, label} mapping, not a %s — e.g. - sachlich or - {value: sachlich, label: Sachlich}"
	ErrMsgOptionEmptyJSON   = "an option written as a bare string must not be empty"
	ErrMsgOptionShapeJSON   = `an option must be a JSON string or a {"value", "label"} object`

	// yaml node kind names for author-facing messages.
	yamlKindSequence = "sequence"
	yamlKindMapping  = "mapping"
	yamlKindScalar   = "scalar"
	yamlKindAlias    = "alias"
	yamlKindDocument = "document"
	yamlKindUnknown  = "node of unknown kind"

	// Message tag messages
	ErrMsgMessageMissingRole      = "missing required 'role' attribute"
	ErrMsgMessageInvalidRole      = "invalid role - must be system, user, assistant, or tool"
	ErrMsgMessageNestedNotAllowed = "nested message tags are not allowed"

	// YAML frontmatter size limits
	ErrMsgFrontmatterTooLarge = "YAML frontmatter exceeds maximum size limit"

	// Deployment status messages
	ErrMsgInvalidDeploymentStatus = "invalid deployment status"
	ErrMsgStatusTransitionDenied  = "status transition not allowed"
	ErrMsgArchivedVersionReadOnly = "archived versions are read-only"

	// Label messages
	ErrMsgInvalidLabelName   = "invalid label name"
	ErrMsgLabelNotFound      = "label not found"
	ErrMsgLabelNameTooLong   = "label name exceeds maximum length"
	ErrMsgLabelNameEmpty     = "label name cannot be empty"
	ErrMsgLabelVersionError  = "label version mismatch"
	ErrMsgInvalidLabelFormat = "must start with lowercase letter and contain only lowercase letters, digits, underscores, or hyphens"

	// Schema validation messages
	ErrMsgSchemaValidationFailed     = "schema validation failed"
	ErrMsgSchemaInvalidType          = "schema has invalid type"
	ErrMsgSchemaMissingType          = "schema missing required 'type' field"
	ErrMsgSchemaMissingProperties    = "object schema missing 'properties' field"
	ErrMsgSchemaInvalidProperties    = "schema 'properties' field must be an object"
	ErrMsgSchemaInvalidRequired      = "schema 'required' field must be an array"
	ErrMsgSchemaInvalidEnum          = "enum values must be a non-empty array"
	ErrMsgSchemaUnsupportedProvider  = "unsupported provider for schema validation"
	ErrMsgSchemaAdditionalProperties = "strict mode requires additionalProperties: false"
	ErrMsgSchemaPropertyOrdering     = "propertyOrdering requires Gemini 2.5+ provider"
	ErrMsgEnumEmptyValues            = "enum constraint requires at least one value"
	ErrMsgGuidedDecodingConflict     = "only one guided decoding constraint allowed"

	// Core execution parameter validation messages
	ErrMsgTemperatureOutOfRange = "temperature must be between 0.0 and 2.0"
	ErrMsgTopPOutOfRange        = "top_p must be between 0.0 and 1.0"
	ErrMsgMaxTokensInvalid      = "max_tokens must be positive"
	ErrMsgTopKInvalid           = "top_k must be non-negative"
	ErrMsgThinkingBudgetInvalid = "thinking.budget_tokens must be positive"

	// Inference parameter validation messages
	ErrMsgMinPOutOfRange              = "min_p must be between 0.0 and 1.0"
	ErrMsgRepetitionPenaltyOutOfRange = "repetition_penalty must be greater than 0.0"
	ErrMsgLogprobsOutOfRange          = "logprobs must be between 0 and 20"
	ErrMsgStopTokenIDNegative         = "stop_token_ids values must be non-negative"
	ErrMsgLogitBiasValueOutOfRange    = "logit_bias values must be between -100.0 and 100.0"

	// LLM parameter alignment validation messages
	ErrMsgFrequencyPenaltyOutOfRange = "frequency_penalty must be between -2.0 and 2.0"
	ErrMsgPresencePenaltyOutOfRange  = "presence_penalty must be between -2.0 and 2.0"
	ErrMsgNOutOfRange                = "n must be between 1 and 128"
	ErrMsgMaxCompletionTokensInvalid = "max_completion_tokens must be positive"
	ErrMsgReasoningEffortInvalid     = "reasoning_effort must be low, medium, high, or max"
	ErrMsgTopAOutOfRange             = "top_a must be between 0.0 and 1.0"
	ErrMsgServiceTierInvalid         = "service_tier must be auto or default"

	// Media generation validation messages
	ErrMsgInvalidModality               = "invalid modality value"
	ErrMsgImageWidthOutOfRange          = "image width must be between 1 and 8192"
	ErrMsgImageHeightOutOfRange         = "image height must be between 1 and 8192"
	ErrMsgImageNumImagesOutOfRange      = "num_images must be between 1 and 10"
	ErrMsgImageGuidanceScaleOutOfRange  = "guidance_scale must be between 0.0 and 30.0"
	ErrMsgImageStepsOutOfRange          = "steps must be between 1 and 200"
	ErrMsgImageStrengthOutOfRange       = "strength must be between 0.0 and 1.0"
	ErrMsgImageInvalidQuality           = "invalid image quality value"
	ErrMsgImageInvalidStyle             = "invalid image style value"
	ErrMsgAudioSpeedOutOfRange          = "audio speed must be between 0.25 and 4.0"
	ErrMsgAudioInvalidFormat            = "invalid audio output format"
	ErrMsgAudioDurationOutOfRange       = "audio duration must be between 0.0 and 600.0"
	ErrMsgEmbeddingDimensionsOutOfRange = "embedding dimensions must be between 1 and 65536"
	ErrMsgEmbeddingInvalidFormat        = "invalid embedding format"
	ErrMsgEmbeddingInvalidInputType     = "invalid embedding input type"
	ErrMsgEmbeddingInvalidOutputDtype   = "invalid embedding output dtype"
	ErrMsgEmbeddingInvalidTruncation    = "invalid embedding truncation strategy"
	ErrMsgEmbeddingInvalidPoolingType   = "invalid embedding pooling type"
	ErrMsgStreamInvalidMethod           = "invalid streaming method"
	ErrMsgAsyncPollIntervalInvalid      = "async poll interval must be positive"
	ErrMsgAsyncPollTimeoutInvalid       = "async poll timeout must be positive"
	ErrMsgAsyncPollTimeoutTooSmall      = "async poll timeout must be greater than or equal to poll interval"

	// A2A Agent Card compilation messages. (A2A v1.0.1 no longer requires a top-level
	// service URL — transport lives in supportedInterfaces[], which the caller supplies
	// and AgentCard.Validate checks — so there is no missing-URL compile error.)
	ErrMsgA2ACardNilSpec     = "cannot compile agent card from nil spec"
	ErrMsgA2ACardMissingName = "agent card requires a spec name"

	// Requirements block validation messages
	ErrMsgRequirementCapabilityEmpty   = "requirements.mcp[].capability must not be empty"
	ErrMsgRequirementCapabilityDup     = "requirements.mcp[].capability must be unique"
	ErrMsgRequirementCredRefEmpty      = "requirements.credentials[].ref must not be empty"
	ErrMsgRequirementCredRefDup        = "requirements.credentials[].ref must be unique"
	ErrMsgRequirementScopeInvalid      = "requirements scope must be: org, user, or per_call"
	ErrMsgRequirementTooManyEntries    = "requirements list exceeds the maximum number of entries"
	ErrMsgRequirementFieldTooLong      = "requirements field exceeds the maximum length"
	ErrMsgRequirementResourceRefEmpty  = "requirements.resources[].ref must not be empty"
	ErrMsgRequirementResourceRefDup    = "requirements.resources[].ref must be unique"
	ErrMsgRequirementResourceKindEmpty = "requirements.resources[].kind must not be empty"
	ErrMsgRequirementResourceKindForm  = "requirements.resources[].kind must be a lowercase token: a letter, then letters, digits, '_', '.' or '-'"
	ErrMsgRequirementResourceAccess    = "requirements.resources[].access must be: read or write"
	// ErrMsgRequirementResourceCoordinate refuses a URI in a resource's ref or kind. The
	// sentence names the remedy, because the author who wrote one is holding a real
	// coordinate and needs to know where it goes instead.
	ErrMsgRequirementResourceCoordinate = "requirements.resources[] ref and kind must be logical names, not coordinates: a concrete location (anything containing \"://\") belongs in a registry binding, never in a portable definition"

	// requirements.resources[].binding validation messages (v0.45.0, vAudience/aigentverse#549).
	ErrMsgRequirementResourceBindingKind       = "requirements.resources[].binding is allowed only on a resource of kind corpus"
	ErrMsgRequirementResourceBindingScope      = "requirements.resources[].binding is allowed only at scope org: a user- or per_call-scoped resource is resolved per person, never pinned in the definition"
	ErrMsgRequirementResourceBindingCoordEmpty = "requirements.resources[].binding.coordinate must not be empty"
	ErrMsgRequirementResourceBindingCoordForm  = "requirements.resources[].binding.coordinate must be the resource's id: printable ASCII with no spaces and never a URL (\"://\")"
	ErrMsgRequirementResourceBindingLabel      = "requirements.resources[].binding.label must be one line of text without control characters"
	ErrMsgRequirementResourceToolsKind         = "requirements.resources[].tools is allowed only on a resource of kind mcp_server"
	ErrMsgRequirementResourceToolsEmpty        = "requirements.resources[].tools must name at least one tool: drop the entry, or set the kind's resource_modes to none, for an agent that uses none of them"

	// requirements.environment validation messages (v0.33.0, go-exons#4).
	ErrMsgEnvironmentCodeExecution = "requirements.environment.code_execution must be: required or optional"
	ErrMsgEnvironmentNetwork       = "requirements.environment.network must be: required, optional or none"
	ErrMsgEnvironmentTooMany       = "requirements.environment.packages exceeds the maximum number of entries"
	ErrMsgEnvironmentPackageLong   = "requirements.environment.packages[] entry exceeds the maximum length"
	ErrMsgEnvironmentPackageDup    = "requirements.environment.packages[] entries must be unique"
	// ErrMsgEnvironmentPackageForm names the whole grammar, so an author holding a
	// version pin or an image name learns what the field accepts instead.
	ErrMsgEnvironmentPackageForm = "requirements.environment.packages[] entry must be <ecosystem>:<name> with ecosystem one of python, node, r, ruby, rust, go, java, system — a bare package name, no version specifier, no image or runtime name"
	// ErrMsgEnvironmentPackagesNeedExecution refuses packages with no code_execution:
	// a package is only ever installed into an environment that executes code, so a
	// runtime without code execution would activate the skill and fail at its first use.
	ErrMsgEnvironmentPackagesNeedExecution = "requirements.environment.packages requires code_execution to be declared (required or optional)"
	// ErrMsgPromptNoEnvironment: a prompt runs nothing, so it has no environment to need.
	ErrMsgPromptNoEnvironment = "prompt type does not support requirements.environment (valid on skill and agent)"

	// requirements.resource_modes validation messages (v0.40.0, vAudience/atlas#803).
	ErrMsgMediaKindInvalid = "media key must be one of: image, video, audio"

	// v0.48.0 (vAudience/aigentverse#670, go-exons#24)
	ErrMsgDefaultsAgentOnly    = "defaults is for agents only"
	ErrMsgDefaultsUnknownKey   = "defaults has one key, mosaic"
	ErrMsgDefaultMosaicInvalid = "defaults.mosaic must be one full reference, @org/name, without a version"
	ErrMsgMemoryEnabledOffOnly = "memory.enabled may only be false: a definition can switch memory off, never on"
	ErrMsgResourceModeKindForm = "requirements.resource_modes key must be a resource kind: a lowercase token (a letter, then letters, digits, '_', '.' or '-')"
	ErrMsgResourceModeInvalid  = "requirements.resource_modes value must be: all, listed or none"
	// ErrMsgResourceModeWithEntries names the contradiction (a need the mode forbids) and the ways out.
	ErrMsgResourceModeWithEntries = "requirements.resource_modes none contradicts requirements.resources entries of the same kind: remove the entries, or set the mode to listed or all"
	// ErrMsgResourceModeListedEmpty: listed with nothing listed reads as a narrowing and means none.
	ErrMsgResourceModeListedEmpty = "requirements.resource_modes listed needs at least one requirements.resources entry of that kind (write none to allow no resource of it)"
	// ErrMsgPromptNoResourceModes: a prompt binds no resources, so it has no mode to declare.
	ErrMsgPromptNoResourceModes = "prompt type does not support requirements.resource_modes (valid on skill and agent)"

	// PatchSource refusal messages (v0.40.0). Each specific one is an ErrPatch… sentinel.
	ErrMsgPatchRefused          = "patch refused"
	ErrMsgPatchNoFrontmatter    = "document has no frontmatter to patch"
	ErrMsgPatchSourceInvalid    = "source document does not parse"
	ErrMsgPatchEditInvalid      = "invalid edit"
	ErrMsgPatchUnsupportedShape = "frontmatter shape is not editable in place"
	ErrMsgPatchResultInvalid    = "patched document fails Parse or Spec.ValidateStrict (which adds the tool allow-list rules — non-empty, unique, at most MaxToolAllowEntries — a non-empty provider and model on every media/realtime engine block, the execution.fallbacks rules, and the defaults and memory.enabled rules)"
	ErrMsgPatchSelfCheck        = "patched document does not decode to the original with the edits applied"
	ErrMsgPatchSelfCheckDetail  = "the decoded result differs from the expected one at"
	ErrMsgPatchMultiLineQuoted  = "the edited entry holds a quoted scalar spanning several lines; edit it by hand"
	ErrMsgPatchNewComment       = "the result carries a comment line the source did not have (an edited value's text was left behind)"
	ErrMsgPatchInternal         = "patch failed internally"
	ErrMsgPatchLineRange        = "line range outside the frontmatter text"
	ErrMsgPatchPanic            = "recovered panic"
	ErrMsgPatchLineBreak        = "frontmatter contains a line break other than \\n or \\r\\n (U+0085, U+2028, U+2029 or a lone \\r)"
	ErrMsgPatchTooManyEdits     = "too many edits in one call (MaxPatchEdits)"
	ErrMsgPatchZeroEdit         = "a zero SourceEdit — build edits with the Set… constructors"
	ErrMsgPatchRootNotBlock     = "frontmatter root must be a non-empty block mapping"
	ErrMsgPatchNotMapping       = "expected a mapping at"
	ErrMsgPatchAnchor           = "the edited entry carries a YAML anchor or alias; edit it by hand"

	// Tool allow-list validation messages (v0.40.0).
	ErrMsgToolAllowEntryEmpty = "tool allow-list entries must not be empty"
	ErrMsgToolAllowEntryDup   = "tool allow-list entries must be unique"
	ErrMsgToolAllowTooMany    = "tool allow-list exceeds the maximum number of entries"

	// Credential and manifest validation messages
	ErrMsgCredentialNotFound         = "credential label not found in credentials map"
	ErrMsgCredentialMissingProvider  = "credential must specify a provider"
	ErrMsgCredentialValidationFailed = "credential validation failed"
	ErrMsgInvalidProviderBinding     = "provider binding must be required, preferred, or any"
	ErrMsgEstimatedLatencyNegative   = "estimated latency must be non-negative"
	ErrMsgManifestNilSpec            = "cannot compile manifest from nil spec"

	// Spec validation messages
	ErrMsgSpecNameRequired        = "spec name is required"
	ErrMsgSpecNameTooLong         = "spec name exceeds maximum length"
	ErrMsgSpecNameInvalidFormat   = "spec name must be slug format (lowercase letters, digits, hyphens)"
	ErrMsgSpecDescriptionRequired = "spec description is required"
	ErrMsgSpecDescriptionTooLong  = "spec description exceeds maximum length"
	ErrMsgSpecDisplayNameTooLong  = "spec display_name exceeds maximum length"
	// input_order validation. Only a DECLARED order can fail these; a derived one is
	// read off the mapping it orders and is correct by construction.
	ErrMsgSpecInputOrderUnknown   = "input_order names an input that is not declared"
	ErrMsgSpecInputOrderDuplicate = "input_order names the same input twice"
	ErrMsgNameRequired            = "name is required"
	ErrMsgNameInvalidSlug         = "name must match slug pattern"
	ErrMsgDescriptionRequired     = "description is required"
	ErrMsgTypeInvalid             = "type must be: prompt, skill, or agent"
	ErrMsgMissingExecution        = "execution configuration is required"
	ErrMsgNameTooLong             = "name exceeds maximum length"
	ErrMsgDescriptionTooLong      = "description exceeds maximum length"
	ErrMsgYAMLUnmarshalFailed     = "YAML unmarshal failed"
	// Reference resolution messages
	ErrMsgRefNotFound      = "referenced spec not found"
	ErrMsgRefCircular      = "circular reference detected"
	ErrMsgRefDepthExceeded = "reference resolution depth exceeded"
	ErrMsgRefMissingSlug   = "exons.ref requires slug attribute"
	ErrMsgRefInvalidSlug   = "invalid spec slug format"

	// Agent/spec validation messages
	ErrMsgSkillRefEmpty           = "skill reference slug is empty"
	ErrMsgInvalidDocumentType     = "invalid document type"
	ErrMsgPromptNoSkillsAllowed   = "prompt type does not support skills"
	ErrMsgPromptNoToolsAllowed    = "prompt type does not support tools"
	ErrMsgPromptNoConstraints     = "prompt type does not support constraints"
	ErrMsgCatalogGenerationFailed = "catalog generation failed"
	ErrMsgSkillNoSkillsAllowed    = "skill type does not support nested skills"
	ErrMsgMCPServerNameEmpty      = "MCP server name is empty"
	ErrMsgMCPServerURLEmpty       = "MCP server URL is empty"
	ErrMsgMessageTemplateNoRole   = "message template requires a role"

	// Metadata error messages
	ErrMsgPromptNoMemory         = "prompt type does not support memory configuration"
	ErrMsgPromptNoDispatch       = "prompt type does not support dispatch rules"
	ErrMsgPromptNoRegistry       = "prompt type does not support registry metadata"
	ErrMsgSkillNoDispatch        = "skill type does not support dispatch rules"
	ErrMsgMemoryInvalidScope     = "memory scope must match slug pattern"
	ErrMsgDispatchMaxTurns       = "dispatch max_turns must be between 1 and 1000"
	ErrMsgDispatchCostLimit      = "dispatch cost_limit_usd must be between 0 and 1000"
	ErrMsgVerifyNameRequired     = "verification name is required"
	ErrMsgVerifyNameInvalid      = "verification name must match slug pattern"
	ErrMsgVerifyNoAssertions     = "verification expect must have at least one assertion"
	ErrMsgVerifyTimeout          = "verification timeout_seconds must be between 1 and 600"
	ErrMsgRegistryNamespace      = "registry namespace must match slug pattern"
	ErrMsgRegistryOrigin         = "registry origin must be: internal, external, or unknown"
	ErrMsgSafetyGuardrails       = "safety guardrails must be: enabled or disabled"
	ErrMsgEngineProviderRequired = "a media/realtime/speech engine block requires a non-empty provider"
	ErrMsgEngineModelRequired    = "a media/realtime/speech engine block requires a non-empty model"
	ErrMsgVerifyRefAndExpect     = "verification cannot have both ref and expect"
	ErrMsgVerifyRegexInvalid     = "verification output_matches_regex is not a valid regex"
	ErrMsgMemoryReadScopeInvalid = "memory read_scopes entry must match slug pattern"
	ErrMsgDispatchKeywordEmpty   = "dispatch trigger_keywords entry must not be empty"
	ErrMsgTimeoutInvalid         = "timeout_seconds must be between 1 and 3600"
	ErrMsgMaxToolCallsInvalid    = "max_tool_calls must be between 1 and 10000"

	// Import/export error messages
	ErrMsgImportFailed     = "import failed"
	ErrMsgImportZipFailed  = "zip import failed"
	ErrMsgImportNoDocument = "no document found in archive"
	ErrMsgImportReadFailed = "failed to read import file"
	ErrMsgExportFailed     = "export failed"
	ErrMsgExportZipFailed  = "zip export failed"

	// SKILL.md format error messages
	ErrMsgSkillMDInvalidFormat = "invalid SKILL.md format"
	ErrMsgSkillMDMissingFM     = "SKILL.md missing frontmatter"
	ErrMsgSkillMDParseFailed   = "SKILL.md parse failed"

	// Storage error messages
	ErrMsgCryptoRandFailure     = "cryptographic random number generator failure"
	ErrMsgPathTraversalDetected = "invalid template name: path traversal characters detected"
)

// Position represents a location in the source template
type Position struct {
	Offset int // Byte offset from start
	Line   int // 1-indexed line number
	Column int // 1-indexed column number
}

// String returns a human-readable position string
func (p Position) String() string {
	return fmt.Sprintf(FmtPosition, p.Line, p.Column)
}

// NewParseError creates a parse error with position context
func NewParseError(msg string, pos Position, cause error) error {
	var err *cuserr.CustomError
	if cause != nil {
		err = cuserr.WrapStdError(cause, ErrCodeParse, msg)
	} else {
		err = cuserr.NewValidationError(ErrCodeParse, msg)
	}
	return err.
		WithMetadata(MetaKeyLine, strconv.Itoa(pos.Line)).
		WithMetadata(MetaKeyColumn, strconv.Itoa(pos.Column)).
		WithMetadata(MetaKeyOffset, strconv.Itoa(pos.Offset))
}

// NewUnterminatedTagError creates an error for unterminated tags
func NewUnterminatedTagError(pos Position) error {
	return cuserr.NewValidationError(ErrCodeParse, ErrMsgUnterminatedTag).
		WithMetadata(MetaKeyLine, strconv.Itoa(pos.Line)).
		WithMetadata(MetaKeyColumn, strconv.Itoa(pos.Column)).
		WithMetadata(MetaKeyOffset, strconv.Itoa(pos.Offset))
}

// NewUnterminatedStrError creates an error for unterminated string literals
func NewUnterminatedStrError(pos Position) error {
	return cuserr.NewValidationError(ErrCodeParse, ErrMsgUnterminatedStr).
		WithMetadata(MetaKeyLine, strconv.Itoa(pos.Line)).
		WithMetadata(MetaKeyColumn, strconv.Itoa(pos.Column)).
		WithMetadata(MetaKeyOffset, strconv.Itoa(pos.Offset))
}

// NewMismatchedTagError creates an error for mismatched closing tags
func NewMismatchedTagError(expected, actual string, pos Position) error {
	return cuserr.NewValidationError(ErrCodeParse, ErrMsgMismatchedTag).
		WithMetadata(MetaKeyLine, strconv.Itoa(pos.Line)).
		WithMetadata(MetaKeyColumn, strconv.Itoa(pos.Column)).
		WithMetadata(MetaKeyExpected, expected).
		WithMetadata(MetaKeyActual, actual)
}

// NewExecutionError creates an execution error with tag context
func NewExecutionError(msg string, tagName string, pos Position, cause error) error {
	var err *cuserr.CustomError
	if cause != nil {
		err = cuserr.WrapStdError(cause, ErrCodeExec, msg)
	} else {
		err = cuserr.NewValidationError(ErrCodeExec, msg)
	}
	return err.
		WithMetadata(MetaKeyTag, tagName).
		WithMetadata(MetaKeyLine, strconv.Itoa(pos.Line)).
		WithMetadata(MetaKeyColumn, strconv.Itoa(pos.Column))
}

// NewInheritanceError creates an error for a template that declares a parent the executor cannot
// resolve. See Template.resolveInheritance for why these are errors rather than a degraded render.
func NewInheritanceError(msg string, cause error) error {
	var err *cuserr.CustomError
	if cause != nil {
		err = cuserr.WrapStdError(cause, ErrCodeExec, msg)
	} else {
		err = cuserr.NewValidationError(ErrCodeExec, msg)
	}
	return err.WithMetadata(MetaKeyTag, TagNameExtends)
}

// NewInheritanceResolutionError creates an error for an extends chain the EXECUTE walk could not
// resolve, naming the parent THIS document declares and preserving the resolver's own reason as the
// cause. It is the execute-walk twin of NewInheritanceChainError, which the specs walk has always
// returned for the same three conditions.
//
// Why it exists: resolveInheritance returned a typed error for an unreadable declaration and for a
// missing engine, and the resolver's raw error for everything else — an unexported type from
// internal/ with no Unwrap and, for a missing parent, the tag name `include`. So a consumer holding
// the error could machine-match two of the three inheritance failures and had to string-match the
// third against a message that named the wrong verb. Every inheritance failure now carries
// ErrCodeExec with MetaKeyTag == TagNameExtends, which is the whole matchable contract.
func NewInheritanceResolutionError(parentName string, cause error) error {
	var err *cuserr.CustomError
	if cause != nil {
		err = cuserr.WrapStdError(cause, ErrCodeExec, ErrMsgInheritanceUnresolvable)
	} else {
		err = cuserr.NewValidationError(ErrCodeExec, ErrMsgInheritanceUnresolvable)
	}
	return err.
		WithMetadata(MetaKeyTag, TagNameExtends).
		WithMetadata(MetaKeyTemplateName, parentName)
}

// NewInheritanceChainError creates an error for an extends chain that could not be walked to its
// end, naming the ancestor the walk stopped at. See Template.ancestorSpecs.
func NewInheritanceChainError(msg string, parentName string) error {
	return cuserr.NewValidationError(ErrCodeExec, msg).
		WithMetadata(MetaKeyTag, TagNameExtends).
		WithMetadata(MetaKeyTemplateName, parentName)
}

// NewVariableNotFoundError creates a variable not found error
func NewVariableNotFoundError(path string) error {
	return cuserr.NewNotFoundError(MetaKeyVariable, ErrMsgVariableNotFound).
		WithMetadata(MetaKeyPath, path)
}

// NewUnknownTagError creates an unknown tag error
func NewUnknownTagError(tagName string, pos Position) error {
	return cuserr.NewNotFoundError(MetaKeyResolver, ErrMsgUnknownResolver).
		WithMetadata(MetaKeyTag, tagName).
		WithMetadata(MetaKeyLine, strconv.Itoa(pos.Line)).
		WithMetadata(MetaKeyColumn, strconv.Itoa(pos.Column))
}

// NewResolverExistsError creates a resolver collision error
func NewResolverExistsError(tagName string) error {
	return cuserr.NewValidationError(ErrCodeRegistry, ErrMsgResolverExists).
		WithMetadata(MetaKeyTag, tagName)
}

// NewMissingAttributeError creates a missing required attribute error
func NewMissingAttributeError(attrName string, tagName string) error {
	return cuserr.NewValidationError(ErrCodeValidation, ErrMsgMissingAttribute).
		WithMetadata(MetaKeyAttribute, attrName).
		WithMetadata(MetaKeyTag, tagName)
}

// NewInvalidAttributeError creates an invalid attribute value error
func NewInvalidAttributeError(attrName string, value string, reason string) error {
	return cuserr.NewValidationError(ErrCodeValidation, ErrMsgInvalidAttribute).
		WithMetadata(MetaKeyAttribute, attrName).
		WithMetadata(MetaKeyValue, value).
		WithMetadata(MetaKeyReason, reason)
}

// NewResolverError creates an error for resolver failures
func NewResolverError(resolverName string, cause error) error {
	return cuserr.WrapStdError(cause, ErrCodeExec, ErrMsgResolverFailed).
		WithMetadata(MetaKeyResolver, resolverName)
}

// NewTypeConversionError creates a type conversion error
func NewTypeConversionError(fromType, toType string, value any) error {
	return cuserr.NewValidationError(ErrCodeExec, ErrMsgTypeConversion).
		WithMetadata(MetaKeyFromType, fromType).
		WithMetadata(MetaKeyToType, toType).
		WithMetadata(MetaKeyValue, fmt.Sprintf("%v", value))
}

// NewTemplateNotFoundError creates an error for missing templates
func NewTemplateNotFoundError(name string) error {
	return cuserr.NewNotFoundError(MetaKeyTemplateName, ErrMsgTemplateNotFound).
		WithMetadata(MetaKeyTemplateName, name)
}

// NewTemplateExistsError creates an error for duplicate template registration
func NewTemplateExistsError(name string) error {
	return cuserr.NewValidationError(ErrCodeTemplate, ErrMsgTemplateAlreadyExists).
		WithMetadata(MetaKeyTemplateName, name)
}

// NewTemplateDepthError creates an error when max inclusion depth is exceeded
func NewTemplateDepthError(depth, max int) error {
	return cuserr.NewValidationError(ErrCodeTemplate, ErrMsgTemplateDepthExceeded).
		WithMetadata(MetaKeyCurrentDepth, strconv.Itoa(depth)).
		WithMetadata(MetaKeyMaxDepth, strconv.Itoa(max))
}

// NewReservedTemplateNameError creates an error for reserved namespace usage
func NewReservedTemplateNameError(name string) error {
	return cuserr.NewValidationError(ErrCodeTemplate, ErrMsgReservedTemplateName).
		WithMetadata(MetaKeyTemplateName, name)
}

// NewEmptyTemplateNameError creates an error for empty template names
func NewEmptyTemplateNameError() error {
	return cuserr.NewValidationError(ErrCodeTemplate, ErrMsgEmptyTemplateName)
}

// NewFuncRegistrationError creates an error for function registration failures
func NewFuncRegistrationError(msg, funcName string) error {
	err := cuserr.NewValidationError(ErrCodeFunc, msg)
	if funcName != "" {
		err = err.WithMetadata(MetaKeyFuncName, funcName)
	}
	return err
}

// NewEnvVarNotFoundError creates an error for environment variable not found
func NewEnvVarNotFoundError(varName string) error {
	return cuserr.NewNotFoundError(ErrCodeEnv, ErrMsgEnvVarNotFound).
		WithMetadata(MetaKeyEnvVar, varName)
}

// NewEnvVarRequiredError creates an error for required environment variable not set
func NewEnvVarRequiredError(varName string) error {
	return cuserr.NewValidationError(ErrCodeEnv, ErrMsgEnvVarRequired).
		WithMetadata(MetaKeyEnvVar, varName)
}

// NewConfigBlockError creates an error for config block parsing failures
func NewConfigBlockError(msg string, pos Position, cause error) error {
	var err *cuserr.CustomError
	if cause != nil {
		err = cuserr.WrapStdError(cause, ErrCodeConfig, msg)
	} else {
		err = cuserr.NewValidationError(ErrCodeConfig, msg)
	}
	return err.
		WithMetadata(MetaKeyLine, strconv.Itoa(pos.Line)).
		WithMetadata(MetaKeyColumn, strconv.Itoa(pos.Column)).
		WithMetadata(MetaKeyOffset, strconv.Itoa(pos.Offset))
}

// NewConfigBlockParseError creates an error for config block JSON parsing failures
func NewConfigBlockParseError(cause error) error {
	return cuserr.WrapStdError(cause, ErrCodeConfig, ErrMsgConfigBlockParse)
}

// NewInputValidationError creates an error for input validation failures
func NewInputValidationError(inputName, reason string) error {
	return cuserr.NewValidationError(ErrCodeConfig, ErrMsgInputValidationFailed).
		WithMetadata(MetaKeyInputName, inputName).
		WithMetadata(MetaKeyReason, reason)
}

// NewRequiredInputMissingError creates an error for missing required input
func NewRequiredInputMissingError(inputName string) error {
	return cuserr.NewValidationError(ErrCodeConfig, ErrMsgRequiredInputMissing).
		WithMetadata(MetaKeyInputName, inputName)
}

// ErrStrictAttributes is the sentinel every strict-parse refusal matches (WithStrictAttributes):
//
//	if errors.Is(err, exons.ErrStrictAttributes) { … }
//
// errors.As with a *StrictAttributeError reaches every refused issue, not only the first.
var ErrStrictAttributes = errors.New(ErrMsgStrictAttributes)

// StrictAttributeError carries every error-severity issue a strict Parse refused. Issues is never
// empty and is in document order; the first is the one the error message names.
//
// It is the same []ValidationIssue Engine.Validate would report as errors for that template body,
// so a consumer that already renders Validate findings renders these with the same code.
type StrictAttributeError struct {
	Issues []ValidationIssue
}

// Error names the first refused tag, its position and the resolver's reason, and how many
// further issues were refused with it. The ErrMsgStrictAttributes prefix is the enclosing
// go-cuserr error's own message, so it is not repeated here.
func (e *StrictAttributeError) Error() string {
	if len(e.Issues) == 0 {
		return ErrMsgStrictAttributes
	}
	first := e.Issues[0]
	msg := fmt.Sprintf(strictAttrErrFmt, first.TagName, first.Position, first.Message)
	if extra := len(e.Issues) - 1; extra > 0 {
		msg += fmt.Sprintf(strictAttrMoreFmt, extra)
	}
	return msg
}

// Is makes every StrictAttributeError match ErrStrictAttributes.
func (e *StrictAttributeError) Is(target error) bool {
	return target == ErrStrictAttributes
}

// Format strings for StrictAttributeError.Error.
const (
	strictAttrErrFmt  = "tag %q at %s: %s"
	strictAttrMoreFmt = " (and %d more)"
)

// NewStrictAttributeError wraps the refused issues in the package's usual go-cuserr shape:
// ErrCodeValidation, with MetaKeyTag / line / column / offset naming the FIRST issue. The cause is
// a *StrictAttributeError, so errors.Is(err, ErrStrictAttributes) and errors.As both reach it.
func NewStrictAttributeError(issues []ValidationIssue) error {
	cause := &StrictAttributeError{Issues: issues}
	err := cuserr.WrapWithCustomError(cause, cuserr.ErrorCategoryValidation, ErrCodeValidation, ErrMsgStrictAttributes)
	if len(issues) == 0 {
		return err
	}
	first := issues[0]
	return err.
		WithMetadata(MetaKeyTag, first.TagName).
		WithMetadata(MetaKeyLine, strconv.Itoa(first.Position.Line)).
		WithMetadata(MetaKeyColumn, strconv.Itoa(first.Position.Column)).
		WithMetadata(MetaKeyOffset, strconv.Itoa(first.Position.Offset))
}

// NewFrontmatterError creates an error for YAML frontmatter extraction failures
func NewFrontmatterError(msg string, pos Position, cause error) error {
	var err *cuserr.CustomError
	if cause != nil {
		err = cuserr.WrapStdError(cause, ErrCodeConfig, msg)
	} else {
		err = cuserr.NewValidationError(ErrCodeConfig, msg)
	}
	return err.
		WithMetadata(MetaKeyLine, strconv.Itoa(pos.Line)).
		WithMetadata(MetaKeyColumn, strconv.Itoa(pos.Column)).
		WithMetadata(MetaKeyOffset, strconv.Itoa(pos.Offset))
}

// NewFrontmatterParseError creates an error for YAML frontmatter parsing failures.
// It has no source to locate the failure in; Parse and ParseYAMLSpec use
// NewFrontmatterParseErrorAt, which adds the document line, the key and the fix.
func NewFrontmatterParseError(cause error) error {
	return cuserr.WrapStdError(cause, ErrCodeConfig, ErrMsgFrontmatterParse)
}

// NewMessageTagError creates an error for message tag validation failures
func NewMessageTagError(msg string, tagPos Position) error {
	return cuserr.NewValidationError(ErrCodeValidation, msg).
		WithMetadata(MetaKeyTag, TagNameMessage).
		WithMetadata(MetaKeyLine, strconv.Itoa(tagPos.Line)).
		WithMetadata(MetaKeyColumn, strconv.Itoa(tagPos.Column))
}

// NewLabelNotFoundError creates an error for label not found.
func NewLabelNotFoundError(templateName, label string) error {
	return cuserr.NewNotFoundError(ErrCodeLabel, ErrMsgLabelNotFound).
		WithMetadata(MetaKeyTemplateName, templateName).
		WithMetadata(MetaKeyLabel, label)
}

// NewInvalidLabelNameError creates an error for invalid label name.
func NewInvalidLabelNameError(label, reason string) error {
	return cuserr.NewValidationError(ErrCodeLabel, ErrMsgInvalidLabelName).
		WithMetadata(MetaKeyLabel, label).
		WithMetadata(MetaKeyReason, reason)
}

// NewInvalidStatusTransitionError creates an error for invalid status transition.
func NewInvalidStatusTransitionError(from, to DeploymentStatus) error {
	return cuserr.NewValidationError(ErrCodeStatus, ErrMsgStatusTransitionDenied).
		WithMetadata(MetaKeyFromStatus, string(from)).
		WithMetadata(MetaKeyToStatus, string(to))
}

// NewArchivedVersionError creates an error for operations on archived versions.
func NewArchivedVersionError(templateName string, version int) error {
	return cuserr.NewValidationError(ErrCodeStatus, ErrMsgArchivedVersionReadOnly).
		WithMetadata(MetaKeyTemplateName, templateName).
		WithMetadata(MetaKeyVersion, strconv.Itoa(version))
}

// NewInvalidDeploymentStatusError creates an error for invalid deployment status value.
func NewInvalidDeploymentStatusError(status string) error {
	return cuserr.NewValidationError(ErrCodeStatus, ErrMsgInvalidDeploymentStatus).
		WithMetadata(MetaKeyStatus, status)
}

// NewSchemaValidationError creates an error for schema validation failures.
func NewSchemaValidationError(msg, path string) error {
	return cuserr.NewValidationError(ErrCodeSchema, msg).
		WithMetadata(MetaKeyPath, path)
}

// NewSchemaProviderError creates an error for provider-specific schema issues.
func NewSchemaProviderError(msg, provider string) error {
	return cuserr.NewValidationError(ErrCodeSchema, msg).
		WithMetadata(MetaKeyProvider, provider)
}

// NewSpecValidationError creates an error for spec validation failures.
func NewSpecValidationError(msg, specName string) error {
	return cuserr.NewValidationError(ErrCodeSpec, msg).
		WithMetadata(MetaKeySpecName, specName)
}

// NewSpecNameRequiredError creates an error for missing spec name.
func NewSpecNameRequiredError() error {
	return cuserr.NewValidationError(ErrCodeSpec, ErrMsgSpecNameRequired)
}

// NewSpecNameTooLongError creates an error for spec name exceeding max length.
func NewSpecNameTooLongError(name string, maxLen int) error {
	return cuserr.NewValidationError(ErrCodeSpec, ErrMsgSpecNameTooLong).
		WithMetadata(MetaKeySpecName, name).
		WithMetadata(MetaKeyMaxLength, strconv.Itoa(maxLen))
}

// NewSpecNameInvalidFormatError creates an error for invalid spec name format.
func NewSpecNameInvalidFormatError(name string) error {
	return cuserr.NewValidationError(ErrCodeSpec, ErrMsgSpecNameInvalidFormat).
		WithMetadata(MetaKeySpecName, name)
}

// NewSpecDescriptionRequiredError creates an error for missing spec description.
func NewSpecDescriptionRequiredError() error {
	return cuserr.NewValidationError(ErrCodeSpec, ErrMsgSpecDescriptionRequired)
}

// NewSpecDescriptionTooLongError creates an error for spec description exceeding max length.
func NewSpecDescriptionTooLongError(maxLen int) error {
	return cuserr.NewValidationError(ErrCodeSpec, ErrMsgSpecDescriptionTooLong).
		WithMetadata(MetaKeyMaxLength, strconv.Itoa(maxLen))
}

// NewSpecDisplayNameTooLongError creates an error for a display_name exceeding
// SpecDisplayNameMaxLength characters.
func NewSpecDisplayNameTooLongError(maxLen int) error {
	return cuserr.NewValidationError(ErrCodeSpec, ErrMsgSpecDisplayNameTooLong).
		WithMetadata(MetaKeyMaxLength, strconv.Itoa(maxLen))
}

// NewSpecInputOrderUnknownError creates an error for an input_order entry naming an
// input the spec does not declare — an author's typo, which would otherwise drop that
// field to the end of the form with nothing said.
func NewSpecInputOrderUnknownError(key string) error {
	return cuserr.NewValidationError(ErrCodeSpec, ErrMsgSpecInputOrderUnknown).
		WithMetadata(MetaKeyInputName, key)
}

// NewSpecInputOrderDuplicateError creates an error for an input named twice in
// input_order, where the two positions contradict each other.
func NewSpecInputOrderDuplicateError(key string) error {
	return cuserr.NewValidationError(ErrCodeSpec, ErrMsgSpecInputOrderDuplicate).
		WithMetadata(MetaKeyInputName, key)
}

// NewRefNotFoundError creates an error for referenced spec not found.
func NewRefNotFoundError(slug, version string) error {
	return cuserr.NewNotFoundError(ErrCodeRef, ErrMsgRefNotFound).
		WithMetadata(MetaKeySpecSlug, slug).
		WithMetadata(AttrVersion, version)
}

// NewRefCircularError creates an error for circular reference detection.
func NewRefCircularError(slug string, chain []string) error {
	chainStr := ""
	for i, s := range chain {
		if i > 0 {
			chainStr += RefChainSeparator
		}
		chainStr += s
	}
	return cuserr.NewValidationError(ErrCodeRef, ErrMsgRefCircular).
		WithMetadata(MetaKeySpecSlug, slug).
		WithMetadata(MetaKeyRefChain, chainStr)
}

// NewRefDepthExceededError creates an error for reference resolution depth exceeded.
func NewRefDepthExceededError(depth, maxDepth int) error {
	return cuserr.NewValidationError(ErrCodeRef, ErrMsgRefDepthExceeded).
		WithMetadata(MetaKeyCurrentDepth, strconv.Itoa(depth)).
		WithMetadata(MetaKeyMaxDepth, strconv.Itoa(maxDepth))
}

// NewRefMissingSlugError creates an error for missing slug attribute in exons.ref.
func NewRefMissingSlugError() error {
	return cuserr.NewValidationError(ErrCodeRef, ErrMsgRefMissingSlug).
		WithMetadata(MetaKeyTag, TagNameRef)
}

// NewRefInvalidSlugError creates an error for invalid slug format in exons.ref.
func NewRefInvalidSlugError(slug string) error {
	return cuserr.NewValidationError(ErrCodeRef, ErrMsgRefInvalidSlug).
		WithMetadata(MetaKeySpecSlug, slug)
}

// NewCredentialValidationError creates an error for credential validation failures with label context.
func NewCredentialValidationError(label string, cause error) error {
	return cuserr.WrapStdError(cause, ErrCodeCredential, ErrMsgCredentialValidationFailed).
		WithMetadata(MetaKeyCredentialLabel, label)
}

// NewSerializeError creates an error for serialization failures.
func NewSerializeError(msg string, cause error) error {
	if cause != nil {
		return cuserr.WrapStdError(cause, ErrCodeSerialize, msg)
	}
	return cuserr.NewValidationError(ErrCodeSerialize, msg)
}

// NewCatalogError creates an error for catalog generation failures.
func NewCatalogError(msg string, cause error) error {
	if cause != nil {
		return cuserr.WrapStdError(cause, ErrCodeCatalog, msg)
	}
	return cuserr.NewValidationError(ErrCodeCatalog, msg)
}

// NewCatalogFormatError creates an error for unsupported catalog format.
func NewCatalogFormatError(msg string, format string) error {
	return cuserr.NewValidationError(ErrCodeCatalog, msg).
		WithMetadata(MetaKeyFormat, format)
}

// MetaKeyFormat is the metadata key for format values in catalog errors.
const MetaKeyFormat = "format"

// NewExportError creates an error for document export failures.
func NewExportError(msg string, cause error) error {
	if cause != nil {
		return cuserr.WrapStdError(cause, ErrCodeSerialize, msg)
	}
	return cuserr.NewValidationError(ErrCodeSerialize, msg)
}

// NewImportError creates an error for document import failures.
func NewImportError(msg string, cause error) error {
	if cause != nil {
		return cuserr.WrapStdError(cause, ErrCodeSpec, msg)
	}
	return cuserr.NewValidationError(ErrCodeSpec, msg)
}

// NewMetadataValidationError creates an error for metadata field validation failures
// (memory, dispatch, verifications, registry, safety).
func NewMetadataValidationError(msg string, value string) error {
	return cuserr.NewValidationError(ErrCodeMetadata, msg).
		WithMetadata(MetaKeyValue, value)
}

// NewA2AError creates an error for A2A Agent Card compilation failures.
func NewA2AError(msg string, cause error) error {
	if cause != nil {
		return cuserr.WrapStdError(cause, ErrCodeA2A, msg)
	}
	return cuserr.NewValidationError(ErrCodeA2A, msg)
}
