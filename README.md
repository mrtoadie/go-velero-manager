# go-velero-manager

<div align="center">
    <img src="assets/img/header.svg" alt="kube-tools — velero-manager">

[![License: MIT](https://img.shields.io/badge/license-MIT-blue?style=flat-square)](LICENSE) [![Release](https://img.shields.io/github/v/release/mrtoadie/go-velero-manager?include_prereleases&style=flat-square&logo=github&logoColor=white)](https://github.com/mrtoadie/go-velero-manager/releases) ![Platform](https://img.shields.io/badge/platform-linux%20amd64%20%7C%20arm64-blue?style=flat-square&logo=linux&logoColor=white) [![Downloads](https://img.shields.io/github/downloads/mrtoadie/go-velero-manager/total?style=flat-square&logo=github&logoColor=white)](https://github.com/mrtoadie/go-velero-manager/releases) [![AUR](https://img.shields.io/aur/version/velero-manager?style=flat-square&logo=AUR&logoColor=white)](https://aur.archlinux.org/packages/velero-manager) [![Last release](https://img.shields.io/endpoint?url=https%3A%2F%2Fraw.githubusercontent.com%2Fmrtoadie%2Fgo-velero-manager%2Fbadges%2Fbadge.json&style=flat-square&logo=github)](https://github.com/mrtoadie/go-velero-manager/releases)

</div>

**Interactive TUI for managing Velero backups in Kubernetes.**

Lists backups and schedules, creates new ones by namespace, and deletes old
ones — always after an explicit confirmation. Built with Go and
[huh](https://github.com/charmbracelet/huh).

<!-- Screenshot/GIF: assets/img/screenshot.png — replace this comment with the image -->

## Why

`velero get backups` prints a table you have to read; creating a schedule
means remembering flags and cron syntax; deleting something means typing the
name twice without a safety net. This tool turns those three jobs into a
menu: pick with the arrow keys, confirm with `Enter`, and see exactly what
you are about to touch before anything happens.

## Features

- **List backups** — status, age, error and warning counts at a glance
- **Create manual backups** — pick namespaces by name or take all
- **Create schedules** — presets for daily/weekly/monthly, or your own cron
- **List schedules** — with active/paused/failed markers
- **Delete backups** — multi-select with an explicit confirmation step
- **Backup details** — phase, duration, item counts and deduplicated error/warning messages from the logs
- **Paged output** — long lists page through 10 entries at a time

## Requirements

- Linux (amd64 or arm64)
- `velero` and `kubectl` on `PATH`, plus a working kubeconfig
- Velero installed in the `velero` namespace

## Install

### Arch Linux (AUR)

```bash
yay -S velero-manager    # or: paru -S velero-manager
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

## Documentation

**Wiki:** [Usage](https://github.com/mrtoadie/go-velero-manager/wiki/Usage) · [Safety](https://github.com/mrtoadie/go-velero-manager/wiki/Safety)

## Tested on

Developed on **Arch Linux** with **k3s** and **minikube** as reference environments.

| Platform                                                                                                                       | Notes                                    |
| ------------------------------------------------------------------------------------------------------------------------------ | ---------------------------------------- |
| ![Arch Linux](https://img.shields.io/badge/Arch%20Linux-1793D1?style=flat-square&logo=archlinux&logoColor=white)               | Primary development environment (x86_64) |
| ![minikube](https://img.shields.io/badge/minikube-326CE5?style=flat-square&logo=kubernetes&logoColor=white)                    | Local single-node testing                |
| ![k3s](https://img.shields.io/badge/k3s-FFC61C?style=flat-square&logo=k3s&logoColor=black)                                     | Backup source cluster                    |
| ![Raspberry Pi OS](https://img.shields.io/badge/Raspberry%20Pi%20OS-A22846?style=flat-square&logo=raspberrypi&logoColor=white) | ARM64 / ARMv7                            |

## Data Handling & Cluster Safety

Everything stays between you and your cluster:

- **Local and explicit** — go-velero-manager shells out to the `velero` and
  `kubectl` binaries you already have and reads your kubeconfig. No telemetry,
  no analytics, no phone-home, no cloud.
- **You are the operator** — unlike a pure audit tool, this one _can_ act:
  creating backups, schedules or deleting old backups happens only after an
  explicit confirmation in the TUI. Nothing runs on its own and no backup data
  passes through the tool — it talks to Velero, and Velero talks to your storage.
- **Deleting is final** — removing a backup deletes it in Velero, including its
  object storage data. There is no undo.

## Part of the family

[![kube-tools](https://img.shields.io/badge/kube--tools-collection-58a6ff?style=flat-square)](https://mrtoadie.github.io/kube-tools/)

[![clustercheck](https://img.shields.io/badge/go--clustercheck-readiness%20audit-58a6ff?style=flat-square)](https://github.com/mrtoadie/go-clustercheck)
[![kubediff](https://img.shields.io/badge/go--kubediff-snapshot%20diff-58a6ff?style=flat-square)](https://github.com/mrtoadie/go-kubediff)
[![kubecontext-switcher](https://img.shields.io/badge/go--kubecontext-context%20switcher-58a6ff?style=flat-square)](https://github.com/mrtoadie/go-kubecontext-switcher)
[![velero-manager](https://img.shields.io/badge/go--velero--manager-backup%20tui-58a6ff?style=flat-square)](https://github.com/mrtoadie/go-velero-manager)

More at [mrtoadie.github.io](https://mrtoadie.github.io)

## License

MIT — see [LICENSE](LICENSE).
