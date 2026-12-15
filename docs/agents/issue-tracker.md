# Local Markdown issue tracker

Keep each feature in `.scratch/<feature-slug>/`. Create directories as needed.

- Write the spec in `spec.md`.
- Write each ticket in `issues/NN-<slug>.md`, starting at `01`.
- Record the triage label near the top on a `Status:` line using `triage-labels.md`.
- Append comments under `## Comments`.

To publish, create the corresponding file. To fetch a ticket, read it by path or number within the feature.

## Wayfinding

For `/wayfinder`, keep notes, decisions so far, and open questions in `.scratch/<effort>/map.md`.

- Put each question in `issues/NN-<slug>.md`. Set `Type:` to `research`, `prototype`, `grilling`, or `task`.
- List dependencies under `Blocked by: NN, NN`. All listed tickets must be resolved before work begins.
- Choose the lowest-numbered open, unblocked, unclaimed ticket. Save `Status: claimed` before starting.
- Append the result under `## Answer`, set `Status: resolved`, and add a summary and link under `## Decisions so far` in `map.md`.
