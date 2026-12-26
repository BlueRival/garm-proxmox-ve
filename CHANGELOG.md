# Change log

## 0.0.1 - 2026-12-26

- New: the first release of garm-proxmox-ve. It creates a new Proxmox VE virtual machine for each GitHub Actions job and deletes it when the job finishes.
- Fixed: `init` names the option `--provider-api-url` when the address it holds cannot be used.
