[![CLI CI](https://github.com/eclipse-iofog/iofogctl/actions/workflows/ci.yml/badge.svg)](https://github.com/eclipse-iofog/iofogctl/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/eclipse-iofog/iofogctl?include_prereleases)](https://github.com/eclipse-iofog/iofogctl/releases)
[![Go](https://img.shields.io/badge/Go-1.26.11-blue.svg)](https://go.dev/)
[![License](https://img.shields.io/badge/License-EPL--2.0-blue.svg)](LICENSE)
[![govulncheck](https://github.com/eclipse-iofog/iofogctl/actions/workflows/govulncheck.yml/badge.svg)](https://github.com/eclipse-iofog/iofogctl/actions/workflows/govulncheck.yml)
[![CodeQL](https://github.com/eclipse-iofog/iofogctl/actions/workflows/codeql.yml/badge.svg)](https://github.com/eclipse-iofog/iofogctl/actions/workflows/codeql.yml)

[![Linux amd64](https://img.shields.io/badge/linux--amd64-supported-2ea44f?style=flat&logo=linux&logoColor=white)](https://github.com/eclipse-iofog/iofogctl/releases)
[![Linux arm64](https://img.shields.io/badge/linux--arm64-supported-2ea44f?style=flat&logo=linux&logoColor=white)](https://github.com/eclipse-iofog/iofogctl/releases)
[![Linux armv6](https://img.shields.io/badge/linux--armv6-supported-2ea44f?style=flat&logo=linux&logoColor=white)](https://github.com/eclipse-iofog/iofogctl/releases)
[![Linux armv7](https://img.shields.io/badge/linux--armv7-supported-2ea44f?style=flat&logo=linux&logoColor=white)](https://github.com/eclipse-iofog/iofogctl/releases)

[![macOS amd64](https://img.shields.io/badge/macos--amd64-supported-2ea44f?style=flat&logo=apple&logoColor=white)](https://github.com/eclipse-iofog/iofogctl/releases)
[![macOS arm64](https://img.shields.io/badge/macos--arm64-supported-2ea44f?style=flat&logo=apple&logoColor=white)](https://github.com/eclipse-iofog/iofogctl/releases)
[![Windows amd64](https://img.shields.io/badge/windows--amd64-supported-2ea44f?style=flat&logo=windows&logoColor=white)](https://github.com/eclipse-iofog/iofogctl/releases)

Upstream: [eclipse-iofog/iofogctl](https://github.com/eclipse-iofog/iofogctl) · Development mirror: [Datasance/potctl](https://github.com/Datasance/potctl)

`iofogctl` and `potctl` are the command-line tools for installing, configuring and operating Eclipse ioFog and Datasance PoT clusters: control planes, edge nodes and the workloads that run on them. One code base builds both binaries. They have the same commands and differ in name, image registry, YAML `apiVersion` and documentation links.

Most resources are described in YAML files and applied with `deploy -f FILE`. The CLI keeps its configuration in `~/.iofog/v3`. There is no in-place upgrade from v3.7 or older deployments.

Release binaries are built for Linux (amd64, arm64, armv6, armv7), macOS (amd64, arm64) and Windows (amd64).

## Install iofogctl

Package repository: [iofog.datasance.com](https://iofog.datasance.com/)

Linux (DEB or RPM):

```bash
wget -q -O - https://iofog.datasance.com/iofogctl_installer.sh | sudo bash
sudo apt install -y iofogctl   # Debian, Ubuntu
# or
sudo yum install -y iofogctl   # RHEL, CentOS, Fedora
```

macOS (Homebrew):

```bash
brew tap eclipse-iofog/iofogctl
brew install iofogctl
```

## Install potctl

Package repository: [downloads.datasance.com](https://downloads.datasance.com/)

Linux (DEB or RPM):

```bash
wget -q -O - https://downloads.datasance.com/potctl_installer.sh | sudo bash
sudo apt install -y potctl   # Debian, Ubuntu
# or
sudo yum install -y potctl   # RHEL, CentOS, Fedora
```

macOS (Homebrew):

```bash
brew tap Datasance/potctl
brew install potctl
```

## Edge nodes run Edgelet

Edge nodes run [Edgelet](https://github.com/eclipse-iofog/edgelet), not the legacy Java `iofog-agent`. When you deploy an edge node with `deploy -f`, the CLI installs the Edgelet release pinned for this CLI release in [`versions.mk`](versions.mk). To install Edgelet on a host yourself, use the install script from its release page: [eclipse-iofog/edgelet](https://github.com/eclipse-iofog/edgelet/releases) or the [Datasance/edgelet](https://github.com/Datasance/edgelet/releases) mirror.

## Usage

```bash
potctl version
potctl connect --help
potctl deploy -f ecn.yaml
```

Replace `potctl` with `iofogctl` for the Eclipse ioFog binary.

Shell completion: run `potctl completion bash` (or `zsh`, `fish`, `powershell`) and follow the instructions it prints.

Documentation:

- potctl: [docs.datasance.com](https://docs.datasance.com). The command reference is generated into [`docs/potctl_md/`](docs/potctl_md/).
- iofogctl: [iofog.org](https://iofog.org/docs). The command reference is generated into [`docs/iofogctl_md/`](docs/iofogctl_md/).

## Build from source

Requires the Go version in `go.mod`. Build outside `$GOPATH` (Go modules):

```bash
make FLAVOR=iofog build       # iofogctl, written to bin/iofogctl
make FLAVOR=datasance build   # potctl, written to bin/potctl
# or
make iofogctl
make potctl
```

Install to `$GOPATH/bin`:

```bash
make FLAVOR=iofog install
```

## Run the tests

```bash
make test
```

Unit tests only (short mode):

```bash
make test-unit
```

## License

[EPL-2.0](LICENSE)
