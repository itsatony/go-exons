# go-exons

Declarative agent specification format for Go.

An `.exons` file describes a complete agent: identity, execution parameters, tools, memory, dispatch rules, safety constraints, and verification cases — using YAML frontmatter and a content-resistant `{~...~}` template syntax.

go-exons parses, validates, and serializes these specs. It does **not** execute against LLMs — that's the runtime's job.

```
go get github.com/itsatony/go-exons
```

## Quick Start

**1. Define an agent** (`hello.exons`):

```yaml
---
name: greeter
description: A friendly greeter agent
type: agent
execution:
  provider: openai
  model: gpt-4o
  temperature: 0.7
---
{~exons.message role="system"~}
You are a friendly greeter.
{~/exons.message~}

{~exons.message role="user"~}
Say hello to {~exons.var name="user_name" default="World" /~}
{~/exons.message~}
```

**2. Parse and use**:

```go
engine := exons.MustNew()
tmpl, _ := engine.Parse(source)

// Execute template and extract structured messages
messages, _ := tmpl.ExecuteAndExtractMessages(ctx, map[string]any{
    "user_name": "Alice",
})
// messages[0] → {Role: "system", Content: "You are a friendly greeter."}
// messages[1] → {Role: "user",   Content: "Say hello to Alice"}

// Access the parsed spec
spec := tmpl.Spec()
fmt.Println(spec.Name)            // "greeter"
fmt.Println(spec.Execution.Model) // "gpt-4o"
```

## The `.exons` Format

An `.exons` file has two parts: **YAML frontmatter** (configuration) and a **template body** (the prompt).

### Document Types

| Type | Description |
|---|---|
| `prompt` | Simple template — variables, conditionals, loops. No skills/tools/constraints. |
| `skill` | Reusable capability with inputs/outputs. May have memory, registry, verification. |
| `agent` | Full agent with tools, skills, constraints, metadata. All fields available. |

An optional `subtype` refines `type`. Today it is meaningful only for `prompt`:

| Subtype | Meaning |
|---|---|
| `fragment` | A small composable piece that exists to be *referenced* by something larger. |
| `template` | A pre-written prompt carrying runtime `inputs`, rendered per-run. |

`subtype` is **advisory** — go-exons records it and never rejects an unrecognised value.
The consumer that stores or executes the document enforces its own vocabulary. It is
serialized only alongside `type`, since a subtype that refines nothing is meaningless.

### Annotated Example

```yaml
---
name: dns-specialist
description: Deep DNS expert for Cloudflare zone management
type: agent

execution:
  provider: anthropic
  model: claude-sonnet-4-6
  temperature: 0.2
  max_tokens: 4096

inputs:
  zone_id:
    type: string
    description: Cloudflare zone ID
    required: true

tools:
  allow: [dns_list_records, dns_create_record, dns_update_record, dns_delete_record, check_propagation]
  functions:
    - name: check_propagation
      description: Check DNS propagation status worldwide
      parameters:
        type: object
        properties:
          domain: { type: string }
          record_type: { type: string, enum: [A, AAAA, CNAME, MX, TXT] }
        required: [domain]

memory:
  scope: dns-manager
  auto_recall: true
  auto_record: true

dispatch:
  trigger_keywords: [dns, domain, nameserver, propagation]
  trigger_description: Route DNS tasks to this agent
  cost_limit_usd: 0.50

verifications:
  - name: can-list-records
    prompt: "List all DNS records for the test zone"
    input: { zone_id: "test-zone-id" }
    expect:
      tool_calls: [dns_list_records]
      output_contains: "records"
    timeout_seconds: 30

registry:
  namespace: dns-manager
  origin: internal
  version: 1.2.0

safety:
  guardrails: enabled
  require_confirmation_for: [dns_delete_record]
  deny_tools: [write_file]

constraints:
  behavioral:
    - Always verify current state before making changes
  safety:
    - Never delete SOA or NS records
  operational:
    max_turns: 15
    timeout_seconds: 120
---
{~exons.message role="system"~}
You are a DNS specialist agent. When given a DNS task:
1. Read the current state before making changes.
2. Explain what you plan to change and why.
3. After changes, verify propagation.
{~/exons.message~}

{~exons.message role="user"~}
{~exons.var name="input.query" default="What DNS records exist?" /~}
{~/exons.message~}
```

## Template Syntax Reference

The `{~...~}` delimiter was chosen to never collide with prompt content (JSON, XML, Go templates, etc.).

| Tag | Example |
|---|---|
| Variable | `{~exons.var name="user.name" default="Guest" join=", " /~}` |
| Input | `{~exons.input name="tone" join=", " /~}` — a value the document **declared** |
| Conditional | `{~exons.if eval="user.isAdmin"~}...{~exons.else~}...{~/exons.if~}` |
| Loop | `{~exons.for item="x" index="i" in="items"~}...{~/exons.for~}` |
| Include | `{~exons.include template="header" /~}` |
| Message | `{~exons.message role="system"~}...{~/exons.message~}` — nested inside another message it contributes its content only (v0.34.1) |
| Ref | `{~exons.ref slug="my-skill" /~}` — the referenced body is **rendered**, chain and all (v0.34.0) |
| Switch | `{~exons.switch eval="x"~}{~exons.case value="a"~}...{~/exons.case~}{~/exons.switch~}` |
| Skills Catalog | `{~exons.skills_catalog /~}` |
| Tools Catalog | `{~exons.tools_catalog /~}` |
| Env | `{~exons.env name="APP_REGION" default="none" /~}` — **off by default** since v0.35.0; opt in with `WithEnvAllowlist` or `WithEnvEnabled` |
| Now | `{~exons.now format="date" tz="Europe/Berlin" /~}` |
| Extends | `{~exons.extends template="parent"~}` |
| Block | `{~exons.block name="content"~}...{~/exons.block~}` |
| Raw | `{~exons.raw~}not parsed{~/exons.raw~}` |
| Comment | `{~exons.comment~}removed from output{~/exons.comment~}` |
| Escape | `\{~` produces literal `{~` |
| Verbatim fence | `{~~ ... ~~}` emits its body byte-for-byte |

### `exons.input` vs `exons.var`

They look alike and are not interchangeable. `exons.var` reads **anything in the
execution context** — the caller's data, an include's `with=`, a loop's inherited
scope. `exons.input` reads only what the **document declared** in its frontmatter
`inputs:` block.

```yaml
---
name: summarizer
description: Summarize text into bullets.
type: prompt
subtype: template
inputs:
  text:
    type: text
  max_bullets:
    type: number
    default: 5
---
Summarize into at most {~exons.input name="max_bullets" /~} bullets.

{~exons.input name="text" /~}
```

Declared inputs are injected into the context under the reserved root `input` before
execution, with each `default:` applied wherever the caller bound nothing. So
`{~exons.input name="max_bullets"~}` *is* the path `input.max_bullets`, and control
flow reaches declared inputs with no special syntax:

```
{~exons.if eval="input.verbose"~}...{~/exons.if~}
{~exons.for item="s" in="input.sources"~}...{~/exons.for~}
```

Why the split exists: before it, both were spelled `{~exons.var~}`, so nothing could
distinguish a mistyped input from a legitimate context variable — which made "this
declared input is never referenced" undecidable for any tool, however careful. With
two verbs the question is answerable by construction, and
`Template.DryRun(...).Inputs` is the surface that answers it.

That answer is only sound when the analysis was **complete**: check
`result.AnalysisComplete()` before concluding a declared name is referenced nowhere,
because that conclusion licenses telling an author to delete a declaration, and a
region the walk could not reach holds references that are *unknown*, not *absent*.
`DryRunResult.Errors` carries the reasons.

Three properties worth knowing:

- A declared input that is neither bound nor defaulted is **present and nil**, so it
  renders empty, evaluates falsy, and iterates zero times. Because *present ⇔
  declared*, an **absent** name is an author typo, and `exons.input` says so.
- Bind values with `Spec.BindInputs`, and check them with `Spec.ValidateInputBinding`
  **before** rendering. That is why `exons.input` refuses a `required=` attribute —
  render time is too late to ask a user for a value.
- A value bound to an input is swept for byte slices at every depth and they are
  withheld, so an uploaded file's body can never reach the prompt by accident. A list
  of `{name, mime_type, size_bytes}` maps renders as a filename manifest.
- A document that `extends` another **inherits its ancestors' declarations**, with the
  child winning on any name it redeclares. Read the merged contract with
  `Template.DeclaredInputs()` / `DeclaredInputKeys()` — and **check the error before
  publishing the result as the document's contract**: it is returned in exactly the
  cases where `ExecuteWithContext` refuses to render the chain, and the accompanying
  map is partial. Displaying what is known is fine; presenting it as complete is not.
- Parents come from the engine registry by default. A host whose parents live behind
  the **request's identity** attaches a `TemplateSourceResolver` to the execution
  context (`NewContextWithStrategy(vars, strategy).WithTemplateSourceResolver(r)`), and
  **both** walks — the render and `DeclaredInputsWithContext` /
  `ValidateInputBindingWithContext` — resolve through it. A lookup *failure* keeps its
  cause and is never reported as "not found". Details in
  [docs/template-syntax.md](docs/template-syntax.md#where-the-parent-comes-from-a-per-call-resolver-v0300).

### Error recourse

A tag or block construct whose resolution fails does not have to be fatal. `onerror=`
selects the behaviour at the site (`throw` / `remove` / `keepraw`), `default=` supplies
a fallback value, and when no `onerror=` is present the engine's configured error
strategy decides. This applies to `exons.if` / `exons.for` / `exons.switch` and to
individual `elseif` / `case` branches, and it governs a resolver's `Validate` refusal
too. The normative specification — the full list of governed failures, the resolution
order, and the rule that `keepraw` on a block construct emits the *entire* construct —
is in [docs/template-syntax.md](docs/template-syntax.md#error-recourse-onerror-and-default).

### How a value renders

`{~exons.var~}` substitutes text into a prompt a language model will read, so the
rendering is prose-shaped, not Go-shaped:

| Value | Renders as |
|---|---|
| a string, number, boolean | itself (`19.99`, `true`) |
| `nil`, a nil slice/map | the empty string |
| a list | `cost, speed` — element order preserved |
| an object | `beta: 2, gamma: 3` — keys **sorted**, because a Go map has none |
| a list of objects | `(left: eu, right: gdpr), (left: us, right: ccpa)` |
| a `fmt.Stringer` | whatever it says |

Nested composites keep delimiters (`[…]`, `(…)`) so a list of pairs cannot smear
into one comma-run; the top level is unwrapped because that is what reads correctly
inside a sentence. `join` overrides the top-level separator — useful for a `sort`
value, whose ranking is the point:

```
Rank, best first: {~exons.var name="criteria" join=" > " /~}
→ Rank, best first: cost > speed > quality
```

### `exons.now`

`{~exons.now~}` prints a formatted timestamp into the body. The date/time *expression*
functions (`now`, `formatDate`, `year`, …) only exist inside `eval=`, so before this tag
there was no way to drop today's date into a prompt.

`format=` names a format from a **closed vocabulary** — it is not a Go layout string:

| `format=` | Renders as |
|---|---|
| omitted, or `iso` | `2026-07-21T14:30:00Z` (RFC-3339) |
| `date` | `2026-07-21` |
| `datetime` | `2026-07-21 14:30:00` |
| `time` | `14:30:00` |
| `year` | `2026` |
| `month` | `07` |
| `day` | `21` |
| `weekday` | `Tuesday` |
| `unix` | seconds since the epoch |
| `rfc1123` | `Tue, 21 Jul 2026 14:30:00 UTC` |
| `date-de` | `21.07.2026` |

`layout=` is the escape hatch for anything the vocabulary does not cover, and it takes a
raw Go layout. When both are present **`layout=` wins** and `format=` is ignored:

```
{~exons.now layout="Mon Jan 2" /~}   → Tue Jul 21
```

`tz=` takes an IANA name. The default is **UTC**, not the host's local zone: the format
names carry no offset, so a naked wall clock would be ambiguous for a document rendered
across locales.

```
{~exons.now format="datetime" tz="Europe/Berlin" /~}   → 2026-07-21 16:30:00
```

Every attribute is optional, and an unknown format name or unloadable timezone is reported
from *resolve* time rather than parse time — so the engine's configured error strategy
governs it, instead of hard-failing a template a lenient strategy would otherwise render.

The reference time is seeded once per render, so every `{~exons.now~}` in one render agrees
and a test can pin an exact instant. Unseeded, it falls back to `time.Now()`.

### Writing exons syntax as content

Three escape layers, from smallest to largest (full spec: [docs/template-syntax.md](docs/template-syntax.md)):

| Mechanism | Use for | Notes |
|---|---|---|
| `\{~` | a single literal `{~` | one-off inline escape |
| `{~~ ... ~~}` | any verbatim region | body is emitted byte-for-byte and may contain broken syntax, raw blocks, anything; if the body contains `~~}`, add one more tilde per side (`{~~~ ... ~~~}`, etc.) |
| `{~exons.raw~}...{~/exons.raw~}` | self-documenting verbatim | scans to the **first** `{~/exons.raw~}` — cannot contain its own close; use a `{~~` fence for that |

For markdown-format templates (SKILL.md-style bodies), enable `WithMarkdownFences()`: fenced code blocks (```` ``` ```` or `~~~`) become inert so syntax examples never execute, and a fence renders live when its info string starts with `exons` (```` ```exons ````). `ImportFromSkillMD` marks specs with `ContentFormat: "markdown"` so consumers know to enable it. `Validate()` warns when tag-like syntax sits in an inert fence.

## Metadata Fields

Metadata describes agent behavior beyond prompts. These fields live at the YAML top level:

| Field | Allowed On | Purpose |
|---|---|---|
| `memory` | skill, agent | Scope, auto-recall, auto-record, read scopes; `enabled: false` switches memory off |
| `defaults` | agent | What a consumer uses when a request names nothing: `mosaic`, one full `@org/name` |
| `dispatch` | agent | Trigger keywords, description, cost limits |
| `verifications` | all | Test cases with expected tool calls and outputs |
| `registry` | skill, agent | Namespace, origin (internal/external/unknown), version |
| `safety` | all | Guardrails, deny-tools, require-confirmation lists |
| `speech` | all | How the document should SOUND when read aloud: TTS provider/model, voice, free-text delivery `instructions`, region |
| `media` | all | Default media-generation engines when a call names none: `image`, `video`, `audio` (music/sound), each `{provider, model, voice?}` |
| `realtime` | all | Default realtime (live voice call) engine: `{provider, model, voice?}` |
| `transcription` | all | How audio should be turned INTO text. **Schema-declared, not a Go field** — see below |

Go types: `MemorySpec`, `DispatchSpec`, `VerificationCase`, `RegistrySpec`, `SafetyConfig` — all with `Clone()` and `Validate()`; `MediaConfig` (`Image`, `Video`, `Audio *MediaModelRef`), `MediaModelRef`, `RealtimeConfig` (`Provider`, `Model`, `Voice`) and — since v0.43.0 — `SpeechConfig` have `Clone()` and `Validate()`, but their `Validate()` runs from `Spec.ValidateStrict()` (the writer's gate), never from `Parse`: a present sub-block must name a non-blank provider and model, and before v0.42.0 these blocks were inert extensions, so refusing a half-filled one on read would lose a stored agent. `PatchSource` edits them in place with `SetMediaModel(kind, ref)`, `SetRealtime(rc)` and `SetSpeech(sc)` (nil removes; `SetSpeech` replaces the whole block, so a voice-only edit passes a copy of the document's own `Spec.Speech`).

Since v0.48.0 an agent may name its default mosaic, `defaults: {mosaic: "@org/name"}` (`Spec.DefaultMosaic()`), and switch memory off, `memory: {enabled: false}` (`MemorySpec.IsDisabled()`). Both are judged by `ValidateStrict` only: one full reference without a version, agents only, and never `enabled: true`, so a definition cannot override a person's own opt-out. `SetDefaultMosaic` and `SetMemoryEnabled` edit them in place. The reference is the author's statement, not a permission: a consumer checks that the person of the run may read it.

`media:` is not `execution.image` / `execution.audio` either: those carry the settings of an execution whose output is media (size, speed, format) and no model; `media:` names which engine a media tool reaches for by default. `realtime:` is the model you talk to in a live call, and `speech:` voices text already produced; their voices live in different engines' namespaces, so there is no fallback between them. go-exons stores these defaults; a consumer resolves them and still applies its own residency and governance checks.

`speech:` is not `execution.audio`. `execution.*` parameterises the call that produces the document's output, so `execution.audio` is for an agent whose output *is* audio; `speech:` says how text this document produced should be read back. There is deliberately no fallback between them.

`transcription:` is declared in the JSON Schema — so editors and CI can check it — but is deliberately **not** a `Spec` field: consumers read it from `Spec.Extensions["transcription"]`, and a typed field would consume the key and empty that map for every one of them.

## Requirements

`requirements:` declares what a definition NEEDS without binding it, so the document stays portable between tenants and runtimes. It carries abstract names only — never a server URL, a secret, or a concrete coordinate; a registry (e.g. aigentverse) binds each name per workspace, and a runtime resolves the binding.

```yaml
requirements:
  mcp:                       # abstract MCP capabilities
    - capability: dns-management
      credential_ref: cloudflare-api
      scope: org             # org | user | per_call; empty resolves to org
  credentials:               # logical credential refs
    - ref: slack-bot
      provider: slack
      scope: user
  resources:                 # logical resources (v0.31.0)
    - ref: product-docs      # REQUIRED — a logical name, never the coordinate
      kind: corpus           # REQUIRED — opaque runtime token, lowercase: ^[a-z][a-z0-9_.-]*$
      access: read           # read | write; empty resolves to read
      scope: org
      purpose: Answers are grounded in the product documentation
    - ref: methods           # a knowledge base PINNED in the definition (v0.45.0)
      kind: corpus           # binding is allowed on kind corpus only, at scope org only
      binding:
        coordinate: corpus_8kQw2LmN3pRs5TuV7wXyZ   # the runtime's id; printable ASCII, no "://"
        label: Methodenkoffer                       # optional, display only
    - ref: mail-connector    # a connector NARROWED to some of its tools (v0.47.0)
      kind: mcp_server       # tools is allowed on kind mcp_server only; absent = every tool
      tools: [outlook_send_mail, outlook_list_mail]
  environment:               # the execution environment (v0.33.0) — skill and agent only
    code_execution: required # required | optional; absent = undeclared
    packages:                # INFORMATIONAL <ecosystem>:<name>; requires code_execution
      - python:openpyxl
    network: none            # required | optional | none; absent = undeclared, NOT none
```

Go types: `SpecRequirements` with `MCPRequirement`, `CredentialRequirement` and `ResourceRequirement` (whose `EffectiveAccess()` / `EffectiveScope()` resolve the empty defaults). `Parse` refuses: more than `MaxRequirementEntries` (256) entries in any list; a field over `MaxRequirementFieldLen` (512) **characters**; an empty capability/ref/kind; a duplicate capability or ref within its list; an out-of-vocabulary scope or access; and **any resource `ref` or `kind` containing `://`** — a concrete location belongs in the registry's binding, and a definition that carries one leaks its tenant into every export. That check catches URI-shaped coordinates only (`vault:secret/x`, `/mnt/docs` or `urn:…` pass); it guards the common paste, and a registry must still treat every ref as a logical name to bind, never dereference. Values are compared verbatim (never trimmed or case-folded), because bindings are keyed on the exact string. go-exons attaches no meaning to a resource `kind` beyond its shape — with one bounded exception since v0.45.0: a resource of kind `corpus` (`ResourceKindCorpus`, the only member of `ResourceBindingKinds`) may carry `binding: {coordinate, label}` (`ResourceBinding`, vAudience/aigentverse#549), pinning the knowledge base in the versioned definition instead of a workspace binding every agent naming the ref shares. `Parse` refuses a binding on any other kind (so a pin is never accepted and then ignored), at a scope other than org (a user- or per_call-scoped resource is resolved per person), with an empty coordinate, a coordinate that is not printable ASCII without spaces (`ResourceBindingCoordinatePattern`), longer than `MaxResourceBindingCoordinateLen` (256) or containing `://`, and a label with control characters or over 512 characters. A binding grants nothing: the runtime decides at every call whether the person running the definition may read the coordinate. Every reader of the definition, and of every export, sees the coordinate and the label. The second bounded exception, since v0.47.0 (vAudience/aigentverse#625): a resource of kind `mcp_server` (`ResourceKindMCPServer`, the only member of `ResourceToolsKinds`) may carry `tools`, narrowing the connector to those of the server's tools. Absent is every tool, as before; `Parse` refuses the list on any other kind, an empty list (drop the entry, or set `resource_modes.mcp_server: none`), and an empty, repeated or over-long entry or more than 512 entries. A reader before v0.47.0 ignores the key and runs the connector wide.

`requirements.environment` (`EnvironmentRequirement`, go-exons#4) lets a skill or agent say what it needs to RUN, so a registry or runtime can preflight before activation instead of failing mid-conversation. It is abstract — never a runtime, image or interpreter name; which sandbox satisfies it is the runtime's decision. Every field is optional, and **an absent field means the author said nothing** — an undeclared `network` is unknown, never "works offline"; `network: none` is the explicit statement. There is no `code_execution: none`: a definition that runs no code omits the field. `packages` entries match `EnvironmentPackagePattern` — `<ecosystem>:<name>` with ecosystem one of `python`, `node`, `r`, `ruby`, `rust`, `go`, `java`, `system` (an OS-level tool such as `system:libreoffice`), a bare name with no version specifier; at most `MaxEnvironmentPackages` (64), each at most `MaxEnvironmentPackageLen` (128), unique, verbatim. They are informational — go-exons installs nothing — and declaring any requires `code_execution`. A `type: prompt` document refuses the block (a prompt runs nothing). As everywhere in `requirements`, the parser ignores an unknown key inside `environment:` and the schema refuses it. `RequiresCodeExecution()` / `RequiresNetwork()` answer the preflight questions.

`requirements.resource_modes` (v0.40.0, vAudience/atlas#803) is the **narrowing**, per resource **kind**: `all` resources of it, only the `listed` ones, or `none`. `requirements.resources` stays a declaration of what the definition **needs** and narrows nothing by itself, so a kind with no `resource_modes` key is `all` — entries or not — and no document written before v0.40.0 is narrowed by the upgrade. Read it through `SpecRequirements.ResourceMode(kind)`. `Parse` refuses `none` beside entries of the same kind (a need the mode forbids), `listed` with no entry of it, a key outside `ResourceKindPattern`, and the key on a prompt; `all` beside entries is fine. Tools are narrowed in one place only: `Spec.ToolMode()` reads `tools.allow` (absent → `all`, `[]` → `none`, a list → `listed`) and never `resource_modes`. `resource_modes.tools: all` is only an author's note that every tool was chosen, not left unset ([docs/tools-and-resources.md](docs/tools-and-resources.md)). A writer runs `Spec.ValidateStrict()` before publishing: it adds the allow-list rules (non-empty, unique, at most `MaxToolAllowEntries` = 512, go-exons' own sanity bound) that `Parse` deliberately does not enforce on stored documents. Which of `tools`, `requirements.mcp`, `requirements.resources[kind=mcp_server]` and `tools.mcp_servers` to write is [docs/tools-and-resources.md](docs/tools-and-resources.md).

`requirements:` survives every full export (`ExportFull`, `Serialize`, `ExportDirectory`) and is deliberately kept out of the Agent-Skills export, whose portable vocabulary is closed. Since v0.33.0 that export carries the environment in the one portable field that can: agentskills.io `compatibility` (1–500 characters). `Spec.AgentSkillsCompatibility()` composes it — the author's own `compatibility` text first and verbatim, then `EnvironmentRequirement.CompatibilitySentence()` (*"Requires code execution with packages python:openpyxl. Needs no network access."*). The author's text is **appended to, never replaced or cut**: a portable consumer that saw only the prose would miss a declared requirement, while a repeated one is merely redundant. The sentence is not appended when the author's text already contains it (so export → import → export does not grow the field), and when both together exceed 500 characters the author's text is used alone. A package list that does not fit is rendered as whole names plus *"and N more"*, never a truncated name. The composition happens at export only (`SerializeOptions.RenderCompatibility`, set by `AgentSkillsExportOptions`); full exports keep the author's field verbatim.

## Input Kinds

`inputs` declares the parameters a document takes. Each entry is an `InputDef` whose
`type` names an input **kind** — enough for a consumer to render a form control.

| Kind | Bound value | Reads |
|---|---|---|
| `text` | a string | — |
| `number` | a number | — |
| `boolean` | true/false | — |
| `select` | one option value | `options` |
| `multiselect` | a list of option values | `options` |
| `sort` | `options` reordered — declared order is the initial order | `options` |
| `associate` | many-to-many `(options, associate_with)` pairs | `options`, `associate_with` |
| `file-upload` | uploaded files | `accept`, `max_size_bytes`, `max_files` |

`max_size_bytes` bounds each **individual** file; `max_files` bounds **how many**.

Any input may declare `untrusted: true` (v0.41.0): its value is external data (a webhook
body, a mail), sealed by the engine — `{~exons.input~}` renders it inside a fixed data fence
with a notice, `{~exons.var~}` refuses it. A caller can seal a value itself with
`exons.NewUntrustedValue`. See [docs/template-syntax.md](docs/template-syntax.md#untrusted-inputs-the-data-fence-v0410).

```yaml
inputs:
  months:
    type: multiselect
    label: Months to analyse
    options:
      - { value: jan, label: January }
      - { value: feb, label: February }
  report:
    type: file-upload
    accept: ["application/pdf"]
    max_size_bytes: 10485760
    max_files: 3
  ton:
    type: select
    options: [sachlich, locker, begeistert]   # a bare string is the value (v0.44.0)
  owners:
    type: associate
    options:        [{ value: region }]
    associate_with: [{ value: analyst }]
```

An option is a `{value, label}` mapping or — since v0.44.0 — a bare non-blank string, which
is the value with no label (the label falls back to the value). `Serialize` writes a bare
string back in the mapping form (`- value: sachlich`), which every older reader accepts.

**The kind vocabulary is advisory and open.** `Spec.Validate()` does not inspect an
input's *kind* at all — go-exons *declares*, the executing system *validates*. An
unknown kind is legal and forward-compatible; a consumer that does not recognise one
should degrade it to a plain text control rather than reject the document. `inputs`
carries declarations only — never values, never uploaded content.

### Input order

`Spec.Inputs` is a Go map, so the order you wrote the inputs in does not survive the
YAML unmarshal — and a form is a sequence of questions, not a set. Parsing therefore
records the authored key order in **`Spec.InputOrder`**, and consumers read it
through **`Spec.OrderedInputKeys()`**:

```go
spec, _ := exons.ParseFile("intake.exons")
for _, key := range spec.OrderedInputKeys() {   // authored order, not alphabetical
    in := spec.Inputs[key]
    // …render the control
}
```

`OrderedInputKeys()` is **total**: it returns every declared input exactly once —
the ordered ones first, then anything unordered sorted by key — so a `Spec` built in
Go with no order at all still yields a stable sequence instead of Go's randomised map
iteration. Prefer it over `range spec.Inputs` everywhere a human sees the result.

The order serializes as `input_order`, so it survives a JSON or YAML round-trip
through a store that keeps only the projection. You may also write it by hand, which
overrides the authored order:

```yaml
input_order: [full_name, address, zip_code]
inputs:
  zip_code:  { type: text }
  full_name: { type: text }
  address:   { type: text }
```

A hand-written `input_order` is the one input-related thing `Validate()` does check:
naming an input that is not declared, or naming one twice, is an author's
contradiction and is rejected. A derived order cannot fail either check.

## Execution Config

Provider-agnostic LLM parameters (32+ fields). Defined in the `execution/` package.

```yaml
execution:
  provider: openai
  model: gpt-4o
  temperature: 0.7
  max_tokens: 4096
  response_format:
    type: json_schema
    json_schema:
      name: result
      schema: { type: object, properties: { answer: { type: string } } }
```

Serializes to provider-specific formats:

```go
exec := spec.Execution
openAI, _ := exec.ProviderFormat("openai")
anthropic, _ := exec.ProviderFormat("anthropic")
gemini, _ := exec.ProviderFormat("gemini")
```

`ProviderFormat` recognizes these provider names: `openai`, `anthropic`, `google`, `gemini`, `vertex`, `vllm`, `azure`, `mistral`, and `cohere`.
Use `execution.SerializedProviders()` to get this list. It does not restrict the `provider` field: the executor resolves that name against its own catalog.

### Model preference (`fallbacks`, v0.46.1)

A definition can name an ordered **preference** instead of a single model. The runtime runs the first model the
organisation's data-protection setting admits and the fleet serves; the document declares and never resolves.

```yaml
execution:
  provider: bedrock
  model: eu.anthropic.claude-haiku-5-5   # preference 1
  fallbacks:                             # then these, in order
    - { provider: vllm, model: qwen36-nvfp4 }
    - { provider: vllm, model: Qwen3.5-35B-A3B-FP8 }
```

```go
for _, ref := range spec.Execution.ModelPreference() { // primary first, blanks and repeats dropped
	if admitted(ref.Provider, ref.Model) {
		return ref
	}
}
```

`Spec.ValidateStrict` (the writer's gate) refuses a list without a written primary `provider` and `model`, more than `execution.MaxFallbacks`
(8) entries, a blank entry, and a pair named twice (the primary counts); `Parse` does not, so a stored document still
loads. The block's other parameters apply to whichever entry runs. A layer merged over the block that names its own
model replaces the list. `SetExecutionFallbacks` edits it through `PatchSource`. A Go reader before v0.46.1 ignores the
key and runs the primary; a validator of an older published schema refuses it and an older rewriting consumer drops
it, so those update before any writer emits the key.

## Working with Specs

### Parse & Validate

```go
// Parse from string
spec, _ := exons.Parse(source)

// Parse from file
spec, _ := exons.ParseFile("agent.exons")

// Validate
err := spec.Validate()

// Validate credential references
err := spec.ValidateCredentialRefs()
```

### Serialize & Export

```go
// Serialize to YAML+body string
output, _ := spec.Serialize(exons.DefaultSerializeOptions())

// Full export including credentials
output, _ := spec.Serialize(exons.FullExportWithCredentials())

// Agent Skills compatible export
output, _ := spec.ExportToSkillMD()
```

### Patch a stored document in place

`Parse` → edit → `Serialize` damages a stored definition: `ExportFull` drops `credentials:`, any
YAML re-encode drops comments and re-sorts keys, and `Engine.Parse` renders `{~…~}` tags in the
frontmatter. `PatchSource` (v0.40.0) edits typed paths in the frontmatter TEXT. Every line outside
the edited entries is kept byte for byte — comments, key order, unknown keys, credentials,
templated values, the body:

```go
out, err := exons.PatchSource(src,
    exons.SetToolsAllow([]string{"sql_query"}),              // nil removes the key, [] means none
    exons.SetResourceMode("mcp_server", exons.ResourceModeNone),
    exons.SetExecutionModel("claude-sonnet-5"),
)
```

Edits: `SetToolsAllow`, `SetRequirementsResources`, `SetResourceMode`, `SetSkills`,
`SetExecutionProvider` / `SetExecutionModel` / `SetExecutionReasoningEffort`, `SetDisplayName`
(at most `MaxPatchEdits` per call). An edited entry's own lines (its key line and every deeper
line) are replaced; a comment on its key line is carried over (not for a multi-line flow-style
block, which is re-emitted whole), other comments inside it go with it, and removing a block's
last key deletes the whole block. An edited entry holding a quoted scalar that spans several
lines is refused — its continuation lines cannot be told from comments. The source must pass `Parse`; the
result must pass `Parse` and `ValidateStrict`, decode to the original with the edits applied, and
add no comment line, or PatchSource returns an error matching `ErrPatchRefused` (plus one
specific `ErrPatch…` sentinel, `*PatchError` via `errors.As`) and no bytes.

### Import

```go
// Import from .md, .zip, .prompty, or .genspec files
result, _ := exons.Import(data, "agent.zip")
spec := result.Spec

// Import a .prompty file (auto-converts {~prompty.~} tags to {~exons.~})
spec, _ := exons.ImportPrompty(promptyData)

// Import from SKILL.md format
spec, _ := exons.ImportFromSkillMD(content)
```

### Clone

```go
copy := spec.Clone() // Deep copy of all fields
```

## Template Engine

### Basics

```go
engine := exons.MustNew()

// Parse and execute
tmpl, _ := engine.Parse(source)
output, _ := tmpl.Execute(ctx, data)

// Register reusable templates
engine.MustRegisterTemplate("header", "Welcome to {~exons.var name=\"site\" /~}")
```

### Custom Resolvers

```go
type MyResolver struct{}
func (r *MyResolver) TagName() string { return "MyTag" }
func (r *MyResolver) Resolve(ctx context.Context, execCtx *exons.Context, attrs exons.Attributes) (string, error) {
    return "resolved", nil
}
func (r *MyResolver) Validate(attrs exons.Attributes) error { return nil }

engine.RegisterResolver(&MyResolver{})
```

### Custom Functions

```go
engine.RegisterFunc(&exons.Func{
    Name:    "shout",
    MinArgs: 1,
    MaxArgs: 1,
    Fn: func(args []any) (any, error) {
        return strings.ToUpper(fmt.Sprint(args[0])), nil
    },
})
// Use in expressions: {~exons.if eval="shout(name) == 'ALICE'"~}...{~/exons.if~}
```

### Message Extraction

```go
messages, _ := tmpl.ExecuteAndExtractMessages(ctx, data)
// Returns []Message with Role and Content fields
```

### Spec Resolution

```go
resolver := exons.NewMapSpecResolver()
resolver.Add("web-search", searchSpec, searchBody)
engine.SetSpecResolver(resolver)

// Now {~exons.ref slug="web-search" /~} resolves automatically
```

## Catalogs

```go
// Auto-generate skill/tool catalogs and inject into template context
result, _ := engine.ExecuteWithCatalogs(ctx, source, data, spec, exons.CatalogFormatDefault)
```

Formats: `default` (markdown), `detailed`, `compact`, `function_calling` (JSON schema).

## A2A Agent Cards

Generate [Google A2A protocol](https://github.com/google/a2a-spec) Agent Cards from Spec metadata. Pure metadata transformation — no template execution or network calls.

```go
card, _ := spec.CompileAgentCard(ctx, &exons.A2ACardOptions{
    URL:                  "https://agents.example.com/dns",
    ProviderOrganization: "Acme Corp",
    Resolver:             myResolver,
})
jsonBytes, _ := card.ToJSONPretty()
```

Metadata enriches Agent Cards: dispatch keywords become skill tags, registry version becomes the card version, safety config appears in card metadata.

## Token Estimation

```go
// Estimate tokens for raw text
estimate := exons.EstimateTokens(source)
// estimate.EstimatedGPT, estimate.EstimatedClaude, estimate.EstimatedGeneric

// Or estimate after template execution
estimate, _ := tmpl.EstimateTokens(ctx, data)
```

## Debug & Validation

```go
// AST validation (checks for unknown tags, missing attributes)
result, _ := engine.Validate(source)
result.Errors()   // error-severity issues only
result.Warnings() // warning-severity issues only

// Dry run (static analysis without execution)
dryRun, _ := tmpl.DryRun()

// Human-readable execution walkthrough
explanation, _ := tmpl.Explain(ctx, data)
```

### Parse judges grammar, not attributes — gate on Validate too

`Engine.Parse` accepts any document that is grammatically well formed. It does **not** run each
tag's resolver on its attributes, so `{~exons.include ref="x" /~}` (include takes `template=`) or
`{~exons.message~}` (no `role=`) parses cleanly and then fails at every render. An intake or
publish gate must also run `Validate` and refuse its error-severity issues:

```go
if _, err := engine.Parse(source); err != nil {
    return err
}
res, _ := engine.Validate(source)
if errs := res.Errors(); len(errs) > 0 {
    return refuse(errs) // each issue carries TagName, Position and the resolver's reason
}
```

Or build the gate's engine with `WithStrictAttributes()`, and `Parse` / `ParseBody` refuse those
documents themselves, walking every tag, its children and every `if` / `for` / `switch` branch
exactly as `Validate` does:

```go
gate := exons.MustNew(exons.WithStrictAttributes())
if _, err := gate.Parse(source); err != nil {
    var sae *exons.StrictAttributeError
    if errors.As(err, &sae) { // or errors.Is(err, exons.ErrStrictAttributes)
        return refuse(sae.Issues)
    }
    return err
}
```

It is opt-in on purpose: a stricter default would newly refuse stored documents in every consumer
on a library bump. Only error-severity issues are refused (an unknown tag stays a warning), no
error strategy or `onerror=` lifts the check, and frontmatter tags — rendered through `Parse`
during config extraction — are checked too.

`Validate` judges attributes, not whether **this engine** can execute the tag: an unknown tag is a
warning (a resolver may be registered later), and `{~exons.env~}` on an engine that never opted in
passes — yet under the default throw strategy `Execute` fails on either once the render reaches
it. An engine built `WithStrictRenderability()` (v0.40.0, go-exons#13) reports both in `Validate`,
plus an env `name=` the denylist blocks or the allowlist does not cover, at the severity `Execute`
would imply: an error when the tag's `onerror=` (else the engine's error strategy) is throw, a
warning when `Execute` would carry on. A tag inside an `if` / `for` / `switch` body is judged as if
reached. It is separate from `WithStrictAttributes` and does not change `Parse`; turn it on where
every resolver is registered before `Validate` runs.

## Tool Format Export

Define tools once in the spec, export to any provider's format:

```go
spec, _ := exons.Parse(data)
for _, fn := range spec.Tools.Functions {
    openai := fn.ToOpenAITool()       // {"type":"function","function":{...}}
    anthropic := fn.ToAnthropicTool() // {"name":...,"input_schema":{...}}
    gemini := fn.ToGeminiTool()       // {"name":...,"parameters":{...}}
    mcp := fn.ToMCPTool()             // {"name":...,"inputSchema":{...}}
    cohere := fn.ToCohereTool()       // {"name":...,"parameter_definitions":{...}}
    mistral := fn.ToMistralTool()     // OpenAI-compatible format
}

// Or use batch methods on ToolsConfig
openAITools := spec.Tools.ToOpenAITools()
anthropicTools := spec.Tools.ToAnthropicTools()
```

## Security

The template engine is security-hardened by default:

- **Env var access is opt-in** (v0.35.0): `{~exons.env~}` is refused unless the engine is built with `WithEnvAllowlist(names)` (preferred — only the listed names) or `WithEnvEnabled()` (every name the denylist allows). Once enabled, common secret patterns (`*_KEY`, `*_SECRET`, `*_TOKEN`, `*_PASSWORD`, etc.) stay blocked by the default denylist (`WithEnvDenylist` to change it; it never enables the tag by itself). `WithEnvDisabled()` still works and wins over both opt-ins. Under the `throw` strategy a refused tag fails with an error naming the option that enables it.
- **Output size limits**: Rendered output capped at 10MB by default (`WithMaxOutputSize` to override).
- **Zip import protection**: Path traversal and decompression bomb defenses built in.
- **Recursion limits**: Template inclusion, inheritance, and ref resolution all have configurable depth limits.

## JSON Schema

A JSON Schema for validating `.exons` YAML frontmatter ships at `schema/exons.schema.json`. Use it with VS Code's YAML extension or in CI pipelines.

The schema and `Parse` are held together by a test (`schema/agreement_test.go`): a document the schema accepts is one the parser accepts, except for the rules JSON Schema cannot state (uniqueness within the requirements lists, `input_order` naming declared inputs, cross-field rules, the template grammar). The schema is deliberately stricter in four named classes: `type` is required (the parser defaults it to skill); nested objects are closed (the parser ignores unknown keys); an explicit `null` is refused (the parser decodes it to the zero value, so `constraints: ~` on a prompt parses); a non-string scalar in a string field is refused (the parser coerces `ref: 42` to `"42"`); and the tool allow-lists must be non-empty, unique and at most 512 long — rules a writer enforces with `Spec.ValidateStrict()` while `Parse` stays tolerant of stored documents (v0.40.0). The test's divergence vocabulary is closed, so a sixth class has to be declared there.

## Examples

The `examples/` directory contains 8 standalone Go programs covering core workflows. Each is runnable with `go run .`:

1. `01-basic-prompt` — Parse and execute a template
2. `02-chat-agent` — Extract structured messages
3. `03-custom-resolver` — Extend the template engine
4. `04-tool-export` — Export tools to all provider formats
5. `05-template-composition` — Compose agents from skills via SpecResolver
6. `06-validation-and-debug` — Validate, dry-run, explain
7. `07-a2a-agent-card` — Generate A2A Agent Cards
8. `08-syntax-safety` — Write exons syntax as content: markdown fences, verbatim fences, raw blocks

Alongside them, `examples/dns-specialist.exons` is a worked agent document — the full frontmatter surface (execution, inputs, tools, requirements, memory, dispatch, verifications, registry, safety, constraints) on one realistic agent, for reading rather than running.

## Editor Support

VS Code syntax highlighting for `.exons` files is included in `editor/vscode/`.

## Lineage

go-exons evolves from [go-prompty](https://github.com/itsatony/go-prompty), inheriting its battle-tested template engine (lexer, parser, expression evaluator) while redesigning the public API for the agent specification use case.

## License

MIT — see [LICENSE](LICENSE).
