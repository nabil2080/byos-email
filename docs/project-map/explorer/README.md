# BYOS Project Explorer

Local static dashboard for the seven project areas and seven Mermaid diagrams.

## Requirements

- Node.js 20 or newer.
- No BYOS services, databases, credentials, or internet access are needed at runtime.
- Mermaid.js is pinned at `13.0.0` in this isolated directory. The browser loads it from local `node_modules`; no CDN is used.

## Install and launch

From the repository root, install the pinned Explorer dependencies once (internet access is required for this initial install):

```powershell
npm.cmd ci --prefix docs/project-map/explorer
```

Launch the local-only server:

```powershell
node docs/project-map/explorer/server.mjs
```

Open `http://127.0.0.1:4177`. The server binds only to loopback and serves the Explorer, `docs/project-map/`, and an explicit allowlist of reference Markdown files. It does not serve the repository root or secrets. Press `Ctrl+C` to stop it.

## Source of truth

- `../MASTER_INDEX.md` and `../STATUS_AND_CLASSIFICATION.md` own area classifications and evidence scope.
- The seven area documents own detailed implementation/design/evidence descriptions. The Explorer fetches and renders them rather than duplicating their full contents.
- `../diagrams/*.mmd` own editable Mermaid definitions; the Explorer renders each directly from that source.
- `data/areas.json` holds concise navigation metadata, subarea lists, component IDs, and supported relationship edges.
- `data/components.json` holds short component summaries and status/evidence pointers too structured for area Markdown extraction.
- `data/diagrams.json` holds diagram titles and descriptions.
- `verification/data/unknown-inventory.json` preserves the original investigation scope and links each initially unknown record to Explorer IDs.
- `verification/data/verification-results.json` stores item classifications, test runs, output artifact paths, limitations, and blockers. The Verification Dashboard derives status totals from the area and component JSON and test totals from these recorded runs.

When these facts change, update the relevant map documents and JSON metadata according to `../IMPLEMENTATION_UPDATE_RULES.md`. Refreshing the browser reads current local files; no frontend rebuild is needed.

## Capabilities

Search covers areas, subareas, components, documentation titles, and their supporting keywords. Area views show components, status/evidence details, related diagrams, source paths, references, and rendered area documentation. The Verification Dashboard filters components by area and status, searches component names, and opens item evidence and captured test output. The project map highlights documented relationships. Diagram views provide local Mermaid rendering, zoom/pan, a larger dialog, source links, and a readable error state.

## Offline behavior

After dependencies are installed, runtime scripts, CSS, JSON, Markdown, Mermaid sources, and Mermaid rendering code all come from the local repository. The app makes no remote requests. For a fresh checkout without internet, make the pinned npm cache or installed dependency directory available before launch.
