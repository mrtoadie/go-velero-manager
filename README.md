# go-kubediff

<div align="center">
    <img src="assets/img/header.svg" alt="kube-tools — kubediff">

[![License: MIT](https://img.shields.io/badge/license-MIT-blue?style=flat-square)](LICENSE) [![Release](https://img.shields.io/github/v/release/mrtoadie/go-kubediff?include_prereleases&style=flat-square&logo=github&logoColor=white)](https://github.com/mrtoadie/go-kubediff/releases) ![Platform](https://img.shields.io/badge/platform-linux%20amd64%20%7C%20arm64-blue?style=flat-square&logo=linux&logoColor=white) [![Downloads](https://img.shields.io/github/downloads/mrtoadie/go-kubediff/total?style=flat-square&logo=github&logoColor=white)](https://github.com/mrtoadie/go-kubediff/releases) [![AUR](https://img.shields.io/aur/version/kubediff?style=flat-square&logo=AUR&logoColor=white)](https://aur.archlinux.org/packages/kubediff) [![Last release](https://img.shields.io/endpoint?url=https%3A%2F%2Fraw.githubusercontent.com%2Fmrtoadie%2Fgo-kubediff%2Fbadges%2Fbadge.json&style=flat-square&logo=github)](https://github.com/mrtoadie/go-kubediff/releases)

</div>

**What changed in my cluster?**

Point-in-time snapshots of your Kubernetes resources, diffed field by field —
so you can answer _"what did I change since last week?"_, _"what drifted after
the node reboot?"_ or _"what did that Helm upgrade actually touch?"_ without
scrolling through `kubectl get all`.

Built in the same spirit as [go-clustercheck](https://github.com/mrtoadie/go-clustercheck): audit says _how healthy is my cluster_, kubediff says _what changed inside it_.

<!-- Screenshot/GIF: assets/img/screenshot.png — replace this comment with the image -->

## What it does

```bash
kubediff snapshot      # take a snapshot → JSON + Markdown in the context dir
kubediff diff          # compare the two newest snapshots
kubediff timeline      # object counts across your snapshots
```

Each `snapshot` run produces two files with a shared stem:

```
snap-minikube-20261130-221500.json   # normalized data, diff material
snap-minikube-20261130-221500.md     # human-readable inventory report
```

Everything is stored per cluster context:

```
~/kubetools/kubediff/
└── minikube/
    ├── snap-minikube-20261130-221500.json
    ├── snap-minikube-20261130-221500.md
    ├── snap-minikube-20261201-090000.json
    ├── snap-minikube-20261201-090000.md
    ├── report-minikube-20261201-090012.html
    └── timeline-minikube-20261224-101500.html
```

The directory is created on first write; override the root with `$KUBEDIFF_HOME`.

- The **JSON** file is the machine-readable capture — normalized, stable field order, ready for `kubediff diff`.
- The **Markdown** file is a clean inventory report: one section per kind, each object listed by namespace and name.
- The **HTML** report is a self-contained page (inline CSS, no JavaScript, no external assets) with one card per kind, green/red/blue rows for added/removed/changed and collapsible field-level diffs. The timeline has the same look as a matrix of kinds × snapshots.

### Normalization — the part that makes diffs useful

Raw cluster data churns constantly without anything meaningful changing. Every snapshot therefore strips:

- `status` — runtime truth, not desired state. The diff compares what the cluster is _told to be_
- `metadata.resourceVersion`, `uid`, `creationTimestamp`, `managedFields`, `generation`, `selfLink` — bookkeeping that rotates on every sync
- the `kubectl.kubernetes.io/last-applied-configuration` annotation — apply noise, not cluster state

The result: two snapshots of an untouched cluster diff to **zero changes**, and everything the diff reports is a real difference.

### Diffing

`kubediff diff` matches objects per kind by `namespace/name` and walks both versions recursively:

- **Added / removed** — objects that exist on only one side
- **Changed** — objects present in both, reported field by field with dot-joined paths (e.g. `spec.replicas: 2 -> 3`)
- **Named slices** — slices whose elements are maps with a unique `name` (`containers`, `initContainers`, `env`, `volumeMounts`, …) are matched by name and walked per element, so a container image bump reads as `spec.template.spec.containers[web].image`. Everything else (e.g. `args`, `ports`) is compared wholesale — one entry beats twelve fragmented lines

With no arguments, `kubediff diff` uses the two newest snapshots of the selected context (default: the context with the newest snapshot). Snapshots from different clusters live in separate directories and are never mixed — and if you hand it two files from different contexts, it prints a warning before trusting the result.

`kubediff diff` exits non-zero when there are differences, so it drops straight into CI or a cron job.

### Supported kinds

`namespaces`, `deployments`, `statefulsets`, `daemonsets`, `services`, `ingresses`, `configmaps`, `horizontalpodautoscalers`, `poddisruptionbudgets`

`namespaces` is cluster-scoped — it shows up in snapshots and diffs as an object with a bare name (no namespace prefix).

**Secrets are deliberately not captured.** Snapshot files are meant to be harmless — keep them around, commit them to a repo, paste them into an issue. Excluding secrets keeps every one of those scenarios safe by default.

## Requirements

- Linux (amd64 or arm64) — one static binary, no runtime dependencies
- A kubeconfig reachable via `$KUBECONFIG` or `~/.kube/config`
- **Read** access to the kinds you want to snapshot (`get`/`list` only)

## Install

### Arch Linux (AUR)

```bash
yay -S kubediff    # or: paru -S kubediff
```

### Prebuilt binaries

Binaries for linux/amd64 and linux/arm64 hang off the [latest release](https://github.com/mrtoadie/go-kubediff/releases/latest).

### From source

```bash
git clone https://github.com/mrtoadie/go-kubediff
cd go-kubediff
go build -trimpath -ldflags "-s -w" -o kubediff .
```

## Usage

```text
kubediff snapshot                                      capture all default kinds
kubediff snapshot -kinds deployments,services          capture a subset
kubediff snapshot -exclude kube-system,kube-public     skip namespaces
kubediff diff                                          compare the two newest snapshots
kubediff diff -html                                    write HTML report into context dir
kubediff diff -html -open                              … and open it in the browser
kubediff diff -context minikube -md                    pick a context, render markdown
kubediff diff old.json new.json                        compare two specific files
kubediff diff -kind deployments -namespace monitoring  restrict the diff
kubediff timeline -last 5                              object counts over time
kubediff timeline -html -open                          matrix as an HTML page
kubediff timeline -context minikube                    timeline for one context
kubediff -version                                      print version
```

Storage root: `~/kubetools/kubediff/<context>/`, overridable via `$KUBEDIFF_HOME`. Set `$KUBEDIFF_OPEN=1` to open HTML output in the browser by default.

Output example:

```
| kubediff dev
collecting from context "minikube"...
  configmaps:              12 objects
  deployments:              8 objects
  services:                14 objects
34 objects captured
written: /home/toadie/kubetools/kubediff/minikube/snap-minikube-20261130-221500.json
       + /home/toadie/kubetools/kubediff/minikube/snap-minikube-20261130-221500.md
```

## Documentation

**Wiki:** [Usage](https://github.com/mrtoadie/go-kubediff/wiki/Usage) · [Diffing](https://github.com/mrtoadie/go-kubediff/wiki/Diffing) · [Safety](https://github.com/mrtoadie/go-kubediff/wiki/Safety)

## Tested on

Developed on **Arch Linux** with **k3s** and **minikube** as reference environments.

| Platform                                                                                                                       | Notes                                    |
| ------------------------------------------------------------------------------------------------------------------------------ | ---------------------------------------- |
| ![Arch Linux](https://img.shields.io/badge/Arch%20Linux-1793D1?style=flat-square&logo=archlinux&logoColor=white)               | Primary development environment (x86_64) |
| ![minikube](https://img.shields.io/badge/minikube-326CE5?style=flat-square&logo=kubernetes&logoColor=white)                    | Local single-node testing                |
| ![k3s](https://img.shields.io/badge/k3s-FFC61C?style=flat-square&logo=k3s&logoColor=black)                                     | Multi-node Raspberry Pi 4 cluster        |
| ![Raspberry Pi OS](https://img.shields.io/badge/Raspberry%20Pi%20OS-A22846?style=flat-square&logo=raspberrypi&logoColor=white) | ARM64 / ARMv7                            |

## Design notes

- **Dynamic client, no boilerplate.** One generic List call per kind through `k8s.io/client-go/dynamic` — no generated clients, no informers, no caches. Small code, one query per kind.
- **Same kubeconfig rules as kubectl.** Honors `$KUBECONFIG` and the current context, so tooling composes naturally: switch context, snapshot, switch back.
- **Stable output.** Kinds sorted alphabetically, objects sorted by namespace/name — snapshots diff cleanly and reports read the same way every time.
- **Filters happen before diffing.** `-kind` and `-namespace` narrow the object sets inside the diff, so added/removed/changed stay consistent. A cluster-scoped `namespaces` object passes a namespace filter when its own name matches (e.g. `-namespace test3` reports the namespace itself being deleted).
- **Reports are static files.** The HTML renderer builds one document with inline CSS and escaped values (`html.EscapeString`) — no template runtime, no JavaScript, no external resources.

## 🛡️ Data Handling & Cluster Safety

Everything stays on your machine:

- **Read-only by design** — go-kubediff talks to the Kubernetes API with `get`/`list` requests only. It never creates, patches or deletes any resource.
- **Local storage only** — snapshots and reports are written to your local `~/kubetools/kubediff/` tree. Nothing is sent anywhere: no telemetry, no analytics, no phone-home, no cloud. The only network traffic is the conversation with your kube-apiserver.

## Part of the family

[![kube-tools](https://img.shields.io/badge/kube--tools-collection-58a6ff?style=flat-square)](https://mrtoadie.github.io/kube-tools/)

[![clustercheck](https://img.shields.io/badge/go--clustercheck-readiness%20audit-58a6ff?style=flat-square)](https://github.com/mrtoadie/go-clustercheck)
[![kubediff](https://img.shields.io/badge/go--kubediff-snapshot%20diff-58a6ff?style=flat-square)](https://github.com/mrtoadie/go-kubediff)
[![kubecontext-switcher](https://img.shields.io/badge/go--kubecontext-context%20switcher-58a6ff?style=flat-square)](https://github.com/mrtoadie/go-kubecontext-switcher)
[![velero-manager](https://img.shields.io/badge/go--velero--manager-backup%20tui-58a6ff?style=flat-square)](https://github.com/mrtoadie/go-velero-manager)

More at [mrtoadie.github.io](https://mrtoadie.github.io)

## License

MIT — see [LICENSE](LICENSE).
