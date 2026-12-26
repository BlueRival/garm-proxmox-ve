# Configuration reference

The GARM Proxmox Provider reads a TOML file. GARM passes its path to the
provider (`config_file` in the GARM `[provider.external]` section).
`garm-proxmox-ve init` writes it for you, at
`/etc/garm/garm-proxmox-ve.toml` by default. A commented example is in
[examples/garm-proxmox-ve.toml](../examples/garm-proxmox-ve.toml).

The provider refuses unknown keys, so a typo is reported instead of being
ignored. Keep the file readable only by the user that runs GARM.

## Top level

| Key         | Default  | Description |
| ----------- | -------- | ----------- |
| `log_level` | `"info"` | `debug`, `info`, `warn` or `error`. Logs go to stderr, never to stdout (GARM reads stdout). |
| `log_file`  | none     | Also append logs to this file. GARM does not keep the stderr of successful calls, so this helps when debugging. |

## `[proxmox]`: the API connection

| Key                       | Default  | Description |
| ------------------------- | -------- | ----------- |
| `api_url`                 | required | URL of the Proxmox VE API, for example `https://pve1.example.lan:8006`. In a cluster, any node works. The `/api2/json` suffix is optional. |
| `token_id`                | required | API token ID, `user@realm!tokenname`, for example `garm@pve!provider`. |
| `token_secret_file`       | none     | File that holds only the token secret. Use this or `token_secret`. |
| `token_secret`            | none     | The token secret itself. Prefer `token_secret_file`. |
| `ca_cert_file`            | none     | PEM file of the CA that signed the API certificate, for example a copy of `/etc/pve/pve-root-ca.pem`. |
| `tls_fingerprint`         | none     | SHA-256 fingerprint of the API certificate, as shown in *node > System > Certificates* (hex, colons optional). The certificate is then accepted whoever signed it. Run init again after the certificate changes. |
| `insecure_skip_verify`    | `false`  | Do not check the API certificate at all. Last resort. |
| `request_timeout_seconds` | `60`     | Timeout of one API request. |

`ca_cert_file`, `tls_fingerprint` and `insecure_skip_verify` are mutually
exclusive. With none of them, the certificate must be signed by a CA the
system trusts (for example one from Let's Encrypt).

## `[vm]`: the runner VMs

| Key                | Default        | Description |
| ------------------ | -------------- | ----------- |
| `vmid_min`         | required       | First VMID the provider may use. |
| `vmid_max`         | required       | Last VMID the provider may use. The provider never creates, changes or deletes a VM outside `vmid_min`-`vmid_max`. |
| `ranges`           | none           | Named parts of the VMID range, such as `ranges = { team-a = [7000, 7009], team-b = [7010, 7019] }`. A pool or scale set gets its VMIDs only from the range that `vmid_range` in its `extra_specs` names. One without `vmid_range` gets only VMIDs that are in no named range. Ranges must not overlap. |
| `template`         | none           | Template (name or VMID) used when a GARM pool has the image `default`. |
| `nodes`            | all online nodes | Nodes that may run runners. In a cluster, a new runner goes to the allowed node with the most free memory. |
| `max_memory_mb`    | `0`            | Most memory in MiB for all runner VMs of this GARM together. A creation that would pass it fails with "the host is full", and GARM tries again. `0` means no limit. |
| `lock_file`        | none           | Required with `max_memory_mb`: an absolute path to a file that creations lock while they check the limit. The provider creates it. Provider configurations for the same host use the same file. |
| `pool`             | none           | Proxmox resource pool that runner VMs are added to. It must exist. |
| `clone_mode`       | `"linked"`     | `linked`: fast and small, the clone stays on the template storage. `full`: a full copy, on `storage` when set. LVM (not LVM-thin) cannot hold linked clones: init writes `full` for it, and the provider makes a full copy when Proxmox refuses a linked clone. |
| `storage`          | none           | Target storage of full clones. |
| `bridge`           | none           | Bridge of the runner network card (`net0`). Empty keeps the template network settings. |
| `vlan`             | `0`            | VLAN tag of `net0`. `0` means no tag. |
| `skip_backup`      | `false`        | Set `backup=0` on every disk of a new VM, so that Proxmox backup jobs skip the disks. A job for all guests still visits the VM and saves its configuration, and reports an error when the VM is deleted meanwhile: exclude the VMIDs in the job to prevent that. `false` keeps the setting of the template. |
| `cross_node_clone` | `false`        | Clone a template to another node. Only works when the template disks are on shared storage. Without it, the provider looks for a template with the same name on each node. |

A new VM takes the lowest free VMID. Its MAC address always comes from the API URL and the VMID, and with
the `iso` method it is also the DHCP client ID. So a DHCP server needs only as many addresses as the most VMs
that run at once, however many jobs run. With the `snippet` method, the guest picks its own client ID, and some
DHCP servers then reserve one address for each VM ever made.

## `[network]`: static addresses

Without this section the runner VMs use DHCP. With it, each VM has a static IPv4 address that follows from its
VMID: the VM with number `vmid_min` has `first_address`, and each next number has the next address. Keep the
whole range out of the DHCP server's range, and give each provider its own range. It needs the `iso` method.

```toml
[network]
first_address = "172.20.7.1/16"
gateway = "172.20.0.1"
nameservers = ["172.20.0.1"]
search = ["corp.example.com"]
routes = [{ to = "172.21.0.0/16", via = "172.20.0.85" }]
```

| Key             | Default  | Description |
| --------------- | -------- | ----------- |
| `first_address` | none     | Address of the VM with number `vmid_min`, with the prefix length of the network. |
| `gateway`       | required | Default gateway, in the same network and outside the range. |
| `nameservers`   | required | DNS servers. |
| `search`        | none     | DNS search domains. |
| `routes`        | none     | Routes besides the default one: `to` is a network, `via` a gateway in the network of the VMs. |

## `[cloud_init]`: how the runner setup reaches the VM

Each runner VM receives a cloud-init configuration that downloads the
GitHub Actions runner, registers it with GitHub through GARM, and starts it.

| Key            | Default                 | Description |
| -------------- | ----------------------- | ----------- |
| `method`       | `"iso"`                 | `iso`: the provider builds a small NoCloud ISO and uploads it through the API. `snippet`: it writes a snippet file over SSH and attaches it with `cicustom`. |
| `storage`      | `"local"`               | Storage that receives the ISO (content type "ISO image") or the snippet (content type "Snippets"). init creates `garm-cloudinit` for this. |
| `snippets_dir` | `"/var/lib/vz/snippets"` | Snippet method only: the snippets directory of `storage` on the nodes. |

The Proxmox API cannot upload snippets, hence the SSH connection of the
snippet method. Its settings go in `[cloud_init.ssh]`:

| Key                | Default  | Description |
| ------------------ | -------- | ----------- |
| `user`             | `"root"` | SSH user on the nodes. |
| `port`             | `22`     | SSH port. |
| `private_key_file` | required | Private key used to log in. |
| `known_hosts_file` | required | `known_hosts` file used to check the node host keys. |

`[cloud_init.ssh.hosts]` maps a node name to the address to connect to, for
example `pve1 = "192.0.2.11"`. By default the provider connects to the node
name.

## `[flavors.<name>]`: VM sizes

A GARM pool picks a flavor by name (`garm-cli pool add --flavor small`).
Each value that is 0 or missing keeps the template setting. Disks only grow.

| Key         | Description |
| ----------- | ----------- |
| `cores`     | Number of vCPU cores. |
| `memory_mb` | Memory in MiB. |
| `disk_gb`   | Minimum size of the boot disk in GiB. |
| `cpu_units` | CPU weight when the host is busy, 1 to 10000. Proxmox gives other guests 100, so with 10 a runner gets a tenth of the CPU time of such a guest. On an idle host it changes nothing. Needs the privilege `VM.Config.CPU`. |

The flavor `default` keeps the template hardware, unless you define
`[flavors.default]`. init writes `small` (2 cores, 4 GB, 20 GB), `medium`
(4, 8 GB, 40 GB) and `large` (8, 16 GB, 80 GB).

## GARM pool settings

| GARM pool field | Meaning for this provider |
| --------------- | ------------------------- |
| `image`         | `default` (the `vm.template` setting), or the name or VMID of another template. |
| `flavor`        | A `[flavors.<name>]` section, or `default`. |
| `extra_specs`   | Optional JSON settings for the VMs of this pool, below. |

`extra_specs` keys:

| Key                 | Description |
| ------------------- | ----------- |
| `cores`, `memory_mb`, `disk_gb` | Override the flavor. |
| `vmid_range`        | Name of the range in `vm.ranges` that the VMs get their VMIDs from. |
| `nodes`             | Override `vm.nodes`. |
| `bridge`, `vlan`    | Override `vm.bridge` and `vm.vlan`. |
| `extra_packages`    | Packages cloud-init installs at boot. |
| `disable_updates`   | Skip the package upgrade that cloud-init runs at boot. The template built by init is already up to date, so this makes runners start faster. |
| `enable_boot_debug` | Run the runner install script with `set -x`. |
| `runner_install_template`, `pre_install_scripts`, `extra_context` | The cloud-init options shared by all GARM providers, see [garm-provider-common](https://github.com/cloudbase/garm-provider-common). |

For example:

```bash
garm-cli pool update <pool ID> --extra-specs '{"disable_updates": true, "memory_mb": 2048}'
```
