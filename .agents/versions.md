# New versions

- **Go:** `go.mod` names the version that builds the program. Move it to the newest release, in a pull request of its own.
- **golangci-lint:** the version is in `.github/hooks/before-check/action.yml` and in `CONTRIBUTING.md`. Change both.
- **govulncheck and actionlint:** the versions are in `.github/pipeline.json`. Dependabot does not read that file.
- **Proxmox VE:** the README names the oldest version that works, and lists what was tested. Add a line only for a
  version that a real server ran. `docs/manual-testing.md` says how.
- **GARM:** the program speaks the versions of the provider interface that `github.com/cloudbase/garm-provider-common`
  holds. A new version of the interface is a feature with its own issue.
