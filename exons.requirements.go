package exons

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Requirement scope values. They resolve the MCP/credential "mixed bag":
//   - org:      one shared credential for the whole org
//   - user:     resolved per invoking identity at runtime (same portable
//     definition, different secret per caller)
//   - per_call: supplied at invocation, never stored
//
// The portable definition is identical across all three; only resolution differs.
const (
	RequirementScopeOrg     = "org"
	RequirementScopeUser    = "user"
	RequirementScopePerCall = "per_call"
)

// Resource access values. Access says what the definition does WITH a resource,
// which is what a registry needs to decide whether a binding may be granted:
//   - read:  the definition only reads the resource (the default — an empty
//     access resolves to read, exactly as an empty scope resolves to org)
//   - write: the definition may modify it
const (
	ResourceAccessRead  = "read"
	ResourceAccessWrite = "write"
)

// ResourceKindPattern is the shape of ResourceRequirement.Kind: a lowercase
// token. exons attaches NO meaning to a kind — it is interpreted only by the
// runtime that binds it — so the one thing the format guarantees is that two
// runtimes can never disagree about it by CASE ("Corpus" vs "corpus"). The
// schema states the same pattern; the agreement test holds the two together.
const ResourceKindPattern = `^[a-z][a-z0-9_.-]*$`

// requirementCoordinateMarker is the substring that makes a value a concrete
// coordinate rather than a logical name. A resource's ref and kind refuse it:
// the design keeps tenant-specific locations (and the tenant ids they carry)
// in the registry's binding plane, so a definition exported from one tenant
// never names a location inside it.
//
// ⚠ IT IS A NARROW HEURISTIC AND IS DELIBERATELY NOT WIDENED: it catches
// URI-shaped coordinates ("s3://…", "https://…") and nothing else, so
// "vault:secret/x", "/mnt/docs" or "urn:…" pass. It is a guard against the
// common paste, not a proof that a value is logical — a registry must still
// treat every ref as a logical name and bind it, never dereference it.
const requirementCoordinateMarker = "://"

// Field labels naming which resource field a refusal is about, carried as the
// error's context so a coordinate found in kind is not reported against ref.
const (
	resourceFieldRef  = "ref"
	resourceFieldKind = "kind"
	// resourceToolsFieldPrefix + ref + resourceToolsFieldSuffix names one resource's tools list in a
	// tool-name refusal (an empty, repeated or surplus entry).
	resourceToolsFieldPrefix = "requirements.resources["
	resourceToolsFieldSuffix = "].tools"
)

var resourceKindRegex = regexp.MustCompile(ResourceKindPattern)

// Bounds on the requirements block (defense-in-depth beyond the whole-document
// frontmatter size cap): cap list length and per-field length so the governance
// seam cannot be flooded with oversized or excessive entries.
//
// MaxRequirementFieldLen counts CHARACTERS (runes), not bytes, since v0.31.0 —
// the schema's maxLength counts characters, and a byte cap made the parser
// refuse a 512-character non-ASCII value the published schema accepted.
const (
	MaxRequirementEntries  = 256
	MaxRequirementFieldLen = 512
)

// SpecRequirements is an additive, portable block declaring the abstract capability
// and credential needs of a definition WITHOUT binding them. It is the seam that
// keeps a definition portable while letting governance and authoring-time
// preflight have teeth: it carries abstract capabilities and logical credential
// refs + scope — never server URLs, never secrets. Resolution (capability →
// concrete MCP server, ref → secret) happens at runtime in other systems.
type SpecRequirements struct {
	// MCP declares abstract MCP capabilities the definition needs.
	MCP []MCPRequirement `yaml:"mcp,omitempty" json:"mcp,omitempty"`
	// Credentials declares logical credential refs the definition needs.
	Credentials []CredentialRequirement `yaml:"credentials,omitempty" json:"credentials,omitempty"`
	// Resources declares logical resources (a document corpus, a folder, a
	// toolset…) the definition needs, bound to a concrete coordinate per
	// workspace by a registry. Added in v0.31.0.
	Resources []ResourceRequirement `yaml:"resources,omitempty" json:"resources,omitempty"`
	// Environment declares the abstract execution environment the definition
	// needs (code execution, informational packages, network). Valid on skill
	// and agent documents only; see EnvironmentRequirement. Added in v0.33.0.
	Environment *EnvironmentRequirement `yaml:"environment,omitempty" json:"environment,omitempty"`
	// ResourceModes is the NARROWING, per resource KIND: every resource of the
	// kind (all), only the Resources entries of it (listed), or none. Resources
	// itself only declares needs. Added in v0.40.0 (vAudience/atlas#803). Read it
	// through ResourceMode: an absent key means all. Valid on skill and agent
	// documents only — a prompt refuses it. See ResourceMode.
	ResourceModes map[string]ResourceMode `yaml:"resource_modes,omitempty" json:"resource_modes,omitempty"`
}

// MCPRequirement declares one abstract MCP capability requirement. Capability is
// an abstract name (e.g. "dns-management"), not a server URL — a router resolves
// it to a concrete server at runtime. CredentialRef is a logical name, not a
// secret.
type MCPRequirement struct {
	Capability    string `yaml:"capability" json:"capability"`
	CredentialRef string `yaml:"credential_ref,omitempty" json:"credential_ref,omitempty"`
	Scope         string `yaml:"scope,omitempty" json:"scope,omitempty"`
}

// CredentialRequirement declares one logical credential requirement. Ref is a
// logical name the binding plane maps to a resolver coordinate; the resolver
// releases the secret at runtime. The definition never carries the secret.
type CredentialRequirement struct {
	Ref      string `yaml:"ref" json:"ref"`
	Provider string `yaml:"provider,omitempty" json:"provider,omitempty"`
	Scope    string `yaml:"scope,omitempty" json:"scope,omitempty"`
}

// ResourceRequirement declares one logical resource requirement.
//
// ⚠ REF IS A LOGICAL NAME, NEVER THE COORDINATE. "product-docs" is portable;
// "s3://acme-tenant-42/docs" is a location inside one tenant, and a definition
// carrying it leaks that tenant into every export. A registry (aigentverse)
// binds the ref to a coordinate per workspace; Validate refuses any ref or kind
// containing "://" to keep that line where the design draws it.
type ResourceRequirement struct {
	// Ref is REQUIRED: the logical name a binding maps to a concrete coordinate.
	// Unique within resources, compared verbatim (never trimmed or case-folded).
	Ref string `yaml:"ref" json:"ref"`
	// Kind is REQUIRED: an opaque, runtime-interpreted type token ("corpus",
	// "folder", "toolset"). exons attaches no meaning to it beyond its shape,
	// ResourceKindPattern.
	Kind string `yaml:"kind" json:"kind"`
	// Access is ResourceAccessRead or ResourceAccessWrite; empty resolves to
	// read (EffectiveAccess).
	Access string `yaml:"access,omitempty" json:"access,omitempty"`
	// Scope uses the same org|user|per_call vocabulary as the other
	// requirements; empty resolves to org (EffectiveScope).
	Scope string `yaml:"scope,omitempty" json:"scope,omitempty"`
	// Purpose is optional human prose: why the definition needs the resource.
	Purpose string `yaml:"purpose,omitempty" json:"purpose,omitempty"`
	// Binding optionally PINS the resource to a concrete coordinate in the
	// definition itself (v0.45.0, vAudience/aigentverse#549). Only a kind in
	// ResourceBindingKinds may carry one, and only at org scope. See
	// ResourceBinding for why this is the one sanctioned exception to "ref is a
	// logical name, never the coordinate".
	Binding *ResourceBinding `yaml:"binding,omitempty" json:"binding,omitempty"`
	// Tools NARROWS a resource to these tools of it (v0.47.0, vAudience/aigentverse#625). Only a kind in
	// ResourceToolsKinds may carry it. nil (absent) is every tool the resource offers, exactly as before;
	// an empty list is refused, so there is no third state ("bound, nothing usable": drop the entry, or
	// say none in resource_modes). Names are the runtime's own tool names, compared VERBATIM: non-empty,
	// unique, at most MaxToolAllowEntries. ⚠ A reader on an older exons ignores the key and runs the
	// resource WIDE, so a runtime pins this release before anyone relies on the list.
	Tools []string `yaml:"tools,omitempty" json:"tools,omitempty"`
}

// ResourceKindMCPServer is a connector: an MCP server the runtime routes to. It is named only because
// it is the one kind that may carry Tools; exons still interprets nothing else about it.
const ResourceKindMCPServer = "mcp_server"

// ResourceToolsKinds are the kinds whose requirement may carry Tools. Every other kind refuses the
// list, so a narrowing is never silently accepted and then ignored by a runtime that does not read it.
var ResourceToolsKinds = []string{ResourceKindMCPServer}

// isResourceToolsKind reports whether kind may carry Tools.
func isResourceToolsKind(kind string) bool {
	for _, k := range ResourceToolsKinds {
		if k == kind {
			return true
		}
	}
	return false
}

// validateResourceTools judges a resource's Tools list; a nil list (absent) is not judged.
func validateResourceTools(res ResourceRequirement) error {
	if res.Tools == nil {
		return nil
	}
	if !isResourceToolsKind(res.Kind) {
		return NewSpecValidationError(ErrMsgRequirementResourceToolsKind, res.Ref)
	}
	if len(res.Tools) == 0 {
		return NewSpecValidationError(ErrMsgRequirementResourceToolsEmpty, res.Ref)
	}
	if requirementFieldTooLong(res.Tools...) {
		return NewSpecValidationError(ErrMsgRequirementFieldTooLong, res.Ref)
	}
	return validateToolNameList(res.Tools, resourceToolsFieldPrefix+res.Ref+resourceToolsFieldSuffix)
}

// ResourceKindCorpus is the one resource kind exons knows by name: a document
// corpus (a knowledge base). It is named only because it is the one kind that
// may carry a definition-pinned Binding; exons still interprets nothing else
// about it.
const ResourceKindCorpus = "corpus"

// ResourceBindingKinds are the kinds whose requirement may carry a Binding.
// Every other kind refuses one, so a pin is never silently accepted and then
// ignored by a runtime that does not read it.
var ResourceBindingKinds = []string{ResourceKindCorpus}

// MaxResourceBindingCoordinateLen bounds ResourceBinding.Coordinate, in bytes
// (the coordinate is printable ASCII, so bytes and characters agree).
const MaxResourceBindingCoordinateLen = 256

// ResourceBindingCoordinatePattern is the shape of ResourceBinding.Coordinate:
// one or more printable ASCII characters, no space. The schema states the same
// pattern; the agreement test holds the two together.
const ResourceBindingCoordinatePattern = `^[!-~]+$`

var resourceBindingCoordinateRegex = regexp.MustCompile(ResourceBindingCoordinatePattern)

// ResourceBinding pins a resource requirement to one concrete coordinate inside
// the definition (v0.45.0, vAudience/aigentverse#549): the knowledge base an
// agent is built around, versioned and reviewed with the agent rather than held
// in a workspace binding every agent naming the same ref shares.
//
// ⚠ IT IS THE ONE SANCTIONED EXCEPTION to keeping tenant-specific locations out
// of a portable definition, and it is bounded on purpose:
//   - only a kind in ResourceBindingKinds (a corpus) — never a server, folder or
//     toolset;
//   - only at org scope — a user- or per_call-scoped resource is resolved per
//     person, which a value fixed in the document contradicts;
//   - Coordinate is an OPAQUE ID the runtime resolves, never a URL (no "://"),
//     printable ASCII without spaces — so it cannot carry a signed link or a
//     credential;
//   - it GRANTS NOTHING: the runtime decides at every call whether the person
//     running the definition may read the coordinate.
//
// A registry that sees a Binding prefers it over its workspace binding for the
// same ref. Every reader of the definition (and of an export of it) sees the
// coordinate and the label.
type ResourceBinding struct {
	// Coordinate is REQUIRED: the runtime's own id of the resource (for a
	// corpus, the knowledge base's id).
	Coordinate string `yaml:"coordinate" json:"coordinate"`
	// Label is optional display text naming the resource for a person. It is
	// never used to resolve anything.
	Label string `yaml:"label,omitempty" json:"label,omitempty"`
}

// Clone returns a copy of the binding (nil-safe).
func (b *ResourceBinding) Clone() *ResourceBinding {
	if b == nil {
		return nil
	}
	cp := *b
	return &cp
}

// isResourceBindingKind reports whether kind may carry a Binding.
func isResourceBindingKind(kind string) bool {
	for _, k := range ResourceBindingKinds {
		if k == kind {
			return true
		}
	}
	return false
}

// validate checks a binding against the requirement that carries it.
func (b *ResourceBinding) validate(res ResourceRequirement) error {
	if !isResourceBindingKind(res.Kind) {
		return NewSpecValidationError(ErrMsgRequirementResourceBindingKind, res.Ref)
	}
	if res.EffectiveScope() != RequirementScopeOrg {
		return NewSpecValidationError(ErrMsgRequirementResourceBindingScope, res.Ref)
	}
	if b.Coordinate == "" {
		return NewSpecValidationError(ErrMsgRequirementResourceBindingCoordEmpty, res.Ref)
	}
	if len(b.Coordinate) > MaxResourceBindingCoordinateLen || requirementFieldTooLong(b.Label) {
		return NewSpecValidationError(ErrMsgRequirementFieldTooLong, res.Ref)
	}
	if !resourceBindingCoordinateRegex.MatchString(b.Coordinate) ||
		strings.Contains(b.Coordinate, requirementCoordinateMarker) {
		return NewSpecValidationError(ErrMsgRequirementResourceBindingCoordForm, res.Ref)
	}
	if strings.ContainsFunc(b.Label, unicode.IsControl) {
		return NewSpecValidationError(ErrMsgRequirementResourceBindingLabel, res.Ref)
	}
	return nil
}

// EffectiveAccess returns the access this requirement resolves to: the
// declared value, or ResourceAccessRead when none was declared. It does not
// validate — an out-of-vocabulary value is returned verbatim, and Validate is
// what refuses it.
func (r ResourceRequirement) EffectiveAccess() string {
	if r.Access == "" {
		return ResourceAccessRead
	}
	return r.Access
}

// EffectiveScope returns the scope this requirement resolves to: the declared
// value, or RequirementScopeOrg when none was declared. Like EffectiveAccess
// it returns an out-of-vocabulary value verbatim rather than correcting it.
func (r ResourceRequirement) EffectiveScope() string {
	if r.Scope == "" {
		return RequirementScopeOrg
	}
	return r.Scope
}

// isValidResourceAccess reports whether access is a recognized access value.
// An empty access is allowed (it resolves to read).
func isValidResourceAccess(access string) bool {
	switch access {
	case "", ResourceAccessRead, ResourceAccessWrite:
		return true
	default:
		return false
	}
}

// requirementFieldTooLong reports whether any value exceeds
// MaxRequirementFieldLen characters. Runes, not bytes: see the constant.
func requirementFieldTooLong(values ...string) bool {
	for _, v := range values {
		if utf8.RuneCountInString(v) > MaxRequirementFieldLen {
			return true
		}
	}
	return false
}

// isValidRequirementScope reports whether scope is a recognized scope value. An
// empty scope is allowed (it defaults during resolution).
func isValidRequirementScope(scope string) bool {
	switch scope {
	case "", RequirementScopeOrg, RequirementScopeUser, RequirementScopePerCall:
		return true
	default:
		return false
	}
}

// Validate checks the requirements block shape: non-empty capabilities/refs,
// capability and ref uniqueness, and a valid scope enum on every entry — and,
// for resources, a non-empty kind in ResourceKindPattern's shape, a valid
// access enum, no coordinate ("://") in ref or kind, and a Binding only where
// ResourceBinding allows one; and the environment
// block (EnvironmentRequirement.Validate). A nil Requirements is valid (the
// block is optional). Whether an environment is allowed on the document's TYPE
// is Spec.Validate's call — a prompt refuses it.
func (r *SpecRequirements) Validate() error {
	if r == nil {
		return nil
	}
	if len(r.MCP) > MaxRequirementEntries || len(r.Credentials) > MaxRequirementEntries ||
		len(r.Resources) > MaxRequirementEntries {
		return NewSpecValidationError(ErrMsgRequirementTooManyEntries, "")
	}

	seenCapabilities := make(map[string]struct{}, len(r.MCP))
	for _, m := range r.MCP {
		if m.Capability == "" {
			return NewSpecValidationError(ErrMsgRequirementCapabilityEmpty, "")
		}
		if requirementFieldTooLong(m.Capability, m.CredentialRef) {
			return NewSpecValidationError(ErrMsgRequirementFieldTooLong, m.Capability)
		}
		if _, dup := seenCapabilities[m.Capability]; dup {
			return NewSpecValidationError(ErrMsgRequirementCapabilityDup, m.Capability)
		}
		seenCapabilities[m.Capability] = struct{}{}
		if !isValidRequirementScope(m.Scope) {
			return NewSpecValidationError(ErrMsgRequirementScopeInvalid, m.Capability)
		}
	}

	seenRefs := make(map[string]struct{}, len(r.Credentials))
	for _, c := range r.Credentials {
		if c.Ref == "" {
			return NewSpecValidationError(ErrMsgRequirementCredRefEmpty, "")
		}
		if requirementFieldTooLong(c.Ref, c.Provider) {
			return NewSpecValidationError(ErrMsgRequirementFieldTooLong, c.Ref)
		}
		if _, dup := seenRefs[c.Ref]; dup {
			return NewSpecValidationError(ErrMsgRequirementCredRefDup, c.Ref)
		}
		seenRefs[c.Ref] = struct{}{}
		if !isValidRequirementScope(c.Scope) {
			return NewSpecValidationError(ErrMsgRequirementScopeInvalid, c.Ref)
		}
	}

	if err := r.validateResources(); err != nil {
		return err
	}
	if err := r.validateResourceModeVocabulary(); err != nil {
		return err
	}
	return r.Environment.Validate()
}

// validateResources checks the resources list. The whitespace policy is the
// other lists': values are compared VERBATIM — never trimmed — because every
// consumer keys bindings on the exact string, and a validator that trimmed
// would bless a ref no binding lookup can find.
func (r *SpecRequirements) validateResources() error {
	seen := make(map[string]struct{}, len(r.Resources))
	for _, res := range r.Resources {
		if res.Ref == "" {
			return NewSpecValidationError(ErrMsgRequirementResourceRefEmpty, "")
		}
		if res.Kind == "" {
			return NewSpecValidationError(ErrMsgRequirementResourceKindEmpty, res.Ref)
		}
		if requirementFieldTooLong(res.Ref, res.Kind, res.Purpose) {
			return NewSpecValidationError(ErrMsgRequirementFieldTooLong, res.Ref)
		}
		// Before the kind pattern, so a coordinate pasted into kind gets the
		// sentence that says where it belongs rather than a shape complaint.
		if strings.Contains(res.Ref, requirementCoordinateMarker) {
			return NewSpecValidationError(ErrMsgRequirementResourceCoordinate, resourceFieldRef+"="+res.Ref)
		}
		if strings.Contains(res.Kind, requirementCoordinateMarker) {
			return NewSpecValidationError(ErrMsgRequirementResourceCoordinate, resourceFieldKind+"="+res.Kind)
		}
		if !resourceKindRegex.MatchString(res.Kind) {
			return NewSpecValidationError(ErrMsgRequirementResourceKindForm, res.Ref)
		}
		if _, dup := seen[res.Ref]; dup {
			return NewSpecValidationError(ErrMsgRequirementResourceRefDup, res.Ref)
		}
		seen[res.Ref] = struct{}{}
		if !isValidResourceAccess(res.Access) {
			return NewSpecValidationError(ErrMsgRequirementResourceAccess, res.Ref)
		}
		if !isValidRequirementScope(res.Scope) {
			return NewSpecValidationError(ErrMsgRequirementScopeInvalid, res.Ref)
		}
		if res.Binding != nil {
			if err := res.Binding.validate(res); err != nil {
				return err
			}
		}
		if err := validateResourceTools(res); err != nil {
			return err
		}
	}
	return nil
}

// Clone returns a deep copy of the SpecRequirements block. copy() is a true deep
// copy for MCP and credentials because MCPRequirement and CredentialRequirement
// are all-scalar value types; ResourceRequirement carries a *ResourceBinding
// since v0.45.0 and a Tools slice since v0.47.0, so resources are copied per element (cloneResources).
// Environment carries a slice and has its own Clone.
func (r *SpecRequirements) Clone() *SpecRequirements {
	if r == nil {
		return nil
	}
	clone := &SpecRequirements{}
	if r.MCP != nil {
		clone.MCP = make([]MCPRequirement, len(r.MCP))
		copy(clone.MCP, r.MCP)
	}
	if r.Credentials != nil {
		clone.Credentials = make([]CredentialRequirement, len(r.Credentials))
		copy(clone.Credentials, r.Credentials)
	}
	clone.Resources = cloneResources(r.Resources)
	clone.Environment = r.Environment.Clone()
	if r.ResourceModes != nil {
		clone.ResourceModes = make(map[string]ResourceMode, len(r.ResourceModes))
		for k, v := range r.ResourceModes {
			clone.ResourceModes[k] = v
		}
	}
	return clone
}

// cloneResources deep-copies a resources list (nil stays nil, empty stays empty).
func cloneResources(res []ResourceRequirement) []ResourceRequirement {
	if res == nil {
		return nil
	}
	out := make([]ResourceRequirement, len(res))
	for i, r := range res {
		r.Binding = r.Binding.Clone()
		if r.Tools != nil {
			r.Tools = append(make([]string, 0, len(r.Tools)), r.Tools...)
		}
		out[i] = r
	}
	return out
}

// ValidateRequirements validates the spec's requirements block (shape, ref
// uniqueness, scope enum). It is safe to call on a nil spec or a spec without a
// requirements block.
func (s *Spec) ValidateRequirements() error {
	if s == nil {
		return nil
	}
	return s.Requirements.Validate()
}
