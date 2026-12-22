package exons

import "regexp"

// DefaultsConfig names what a consumer uses with this agent when a request names nothing itself.
//
// DECLARATION-ONLY, and a statement by the author, never a permission: a consumer resolves the reference
// for the person of the run and checks that this person may read it. v0.48.0 (vAudience/aigentverse#670,
// go-exons#24).
//
// ⚠ WHERE THE RULES LIVE. The shape and the agents-only rule are ValidateDefaults', which Spec.ValidateStrict
// (the writer's gate) runs; never Parse or Spec.Validate. Before v0.48.0 a `defaults:` block landed inertly in
// Spec.Extensions, and a reader must not lose a stored document on a library bump (MediaConfig's reasoning).
type DefaultsConfig struct {
	// Mosaic is the default mosaic as one full `@org/name`. It carries no version: like every unpinned
	// reference it follows the mosaic's current version.
	Mosaic string `yaml:"mosaic,omitempty" json:"mosaic,omitempty"`

	// Unknown holds every other key of the block, so an export of a stored document loses nothing. A writer is
	// refused (ValidateDefaults): the block is closed, as the schema says.
	Unknown map[string]any `yaml:",inline" json:"-"`
}

// MaxDefaultMosaicLen bounds defaults.mosaic. The pattern admits ASCII only, so characters and bytes agree.
const MaxDefaultMosaicLen = 256

// DefaultMosaicPattern is the shape of defaults.mosaic: `@org/name` in printable ASCII with no space, no second `@`
// (a version suffix) and no second `/`. The slug alphabet itself is the registry's (go-exons#1). ⚠ The classes are
// spelled as ranges, never `\s`: schema/exons.schema.json states the same pattern and a JavaScript validator's `\s`
// covers characters Go's does not, so one side would accept what the other refuses.
const DefaultMosaicPattern = `^@[!-.0-?A-~]+/[!-.0-?A-~]+$`

var defaultMosaicRegex = regexp.MustCompile(DefaultMosaicPattern)

// Clone creates a copy of the DefaultsConfig.
func (d *DefaultsConfig) Clone() *DefaultsConfig {
	if d == nil {
		return nil
	}
	c := &DefaultsConfig{Mosaic: d.Mosaic}
	if d.Unknown != nil {
		c.Unknown = deepCopyMap(d.Unknown)
	}
	return c
}

// DefaultMosaic returns the declared default mosaic, or "" when the document declares none.
func (s *Spec) DefaultMosaic() string {
	if s == nil || s.Defaults == nil {
		return ""
	}
	return s.Defaults.Mosaic
}

// ValidateDefaults refuses a `defaults:` block on anything but an agent, and one that does not name a mosaic
// as `@org/name`. An empty block is refused rather than read as "no default": absent is how a document says that.
func (s *Spec) ValidateDefaults() error {
	if s == nil || s.Defaults == nil {
		return nil
	}
	if s.EffectiveType() != DocumentTypeAgent {
		return NewSpecValidationError(ErrMsgDefaultsAgentOnly, s.Name)
	}
	if len(s.Defaults.Unknown) > 0 {
		return NewSpecValidationError(ErrMsgDefaultsUnknownKey, s.Name)
	}
	m := s.Defaults.Mosaic
	if len(m) > MaxDefaultMosaicLen || !defaultMosaicRegex.MatchString(m) {
		return NewSpecValidationError(ErrMsgDefaultMosaicInvalid, s.Name)
	}
	return nil
}
