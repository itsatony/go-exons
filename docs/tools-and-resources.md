# Tools, MCP and resources: which field says what

An agent definition has **four** places that mention tools or MCP servers. They are not
synonyms. Each answers a different question, is resolved by a different party, and survives a
copy between tenants differently. Reading one as another is how a runtime ends up enforcing one
list while a UI displays another.

| Field | What it is | Names a concrete location? | Who resolves it | Declaration or narrowing? |
|---|---|---|---|---|
| `tools.functions[]` | Inline tool **definitions**: name, description, JSON-Schema parameters | No | Nobody — the document carries the whole definition | **Declaration** (adds tools) |
| `tools.mcp_servers[]` | A **URL-bound** MCP server: `name`, `url`, `transport`, optional `tools` | **Yes** — the URL | The runtime connects to the URL as written | **Declaration** (adds a server's tools); its `tools` list **narrows that one server** |
| `tools.allow` | Allow-list over the tool names offered **from every source** (inline functions, MCP servers, tools a runtime adds itself) | No | The runtime, by exact name match | **Narrowing** only — never adds a tool |
| `requirements.mcp[]` | An **abstract MCP capability** the definition needs (`dns-management`), with a logical credential ref and scope | No | A router maps the capability to a concrete server at runtime | **Declaration of need** (portable; adds nothing by itself) |
| `requirements.resources[]` with `kind: mcp_server` (or any kind) | A **logical resource** the definition needs (`ref: crm-tools`, `kind: mcp_server`) | No — `://` is refused | A registry binds the ref to a concrete coordinate per workspace (e.g. aigentverse `/resource-bindings`) | **Declaration of need**; on `kind: mcp_server` its optional `tools` (v0.47.0) **narrows that one connector** |
| `requirements.resource_modes.<kind>` (v0.40.0) | Per kind: `all`, `listed` or `none` | No | Read through `SpecRequirements.ResourceMode(kind)` | **Narrowing**: `listed` = only the resources entries of the kind, `none` = no resource of it; absent or `all` = unrestricted. `tools: all` is a confirmation only (below) |

## The two narrowings, and why each has three answers

A narrowing must be able to say three different things: *everything*, *only these*, and
*nothing*. Absent and empty must therefore mean different things, and a round trip must keep them
apart.

**Tools** already could, through `tools.allow` alone (since v0.32.0 the empty form survives a
round trip):

| `tools.allow` | `Spec.ToolMode()` | Meaning |
|---|---|---|
| absent (or no `tools:` block) | `all` | no narrowing — every tool from every source |
| `[]` | `none` | no tools at all |
| `[a, b]` | `listed` | only `a` and `b` |

`tools.allow` is the **only** place that says how much of the whole tool surface an agent gets: two spellings for one fact is a document
that can say both at once. `Spec.ToolMode()` therefore never reads `requirements.resource_modes`.

Absent `tools.allow` cannot say whether the author *chose* every tool or never decided. Two
consumers write that down as `requirements.resource_modes.tools: all`: aigentverse writes it when
the author picks "every tool", and atlas reads it on an API run: an agent whose tools were never
decided gets none there, a confirmed one gets every tool its caller may use (less the agent's
`safety.deny_tools`; atlas has exceptions of its own, e.g. for its guide agent). It is a **confirmation, not a narrowing**:

- write only `all`, and only while `tools.allow` is absent; beside a list, the list wins;
- `none` is not a way to switch tools off: it parses, `ToolMode()` still says `all`, and a runtime
  may refuse the whole agent (atlas does). To allow no tool, write `tools.allow: []`;
- `listed` is refused by `Parse` unless a resource of a kind named `tools` stands beside it.

**Resources** could not. `requirements.resources` declares what the definition NEEDS, and that
stays its whole meaning. The narrowing is a separate key, `requirements.resource_modes`, per kind:

```yaml
requirements:
  resources:
    - ref: churn-docs
      kind: corpus
  resource_modes:
    corpus: listed       # only churn-docs
    mcp_server: none     # no MCP server resources at all
    # folder: absent → all
```

`ResourceMode(kind)` returns the declared mode, or `all` when the kind has no key — **even when
`resources` declares entries of that kind**, because those are needs, not a narrowing. Every
document written before v0.40.0 therefore keeps its meaning: nothing is narrowed until an author
writes `listed` or `none`. `Parse` refuses `none` beside entries of the same kind (a need the mode
forbids) and `listed` with no entry of the kind (that is `none` spelled as a list nobody wrote);
`all` beside entries is valid. A prompt refuses the key, as it refuses `requirements.environment`.

## Which to write

- The agent should be offered **fewer tools** than its runtime has → `tools.allow`.
- The agent needs a capability any compliant server could provide, and the definition must stay
  portable → `requirements.mcp[]`.
- The agent may use **specific** MCP servers that each workspace binds for itself →
  `requirements.resources[]` with `kind: mcp_server` plus `resource_modes.mcp_server: listed`,
  or `resource_modes.mcp_server: none` when it may use none.
- The agent is pinned to one server at one address, and will never be copied into another
  tenant → `tools.mcp_servers[]`. The URL travels with every export; prefer a resource binding
  wherever the definition is shared.

go-exons attaches no meaning to a resource `kind` beyond its shape (`ResourceKindPattern`);
`corpus`, `toolset` and `mcp_server` are conventions of the runtimes that bind them. The one
exception (v0.45.0): a `corpus` entry may PIN its knowledge base in the definition with
`binding: {coordinate, label}`, which a registry prefers over its workspace binding for that ref.
Only `corpus`, only at scope org; the coordinate is the runtime's opaque id, never a URL, and grants
nothing.

The second exception (v0.47.0, vAudience/aigentverse#625): an `mcp_server` entry may NARROW its
connector to some of the server's tools with `tools: [outlook_send_mail]`. Absent is every tool the
server offers, as before; an empty list is refused (drop the entry, or set
`resource_modes.mcp_server: none`). Names are the runtime's own tool names, compared verbatim. The
list belongs to the definition, versioned and reviewed with it, never to the workspace binding that
other definitions share. ⚠ A reader on an older go-exons ignores the key and runs the connector
wide, so a runtime pins v0.47.0 before anyone relies on the list.

## Editing these fields without damaging the document

`exons.PatchSource(src, edits...)` (v0.40.0) edits `tools.allow`, `requirements.resources`,
`requirements.resource_modes.<kind>`, `skills`, `execution.provider` / `model` /
`reasoning_effort` and `display_name` in the frontmatter text. Every line outside the edited
entries stays byte for byte — comments, key order, unknown keys, credentials, templated values;
inside an edited entry only its key-line comment is carried over, and removing a block's last key
deletes the block. Prefer it over Parse → Serialize for a stored definition: `ExportFull` drops
credentials and comments, and `Engine.Parse` renders frontmatter tags. A writer runs
`Spec.ValidateStrict()` before publishing; PatchSource runs it on its result.

```go
out, err := exons.PatchSource(src,
    exons.SetToolsAllow([]string{}),                         // none
    exons.SetResourceMode("mcp_server", exons.ResourceModeNone),
)
if errors.Is(err, exons.ErrPatchRefused) { /* nothing was written */ }
```
