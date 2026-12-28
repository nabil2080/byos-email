# Implementation Update Rules

## Contract

Every future implementation task must update documentation in the same task, once the actual implementation and checks are known. A task is not documentation-complete until the relevant current-state description and applicable editable diagrams match the resulting source.

## Required updates

1. Update the relevant area document in `docs/project-map/` with source paths, responsibilities, dependencies, established decisions, exact checks run, results, limitations and follow-up work.
2. Update the component row/status and evidence distinctions in `STATUS_AND_CLASSIFICATION.md`. Do not infer test execution from the existence of a test.
3. Update diagrams affected by the change. Architecture/service changes update `02-service-architecture.mmd`; email flow changes update `03-email-processing.mmd`; cryptographic boundary or key ownership changes update `04-security-crypto.mmd`; storage routing/provider changes update `05-storage.mmd`; user-facing feature changes update `06-product-functionality.mmd`.
4. Update `MASTER_INDEX.md` if a project area, component ownership or navigation relationship changes.
5. Record a newly established design or architecture decision, its evidence, and any superseded decision. Do not invent a decision to fill a blank.
6. Record tests actually executed with exact command, scope and concise raw output/reference. Record tests not run as not run.
7. Record remaining limitations and follow-up work, even when the implementation is considered done.

## Evidence and diagram quality

- Keep observed source behavior, design intent, historical evidence, assumptions and recommendations visibly separate.
- Use Mermaid as canonical diagram source under `diagrams/`. Keep diagrams small enough to read, use consistent component names and link each from its area file.
- Do not mark an entire area `COMPLETED_AND_VERIFIED` when only one subpath was exercised.
- Preserve report and test provenance: date, command, environment type (mock, local disposable, shared), and whether the run changed state.
- Never include secrets, access tokens, customer data or sensitive local environment values.

## Scope and maintenance

Update only relevant map files. Do not duplicate a detailed milestone report; link it. Do not create new milestone numbering as a substitute for categorization. If evidence cannot establish a behavior, label it UNKNOWN or NEEDS REVIEW and name the missing evidence. Architecture diagrams must describe current implementation, not proposed future design.

When embedding a diagram snapshot in an area document, update its `.mmd` canonical file and the embedded Mermaid block together. Diagram previews must remain editable text and match the current implementation.


## Explorer synchronization

The local BYOS Project Explorer is in `explorer/`. It reads the seven area Markdown files and Mermaid files directly, and uses `explorer/data/areas.json`, `components.json`, and `diagrams.json` for structured navigation, component summaries/evidence pointers, status labels, diagram titles, and relationship edges. When an implementation changes one of those facts, update the relevant area/status documentation and corresponding JSON entry in the same task. When a source diagram changes, the Explorer must render the updated `.mmd` file after refresh; keep its embedded Markdown snapshot synchronized as required above.

Do not edit Explorer UI components to restate detailed area prose. Keep detailed explanations in area Markdown and concise discovery metadata in JSON. Add a new component/area to the relevant data file so search, cards, and details stay generated from source data. See `explorer/README.md` for local launch and authority boundaries.
