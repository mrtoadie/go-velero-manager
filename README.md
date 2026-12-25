# go-velero-manager

<div align="center">

![kube-tools — velero-manager](assets/img/header.svg)

[![License: MIT](https://img.shields.io/badge/license-MIT-blue?style=flat-square)](LICENSE)
[![Release](https://img.shields.io/github/v/release/mrtoadie/go-velero-manager?include_prereleases&style=flat-square&logo=github&logoColor=white)](https://github.com/mrtoadie/go-velero-manager/releases)
[![Platform](https://img.shields.io/badge/platform-linux%20amd64%20%7C%20arm64-blue?style=flat-square&logo=linux&logoColor=white)](https://github.com/mrtoadie/go-velero-manager/releases)
[![Downloads](https://img.shields.io/github/downloads/mrtoadie/go-velero-manager/total?style=flat-square&logo=github&logoColor=white)](https://github.com/mrtoadie/go-velero-manager/releases)
[![AUR](https://img.shields.io/aur/version/velero-manager?style=flat-square&logo=AUR&logoColor=white)](https://aur.archlinux.org/packages/velero-manager)
[![Last release](https://img.shields.io/endpoint?url=https%3A%2F%2Fraw.githubusercontent.com%2Fmrtoadie%2Fgo-velero-manager%2Fbadges%2Fbadge.json&style=flat-square&logo=github)](https://github.com/mrtoadie/go-velero-manager/releases)

</div>

Interactive TUI tool for managing [Velero](https://velero.io/) backups in [Kubernetes](https://kubernetes.io/). Built with Go and [huh](https://github.com/charmbracelet/huh).

## Features

- **List backups** — status, age, error and warning counts at a glance
- **Create manual backups** — pick namespaces by name or take all
- **Create schedules** — presets for daily/weekly/monthly, or your own cron
- **List schedules** — with active/paused/failed markers
- **Delete backups** — multi-select with an explicit confirmation step

## Documentation

Wiki: [Usage](https://github.com/mrtoadie/go-velero-manager/wiki/Usage) · [Safety](https://github.com/mrtoadie/go-velero-manager/wiki/Safety)

→ [Usage](https://github.com/mrtoadie/go-velero-manager/wiki/Usage) — menu, flags and the exact `velero` calls behind it
→ [Safety](https://github.com/mrtoadie/go-velero-manager/wiki/Safety) — what it touches, what it never touches

## Requirements

- Linux (amd64 or arm64)
- `velero` and `kubectl` on `PATH`, plus a working kubeconfig
- Velero installed in the `velero` namespace

## Install

### AUR (Arch Linux)

```bash
yay -S velero-manager
```

### Release binary

```bash
curl -LO https://github.com/mrtoadie/go-velero-manager/releases/latest/download/velero-manager-linux-amd64
chmod +x velero-manager-linux-amd64
sudo install -Dm755 velero-manager-linux-amd64 /usr/local/bin/velero-manager
```

On a Raspberry Pi or another arm64 box use the `velero-manager-linux-arm64` asset.

### From source

```bash
git clone https://github.com/mrtoadie/go-velero-manager.git
cd go-velero-manager
make build          # binary in bin/velero-manager
make install        # or: install -Dm755 bin/velero-manager ~/.local/bin/velero-manager
```

## Usage

```bash
velero-manager              # main menu
velero-manager --version    # print the version
```

The menu is navigated with the arrow keys, `Enter` confirms, `space` toggles items in the backup deletion list, `Ctrl+C` quits.

## Safety

- Nothing leaves your machine. velero-manager shells out to the `velero` and `kubectl` binaries you already have and reads your kubeconfig.
- Every destructive action asks for confirmation and lists exactly what it is about to touch.
- Deleting a backup removes it in Velero, including its object storage data — there is no undo.

---

✅ Tested and developed on [Arch Linux](https://archlinux.org/) and a [K3s](https://k3s.io/) cluster

## License

velero-manager is licensed under the [MIT License](LICENSE).
