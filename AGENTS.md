## Agent skills

### Issue tracker

Track issues in local Markdown under `.scratch/<feature-slug>/`. See `docs/agents/issue-tracker.md`.

### Triage labels

Use the five default triage labels in each issue’s `Status:` line. See `docs/agents/triage-labels.md`.

### Domain docs

Use a single-context layout with `GLOSSARY.md` and `docs/adr/`. See `docs/agents/domain.md`.

## Language

Write all code, code comments, and Git commit messages in English.
Provide help and documentation in both English and Simplified Chinese.
Keep examples and expected behavior equivalent across languages.

## Implementation

Follow the [English course plan](docs/en/course.md) and [Chinese course plan](docs/zh-CN/course.md). Use upstream K3s commit `e9ea7119a4f59ea0f01c66b2952abe376b10dd18` for comparison. Implement the orchestration layer independently. Preserve source attribution and copyright notices for adapted code. Builds and runtime must be independent of the local upstream checkout. Use Apache-2.0 for the project.

Use module `k3s-from-scratch`, Go 1.26.12 or later, binary `bin/k3s` and lab data directory `.local/k3s`. Introduce dependencies only when needed. Match upstream versions of urfave/cli v2.27.7, logrus v1.10.2, sigs.k8s.io/yaml v1.6.0, Kine v0.17.9 and Kubernetes v1.37.4-k3s1.

Use explicit constructors, contextual errors and context cancellation. Document goroutine ownership and shutdown. Introduce interfaces for concrete needs. Remove simulations from the default path as each real component arrives. Retain useful fakes in tests only.

## Delivery and verification

Keep one local branch per stage and one English Conventional Commit per coherent learning step. Branch each stage from the previous stage's last commit. Keep changes local.

Run gofmt, go vet and unit tests. Run race checks where applicable. Use native macOS or Linux for early stages, Docker for Linux integration and Linux VMs or hosts for complete node, systemd, networking and HA tests. Provide make lab-up, lab-status and lab-down with SERVERS and AGENTS settings for cluster labs. Record unavailable checks as unverified. Never count simulated outcomes as real integration results.

Maintain bilingual source guides, architecture diagrams, progress, stage navigation and three levels of exercises with separate answers. Track PLANNED, IMPLEMENTED, VERIFIED and BLOCKED independently from component simulation. For Linux labs, pull Docker Hub images on the development host for the target architecture and import them into the test host cache.
