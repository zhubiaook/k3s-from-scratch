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
- Choose the lowest-numbered open, unblocked, unclaimed ticket. Save `Progress: claimed` before starting.
- Append the result under `## Answer`, set `Progress: resolved`, and add a summary and link under `## Decisions so far` in `map.md`.

## 本地 Markdown 议题

每个功能使用 `.scratch/<feature-slug>/`，需要时创建。规格放在 `spec.md`。议题从 01 编号，使用 `issues/NN-<slug>.md`。在开头的 `Status:` 行填写 `triage-labels.md` 中的分类，评论追加到 `## Comments` 下。创建文件即发布，按路径或功能内的编号读取。

使用 `/wayfinder` 时，将笔记、已定决策和开放问题记在 `.scratch/<effort>/map.md`。每个问题对应一个议题，`Type:` 为 `research`、`prototype`、`grilling` 或 `task`。用 `Blocked by: NN, NN` 记录依赖，全部解决后才能开始。选择编号最小、开放、未受阻且未被领取的议题，先写入 `Progress: claimed`。答案追加到 `## Answer`，设置 `Progress: resolved`，并在 `map.md` 的 `## Decisions so far` 下补充摘要和链接。
