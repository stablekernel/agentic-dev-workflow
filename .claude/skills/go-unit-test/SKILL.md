---
name: go-unit-test
description: run Go unit tests
---

## Setup

- if test name or pattern: tests = `-run ${name_or_pattern}`
- if no package: package = `./...`

## Test

```bash
go test -v $tests $package
```
