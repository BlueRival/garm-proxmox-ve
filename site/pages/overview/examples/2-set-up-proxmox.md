## Set Up Proxmox VE {#set-up}

Run `garm-proxmox-ve init` as root on the GARM host. It asks for your Proxmox administrator password and the runner settings. Then it creates a Proxmox user, an API token and a runner template, and writes the provider configuration file.

```shell Set up Proxmox VE
garm-proxmox-ve init --api-url https://pve1.example.lan:8006 --admin-user root@pam
```
