# Agentic Development Workflow

This repository is a skeleton for a basic agentic development workflow. To try it in place, clone to a directory, start Claude or Cursor in that directory, then run one or more of the stages with a Jira ticket. To use it for a project, copy `.claude/skills/*` to your project's skills directory.

## Dependencies

- [sk-context-mcp](https://github.com/stablekernel/sk-context-mcp)

## Stages

- intake -- add a ticket to the project
- design -- ensure intake then create design
- implement -- ensure design then create implementation
- publish -- ensure implementation then publish as a pull request
- deploy-test \<env> -- ensure implementation then deploy the branch to \<env> (e.g. `uk-li-dev`) via GitHub Actions

## Deploy prerequisites

`deploy-test` dispatches a GitHub Actions workflow that has `workflow_dispatch` with an `environment` input. If the project has none, the skill scaffolds `.github/workflows/deploy.yml` (Pulumi + AWS OIDC) from `.claude/skills/deploy-test/workflow.yml` and stops with the one-time setup:

- merge the workflow to the default branch
- create a GitHub environment per target env, with variables `AWS_DEPLOY_ROLE_ARN`, `AWS_REGION` and secret `PULUMI_ACCESS_TOKEN`
- create an AWS IAM role that trusts GitHub OIDC for the repo
- create the matching Pulumi stack
