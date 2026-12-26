// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 The garm-provider-proxmox Authors

// Package version holds the build version. scripts/build.sh sets it at link time
// from the file VERSION.
package version

// Version is the version of garm-proxmox-ve.
var Version = "0.0.0-dev"

// UserAgent is sent with every Proxmox API request.
func UserAgent() string {
	return "garm-proxmox-ve/" + Version
}
