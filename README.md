# go-velero-manager

<div align="center">
    <img src="assets/img/header.svg" alt="kube-tools — velero-manager">

[![License: MIT](https://img.shields.io/badge/license-MIT-blue?style=flat-square)](LICENSE) [![Release](https://img.shields.io/github/v/release/mrtoadie/go-velero-manager?include_prereleases&style=flat-square&logo=github&logoColor=white)](https://github.com/mrtoadie/go-velero-manager/releases) ![Platform](https://img.shields.io/badge/platform-linux%20amd64%20%7C%20arm64-blue?style=flat-square&logo=linux&logoColor=white) [![Downloads](https://img.shields.io/github/downloads/mrtoadie/go-velero-manager/total?style=flat-square&logo=github&logoColor=white)](https://github.com/mrtoadie/go-velero-manager/releases) [![Last release](https://img.shields.io/endpoint?url=https%3A%2F%2Fraw.githubusercontent.com%2Fmrtoadie%2Fgo-velero-manager%2Fbadges%2Fbadge.json&style=flat-square&logo=github)](https://github.com/mrtoadie/go-velero-manager/releases)
</div>

Interactive TUI tool for managing [Velero](https://velero.io/) backups in [Kubernetes](https://kubernetes.io/). Built with Go and [huh](https://github.com/charmbracelet/huh).

## Features

- List all Velero backups with status, errors, warnings
- Multi-select backups for deletion
- Confirmation prompt before irreversible deletion
- Sorted by creation date (newest first)

![velero-manager](assets/screenshot_01.png)

## Requirements

- Go 1.19+
- [Velero](https://velero.io/) installed and configured
- [Kubernetes](https://kubernetes.io/) cluster access

## Install

```bash
git clone https://github.com/toadie/velero-manager.git
cd velero-manager go build -o velero-manager
./velero-manager
```

Or run directly:

```bash
go run main.go
```

---

## 🛡️ Data Handling & Cluster Safety

Everything stays between you and your cluster:

- **Local and explicit** — go-velero-manager performs no network
  calls except to your Kubernetes API server and the Velero CLI.
  No telemetry, no analytics, no phone-home, no cloud.
- **You are the operator** — unlike a pure audit tool, this one
  _can_ act: creating backups, schedules or deleting old backups
  happens only after an explicit confirmation in the TUI. Nothing
  runs on its own, nothing is scheduled by the tool itself, and
  no backup data passes through it — it talks to Velero, and
  Velero talks to your storage.

---

:white_check_mark: Tested and developed on [Arch Linux](https://archlinux.org/) and a [K3S](https://k3s.io/) cluster

## License

velero-manager is licensed under the [MIT License](LICENSE).
