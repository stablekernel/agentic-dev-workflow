---
name: deploy-test
description: deploy the current branch to a lower environment via GitHub Actions
metadata:
  requires: [git, gh]
---

## Setup

- if no env: stop
  - env is the target environment and Pulumi stack name, e.g. `uk-li-dev`
- @implement
- @unit-test
- if test failures: stop
- `gh auth status`
- if not authenticated: show error, suggest `! gh auth login`, stop

## Workflow

- if workflow arg: workflow = arg
- else: workflow = file in `.github/workflows/` with `workflow_dispatch` and an `environment` input
- if more than one candidate: ask user which one, stop until answered
- if none: follow the Scaffold section below, stop

## Deploy

- branch = current branch
- git: add untracked files, commit, push `$branch`
- started = current UTC time, `date -u +%Y-%m-%dT%H:%M:%SZ`
- `gh workflow run $workflow --ref $branch -f environment=$env`
- if dispatch fails (403, 404, workflow not on default branch): show error and troubleshooting options, stop
- find the run this dispatch created (runs appear a few seconds after dispatch):
  - every 5s, up to 60s: `gh run list --workflow $workflow --branch $branch --event workflow_dispatch --created ">=$started" --limit 1 --json databaseId,url --jq '.[0]'`
  - if no run found: show error, stop; never fall back to an older run
  - run = `.databaseId`, run_url = `.url`
- `gh run watch $run --exit-status`
- if failed:
  - `gh run view $run --log-failed`
  - summarize failure (call out AWS/Pulumi auth errors explicitly), stop
- append to `docs/tickets/$ticket.changelog.md`: env, run URL, result

## Scaffold

- copy `workflow.yml` (next to this skill) to `.github/workflows/deploy.yml`
- if the Pulumi program needs a language runtime (Node, Python, Go, .NET): add the matching `actions/setup-*` step, pinned to a commit SHA
- tell user the one-time setup, then stop without dispatching:
  - merge `deploy.yml` to the default branch (`workflow_dispatch` only works from there)
  - create GitHub environment `$env`
  - set environment variables `AWS_DEPLOY_ROLE_ARN` and `AWS_REGION`
  - set environment secret `PULUMI_ACCESS_TOKEN`
  - create an AWS IAM role trusting GitHub OIDC for this repo and environment
  - ensure Pulumi stack `$env` exists
