## Overview {#points}

### One Runner per Job

A runner is the machine that runs a GitHub Actions job. GARM, a separate open source program from Cloudbase, asks GitHub for jobs. When GARM needs a runner, garm-proxmox-ve makes a copy of your Debian or Ubuntu template and starts it.

### Reserved VM Numbers

You can give each pool or scale set its own range of virtual machine numbers. garm-proxmox-ve never creates, changes or deletes a virtual machine outside the range you reserve for it.

### Memory for Other Virtual Machines

You can limit how much of the server's memory all your runners use together. If another runner would put you over the limit, garm-proxmox-ve won't create it. GARM tries again later.

### What You Need

You need Proxmox VE 8.4 or later and GARM 0.2 or later with GitHub credentials. Your Proxmox servers and runners need internet access. By default, each runner uses 4 GB of memory.

### Which Jobs You Can Run

The runners support only 64-bit x86 Linux. They run the code in your workflows inside your network, so use them only for repositories you trust.

### Our Own GitHub Jobs

We started with Impre-visible's garm-provider-proxmox. We now use garm-proxmox-ve to run our own GitHub Actions jobs on three separate Proxmox VE 9.3 servers.

## After Setup {#after-setup}

Give GARM permission to read the configuration and token files. Add the provider to GARM and restart GARM. Then create a scale set and use its name in your workflow's `runs-on` field. If you name the scale set `proxmox`, use `runs-on: proxmox`.

[Installation guide](https://github.com/BlueRival/garm-proxmox-ve/blob/main/docs/install.md)
