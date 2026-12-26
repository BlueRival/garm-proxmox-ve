# garm-proxmox-ve

An open-source GARM provider for Proxmox VE, written in Go. Its home page is https://bluerival.com/oss/garm-proxmox-ve.

- `CONTRIBUTING.md` says how to work on it: "House rules" and "Build and test" for the code, "Releases" for how a
  change reaches users. Follow it.
- Before a commit, run `golangci-lint run` and `scripts/test.sh`.
- A pull request description has one `change_scope:` line: `revision`, `minor` or `major`, and a `## Change log`
  section that lists what a user would notice. Never set the version by hand, and never edit `VERSION`, `CHANGELOG.md` or
  `site/pages/overview/history.md`: the release bot writes them.
- `site` is the folder of the home page.
- Every change has a GitHub issue, and one pull request per issue. The description says `Closes #<number>`.
- Never run the program against a Proxmox server without the explicit approval of the person who owns that server.

## Procedures

Read the file in `.agents/` that matches the work before starting it. `.agents/index.md` lists them.
