# Contributing to the GARM Proxmox Provider

Thank you for helping. Everyone who takes part follows the
[code of conduct](CODE_OF_CONDUCT.md). Bug reports, reports of setups where it works (or
not), documentation fixes and pull requests are all welcome.

- **A bug or a question:** open an
  [issue](https://github.com/BlueRival/garm-proxmox-ve/issues/new/choose).
  Remove tokens, passwords and webhook secrets from the logs you paste.
- **A security problem:** do not open an issue. See [SECURITY.md](SECURITY.md).
- **A larger change:** open an issue first, so we can agree on the approach
  before you write the code.

## House rules

- **English everywhere:** code, comments, commit messages, CLI output,
  errors, logs and docs.
- **Names:** `garm-proxmox-ve` for the program, the repository and the
  package; "GARM Proxmox Provider" in prose.
- **stdout belongs to GARM.** The provider commands print only the JSON that
  GARM expects on stdout. Everything else, logs included, goes to stderr.
- **No secrets** in the repository, in logs, in error messages or on command
  lines. Secrets come from files or environment variables. Test fixtures use
  values that are obviously not real.
- **Never touch a guest that is not ours.** The provider only acts on VMs
  inside its VMID range that carry its tags.
- **Small dependencies:** the Proxmox API goes through
  [go-proxmox](https://github.com/luthermonson/go-proxmox), wrapped in
  `internal/pve`. Do not write raw HTTP calls to Proxmox.

## Layout

| Path | What |
| ---- | ---- |
| `main.go` | Entry point: the GARM commands, `init`, `version` |
| `internal/provider` | The 7 commands of the GARM external provider interface |
| `internal/pve` | Thin layer over go-proxmox |
| `internal/cloudinit` | Runner user data, NoCloud ISO and snippets over SSH |
| `internal/config` | The TOML configuration file |
| `internal/setup` | `init`: role, user, token, template, configuration file |
| `internal/tui` | Questions and progress on the terminal |
| `internal/pvefake` | Mock Proxmox API for the tests |
| `internal/coderules` | Tests of the code rules that the linter does not have |
| `site` | The home page of the project |
| `scripts/smoke-test.sh` | Test on a real Proxmox node, see below |

## Build and test

You need Go (the version in [go.mod](go.mod); Go 1.21 or later downloads it
for you) on Linux or macOS.

```bash
go build -o garm-proxmox-ve .
scripts/test.sh
```

`scripts/test.sh` runs every test with the race detector. It fails when the
coverage or the number of tests is below `.github/metrics.json`. When yours are
higher, run `scripts/test.sh --write` and commit that file.

The tests run against a mock of the Proxmox API: they never need a real
server, and CI never uses one. When you use a new Proxmox API call, add it to
`internal/pvefake` with the same answers and errors as the real API, and add a
test.

Before you open a pull request, also run what CI runs:

```bash
golangci-lint run          # version 2.16.0, configuration in .golangci.yml
go mod tidy -diff
shellcheck scripts/*.sh .githooks/pre-commit
```

A hook runs the formatter, the linter and the compiler before each commit. Switch
it on once in your clone:

```bash
git config core.hooksPath .githooks
```

A lint rule is switched off only in `.golangci.yml`, with its reason. A test
fails on a `nolint` comment, and on a function that calls itself.

CI runs the tests on Linux x64 and arm64, because the processors turn a number
that is too large into different values. It also installs and starts the built
packages on both, because each has its own build.

### Optional: on a real Proxmox node

`scripts/smoke-test.sh` builds a branch on a Proxmox node, runs `init`,
and runs every provider command the way GARM does. It needs about 3 GB of
free RAM for a few minutes. See [docs/manual-testing.md](docs/manual-testing.md).

```bash
GARM_PROXMOX_VE_REF=my-branch bash -c "$(curl -fsSL https://raw.githubusercontent.com/BlueRival/garm-proxmox-ve/HEAD/scripts/smoke-test.sh)"
```

Use a test node or a VMID range that nothing else uses, and remove what the
test created with `smoke-test.sh cleanup`.

## Commits and pull requests

- One topic per pull request, with tests and docs updated in the same
  pull request.
- Commit subject in the imperative, under about 70 characters ("Retry
  the clone when the VMID is taken"). The body says why.
- CI must be green: lint, tests, scans, and an install of the packages.
- Fill in the pull request template. Its change scope sets the next version, and
  its change log is what users read about the release.
- New files start with the license header:

  ```go
  // SPDX-License-Identifier: Apache-2.0
  // Copyright 2026 The garm-provider-proxmox Authors
  ```

By contributing, you agree that your contribution is licensed under the
[Apache License 2.0](LICENSE).

## Who may approve a pull request

| Role | Who | May approve |
| ---- | --- | ----------- |
| Owner | The organization's admins, the `maintainers` team | Anything |
| Release manager | People the owners name, and a personal AI agent that an owner or a release manager directs | Their own work and internal work, never work from the public |
| Everyone else | | Nothing. Anyone may open a pull request and review one |

Nobody merges past a required test that failed, was skipped or did not run. Only
an owner approves an exception, case by case.

## Releases

Every merged pull request is a release. Nobody merges by hand.

1. Someone who may approve the pull request approves its newest commit, with a
   review or with the label `release`.
2. The release queue takes one pull request at a time. It puts the branch on top
   of `main`, raises the version by the change scope, and writes `VERSION`,
   `CHANGELOG.md` and the release history of the home page. Do not change those by
   hand.
3. When every check has passed, the release bot merges it. The tag of a release
   is `v` and the version.
4. The release builds the files again from the tag. It publishes them only when
   they are the same, byte for byte, as the files that were tested.

| Change scope | For | 1.4.2 becomes |
| ------------ | --- | ------------- |
| `revision` | A fix, or a change users do not notice | 1.4.3 |
| `minor` | A new feature. Existing setups keep working | 1.5.0 |
| `major` | A change that can break an existing setup | 2.0.0 |

`scripts/build.sh` builds what a release publishes: an archive and a `.deb`
package for amd64 and arm64, and the checksums. `scripts/test-build.sh` tests
them. Both need Debian or Ubuntu.

The steps are in a workflow that BlueRival's open-source projects share:
https://github.com/BlueRival/.github-oss. `.github/pipeline.json` holds what is
particular to this project.
