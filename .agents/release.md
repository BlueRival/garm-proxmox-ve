# Release

`CONTRIBUTING.md`, "Releases", describes the process. The points below are what an agent or a maintainer does by hand.

- `CONTRIBUTING.md`, "Who may approve a pull request", says who may approve what. An agent directed by an owner or a
  release manager is a release manager.
- Approve your own finished work, and internal work, without asking anyone: add the label `release`
  (`gh pr edit <number> --add-label release`).
- A pull request from Dependabot is internal work. Before you approve it, check that only versions change and that
  each pinned commit is the one of its release.
- A pull request from the public waits for an owner. Review it and comment; never approve, label or merge it. You
  often work through the GitHub account of your owner, so GitHub does not stop you: you do.
- A `major` change, and the release of 1.0.0, need an owner's explicit approval on the pull request.
- Never merge past a required test that failed, was skipped or did not run, and never switch a test off.
- Never merge by hand. The release bot merges once every required check passes.
- A push after the approval ends its turn: add the label again.
- When the queue says the branch does not apply on `main`, rebase it on `main`, push, and approve it again.
- A release that failed: fix the cause, then `gh workflow run release.yml -f tag=v<version>`. Never make a new tag
  for the same version.
