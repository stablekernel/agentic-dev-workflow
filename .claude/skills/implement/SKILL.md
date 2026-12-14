---
name: implement
description: implement the design for a ticket
---

## Setup

- always run named skills
- @design

## Branch

- branch = ticket
- if current branch != branch: `git checkout -b $branch`

## Implement

- doc = read `docs/tickets/$ticket.design.md`

- generate code that implements \<doc>:
  - include unit tests
  - do not test `main()`

- run unit tests
- save change log as Markdown to `docs/tickets/$ticket.changelog.md`
