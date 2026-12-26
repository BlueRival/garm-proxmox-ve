## Install the Provider on the GARM Host {#install}

Choose `amd64` or `arm64` to match the machine that runs GARM. On that machine, download the Debian package for garm-proxmox-ve, check its SHA-256 checksum and install it.

```shell Install garm-proxmox-ve
base=https://github.com/BlueRival/garm-proxmox-ve/releases/latest/download
curl -fsSLO "$base/garm-proxmox-ve_amd64.deb"
curl -fsSLO "$base/garm-proxmox-ve_checksums.txt"
sha256sum --check --ignore-missing garm-proxmox-ve_checksums.txt
sudo apt-get install -y ./garm-proxmox-ve_amd64.deb
```
