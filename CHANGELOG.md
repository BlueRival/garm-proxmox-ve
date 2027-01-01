# Change log

## 0.0.8 - 2027-01-01

- SECURITY.md says that version 0 is strictly for non-production use, and that all our software is used at your own risk and has no warranty.
- SECURITY.md no longer promises a time for an answer or a fix for version 0.

## 0.0.7 - 2026-12-27

- Fixed: a VM that was just cloned was reported to GARM under a placeholder name, and could not be deleted until Proxmox VE listed its real name.

## 0.0.6 - 2026-12-26

- Internal: the project is marked as not shown on the website.

## 0.0.5 - 2026-12-26

- Changed: the home page of the Debian package is the GitHub repository.

## 0.0.4 - 2026-12-26

- Fixed: `init` trusted the certificate of the API address for GARM without asking, when no CA vouched for it.

## 0.0.3 - 2026-12-26

- Internal: the smoke test checks what it downloads.

## 0.0.2 - 2026-12-26

- Fixed: deleting a runner removed its VM number from the exclusion list of backup jobs.

## 0.0.1 - 2026-12-26

- New: the first release of garm-proxmox-ve. It creates a new Proxmox VE virtual machine for each GitHub Actions job and deletes it when the job finishes.
- Fixed: `init` names the option `--provider-api-url` when the address it holds cannot be used.
