# Security policy

The GARM Proxmox Provider holds a Proxmox API token and creates VMs that run
code from GitHub workflows, so security reports matter.

## Use at your own risk

- Version 0 of any software from BlueRival or its subsidiaries is strictly for non-production use.
  You use it at your own risk.
- You also use our production software, version 1 and newer, at your own risk. None of our software
  has a warranty.

## Reporting a vulnerability

Please do not open a public issue. Report it privately through
[GitHub security advisories](https://github.com/BlueRival/garm-proxmox-ve/security/advisories/new),
with the steps to reproduce it and the versions involved.

- We read every report.
- There is no service level (SLA) for version 0: we do not promise when a report is answered or when
  a problem is fixed.
- If we publish an advisory, it credits the reporter, unless they ask not to be named.

## Supported versions

Fixes go into the latest release only, with no promise of a time. See
[Updating](docs/install.md#updating).

## Verify a release

Each file of a release has a signed statement of which workflow built it, and
from which commit. GitHub's command line tool checks it:

```bash
gh release download v<version> --repo BlueRival/garm-proxmox-ve
gh attestation verify garm-proxmox-ve_amd64.deb --repo BlueRival/garm-proxmox-ve --signer-repo BlueRival/.github-oss
```

## Good to know

- Runner VMs run the code of the jobs they receive. On a public repository,
  a pull request from a fork can run a workflow on them unless you require
  an approval first: GitHub advises against self-hosted runners for public
  repositories.
- The provider's Proxmox user only has the privileges listed in
  [docs/privileges.md](docs/privileges.md), on its own pool, template,
  storages and bridge.
- GARM's API and web interface use plain HTTP by default: keep them on your
  local network. Publish only `/webhooks`, and only when you use pools.
