# Code Guardian — CLAUDE.md

## What this is
Code Guardian is a reactive AI agent that reviews pull requests for security vulnerabilities and code quality issues. It is part of the larger CodeSentinel platform. This repo contains the agent service only.

## Module
github.com/Jinshuang-555/code-guardian

## How to run
```bash
# Install dependencies
go mod tidy

# Run the agent locally against a sample diff
go run main.go
```

## Required environment variables
Copy `.env.example` to `.env` and fill in values before running.
```
ANTHROPIC_API_KEY=sk-ant-...
```
Never commit `.env`.

## Project structure
```
agent/
  types.go      # Domain types: ReviewJob, ReviewResult, Finding, RiskLevel
  tools.go      # Claude tool definitions (flag_finding, set_summary)
  agent.go      # Core agent loop: Perceive → Reason → Act → Report
main.go         # Local test harness
```

## The agent loop
Every review runs through four steps:
1. **Perceive** — build context from the incoming ReviewJob (diff, author, repo)
2. **Reason** — single Claude API call with tool use; Claude flags findings and sets summary
3. **Act** — apply the 3-tier risk gate (low / medium / high) to determine overall risk
4. **Report** — return a structured ReviewResult

## Key conventions
- The agent is stateless — no memory between invocations. Context is always passed in.
- Fail open: if the Claude API call fails, log and return an error. Never silently block.
- All Claude interactions use tool use — never parse free-form text responses.
- Risk gate logic: overall risk = highest severity among all findings or Claude's assessment, whichever is greater.

## What is intentionally excluded
- Infrastructure lives in a separate repo (infra-eks)

## Stack
- Language: Go (Gin for HTTP when wired up)
- AI: Claude API via anthropic-sdk-go
- Messaging: Kafka (4 topics: pr-events, review-jobs, review-results, sec-scan)
- Storage: RDS (Postgres), OpenSearch, S3
- Infra: AWS EKS via Terraform, GitHub Actions CI/CD
- Observability: Grafana LGTM + OpenTelemetry
- Service mesh: Cilium eBPF