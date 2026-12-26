# Install

You need a working GARM (0.2 or later) with GitHub credentials and a
repository or organization. See the
[GARM quick start](https://github.com/cloudbase/garm/blob/main/doc/quickstart-systemd.md).
The commands below assume that GARM runs as the user `garm` and reads its
files from `/etc/garm`, as in the GARM documentation.

## 1. Install the provider on the GARM host

Pick a version on the
[releases page](https://github.com/BlueRival/garm-proxmox-ve/releases)
and your architecture (`amd64` or `arm64`):

```bash
VERSION=v0.1.0
ARCH=amd64
BASE=https://github.com/BlueRival/garm-proxmox-ve/releases/download/$VERSION
```

With the Debian package (installs `/usr/bin/garm-proxmox-ve`):

```bash
curl -fsSLO "$BASE/garm-proxmox-ve_${ARCH}.deb"
curl -fsSLO "$BASE/garm-proxmox-ve_checksums.txt"
sha256sum --check --ignore-missing garm-proxmox-ve_checksums.txt
apt install "./garm-proxmox-ve_${ARCH}.deb"
```

Or with the archive, on any Linux:

```bash
curl -fsSLO "$BASE/garm-proxmox-ve_linux_${ARCH}.tar.gz"
curl -fsSLO "$BASE/garm-proxmox-ve_checksums.txt"
sha256sum --check --ignore-missing garm-proxmox-ve_checksums.txt
tar -xzf "garm-proxmox-ve_linux_${ARCH}.tar.gz" garm-proxmox-ve
install -m 0755 garm-proxmox-ve /usr/bin/
```

Check it with `garm-proxmox-ve version`.

## 2. Prepare Proxmox VE with `init`

[`init`](init.md) creates the Proxmox user, its API token, the runner
template, and writes the provider configuration. Run it **on the GARM
host**, as root, so that it writes the files where GARM reads them. It
connects to Proxmox with an admin account that it only uses during the run:

```bash
garm-proxmox-ve init --api-url https://pve1.example.lan:8006 --admin-user root@pam
```

It asks for the password and the settings (VMID range, storage, bridge,
...), then writes:

| File | What |
| ---- | ---- |
| `/etc/garm/garm-proxmox-ve.toml` | Provider configuration ([reference](configuration.md)) |
| `/etc/garm/proxmox-token-secret` | Secret of the Proxmox API token |
| `/etc/garm/pve-root-ca.pem` | CA of the Proxmox certificate, when one is needed |

[Running it from another machine](init.md#running-it-from-another-machine)
explains the other ways to log in, for example with an admin API token.

## 3. Let GARM read the files

init creates the files for root only. Give them to the `garm` group:

```bash
chgrp garm /etc/garm/garm-proxmox-ve.toml /etc/garm/proxmox-token-secret
chmod 0640 /etc/garm/garm-proxmox-ve.toml /etc/garm/proxmox-token-secret
```

init keeps this owner and mode when you run it again.

## 4. Add the provider to GARM

Add this to the GARM configuration (`/etc/garm/config.toml`). init prints
the same block at the end:

```toml
[[provider]]
name = "proxmox"
provider_type = "external"
description = "Proxmox VE runners"
  [provider.external]
  config_file = "/etc/garm/garm-proxmox-ve.toml"
  provider_executable = "/usr/bin/garm-proxmox-ve"
  interface_version = "v0.1.0"
```

GARM 0.2.2 needs `v0.1.0` here when it runs scale sets.

Restart GARM, then check that it sees the provider:

```bash
systemctl restart garm
garm-cli provider list
```

## 5. Create a scale set or a pool

Both tell GARM which provider, template and size to use for a set of labels.
With a **scale set**, GARM asks GitHub for jobs, so nothing on your network has
to be reachable from the internet. With a **pool**, GitHub tells GARM about each
job through a webhook, which needs a public URL.

A scale set:

```bash
garm-cli scaleset add --org <organization ID> --provider-name proxmox \
  --name proxmox --image default --flavor small --os-type linux --os-arch amd64 \
  --min-idle-runners 0 --max-runners 4 --enabled
```

Its name is the label to use in `runs-on`. The
[GARM documentation](https://github.com/cloudbase/garm/blob/main/doc/scale-sets.md)
explains the rest.

A pool: find the ID of your repository with `garm-cli repo list` (or
`garm-cli org list`), then:

```bash
garm-cli pool add --repo <repository ID> --provider-name proxmox \
  --image default --flavor small --os-type linux --os-arch amd64 \
  --tags proxmox --min-idle-runners 0 --max-runners 4 --enabled
```

- `--image default` uses the template of the configuration file.
- `--flavor` is a VM size: `small` (2 vCPU, 4 GB), `medium` or `large`, see
  [flavors](configuration.md#flavorsname-vm-sizes).
- `--tags` are the labels to use in `runs-on`.
- `--min-idle-runners 0` creates VMs only when jobs are queued.

## 6. Check what the runners reach

Each runner VM calls GARM while it starts: it downloads its setup from the
**metadata URL** and reports its progress to the **callback URL**. Both must
use an address that the runner VMs can reach, on their bridge and VLAN:

```bash
garm-cli controller show
garm-cli controller update \
  --metadata-url http://192.168.1.50:9997/api/v1/metadata \
  --callback-url http://192.168.1.50:9997/api/v1/callbacks
```

With a pool, add the webhook in GitHub as the
[GARM documentation](https://github.com/cloudbase/garm/blob/main/doc/webhooks.md)
explains, or with `garm-cli repo webhook install <repository ID>` when the
GitHub credentials are allowed to manage webhooks.

## Updating

Install the new version as in step 1. There is nothing to restart: GARM
runs the provider program for each operation. Run `init` again after a
change on the Proxmox side, for example a new certificate: it keeps what
still works.
