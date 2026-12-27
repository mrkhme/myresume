# General instructions

- Prefer KISS, YAGNI and existing functionality.
- Read only task-relevant files.
- Keep responses and tool output concise.
- Prefer RTK for supported commands to reduce token usage.
- Use unfiltered output when exact results are required for correctness, security or debugging.
- Follow OpenSpec for behavioral changes.
- After implementing each OpenSpec change and running the relevant checks,
  rebuild the dev binary from the repository root with `go build -o bin/ ./cmd/myresume`.
  Before reporting completion, run `./bin/myresume version` (on Windows,
  `./bin/myresume.exe version`) and verify that it reports `dev`.
- Do not use competing planning workflows.
- Follow [docs/DEVELOPMENT.md](docs/DEVELOPMENT.md) where relevant.
- Never sacrifice correctness or security to save tokens.

## Parallel agents

- Assess dependencies before both specification and implementation. Spawn
  sub-agents and run independent work in parallel whenever doing so saves
  meaningful time. Keep trivial or tightly coupled work sequential.
- For multiple requested roadmap items, assign independent OpenSpec proposals
  to separate agents. Group items that deliver one capability. Check existing
  changes first and document dependencies between proposals.
- Within one proposal, parallelize independent research or scenario analysis.
  Keep one owner for each artifact and follow OpenSpec's artifact order.
  A proposal request never starts implementation.
- During implementation, agree on shared interfaces and acceptance criteria
  first. Assign independent tasks and their tests to agents in parallel,
  within or across changes requested for implementation.
- Give each agent the relevant context, scope, files it owns and expected
  checks. Agents share the workspace. Assign each file to one writer at a
  time, including shared task lists and the roadmap.
- The coordinating agent reconciles assumptions, reviews and integrates the
  results, updates shared progress and runs the relevant checks on the
  combined work.
