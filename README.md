# Anthropic Model 8 Free Desktop — Evaluation & Governance Rig

<img width="627" height="306" alt="images1" src="https://github.com/user-attachments/assets/bb6ade9b-8313-4790-9743-6ff39fbc0793" />

A lightweight **Go** desktop companion and evaluation policy tracker for **Anthropic Model 8** — mirroring the 14-day capability research hold, automated safety gating, and recursive self-improvement (RSI) evaluation checkpoints introduced in late-2026 governance workflows on Windows x64.
<img width="1536" height="1024" alt="images2" src="https://github.com/user-attachments/assets/89d47cf5-8fe7-42e5-ae56-8e942d980207" />

## Fourteen-Day Capability Hold and RSI Safety Checkpoints

Model 8 pairs frontier coding and reasoning scores with strict evaluation holds that pause autonomous training-kernel authoring and automated compute-multiplier searches until safety sign-offs complete.

- **Research Speed-Limit Ledger**: Tracks active hold windows, expiration timestamps, and approved capability categories in deterministic JSON.
- **Policy Gate Enforcement**: Flags tasks involving automated kernel synthesis or recursive optimizer loops for manual safety review.
- **Evaluation Dashboard Snapshots**: Keeps side-by-side coding benchmark cards and audit logs organized per evaluation run.
- **Zero External Dependencies**: Compiled Go binary runs cleanly offline on Windows 10/11 workstations.

<img width="733" height="408" alt="images3" src="https://github.com/user-attachments/assets/3ef947b5-07a2-40d2-955c-4564f5d99119" />

## Go Policy Gatekeeper CLI and Hold Schedule Verification

Use the included Go module (`files/cmd/model8-guard/`) to evaluate proposed task categories against the 14-day pilot speed-limit rules and emit structured compliance verdicts.

<img width="576" height="288" alt="images4" src="https://github.com/user-attachments/assets/b2bd99fc-62d8-442e-b410-ac4b3ca665a6" />

### Build & Run

```bash
go build -o model8-guard ./cmd/model8-guard
./model8-guard --task "general-code-review" --day 5
```
<img width="631" height="312" alt="images5" src="https://github.com/user-attachments/assets/cc4637d3-7bfa-45d5-b0f0-ee5fc49a0266" />

### Policy Matrix

| Task Class | Days 1–14 Status | Post-Hold Requirement |
| :--- | :--- | :--- |
| `general-code-review` | Permitted | Standard audit logging |
| `ui-prototyping` | Permitted | Standard audit logging |
| `training-kernel-opt` | Held (Review) | Signed safety checklist |
| `compute-search-auto` | Held (Review) | Dual governance sign-off |

### License

Apache-2.0.

<img width="2400" height="1256" alt="images6" src="https://github.com/user-attachments/assets/2429fe4b-7219-4849-82b0-0a28480e8700" />
