# garm-proxmox-ve

<img src="https://bluerival.com/oss/garm-proxmox-ve/_assets/_mascot/icon_center_300.png" alt="The garm-proxmox-ve border collie" width="180" align="right">

[![Release](https://github.com/BlueRival/garm-proxmox-ve/actions/workflows/release.yml/badge.svg)](https://github.com/BlueRival/garm-proxmox-ve/actions/workflows/release.yml)
[![codecov](https://codecov.io/gh/BlueRival/garm-proxmox-ve/branch/main/graph/badge.svg)](https://codecov.io/gh/BlueRival/garm-proxmox-ve)
[![Quality Gate Status](https://sonarqube.us/api/project_badges/measure?project=BlueRival_garm-proxmox-ve&metric=alert_status)](https://sonarqube.us/summary/new_code?id=BlueRival_garm-proxmox-ve)
[![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/BlueRival/garm-proxmox-ve/badge)](https://scorecard.dev/viewer/?uri=github.com/BlueRival/garm-proxmox-ve)

**garm-proxmox-ve creates a new virtual machine on Proxmox VE for each GitHub Actions job and deletes it when the job finishes.**

[Home page](https://bluerival.com/oss/garm-proxmox-ve) | [Installation guide](docs/install.md) | [Change log](CHANGELOG.md)

If your team runs its own Proxmox VE servers, you can use virtual machines on those servers as GitHub Actions runners. Cloudbase's GitHub Actions Runner Manager (GARM) asks GitHub for jobs and calls garm-proxmox-ve to create the runners.

- **VM numbers:** garm-proxmox-ve never creates, changes or deletes a VM outside the range you reserve for it.
- **Memory:** You can set a limit on the total memory your runners use on a host.
- **Backups:** You can tell Proxmox VE to leave runner disks out of backups.
- **IP addresses:** You can assign a fixed IPv4 address to each VM number.
- **Scale sets:** With a scale set, you don't need a public URL for GARM.
- **License:** BlueRival makes garm-proxmox-ve available free under the Apache-2.0 license.

<br clear="right">

## How it works

```text
GitHub <──asks for jobs── GARM ──> garm-proxmox-ve ──> Proxmox VE
  ^                                                        │
  │                                                  new runner VM
  └───────── registers, runs one job, then is deleted ─────┘
```

- A **runner** is the machine that runs the jobs of a GitHub Actions
  workflow. Here, each job gets a fresh VM that nobody used before.
- [GARM](https://github.com/cloudbase/garm) (GitHub Actions Runner Manager)
  gets the jobs from GitHub and asks this provider for a VM.
- The provider clones a **template** (a VM that Proxmox copies to make new
  ones), starts the clone and deletes it when GARM says the job is done.

This project started from
[Impre-visible/garm-provider-proxmox](https://github.com/Impre-visible/garm-provider-proxmox).

## Install

On the GARM host, as a user that may use `sudo`:

```bash
base=https://github.com/BlueRival/garm-proxmox-ve/releases/latest/download
curl -fsSLO "$base/garm-proxmox-ve_amd64.deb"
curl -fsSLO "$base/garm-proxmox-ve_checksums.txt"
sha256sum --check --ignore-missing garm-proxmox-ve_checksums.txt
sudo apt-get install -y ./garm-proxmox-ve_amd64.deb
```

The [installation guide](docs/install.md) has the archive for other systems.

## Quick start

You need a running GARM. Then:

1. Install the provider on the GARM host.
2. Run `garm-proxmox-ve init`. It creates the Proxmox user, the API token and
   the template, and writes the configuration file.
3. Add the provider to the GARM configuration, and create a scale set.
4. In your workflows, use the name of the scale set:

   ```yaml
   runs-on: proxmox
   ```

[Install](docs/install.md) has the commands of each step.

## Requirements

- **GARM 0.2 or later**, with GitHub credentials.
- **Proxmox VE 8.4 or later, or 9.** A single node or a cluster.
- **A 64-bit x86 CPU.** The runners only need x86-64-v2: they work on CPUs
  from about 2010 on, even without AVX (for example a Xeon X5670).
- **Internet access** for the nodes and the runner VMs (GitHub, the
  Debian or Ubuntu mirrors, Docker).
- **Memory:** 4 GB for each runner that runs at the same time (2 vCPU, 4 GB,
  20 GB of disk by default).
- **A public HTTPS URL** only when GARM uses pools, which need GitHub
  webhooks. Scale sets need none.

Runners run the code of your workflows on your network: use them for
repositories you trust. See [SECURITY.md](SECURITY.md).

## Documentation

- [Install](docs/install.md): the provider, GARM and a first scale set.
- [Set up Proxmox with `init`](docs/init.md): the role, user, API token and
  template.
- [The runner VMs](docs/runners.md): what they have, and what to change in
  a workflow written for `ubuntu-latest`.
- [Configuration reference](docs/configuration.md) and an
  [example configuration](examples/garm-proxmox-ve.toml).
- [Required Proxmox privileges](docs/privileges.md), with the `pveum`
  commands.
- [Testing on a real node](docs/manual-testing.md), without GARM.

## Tested versions

| Proxmox VE | GARM  | Setup | Status |
| ---------- | ----- | ----- | ------ |
| 9.3        | 0.2.2 | Single node, LVM-thin | Runs our own GitHub jobs, with scale sets on three separate hosts |
| 8.4, 9.x   | 0.2.x | Single node or cluster | Covered by the tests against a mock Proxmox API |

If it works (or not) on another setup, please
[open an issue](https://github.com/BlueRival/garm-proxmox-ve/issues).

## Troubleshooting

Run the commands below on the GARM host.

**The job stays "Queued" and no VM is created.**
Check the label first: `runs-on` must be the name or a label of a scale set
(`garm-cli scaleset list`). A pool must have every label of `runs-on`
(`garm-cli pool list`), and needs a webhook in GitHub that reaches GARM. Then
look at the GitHub errors: `garm-cli org show <organization>` or
`garm-cli repo show <repository>` lists them under *Events*.
`403 Resource not accessible` means that the token lacks *Read and write*.

**A VM starts, but the runner never shows up in GitHub.**
The VM must reach the metadata and callback URLs of GARM
(`garm-cli controller show`), and the internet. Check the addresses, the
bridge and the VLAN of the runners. `garm-cli runner show <name>` shows the
messages that the VM sent while it started.

**The VM is not created, or the runner is in the `error` state.**
`garm-cli runner show <name>` shows the reason in *Provider Fault*. Common
ones: not enough free memory, a full storage, or no free VMID left in the
range. Free some space, or lower the number of runners.

**It stopped working after a change in Proxmox.**
For example a new certificate, a deleted API token, or a template removed by
hand. Run `garm-proxmox-ve init` again: it checks everything and repairs what
is missing.

## Contributing

Bug reports, tests on other setups and pull requests are welcome. Read
[CONTRIBUTING.md](CONTRIBUTING.md) first: it explains how to build, test
and release.

## License

Apache-2.0. See [LICENSE](LICENSE).
