# Add a feature or change what the program does

1. Take or open the issue, then make a branch from `main`.
2. A change that can break an existing setup needs the explicit approval of an owner on the issue before any code is
   written. That covers the configuration file, the options of `init`, the extra specs, the names of the published files,
   and what the program finds or deletes on a server.
3. Write the test first, and see it fail. A new Proxmox API call goes into `internal/pvefake` with the answers and
   errors of the real API.
4. Change the code. "House rules" in `CONTRIBUTING.md` hold.
5. Text from outside, such as a file, an extra spec or an answer of the API, gets a fuzz test when the program parses it.
6. Update the page in `docs` and `examples/garm-proxmox-ve.toml` in the same pull request.
7. Run `golangci-lint run` and `scripts/test.sh --write`, and commit `.github/metrics.json` when its numbers went up.
8. Open the pull request. Scope: `minor` for a new feature, `major` when an existing setup can break.
9. `.agents/release.md` says who may approve it.
