package schema_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	exons "github.com/itsatony/go-exons"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"gopkg.in/yaml.v3"
)

// agreementSchemaURL is the resource name the compiled schema is registered under.
// It is a label for the compiler, never fetched.
const agreementSchemaURL = "https://github.com/itsatony/go-exons/schema/exons.schema.json"

// Divergence reasons. A corpus row whose two verdicts differ must name one of these,
// so the set of ways the instruments may disagree is CLOSED and reviewed here rather
// than grown one row at a time.
const (
	// parserOnlyUniqueness: JSON Schema's uniqueItems compares whole items, so "ref
	// is unique within the list" is expressible only in Go.
	parserOnlyUniqueness = "parser-only: uniqueness of a key within a requirements list"
	// parserOnlyInputOrder: input_order must name declared inputs — a cross-field rule.
	parserOnlyInputOrder = "parser-only: input_order names only declared inputs"
	// schemaStricterClosed: every $def is additionalProperties:false while yaml.v3
	// ignores an unknown nested key.
	schemaStricterClosed = "schema-stricter: nested objects are closed, the parser ignores unknown keys"
	// schemaStricterType: the schema requires type; the parser defaults it to skill.
	schemaStricterType = "schema-stricter: type is required, the parser defaults it to skill"
	// schemaStricterNull: yaml.v3 decodes an explicit null into the zero value — a
	// nil pointer, a nil slice, an empty string — or drops a null list entry, while
	// the schema's object/array/string types refuse null outright. So a prohibited
	// block written as `constraints: ~` is ABSENT to the parser and present to the
	// schema.
	schemaStricterNull = "schema-stricter: an explicit null the parser decodes to the zero value"
	// schemaStricterScalar: yaml.v3 decodes a non-string scalar into a string field
	// (`ref: 42` → "42", `kind: true` → "true"); the schema's type: string refuses it.
	schemaStricterScalar = "schema-stricter: a non-string scalar the parser coerces into a string"
	// parserOnlyResourceModes: a resource_modes value is checked against the
	// resources entries of the same kind — a cross-field rule over a map key and a
	// list's item field, which JSON Schema cannot express (v0.40.0).
	parserOnlyResourceModes = "parser-only: resource_modes agrees with the resources entries of its kind"
	// schemaStricterToolLists: the schema states the allow-list rules (non-empty, unique, ≤512)
	// that a WRITER enforces with Spec.ValidateStrict; Parse stays tolerant so a stored document
	// carrying a duplicate still loads (v0.40.0 review H3).
	schemaStricterToolLists = "schema-stricter: tool allow-lists are checked by ValidateStrict, not Parse"
	// schemaStricterEngineRefs: a present media.* / realtime / speech block must name a non-blank
	// provider and model. The schema states it; Spec.ValidateStrict enforces it for writers;
	// Parse does not, because before v0.42.0 these blocks were inert Extensions and a
	// stored half-filled one must still load (go-exons#20); speech joined in v0.43.0
	// (unchecked since v0.27.0, so the same reasoning holds).
	schemaStricterEngineRefs = "schema-stricter: media/realtime/speech provider+model are checked by ValidateStrict, not Parse"
	// schemaStricterFallbacks: an execution.fallbacks entry must name a non-blank provider and model, and the
	// list holds at most 8 — stated by the schema, checked in Go by ValidateStrict only (v0.46.1, aigentverse#580).
	schemaStricterFallbacks = "schema-stricter: execution.fallbacks entries and length are checked by ValidateStrict, not Parse"
	// schemaStricterDefaults: defaults: is agents-only and names one full @org/name, and memory.enabled is false
	// only — stated by the schema, checked in Go by ValidateStrict only (v0.48.0, aigentverse#670, go-exons#24).
	schemaStricterDefaults = "schema-stricter: defaults and memory.enabled are checked by ValidateStrict, not Parse"
)

// divergenceDirection is which instrument is the stricter one for a reason.
type divergenceDirection int

const (
	// parserStricter: the schema accepts and the parser refuses — aigentverse#72's
	// direction, admitted only for a rule JSON Schema cannot express.
	parserStricter divergenceDirection = iota + 1
	// schemaStricter: the schema refuses what the parser accepts.
	schemaStricter
)

// divergenceVocabulary is the CLOSED set of reasons a row may give, each with the
// only direction it may explain. A reason not in this map is refused, so a new way
// for the instruments to disagree has to be declared here, next to its argument.
var divergenceVocabulary = map[string]divergenceDirection{
	parserOnlyUniqueness:     parserStricter,
	parserOnlyInputOrder:     parserStricter,
	parserOnlyResourceModes:  parserStricter,
	schemaStricterClosed:     schemaStricter,
	schemaStricterType:       schemaStricter,
	schemaStricterNull:       schemaStricter,
	schemaStricterScalar:     schemaStricter,
	schemaStricterToolLists:  schemaStricter,
	schemaStricterEngineRefs: schemaStricter,
	schemaStricterFallbacks:  schemaStricter,
	schemaStricterDefaults:   schemaStricter,
}

// Corpus floors. The corpus is hand-listed, so its size is the thing a careless
// edit shrinks; each floor is the count at v0.48.0 (raised with the defaults rows; v0.47.0 with the resource tools rows; v0.46.1 with the execution.fallbacks rows; v0.45.0 with the resource binding rows; v0.44.0 with the bare-string option rows; v0.43.0 with the speech rows; v0.42.0 with the media/realtime rows; v0.40.0 raised from v0.33.0's with the resource_modes and allow-list rows; v0.33.0 raised v0.31.0's with the
// requirements.environment rows) and is lowered only with a reason. Every declared reason must also be exercised by at least one row
// (TestSchemaAndParserAgree's reverse axis), or the vocabulary holds dead entries.
const (
	agreementCorpusFloor         = 167
	agreementAgreeRowsFloor      = 116
	agreementParserStricterFloor = 5
	agreementSchemaStricterFloor = 46
)

// agreementCase is one document and the verdict EACH instrument must return for it.
type agreementCase struct {
	name        string
	frontmatter string
	wantSchema  bool // true = the schema accepts
	wantParser  bool // true = exons.Parse accepts
	// divergence names why the two verdicts differ; empty iff they agree.
	divergence string
}

// agreementHead is the minimal valid identity every row builds on unless it is
// testing identity itself.
const agreementHead = "name: doc\ndescription: a document\n"

func agree(name, fm string, accept bool) agreementCase {
	return agreementCase{name: name, frontmatter: fm, wantSchema: accept, wantParser: accept}
}

func diverge(name, fm string, schemaAccepts, parserAccepts bool, reason string) agreementCase {
	return agreementCase{name: name, frontmatter: fm, wantSchema: schemaAccepts, wantParser: parserAccepts, divergence: reason}
}

func agent(extra string) string { return agreementHead + "type: agent\n" + extra }

// toolNames is n distinct tool names as a flow-list body: "t0, t1, …".
func toolNames(n int) string {
	names := make([]string, n)
	for i := range names {
		names[i] = "t" + strconv.Itoa(i)
	}
	return strings.Join(names, ", ")
}
func prompt(extra string) string { return agreementHead + "type: prompt\n" + extra }
func skill(extra string) string  { return agreementHead + "type: skill\n" + extra }

func agreementCorpus() []agreementCase {
	umlauts := func(n int) string { return strings.Repeat("ä", n) }
	return []agreementCase{
		// --- identity: aigentverse#72's headline — the schema accepted what Parse refused.
		agree("minimal agent", agent(""), true),
		agree("description missing", "name: doc\ntype: agent\n", false),
		agree("description empty", "name: doc\ndescription: \"\"\ntype: agent\n", false),
		// 1024 umlauts are 2048 bytes: under the old byte cap the parser refused a
		// description the schema's character maxLength accepted.
		agree("description 1024 non-ASCII characters", "name: doc\ndescription: "+umlauts(1024)+"\ntype: agent\n", true),
		agree("description 1025 non-ASCII characters", "name: doc\ndescription: "+umlauts(1025)+"\ntype: agent\n", false),
		diverge("type missing", agreementHead, false, true, schemaStricterType),
		// display_name (v0.38.0): optional, counted in characters like description.
		agree("display_name 80 non-ASCII characters", agent("display_name: "+umlauts(80)+"\n"), true),
		agree("display_name 81 non-ASCII characters", agent("display_name: "+umlauts(81)+"\n"), false),
		agree("display_name with spaces and capitals", agent("display_name: Churn Analyst (DACH)\n"), true),

		// --- requirements: undeclared in the schema before v0.31.0, so ANY value passed it.
		agree("requirements with every field", agent(`requirements:
  mcp:
    - capability: dns-management
      credential_ref: cloudflare-api
      scope: org
  credentials:
    - ref: slack-bot
      provider: slack
      scope: user
  resources:
    - ref: product-docs
      kind: corpus
      access: write
      scope: per_call
      purpose: answers are grounded in the product documentation
`), true),
		agree("requirements empty mapping", agent("requirements: {}\n"), true),
		agree("mcp capability missing", agent("requirements:\n  mcp:\n    - scope: org\n"), false),
		agree("mcp scope out of vocabulary", agent("requirements:\n  mcp:\n    - capability: x\n      scope: global\n"), false),
		agree("credential ref empty", agent("requirements:\n  credentials:\n    - ref: \"\"\n"), false),
		agree("credential scope out of vocabulary", agent("requirements:\n  credentials:\n    - ref: r\n      scope: team\n"), false),
		agree("mcp capability 512 non-ASCII characters", agent("requirements:\n  mcp:\n    - capability: "+umlauts(512)+"\n"), true),
		agree("mcp capability 513 non-ASCII characters", agent("requirements:\n  mcp:\n    - capability: "+umlauts(513)+"\n"), false),
		diverge("mcp capability duplicated", agent("requirements:\n  mcp:\n    - capability: a\n    - capability: a\n"), true, false, parserOnlyUniqueness),
		diverge("credential entry with an unknown key", agent("requirements:\n  credentials:\n    - ref: r\n      credential_ref: r\n"), false, true, schemaStricterClosed),
		diverge("requirements unknown list", agent("requirements:\n  datasets:\n    - ref: r\n"), false, true, schemaStricterClosed),

		// --- tool allow-lists (go-exons#3). The schema's MCPServer did not declare
		// `transport` or `tools` under additionalProperties:false, so it refused the
		// very narrowing go-vaibstract now enforces, while Parse accepted it.
		agree("tools allow populated", agent("tools:\n  allow: [a]\n"), true),
		agree("tools allow EMPTY (no tools)", agent("tools:\n  allow: []\n"), true),
		agree("mcp server with transport and tools", agent("tools:\n  mcp_servers:\n    - name: s\n      url: https://mcp.example.com/mcp\n      transport: sse\n      tools: [search]\n"), true),
		agree("mcp server tools EMPTY (none)", agent("tools:\n  mcp_servers:\n    - name: s\n      url: https://mcp.example.com/mcp\n      tools: []\n"), true),
		// v0.40.0: the schema states the writer's rules (non-empty, unique, ≤ MaxToolAllowEntries);
		// Parse does not enforce them, Spec.ValidateStrict does.
		diverge("tools allow duplicated", agent("tools:\n  allow: [a, a]\n"), false, true, schemaStricterToolLists),
		diverge("tools allow empty entry", agent("tools:\n  allow: [a, \"\"]\n"), false, true, schemaStricterToolLists),
		agree("tools allow 512 entries", agent("tools:\n  allow: ["+toolNames(512)+"]\n"), true),
		diverge("tools allow 513 entries", agent("tools:\n  allow: ["+toolNames(513)+"]\n"), false, true, schemaStricterToolLists),
		agree("tools allow on a prompt", prompt("tools:\n  allow: [a]\n"), true),
		diverge("mcp server tools duplicated", agent("tools:\n  mcp_servers:\n    - name: s\n      url: https://mcp.example.com/mcp\n      tools: [x, x]\n"), false, true, schemaStricterToolLists),
		diverge("mcp server tools empty entry", agent("tools:\n  mcp_servers:\n    - name: s\n      url: https://mcp.example.com/mcp\n      tools: [\"\"]\n"), false, true, schemaStricterToolLists),

		// --- execution.fallbacks, the ordered model preference (v0.46.1, aigentverse#580).
		agree("execution fallbacks", agent("execution:\n  provider: bedrock\n  model: eu.anthropic.claude-haiku-5-5\n  fallbacks:\n    - {provider: vllm, model: qwen36-nvfp4}\n    - {provider: vllm, model: Qwen3.5-35B-A3B-FP8}\n"), true),
		agree("execution fallbacks empty list", agent("execution:\n  model: m\n  fallbacks: []\n"), true),
		agree("execution fallbacks not a list", agent("execution:\n  model: m\n  fallbacks: vllm\n"), false),
		agree("execution fallbacks without a primary (a writer rule only)", agent("execution:\n  fallbacks:\n    - {provider: vllm, model: q}\n"), true),
		agree("execution fallbacks duplicate (a writer rule only)", agent("execution:\n  provider: vllm\n  model: q\n  fallbacks:\n    - {provider: vllm, model: q}\n"), true),
		diverge("execution fallback without model", agent("execution:\n  model: m\n  fallbacks:\n    - {provider: vllm}\n"), false, true, schemaStricterFallbacks),
		diverge("execution fallback blank provider", agent("execution:\n  model: m\n  fallbacks:\n    - {provider: \" \", model: q}\n"), false, true, schemaStricterFallbacks),
		diverge("execution fallbacks over eight", agent("execution:\n  model: m\n  fallbacks:\n"+strings.Repeat("    - {provider: p, model: q}\n", 9)), false, true, schemaStricterFallbacks),
		diverge("execution fallback unknown key", agent("execution:\n  model: m\n  fallbacks:\n    - {provider: vllm, model: q, weight: 2}\n"), false, true, schemaStricterClosed),
		// --- defaults.mosaic and memory.enabled (v0.48.0, aigentverse#670, go-exons#24).
		agree("defaults mosaic", agent("defaults: {mosaic: \"@acme/notes\"}\n"), true),
		agree("defaults not a mapping", agent("defaults: \"@acme/notes\"\n"), false),
		agree("memory enabled false", agent("memory: {enabled: false}\n"), true),
		diverge("defaults empty mapping", agent("defaults: {}\n"), false, true, schemaStricterDefaults),
		diverge("defaults mosaic bare name", agent("defaults: {mosaic: notes}\n"), false, true, schemaStricterDefaults),
		diverge("defaults mosaic with a version", agent("defaults: {mosaic: \"@acme/notes@1.0.0\"}\n"), false, true, schemaStricterDefaults),
		diverge("defaults on a skill", skill("defaults: {mosaic: \"@acme/notes\"}\n"), false, true, schemaStricterDefaults),
		diverge("defaults on a prompt", prompt("defaults: {mosaic: \"@acme/notes\"}\n"), false, true, schemaStricterDefaults),
		diverge("defaults unknown key", agent("defaults: {mosaic: \"@acme/notes\", tone: x}\n"), false, true, schemaStricterClosed),
		diverge("memory enabled true", agent("memory: {enabled: true}\n"), false, true, schemaStricterDefaults),

		// --- media / realtime engine defaults (v0.42.0, go-exons#20).
		agree("media all three sub-blocks", agent("media:\n  image: {provider: openai, model: gpt-image-2}\n  video: {provider: google, model: veo-3}\n  audio: {provider: elevenlabs, model: music-v1, voice: rachel}\n"), true),
		agree("media empty mapping", agent("media: {}\n"), true),
		agree("realtime with voice", agent("realtime: {provider: openai, model: gpt-realtime-2.1, voice: marin}\n"), true),
		agree("realtime without voice", agent("realtime: {provider: openai, model: gpt-realtime-2.1}\n"), true),
		agree("media on a prompt", prompt("media:\n  image: {provider: openai, model: gpt-image-2}\n"), true),
		agree("media not a mapping", agent("media: openai\n"), false),
		agree("realtime not a mapping", agent("realtime: [openai]\n"), false),
		diverge("media image without model", agent("media:\n  image: {provider: openai}\n"), false, true, schemaStricterEngineRefs),
		diverge("media video blank provider", agent("media:\n  video: {provider: \" \", model: veo-3}\n"), false, true, schemaStricterEngineRefs),
		diverge("realtime without provider", agent("realtime: {model: gpt-realtime-2.1, voice: marin}\n"), false, true, schemaStricterEngineRefs),
		diverge("media unknown sub-block", agent("media:\n  hologram: {provider: x, model: y}\n"), false, true, schemaStricterClosed),
		diverge("realtime unknown key", agent("realtime: {provider: openai, model: gpt-realtime-2.1, pitch: 3}\n"), false, true, schemaStricterClosed),

		// --- speech engine rule (v0.43.0, vAudience/atlas#849): same rule as realtime.
		agree("speech provider model voice", agent("speech: {provider: openai, model: gpt-4o-mini-tts, voice: sage}\n"), true),
		agree("speech without voice", agent("speech: {provider: openai, model: gpt-4o-mini-tts}\n"), true),
		diverge("speech only a voice", agent("speech: {voice: sage}\n"), false, true, schemaStricterEngineRefs),
		diverge("speech blank model", agent("speech: {provider: openai, model: \" \"}\n"), false, true, schemaStricterEngineRefs),

		// --- requirements.resource_modes (v0.40.0, vAudience/atlas#803).
		agree("resource_modes none for a kind with no entries", agent("requirements:\n  resource_modes:\n    corpus: none\n"), true),
		agree("resource_modes all for a kind with no entries", skill("requirements:\n  resource_modes:\n    mcp_server: all\n"), true),
		agree("resource_modes listed with an entry of the kind", agent("requirements:\n  resources:\n    - ref: docs\n      kind: corpus\n  resource_modes:\n    corpus: listed\n"), true),
		agree("resource_modes none beside entries of ANOTHER kind", agent("requirements:\n  resources:\n    - ref: docs\n      kind: corpus\n  resource_modes:\n    mcp_server: none\n"), true),
		agree("resource_modes value out of vocabulary", agent("requirements:\n  resource_modes:\n    corpus: some\n"), false),
		agree("resource_modes value empty", agent("requirements:\n  resource_modes:\n    corpus: \"\"\n"), false),
		agree("resource_modes kind uppercase", agent("requirements:\n  resource_modes:\n    Corpus: none\n"), false),
		agree("resource_modes kind is a coordinate", agent("requirements:\n  resource_modes:\n    \"s3://x\": none\n"), false),
		agree("resource_modes on a prompt", prompt("requirements:\n  resource_modes:\n    corpus: none\n"), false),
		agree("resource_modes empty mapping on a prompt", prompt("requirements:\n  resource_modes: {}\n"), false),
		diverge("resource_modes none beside entries of the kind", agent("requirements:\n  resources:\n    - ref: docs\n      kind: corpus\n  resource_modes:\n    corpus: none\n"), true, false, parserOnlyResourceModes),
		agree("resource_modes all beside entries of the kind", agent("requirements:\n  resources:\n    - ref: docs\n      kind: corpus\n  resource_modes:\n    corpus: all\n"), true),
		diverge("resource_modes listed with no entry of the kind", agent("requirements:\n  resource_modes:\n    corpus: listed\n"), true, false, parserOnlyResourceModes),
		diverge("resource_modes null on a prompt", prompt("requirements:\n  resource_modes: ~\n"), false, true, schemaStricterNull),

		// --- requirements.resources (aigentverse#80).
		agree("resource minimal", agent("requirements:\n  resources:\n    - ref: product-docs\n      kind: corpus\n"), true),
		agree("resource kind with every token character", agent("requirements:\n  resources:\n    - ref: r\n      kind: vai.corpus_v2-beta\n"), true),
		agree("resource access read", agent("requirements:\n  resources:\n    - ref: r\n      kind: folder\n      access: read\n"), true),
		agree("resource ref missing", agent("requirements:\n  resources:\n    - kind: corpus\n"), false),
		agree("resource kind missing", agent("requirements:\n  resources:\n    - ref: r\n"), false),
		agree("resource kind uppercase", agent("requirements:\n  resources:\n    - ref: r\n      kind: Corpus\n"), false),
		agree("resource kind leading digit", agent("requirements:\n  resources:\n    - ref: r\n      kind: 2corpus\n"), false),
		agree("resource ref is a coordinate", agent("requirements:\n  resources:\n    - ref: s3://tenant-42/docs\n      kind: corpus\n"), false),
		agree("resource kind is a coordinate", agent("requirements:\n  resources:\n    - ref: r\n      kind: s3://corpus\n"), false),
		agree("resource access out of vocabulary", agent("requirements:\n  resources:\n    - ref: r\n      kind: corpus\n      access: admin\n"), false),
		agree("resource scope out of vocabulary", agent("requirements:\n  resources:\n    - ref: r\n      kind: corpus\n      scope: team\n"), false),
		agree("resource ref 512 non-ASCII characters", agent("requirements:\n  resources:\n    - ref: "+umlauts(512)+"\n      kind: corpus\n"), true),
		agree("resource ref 513 non-ASCII characters", agent("requirements:\n  resources:\n    - ref: "+umlauts(513)+"\n      kind: corpus\n"), false),
		agree("resource purpose 513 characters", agent("requirements:\n  resources:\n    - ref: r\n      kind: corpus\n      purpose: "+strings.Repeat("p", 513)+"\n"), false),
		diverge("resource ref duplicated", agent("requirements:\n  resources:\n    - ref: r\n      kind: corpus\n    - ref: r\n      kind: folder\n"), true, false, parserOnlyUniqueness),
		diverge("resource entry with an unknown key", agent("requirements:\n  resources:\n    - ref: r\n      kind: corpus\n      uri: x\n"), false, true, schemaStricterClosed),

		// --- requirements.resources[].binding (v0.45.0, vAudience/aigentverse#549).
		agree("binding on a corpus", agent("requirements:\n  resources:\n    - ref: r\n      kind: corpus\n      binding:\n        coordinate: corpus_8kQw2\n        label: Wissensbasis\n"), true),
		agree("binding at scope org", agent("requirements:\n  resources:\n    - ref: r\n      kind: corpus\n      scope: org\n      binding:\n        coordinate: corpus_x\n"), true),
		agree("binding on a folder", agent("requirements:\n  resources:\n    - ref: r\n      kind: folder\n      binding:\n        coordinate: f1\n"), false),
		agree("binding at scope user", agent("requirements:\n  resources:\n    - ref: r\n      kind: corpus\n      scope: user\n      binding:\n        coordinate: corpus_x\n"), false),
		agree("binding coordinate missing", agent("requirements:\n  resources:\n    - ref: r\n      kind: corpus\n      binding:\n        label: x\n"), false),
		agree("binding coordinate with a space", agent("requirements:\n  resources:\n    - ref: r\n      kind: corpus\n      binding:\n        coordinate: \"corpus x\"\n"), false),
		agree("binding coordinate non-ASCII", agent("requirements:\n  resources:\n    - ref: r\n      kind: corpus\n      binding:\n        coordinate: corpus_ä\n"), false),
		agree("binding coordinate is a URL", agent("requirements:\n  resources:\n    - ref: r\n      kind: corpus\n      binding:\n        coordinate: https://kb/x\n"), false),
		// --- requirements.resources[].tools (v0.47.0, vAudience/aigentverse#625).
		agree("tools on an mcp_server", agent("requirements:\n  resources:\n    - ref: c\n      kind: mcp_server\n      tools: [outlook_send_mail]\n"), true),
		agree("tools on a corpus", agent("requirements:\n  resources:\n    - ref: r\n      kind: corpus\n      tools: [search]\n"), false),
		agree("tools empty list", agent("requirements:\n  resources:\n    - ref: c\n      kind: mcp_server\n      tools: []\n"), false),
		agree("tools repeated entry", agent("requirements:\n  resources:\n    - ref: c\n      kind: mcp_server\n      tools: [a, a]\n"), false),
		agree("tools empty entry", agent("requirements:\n  resources:\n    - ref: c\n      kind: mcp_server\n      tools: [\"\"]\n"), false),
		agree("binding coordinate 256 characters", agent("requirements:\n  resources:\n    - ref: r\n      kind: corpus\n      binding:\n        coordinate: "+strings.Repeat("c", 256)+"\n"), true),
		agree("binding coordinate 257 characters", agent("requirements:\n  resources:\n    - ref: r\n      kind: corpus\n      binding:\n        coordinate: "+strings.Repeat("c", 257)+"\n"), false),
		agree("binding label with a newline", agent("requirements:\n  resources:\n    - ref: r\n      kind: corpus\n      binding:\n        coordinate: corpus_x\n        label: \"a\\nb\"\n"), false),
		diverge("binding null on a folder", agent("requirements:\n  resources:\n    - ref: r\n      kind: folder\n      binding: ~\n"), false, true, schemaStricterNull),
		diverge("binding with an unknown key", agent("requirements:\n  resources:\n    - ref: r\n      kind: corpus\n      binding:\n        coordinate: corpus_x\n        url: y\n"), false, true, schemaStricterClosed),

		// --- the type-specific prohibitions, each with the AGENT control that proves
		// the prohibition is about the type and not about the block.
		agree("agent carries every prohibited-elsewhere block", agent(`skills:
  - slug: helper
tools:
  functions:
    - name: f
      description: a function
constraints:
  behavioral: [be careful]
memory:
  scope: mem
dispatch:
  trigger_keywords: [dns]
registry:
  namespace: reg
`), true),
		agree("prompt with skills", prompt("skills:\n  - slug: helper\n"), false),
		agree("prompt with an empty skills list", prompt("skills: []\n"), true),
		agree("prompt with tool functions", prompt("tools:\n  functions:\n    - name: f\n      description: a function\n"), false),
		agree("prompt with an empty tool functions list", prompt("tools:\n  functions: []\n"), true),
		agree("prompt with constraints", prompt("constraints:\n  behavioral: [be careful]\n"), false),
		agree("prompt with memory", prompt("memory:\n  scope: mem\n"), false),
		agree("prompt with dispatch", prompt("dispatch:\n  trigger_keywords: [dns]\n"), false),
		agree("prompt with registry", prompt("registry:\n  namespace: reg\n"), false),
		agree("skill with skills", skill("skills:\n  - slug: helper\n"), false),
		agree("skill with dispatch", skill("dispatch:\n  trigger_keywords: [dns]\n"), false),
		agree("skill with memory and registry", skill("memory:\n  scope: mem\nregistry:\n  namespace: reg\n"), true),

		// --- nulls and scalar coercion: the parser's zero-value decoding makes these
		// ABSENT or valid to it, while the schema's types refuse them.
		diverge("prompt with constraints null", prompt("constraints: ~\n"), false, true, schemaStricterNull),
		diverge("prompt with memory null", prompt("memory: ~\n"), false, true, schemaStricterNull),
		diverge("prompt with dispatch null", prompt("dispatch: ~\n"), false, true, schemaStricterNull),
		diverge("prompt with registry null", prompt("registry: ~\n"), false, true, schemaStricterNull),
		diverge("skill with dispatch null", skill("dispatch: ~\n"), false, true, schemaStricterNull),
		diverge("requirements null", agent("requirements: ~\n"), false, true, schemaStricterNull),
		diverge("resources null", agent("requirements:\n  resources: ~\n"), false, true, schemaStricterNull),
		diverge("resources null entry", agent("requirements:\n  resources:\n    - ~\n"), false, true, schemaStricterNull),
		diverge("resource scope null", agent("requirements:\n  resources:\n    - ref: r\n      kind: corpus\n      scope: ~\n"), false, true, schemaStricterNull),
		diverge("credential provider null", agent("requirements:\n  credentials:\n    - ref: r\n      provider: ~\n"), false, true, schemaStricterNull),
		diverge("resource ref is a number", agent("requirements:\n  resources:\n    - ref: 42\n      kind: corpus\n"), false, true, schemaStricterScalar),
		diverge("resource kind is a boolean", agent("requirements:\n  resources:\n    - ref: r\n      kind: true\n"), false, true, schemaStricterScalar),

		// --- requirements.environment (go-exons#4): valid on skill and agent, never on prompt.
		agree("environment every field on a skill", skill("requirements:\n  environment:\n    code_execution: required\n    packages: [python:openpyxl, node:@scope/pkg, go:golang.org/x/text, system:libreoffice]\n    network: none\n"), true),
		agree("environment on an agent", agent("requirements:\n  environment:\n    code_execution: optional\n    network: optional\n"), true),
		agree("environment empty mapping", skill("requirements:\n  environment: {}\n"), true),
		agree("environment on a prompt", prompt("requirements:\n  environment:\n    network: required\n"), false),
		agree("environment empty mapping on a prompt", prompt("requirements:\n  environment: {}\n"), false),
		agree("environment code_execution none", skill("requirements:\n  environment:\n    code_execution: none\n"), false),
		agree("environment code_execution is a boolean", skill("requirements:\n  environment:\n    code_execution: true\n"), false),
		agree("environment network out of vocabulary", skill("requirements:\n  environment:\n    network: offline\n"), false),
		agree("environment package unknown ecosystem", skill("requirements:\n  environment:\n    code_execution: required\n    packages: [pypi:openpyxl]\n"), false),
		agree("environment package version specifier", skill("requirements:\n  environment:\n    code_execution: required\n    packages: [\"python:openpyxl>=3.1\"]\n"), false),
		agree("environment package is a url", skill("requirements:\n  environment:\n    code_execution: required\n    packages: [\"python:https://x.example/p\"]\n"), false),
		agree("environment package duplicated", skill("requirements:\n  environment:\n    code_execution: required\n    packages: [python:a, python:a]\n"), false),
		agree("environment package 128 characters", skill("requirements:\n  environment:\n    code_execution: required\n    packages: [python:"+strings.Repeat("a", 121)+"]\n"), true),
		agree("environment package 129 characters", skill("requirements:\n  environment:\n    code_execution: required\n    packages: [python:"+strings.Repeat("a", 122)+"]\n"), false),
		agree("environment packages without code_execution", skill("requirements:\n  environment:\n    packages: [python:openpyxl]\n"), false),
		agree("environment packages with empty code_execution", skill("requirements:\n  environment:\n    code_execution: \"\"\n    packages: [python:openpyxl]\n"), false),
		agree("environment empty packages without code_execution", skill("requirements:\n  environment:\n    packages: []\n"), true),
		diverge("environment with an unknown key", skill("requirements:\n  environment:\n    image: python:3.12-slim\n"), false, true, schemaStricterClosed),
		diverge("environment null on a prompt", prompt("requirements:\n  environment: ~\n"), false, true, schemaStricterNull),

		// --- select options (v0.44.0, vAudience/aigentverse#258): a bare string is the value.
		agree("options as a flow list of strings", prompt("inputs:\n  ton:\n    type: select\n    options: [sachlich, locker, begeistert]\n"), true),
		agree("options as a block list of strings", prompt("inputs:\n  ton:\n    type: select\n    options:\n      - sachlich\n      - locker\n"), true),
		agree("options mixing strings and mappings", prompt("inputs:\n  ton:\n    type: select\n    options: [sachlich, {value: locker, label: Locker}]\n"), true),
		agree("associate_with as strings", prompt("inputs:\n  o:\n    type: associate\n    options: [region]\n    associate_with: [analyst, reviewer]\n"), true),
		agree("option as an empty string", prompt("inputs:\n  ton:\n    type: select\n    options: [a, \"\"]\n"), false),
		agree("option as a blank string", prompt("inputs:\n  ton:\n    type: select\n    options: [a, \"  \"]\n"), false),
		agree("option as a nested list", prompt("inputs:\n  ton:\n    type: select\n    options: [[a, b]]\n"), false),
		diverge("option as a number", prompt("inputs:\n  ton:\n    type: select\n    options: [1, 2]\n"), false, true, schemaStricterScalar),
		diverge("option as a null entry", prompt("inputs:\n  ton:\n    type: select\n    options: [a, ~]\n"), false, true, schemaStricterNull),

		// --- a parser-only cross-field rule, so the divergence vocabulary is exercised.
		diverge("input_order names an undeclared input", agent("inputs:\n  a:\n    type: string\ninput_order: [b]\n"), true, false, parserOnlyInputOrder),
	}
}

// compileAgreementSchema compiles the schema at path.
func compileAgreementSchema(t *testing.T, path string) *jsonschema.Schema {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read schema: %v", err)
	}
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("decode schema: %v", err)
	}
	c := jsonschema.NewCompiler()
	if err := c.AddResource(agreementSchemaURL, doc); err != nil {
		t.Fatalf("add schema resource: %v", err)
	}
	sch, err := c.Compile(agreementSchemaURL)
	if err != nil {
		t.Fatalf("compile schema: %v", err)
	}
	return sch
}

// schemaAccepts validates frontmatter YAML against the compiled schema, going
// through JSON exactly as an editor or CI validator does.
func schemaAccepts(t *testing.T, sch *jsonschema.Schema, frontmatter string) (bool, error) {
	t.Helper()
	var value any
	if err := yaml.Unmarshal([]byte(frontmatter), &value); err != nil {
		t.Fatalf("corpus frontmatter is not YAML: %v", err)
	}
	asJSON, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("corpus frontmatter is not JSON-representable: %v", err)
	}
	inst, err := jsonschema.UnmarshalJSON(bytes.NewReader(asJSON))
	if err != nil {
		t.Fatalf("re-decode instance: %v", err)
	}
	verr := sch.Validate(inst)
	return verr == nil, verr
}

// TestSchemaAndParserAgree is the durable fix for aigentverse#72: the published
// schema accepted documents exons.Parse refused (a missing description, a
// 1024-character non-ASCII description, and any requirements block at all), so an
// editor or a CI job showed green on a document every consumer would reject.
//
// Every corpus row states the verdict of BOTH instruments. Where they differ the
// row must name a reason from the closed divergence vocabulary above, and the
// only direction the #72 defect lives in — schema accepts, parser refuses — is
// admitted only for the parser-only rules JSON Schema cannot express.
//
// ⚠ It is the SCHEMA column that makes this a guard: removing `description` from
// the root's required list, or dropping the requirements $def, turns rows whose
// expected schema verdict is "refuse" into accepts, and the test goes red.
func TestSchemaAndParserAgree(t *testing.T) {
	sch := compileAgreementSchema(t, schemaPath(t))

	corpus := agreementCorpus()
	agreeing := 0
	used := make(map[string]int, len(divergenceVocabulary))
	perDirection := make(map[divergenceDirection]int, 2)
	for _, tc := range corpus {
		t.Run(tc.name, func(t *testing.T) {
			if err := checkDivergence(tc); err != "" {
				t.Fatal(err)
			}

			gotSchema, verr := schemaAccepts(t, sch, tc.frontmatter)
			if gotSchema != tc.wantSchema {
				t.Errorf("schema accepted=%v, want %v (%v)", gotSchema, tc.wantSchema, verr)
			}

			doc := "---\n" + tc.frontmatter + "---\nbody\n"
			_, perr := exons.Parse([]byte(doc))
			if gotParser := perr == nil; gotParser != tc.wantParser {
				t.Errorf("exons.Parse accepted=%v, want %v (%v)", gotParser, tc.wantParser, perr)
			}
		})
		if tc.divergence == "" {
			agreeing++
		} else {
			used[tc.divergence]++
			perDirection[divergenceVocabulary[tc.divergence]]++
		}
	}

	// Anti-vacuity: floors on what was compared, never on what passed.
	if len(corpus) < agreementCorpusFloor {
		t.Errorf("corpus has %d rows, below the floor of %d — rows were deleted", len(corpus), agreementCorpusFloor)
	}
	if agreeing < agreementAgreeRowsFloor {
		t.Errorf("corpus has %d agreement rows, below the floor of %d", agreeing, agreementAgreeRowsFloor)
	}
	if perDirection[parserStricter] < agreementParserStricterFloor {
		t.Errorf("corpus has %d parser-stricter rows, below the floor of %d", perDirection[parserStricter], agreementParserStricterFloor)
	}
	if perDirection[schemaStricter] < agreementSchemaStricterFloor {
		t.Errorf("corpus has %d schema-stricter rows, below the floor of %d", perDirection[schemaStricter], agreementSchemaStricterFloor)
	}
	// Reverse axis: every declared reason is exercised, or it is a dead excuse.
	for reason := range divergenceVocabulary {
		if used[reason] == 0 {
			t.Errorf("divergence reason %q is declared but no corpus row exercises it", reason)
		}
	}
}

// checkDivergence returns why a row's divergence declaration is illegal, or "".
// The reason must be a MEMBER of the closed vocabulary — never merely shaped like
// one — and must explain the direction the row's two verdicts actually diverge in.
func checkDivergence(tc agreementCase) string {
	if tc.wantSchema == tc.wantParser {
		if tc.divergence != "" {
			return "row names a divergence reason but its two verdicts agree"
		}
		return ""
	}
	dir, declared := divergenceVocabulary[tc.divergence]
	if !declared {
		return "row diverges with an undeclared reason " + strconv.Quote(tc.divergence) + "; declare it in divergenceVocabulary"
	}
	want := schemaStricter
	if tc.wantSchema {
		want = parserStricter
	}
	if dir != want {
		return "reason " + strconv.Quote(tc.divergence) + " explains the other direction than this row diverges in"
	}
	return ""
}

// TestDivergenceCheckRefusesIllegalRows probes checkDivergence itself: a guard on
// the vocabulary that accepts anything is the defect it exists to prevent.
func TestDivergenceCheckRefusesIllegalRows(t *testing.T) {
	illegal := map[string]agreementCase{
		"undeclared reason, parser stricter": diverge("x", "", true, false, "parser-only: something nobody declared"),
		"undeclared reason, schema stricter": diverge("x", "", false, true, "schema-stricter: anything"),
		"empty reason on a divergence":       {wantSchema: false, wantParser: true},
		"declared reason, wrong direction":   diverge("x", "", true, false, schemaStricterClosed),
		"reason on an agreeing row":          {wantSchema: true, wantParser: true, divergence: parserOnlyUniqueness},
	}
	for name, tc := range illegal {
		if checkDivergence(tc) == "" {
			t.Errorf("%s: checkDivergence accepted an illegal row", name)
		}
	}
	for reason, dir := range divergenceVocabulary {
		tc := diverge("x", "", dir == parserStricter, dir == schemaStricter, reason)
		if msg := checkDivergence(tc); msg != "" {
			t.Errorf("declared reason %q refused in its own direction: %s", reason, msg)
		}
	}
}

// TestShippedReferenceDocumentPassesBothInstruments runs the one worked document
// the README points readers at through both instruments.
func TestShippedReferenceDocumentPassesBothInstruments(t *testing.T) {
	sch := compileAgreementSchema(t, schemaPath(t))
	raw, err := os.ReadFile(filepath.Join(filepath.Dir(schemaPath(t)), "..", "examples", "dns-specialist.exons"))
	if err != nil {
		t.Fatalf("read reference document: %v", err)
	}
	if _, err := exons.Parse(raw); err != nil {
		t.Fatalf("exons.Parse refused the reference document: %v", err)
	}
	parts := strings.SplitN(string(raw), "\n---\n", 2)
	if len(parts) != 2 {
		t.Fatal("reference document has no closing frontmatter delimiter")
	}
	frontmatter := strings.TrimPrefix(parts[0], "---\n") + "\n"
	if ok, verr := schemaAccepts(t, sch, frontmatter); !ok {
		t.Fatalf("schema refused the reference document: %v", verr)
	}
}

// TestSchemaRequirementsBoundsAreTheGoConstants derives the schema's requirements
// bounds from the Go constants rather than restating them, so a change on either
// side fails here.
func TestSchemaRequirementsBoundsAreTheGoConstants(t *testing.T) {
	root := loadSchema(t)
	defs := root["$defs"].(map[string]any)

	description := root["properties"].(map[string]any)["description"].(map[string]any)
	if got, _ := description["maxLength"].(float64); int(got) != exons.SpecDescriptionMaxLength {
		t.Errorf("description maxLength = %v, want exons.SpecDescriptionMaxLength (%d)", got, exons.SpecDescriptionMaxLength)
	}

	displayName := root["properties"].(map[string]any)["display_name"].(map[string]any)
	if got, _ := displayName["maxLength"].(float64); int(got) != exons.SpecDisplayNameMaxLength {
		t.Errorf("display_name maxLength = %v, want exons.SpecDisplayNameMaxLength (%d)", got, exons.SpecDisplayNameMaxLength)
	}

	reqs := defs["SpecRequirements"].(map[string]any)["properties"].(map[string]any)
	for _, list := range []string{"mcp", "credentials", "resources"} {
		got, _ := reqs[list].(map[string]any)["maxItems"].(float64)
		if int(got) != exons.MaxRequirementEntries {
			t.Errorf("requirements.%s maxItems = %v, want exons.MaxRequirementEntries (%d)", list, got, exons.MaxRequirementEntries)
		}
	}

	bounded := map[string][]string{
		"MCPRequirement":        {"capability", "credential_ref"},
		"CredentialRequirement": {"ref", "provider"},
		"ResourceRequirement":   {"ref", "kind", "purpose"},
	}
	for def, fields := range bounded {
		props := defs[def].(map[string]any)["properties"].(map[string]any)
		for _, f := range fields {
			got, _ := props[f].(map[string]any)["maxLength"].(float64)
			if int(got) != exons.MaxRequirementFieldLen {
				t.Errorf("%s.%s maxLength = %v, want exons.MaxRequirementFieldLen (%d)", def, f, got, exons.MaxRequirementFieldLen)
			}
		}
	}

	resource := defs["ResourceRequirement"].(map[string]any)["properties"].(map[string]any)
	if got := resource["kind"].(map[string]any)["pattern"]; got != exons.ResourceKindPattern {
		t.Errorf("ResourceRequirement.kind pattern = %v, want exons.ResourceKindPattern %q", got, exons.ResourceKindPattern)
	}
	access := resource["access"].(map[string]any)["enum"].([]any)
	wantAccess := []any{"", exons.ResourceAccessRead, exons.ResourceAccessWrite}
	if len(access) != len(wantAccess) {
		t.Fatalf("ResourceRequirement.access enum = %v, want %v", access, wantAccess)
	}
	for i := range wantAccess {
		if access[i] != wantAccess[i] {
			t.Errorf("ResourceRequirement.access enum = %v, want %v", access, wantAccess)
		}
	}
	env := defs["EnvironmentRequirement"].(map[string]any)["properties"].(map[string]any)
	pkgs := env["packages"].(map[string]any)
	if got, _ := pkgs["maxItems"].(float64); int(got) != exons.MaxEnvironmentPackages {
		t.Errorf("EnvironmentRequirement.packages maxItems = %v, want exons.MaxEnvironmentPackages (%d)", got, exons.MaxEnvironmentPackages)
	}
	item := pkgs["items"].(map[string]any)
	if got, _ := item["maxLength"].(float64); int(got) != exons.MaxEnvironmentPackageLen {
		t.Errorf("EnvironmentRequirement.packages[] maxLength = %v, want exons.MaxEnvironmentPackageLen (%d)", got, exons.MaxEnvironmentPackageLen)
	}
	if got := item["pattern"]; got != exons.EnvironmentPackagePattern {
		t.Errorf("EnvironmentRequirement.packages[] pattern = %v, want exons.EnvironmentPackagePattern %q", got, exons.EnvironmentPackagePattern)
	}
	// The pattern's ecosystem alternation is the documented vocabulary, derived.
	wantAlt := "^(" + strings.Join(exons.EnvironmentEcosystems(), "|") + "):"
	if !strings.HasPrefix(exons.EnvironmentPackagePattern, wantAlt) {
		t.Errorf("EnvironmentPackagePattern %q does not open with the ecosystem vocabulary %q", exons.EnvironmentPackagePattern, wantAlt)
	}
	enumIs := func(field string, want []any) {
		got := env[field].(map[string]any)["enum"].([]any)
		if fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("EnvironmentRequirement.%s enum = %v, want %v", field, got, want)
		}
	}
	enumIs("code_execution", []any{"", exons.EnvironmentCodeExecutionRequired, exons.EnvironmentCodeExecutionOptional})
	enumIs("network", []any{"", exons.EnvironmentNetworkRequired, exons.EnvironmentNetworkOptional, exons.EnvironmentNetworkNone})

	modes := reqs["resource_modes"].(map[string]any)
	if got, _ := modes["maxProperties"].(float64); int(got) != exons.MaxRequirementEntries {
		t.Errorf("requirements.resource_modes maxProperties = %v, want exons.MaxRequirementEntries (%d)", got, exons.MaxRequirementEntries)
	}
	names := modes["propertyNames"].(map[string]any)
	if got := names["pattern"]; got != exons.ResourceKindPattern {
		t.Errorf("requirements.resource_modes propertyNames pattern = %v, want exons.ResourceKindPattern %q", got, exons.ResourceKindPattern)
	}
	if got, _ := names["maxLength"].(float64); int(got) != exons.MaxRequirementFieldLen {
		t.Errorf("requirements.resource_modes propertyNames maxLength = %v, want exons.MaxRequirementFieldLen (%d)", got, exons.MaxRequirementFieldLen)
	}
	modeEnum := modes["additionalProperties"].(map[string]any)["enum"].([]any)
	wantModes := make([]any, 0, len(exons.ResourceModeVocabulary()))
	for _, m := range exons.ResourceModeVocabulary() {
		wantModes = append(wantModes, string(m))
	}
	if fmt.Sprint(modeEnum) != fmt.Sprint(wantModes) {
		t.Errorf("requirements.resource_modes enum = %v, want exons.ResourceModeVocabulary() %v", modeEnum, wantModes)
	}
	allowLists := map[string]map[string]any{
		"ToolsConfig.allow": defs["ToolsConfig"].(map[string]any)["properties"].(map[string]any)["allow"].(map[string]any),
		"MCPServer.tools":   defs["MCPServer"].(map[string]any)["properties"].(map[string]any)["tools"].(map[string]any),
	}
	for name, list := range allowLists {
		if got, _ := list["maxItems"].(float64); int(got) != exons.MaxToolAllowEntries {
			t.Errorf("%s maxItems = %v, want exons.MaxToolAllowEntries (%d)", name, got, exons.MaxToolAllowEntries)
		}
		if list["uniqueItems"] != true {
			t.Errorf("%s uniqueItems = %v, want true", name, list["uniqueItems"])
		}
		if got, _ := list["items"].(map[string]any)["minLength"].(float64); got != 1 {
			t.Errorf("%s items.minLength = %v, want 1", name, got)
		}
	}

	scope := defs["RequirementScope"].(map[string]any)["enum"].([]any)
	wantScope := []any{"", exons.RequirementScopeOrg, exons.RequirementScopeUser, exons.RequirementScopePerCall}
	if len(scope) != len(wantScope) {
		t.Fatalf("RequirementScope enum = %v, want %v", scope, wantScope)
	}
	for i := range wantScope {
		if scope[i] != wantScope[i] {
			t.Errorf("RequirementScope enum = %v, want %v", scope, wantScope)
		}
	}
}
