# Changelog

All notable changes to potctl / iofogctl are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- **Release SBOM files**: GoReleaser attaches `<cli>_<version>.cdx.json`, `<cli>_<version>.spdx.json` and `LICENSE-3RD-PARTY.md` from license-gen to each GitHub release.
- **SBOM**: `make sbom` writes `SBOM.md`, `LICENSE-3RD-PARTY.md`, `sbom.cdx.json` (CycloneDX 1.6) and `sbom.spdx.json` (SPDX 2.3) from `sbom.json` with license-gen v1.0.1. CI runs `make sbom-check`, which fails when the files are stale.
- **Second control plane in a namespace**: `deploy` of a Kubernetes control plane stops at once, before it changes the operator, when the namespace already has another ControlPlane, for example from a Helm install. When the operator refuses the ControlPlane (condition `conflict`), `deploy` shows the operator's reason instead of waiting for 10 minutes.
- **Edgelet upgrade without stopping microservices**: when the installed and the new Edgelet can both hand microservices over (`workload handover: yes` in `edgelet version --verbose`), the install scripts replace the embedded runtime while microservices keep running. The same applies to a rollback. An upgrade from an earlier Edgelet still drains the node first.
- **`install.sh --drain`**: stops all microservices of the embedded engine before the Edgelet binary is replaced.

### Fixed

- **WebAssembly shims on remote Agents**: without airgap, `deploy` of an Agent or a remote control plane with `package.wasm` finds the shims that it copied to the host. Before, it stopped with `WASM shim source missing`, because the install script looked for the files in another directory than the one they were copied to.
- **Deploying an Agent with `package.wasm` again**: `deploy` succeeds when the Controller already manages a RuntimeClass with the same name on the node, and keeps that RuntimeClass. Before, it stopped with an error before the Agent was provisioned.
- **Edgelet v1.1.5 upgrade with `package.wasm`**: `deploy` upgrades a node that runs Edgelet v1.1.5 or earlier with WebAssembly shims. Before, Edgelet ended the install commands when it stopped, because they looked like shims to it. The upgrade stopped halfway with exit code 137 or 143, and the node kept the earlier version with its services and microservices stopped. If this happened to a node, deploy the Agent again with this release.
- **Upgrade from Edgelet v1.1.5 with the embedded engine**: on systemd and OpenRC, each microservice starts once after the upgrade. Before, the old Edgelet still ran while the install script stopped the microservices, and it could start one again for a moment. The script now stops the `edgelet` service first. When the microservices do not stop, it starts the service again and replaces nothing.
- **Agent deploy on RHEL, AlmaLinux and similar systems**: `deploy` sees that Edgelet is ready. Before, it waited until its limit of 600 seconds, because `sudo` on these systems does not look in `/usr/local/bin`, where the `edgelet` command is. For the same reason, provisioning, `prune`, control plane deploy and delete, and loading images for airgap did not find the command. They now find it on these systems too.
- **RuntimeClass error in a successful deploy**: when the Controller already manages a RuntimeClass on a remote node, `deploy` no longer prints Edgelet's error message in red. It shows only that it keeps the RuntimeClass.
- **Edgelet uninstall**: on OpenRC, deleting an Agent waits until its microservices have stopped, for up to 120 seconds, before it removes the files. The uninstall also stops the microservices of the embedded engine on a one-service install when `shutdownPolicy` is `leave-running`, disables `edgelet.service` when `edgelet-containerd.service` is not installed, and removes the `edgelet-cgroup-prep` service on OpenRC.
- **Edgelet data-plane restart on OpenRC**: `rc-service edgelet-containerd restart` waits until the old data plane has drained, for up to 120 seconds (was 30). Before, the new one could start while the old one was still stopping microservices.
- **Edgelet upgrade on procd, SysV, Upstart, s6 and runit**: the start script no longer starts a separate `runtime-bootstrap` process next to the daemon, which runs containerd itself on these systems.
- **Edgelet download repository**: the CLI writes its release repository into `/usr/share/edgelet/install.sh` on the node. A newer Edgelet replaces that script with its own and keeps only this line. Without it, upgrades started by the Controller would download from the default repository.
- **Container engine in an Agent upgrade**: an upgrade from the Controller keeps the container engine of the node. Before, the scripts assumed the embedded engine. On a Docker or Podman node the upgrade then stopped with `Data-plane drain did not verify; binary was not replaced`, and the node kept its version. A rollback now also follows an engine that was changed after the install. If an earlier release deployed a Docker or Podman Agent, deploy it again with this release before you upgrade it from the Controller.
- **Edgelet version on Docker and Podman**: a rollback or a downgrade to Edgelet v1.1.5 or earlier starts the runtime of that version. Before, the daemon kept running the runtime of the other version, although `edgelet version` showed the right one.
- **Agent deploy on Alpine and other OpenRC systems**: `deploy` sees that Edgelet is ready. Before, it waited until its limit of 600 seconds, although Edgelet was running. This also applies to `deploymentType: container`.
- **New Edgelet version on Docker and Podman nodes**: `deploy` of an existing Agent restarts Edgelet, so that the new version runs. Before, `deploy` could report success while the old process kept running. This happened with Podman, and with Docker when the SSH user needs `sudo` for `docker`. These deploys now also keep a copy of the earlier version for a rollback. If an earlier release deployed a new version to such a node, deploy the Agent again or restart Edgelet.
- **New image for `deploymentType: container`**: `deploy` restarts the Edgelet container with the new image and settings. Before, a running container stayed as it was. On macOS and Windows, the container is replaced when its image has changed.
- **Edgelet as a native process on macOS**: `deploy` restarts a running Edgelet, so that it uses the new version.
- **Embedded engine after a reboot**: `deploy` of a new version sees that the engine runs, also when the node has emptied `/tmp`. Before, it replaced Edgelet without the upgrade steps, and the old engine kept running.
- **Edgelet upgrade with `/tmp` mounted `noexec`**: the install script unpacks the new binary under `/var/lib/edgelet`, because it runs the new binary once before it replaces the old one.
- **Deploy of an Edgelet version that is already installed**: `deploy` no longer replaces the binary when `sudo` on the node does not look in `/usr/local/bin`.
- **After an Edgelet upgrade that failed halfway**: running the upgrade again keeps the earlier version as the rollback target. Deploying the earlier version puts its binary back. Before, `deploy` reported success and the newer binary stayed.
- **Edgelet v1.1.5 with Docker or Podman on OpenRC**: `deploy` no longer installs `edgelet-containerd` on these nodes. Edgelet waited for it and did not start.
- **Init systems other than systemd and OpenRC**: Edgelet now starts on s6, on BusyBox init and on OpenWrt, where `deploy` failed or ended without a running service. On SysV init, Edgelet starts again after a crash. On OpenWrt there is no limit on restarts after crashes any more, and `deploy` of a new node stops when `/var/lib/edgelet` is in memory. The scripts now use the init system that runs, not one that is only installed. `deploy` ends with an error when Edgelet does not run 15 seconds after its start.
- **Agents with a `scripts` section**: with the default install script, `deploy` also puts its own `detect_init.sh`, probe and restart scripts on the node. Before, they were missing unless `dir` had a copy.
- **Cgroups on OpenRC**: Edgelet's services now start OpenRC's `cgroups` service first. On Alpine, where nothing else starts it, Edgelet ended with `cgroup mode could not be detected`. With an Edgelet later than v1.2.0-rc.1, `deploy` removes the boot service `edgelet-cgroup-prep`, because Edgelet prepares the cgroups of LXC and OrbStack machines itself at each start. Earlier versions keep it, also after a rollback.
- **Uninstall of Edgelet v1.1.5 after a containerd crash**: the uninstall also stops microservices that containerd no longer knows. It stops only processes of Edgelet's own containers, and none while containerd still runs.
- **Network restart on OpenRC**: with an Edgelet later than v1.2.0-rc.1, a restart of the network service no longer restarts Edgelet.
- **Deleting or detaching an Agent**: the uninstall also removes the network of the microservices, the bridge `edgelet0` and the shell completion file. Before, network interfaces stayed until the next reboot. Microservices that kept running after a stop of the service are stopped too. Before, they went on after the uninstall, and their data was deleted. All services that an earlier release left are removed, not only the first one found. When Edgelet or a microservice cannot be stopped, or something below the data directories stays mounted, the uninstall deletes no data. `delete` then shows the error and still removes the Agent from the namespace; finish on the host with `sudo sh /usr/share/edgelet/uninstall.sh --remove-data`. A disk mounted at `/var/lib/edgelet` or `/var/lib/edgelet-containerd` is emptied and stays mounted. On Docker and Podman nodes, the microservices and the network `edgelet` are removed too. Before, the containers kept running, and their data was deleted. Containers that Edgelet did not create stay, and so do those of an engine on another socket than the default one.
- **Download check**: the install script checks a downloaded Edgelet binary against the `SHA256SUMS` of its release. Before, it checked only when a checksum was given, and `--checksum-path` accepted any file whose name was in the list. A rollback that has to download the earlier version checks it against the checksum recorded at its installation. Without a version, the script accepts only a release of Edgelet, not of another product in the same repository.
- **SELinux on Edgelet nodes**: when Edgelet's SELinux policy is loaded on the node, `deploy` of another Edgelet version gives the new binary its label again. Deleting or detaching an Agent removes the policy.
- **AppArmor on Edgelet nodes**: with the embedded engine, the install script warns when the node has AppArmor but no `apparmor_parser`. Microservices then run without an AppArmor profile.

### Deprecated

- **`spec.services.natsServer`** in the Kubernetes control plane YAML is accepted and has no effect with an operator of this release. The NATS client port 4222 is on the `nats` Service, with TLS.

### Security

- Bump Go to **1.27.5** (`go.mod`, CI, CodeQL, govulncheck, release workflow, golangci-lint comment, README). Fixes GO-2026-7037, GO-2026-7039, GO-2026-7049, GO-2026-7051 and GO-2026-7052 in the standard library. golangci-lint moves to **v2.16.0** because v2.12.2 cannot load Go 1.27 code; its new `multiline-if-init` rule is disabled with the other legacy exemptions. govulncheck moves to **v1.11.0** to match the other component repos on Go 1.27.
- Bump **github.com/go-jose/go-jose/v4** to **v4.1.6** (GO-2026-6810).
- Bump **go.opentelemetry.io/otel**, **otel/metric** and **otel/trace** to **v1.47.0** (GO-2026-6974, GO-2026-6975).
- Bump **golang.org/x/net** to **v0.64.0** (GO-2026-7051, GO-2026-7052). This also moves x/crypto to v0.60.0, x/sys to v0.50.0, x/term to v0.48.0, x/text to v0.44.0 and x/sync to v0.25.0.
- Bump **github.com/pkg/sftp** to **v1.13.13** (GO-2026-7077).
- Bump **iofog-go-sdk** to **v3.9.7-rc.2** and the **iofog-operator** module to **v3.9.7-rc.10**, which carry the same Go and dependency fixes.

### Changed

- **Default host of system Agents on a remote control plane**: without `systemAgent.config.host`, `deploy` registers the SSH host of each Controller (`controllers[].host`) as the address where other Agents reach its router and NATS server. Before, it took the host of `controller.publicUrl`, which can be a load balancer, together with the port, for example `10.0.0.5:51121`, and other Agents could not connect. When the SSH host is a loopback or bind address, `deploy` uses `controller.publicUrl` and then `endpoint`, without the port. Before you deploy an existing remote control plane again, set `systemAgent.config.host` if Agents cannot reach the SSH host, for example a private or VPN address. If the registered address changes, the Controller renews the router and NATS certificates of that host and gives connected Agents the new address. Existing Services show the old address in `serviceEndpoint` until you deploy them again.
- **SSH to system Agents of a remote control plane**: after a deploy, commands such as `prune agent` connect to the SSH host of the Controller, also when `systemAgent.config.host` is another address. Before, they connected to the registered address.
- **Default time zone of an Agent**: a new Agent without `timeZone` gets `Etc/UTC`, the default of the Controller. Before, `deploy` wrote `Europe/Istanbul` to the node, and the next `deploy` of the same file changed it to `Etc/UTC`, which restarted the microservices of the embedded engine. An existing node keeps the time zone in its `config.yaml` until its configuration next changes on the Controller, for example with the next `deploy`. **Before that:** set `timeZone` in the Agent YAML if you want to keep another time zone.
- **One Edgelet service on systemd and OpenRC**: with an Edgelet later than **v1.2.0-rc.1**, `deploy` installs only the `edgelet` service, which runs the embedded containerd. `deploy` stops and removes `edgelet-containerd`. From v1.2.0-rc.1, microservices keep running during this change. From v1.1.5 and earlier, they stop and start once. Settings that you added to `edgelet-containerd`, for example a proxy, must be moved to `edgelet`; the install script prints a warning when it finds them. Edgelet v1.2.0-rc.1 and earlier still get two services, also after a rollback.
- **Host shutdown and service stop**: with an Edgelet later than v1.2.0-rc.1, a stop or restart of the `edgelet` service leaves the microservices of the embedded engine running, unless `shutdownPolicy` is `drain-all`. At a host shutdown, Edgelet stops them first, except on s6.
- **NATS data after a control plane is deleted**: with an operator of this release, the key for the stored messages stays in the namespace together with the NATS volumes. A control plane deployed again there can read them, if it uses the same Controller database. To remove the messages, delete the PVCs `js-data-nats-<N>` and the Secret `nats-jetstream-key-<name>`, or the namespace.
- macOS binaries now need macOS 13 or later, the minimum for programs built with Go 1.27.
- Component image pins: operator **3.9.7-rc.10**, controller **3.9.7-rc.8**, router **3.9.7-rc.4**, NATS **2.15.4-1-rc.1**. Edgelet binary **v1.2.0-rc.13** and edgelet image **1.2.0-rc.13**.
- **Homebrew**: a pre-release no longer replaces the Homebrew formula. Only a release does.
- `make vulncheck` and `make security-code` now install the pinned govulncheck (v1.11.0) and gosec (v2.30.0) on every run, so both are always built with the Go in use. A copy left over from an older Go could not load Go 1.27 packages. `make lint` installs golangci-lint v2.16.0 built with the current Go instead of using any golangci-lint on PATH, and `script/bootstrap.sh` installs v2.16.0 (was v2.12.2). gosec was unpinned (`@latest`).

## [v3.9.5] - 16-12-2026

### Changed

- Help text: shared strings no longer say "ioFog" (attach, detach, delete, configure, disconnect, prune, upgrade, rollback, the `--file` and `connect` flags), grammar fixes, and a short description for the root command. `deploy` describes what it does and drops the `route.yaml` example (there is no Route kind). "Edge Compute Network" becomes "cluster" (one control plane and the edge nodes connected to it); the `--ecn-addr` and `version --ecn` flag names stay. `upgrade` and `rollback` say they act on an Agent and that the Controller picks the version when `--semver` is not set.
- `documentation md` writes pages the docs site imports directly: front matter (title, description, audience), one H1, a language on every code block, no generation date, and the built-in namespace default. The pre-commit hook no longer patches the pages with `sed` and removes pages of deleted commands.
- The YAML kind reference moves into this repo as `docs/yaml/` (28 pages) and replaces the `schema.md` files under `docs/operators/`. `docs/docs.yaml` lists what docs.datasance.com publishes: the YAML kinds and the potctl command pages.
- Bump Go to **1.26.11** (`go.mod`, CI, CodeQL, govulncheck, release workflow, golangci-lint comment, README).
- Bump **iofog-go-sdk** to **v3.9.5** and the **iofog-operator** module to **v3.9.5**.
- Component image pins: operator, controller, and router **3.9.5**, NATS **2.15.3**. Edgelet binary stays **v1.1.4** and the edgelet image stays **1.1.4**.

### Component pairing

| Component | Pin |
|-----------|-----|
| CLI | `v3.9.5` |
| Go | `1.26.11` |
| iofog-go-sdk | `v3.9.5` |
| iofog-operator module | `v3.9.5` |
| operator image | `3.9.5` |
| controller | `3.9.5` |
| router | `3.9.5` |
| nats | `2.15.3` |
| edgelet binary | `v1.1.4` |
| edgelet image | `1.1.4` |

## [v3.9.4] - 09-11-2026

### Added

- Microservice and system microservice describe print `imagePullStatus` next to `errorMessage`, including an empty value. `failed` means the desired image is not on the device. `""` means no outstanding pull failure, which is also how an older Controller that omits the key decodes. Observed `status` stays as Controller sent it (`RUNNING` or `QUEUED`). `get` keeps that status word and still appends the registry text from `errorMessage`. After the pull succeeds, a leftover `lastError` suffix is history. Deploy YAML does not send this field.

### Fixed

- `deploy -f` of a Microservice whose name is only in `metadata.name` no longer sends `spec.name: ""`. Controller copies `spec.name` over `metadata.name`, so the empty string failed validation on both `POST /api/v3/microservices/yaml` and `PATCH /api/v3/microservices/yaml/{uuid}`. The CLI now writes the short microservice name into `spec.name`. A fully qualified `metadata.name` (`application/microservice`) with no `spec.application` also fills `spec.application`, because a short `spec.name` stops Controller from reading the application out of metadata. `metadata.name` may be `application/microservice` or the microservice name with `spec.application` set. An explicit `spec.name` that matches is kept. A conflicting `spec.name`, a conflicting `spec.application`, or a `spec.name` written as `application/name` is rejected before the Controller call.

### Changed

- Bump **iofog-go-sdk** to **v3.9.4** and the **iofog-operator** module to **v3.9.4-rc.2**.
- Component image pins: operator, controller, and router **3.9.3**, NATS unchanged**2.15.2**, edgelet binary **v1.1.3** / image **1.1.3**.

### Security

- Bump `google.golang.org/grpc` to **v1.83.2**. Clears **GO-2026-6443** (CVE-2026-84445): a gRPC server using xDS routing can panic on a request that has neither `:authority` nor `Host` (`http2Server.HandleStreams`, `http2Server.operateHeaders`, `RouteAndProcess`). gRPC comes in through airgap image copy (`internal/deploy/airgap` → `go.podman.io/image/v5/copy` → `github.com/containers/ocicrypt/keywrap/keyprovider`). Tidy against **iofog-operator v3.9.4-rc.2** selected v1.83.1 again; this pin holds v1.83.2. govulncheck then reports no findings in imported packages.
- Bump `golang.org/x/net` to **v0.62.0** (`x/crypto` **v0.58.0**, `x/sys` **v0.49.0**, `x/sync` **v0.24.0**, `x/text` **v0.43.0**, `x/term` **v0.47.0**). Clears **GO-2026-6860** (CVE-2026-78661) and **GO-2026-6866** (CVE-2026-97045) in `golang.org/x/net/html`. The CLI reaches `golang.org/x/net` through `k8s.io/client-go/rest` → `golang.org/x/net/http2`.
- Bump `go.podman.io/image/v5` to **v5.42.0**. Clears **GO-2026-6865**: `github.com/klauspost/compress` panics on a two-block frame (`fse.Compress`, `fse.Decompress`, `huff0.Compress1X`, `huff0.Compress4X`, `huff0.ReadTable`). The module was **v1.19.1**, fixed in **v1.20.2**; v5.42.0 selects **v1.20.3**. Compress comes in through airgap and offline image copy (`internal/deploy/airgap`, `internal/deploy/offlineimage` → `go.podman.io/image/v5` zstd). The same bump selects `go.podman.io/storage` **v1.65.0**, `github.com/moby/moby/client` **v0.6.2**, `github.com/moby/moby/api` **v1.56.1**, and `github.com/containerd/stargz-snapshotter/estargz` **v0.19.0**. govulncheck then reports no findings.

### Component pairing

| Component | Pin |
|-----------|-----|
| CLI | `v3.9.4` |
| Go | `1.26.10` |
| iofog-go-sdk | `v3.9.4` |
| iofog-operator module | `v3.9.4` |
| operator image | `3.9.4` |
| controller | `3.9.4` |
| router | `3.9.4` |
| nats | `2.15.2` |
| edgelet binary | `v1.1.4` |
| edgelet image | `1.1.4` |

## [v3.9.3] - 

### Added

- `container.supplementalGroups` on Application, Microservice, and MicroserviceTemplate YAML. Extra host group IDs let a non-root process join the group that owns a device node. A missing key leaves the stored list; `[]` clears it. Describe prints the key, including an empty list, so the next apply matches the Controller.

- Interactive `exec` sends the local terminal size when the session starts. On Unix it sends a new size when the window changes. Windows sends the size once at the start.

### Fixed

- Interactive `exec` forwards stdin to the remote PTY, including Ctrl+C, Ctrl+D, `exit`, and `logout`. The remote shell handles those keys. The local session ends when the remote side closes it, or when local stdin reaches EOF.

### Changed

- Bump **iofog-go-sdk** to **v3.9.3** and the **iofog-operator** module to **v3.9.3**.
- Component image pins: operator, controller, and router **3.9.3**, NATS **2.15.2**, edgelet binary **v1.1.3** / image **1.1.3**.

### Component pairing

| Component | Pin |
|-----------|-----|
| CLI | `v3.9.3` |
| Go | `1.26.10` |
| iofog-go-sdk | `v3.9.3` |
| iofog-operator module | `v3.9.3` |
| operator image | `3.9.3` |
| controller | `3.9.3` |
| router | `3.9.3` |
| nats | `2.15.2` |
| edgelet binary | `v1.1.3` |
| edgelet image | `1.1.3` |

## [v3.9.2] - 24-10-2026

### Added

- Optional `spec.auth.issuerCa` on Kubernetes, local, and remote control planes. Standard base64 of a PEM CA or a concatenated PEM bundle, for an external HTTPS issuer signed by a private CA. Empty uses the system trust store. The Kubernetes translator sets operator `Auth.IssuerCa` (`OIDC_ISSUER_TLS_BASE64_CA` in external mode). Local and remote deploy copy it to Edgelet `spec.auth.issuerCa`. A non-empty value that is not standard base64 is rejected.

### Fixed

- Edgelet provision commands quote the Controller URL, CA certificate, and provisioning key (`edgelet config --a`, `edgelet config cert`, `edgelet provision`), so values that contain spaces or shell metacharacters stay one argument.

### Changed

- Bump Go to **1.26.10** (`go.mod`, CI, CodeQL, govulncheck, release workflow, README).
- Bump **iofog-go-sdk** to **v3.9.2** and the **iofog-operator** module to **v3.9.2-rc.1**.
- Component image pins: operator, controller, and router **3.9.2**, NATS **2.15.1-1**, edgelet binary **v1.1.2** / image **1.1.2**.

### Component pairing

| Component | Pin |
|-----------|-----|
| CLI | `v3.9.2` |
| Go | `1.26.10` |
| iofog-go-sdk | `v3.9.2` |
| iofog-operator module | `v3.9.2` |
| operator image | `3.9.2` |
| controller | `3.9.2` |
| router | `3.9.2` |
| nats | `2.15.1-1` |
| edgelet binary | `v1.1.2` |
| edgelet image | `1.1.2` |


## [v3.9.1] - 12-10-2026

Promotes the v3.9.1-rc.1 line to GA. The operator module moves from **v3.9.1-rc.1** to **v3.9.1**.

### Changed

- Bump **iofog-operator** to **v3.9.1** (same Go **1.26.9** and **golang.org/x/net v0.60.0** as the rc tag).
- **iofog-go-sdk** stays at **v3.9.1**.

### Fixed

- Edgelet install now writes the CLI flavor's GitHub repo to `<share>/flavor.env`. A later host-side `install.sh --upgrade` keeps that repo (`Datasance/edgelet` for potctl) instead of falling back to `eclipse-iofog/edgelet`.

### Component pairing

| Component | Pin |
|-----------|-----|
| CLI | `v3.9.1` |
| Go | `1.26.9` |
| iofog-go-sdk | `v3.9.1` |
| iofog-operator module | `v3.9.1` |
| operator image | `3.9.1` |
| controller | `3.9.1` |
| router | `3.9.1` |
| nats | `2.15.1` |
| edgelet binary | `v1.1.1` |
| edgelet image | `1.1.1` |

## [v3.9.1-rc.1] - 12-10-2026

### Security

- Bump Go to **1.26.9** and **golang.org/x/net** to **v0.60.0** (`x/crypto` v0.57.0, `x/sys` v0.48.0, `x/sync` v0.23.0, `x/text` v0.42.0, `x/term` v0.46.0). Clears the HTTP/2 findings govulncheck reported on v3.9.0 (Go 1.26.6): HPACK encoder race (CVE-2026-97032), Trailer-header memory exhaustion (CVE-2026-78659), `SETTINGS_INITIAL_WINDOW_SIZE` CPU burn (CVE-2026-78669), and HTTP/2 flow-control refund (CVE-2026-78663). Call paths were `docker.Client.Close`, `install.NewKubernetes`, SSH folder create, and password prompt via `net/http` and `golang.org/x/net/http2`.
- Bump **iofog-go-sdk** to **v3.9.1** and the **iofog-operator** module to **v3.9.1-rc.1** (same Go and `x/net` pins). There is no `v3.9.1` operator module tag yet.

### Added

- Operator guides under `docs/operators/` for control plane (Kubernetes, local, remote), agents and edgelet bootstrap, workloads, RBAC, secrets, config maps, certificates, volumes, registries, catalog items, models, knowledge, runtime classes, NATS rules, services, and offline images. `docs/operators/edgelet-installation.md` now points at `docs/operators/agent/edgelet-bootstrap.md`.

### Fixed

- `describe` for Role, RoleBinding, and ServiceAccount prints Controller-style deploy YAML: `rules`, `roleRef`, and `subjects` at the document root, with ServiceAccount `applicationName` on metadata.

### Changed

- Component image pins: router **3.9.1**, NATS **2.15.1**. Operator image, controller image, and edgelet binary/image stay **3.9.0** / **v1.1.0** / **1.1.0** until those tags are published.

### Component pairing

| Component | Pin |
|-----------|-----|
| CLI | `v3.9.1` |
| Go | `1.26.9` |
| iofog-go-sdk | `v3.9.1` |
| iofog-operator module | `v3.9.1-rc.1` |
| operator image | `3.9.1-rc.1` |
| controller | `3.9.0` |
| router | `3.9.1` |
| nats | `2.15.1` |
| edgelet binary | `v1.1.0` |
| edgelet image | `1.1.0` |

## [v3.9.0] - 26-09-2026
Stable v3.9 release. Promotes component and module pins from the v3.9.0-rc line to GA.
### Fixed
- Airgap controller image collection: resolve Router, Debug, and NATS from the Controller catalog using v3.9 display names first (`Router`, `Debug`, `NATS`), with lowercase fallbacks.
### Changed
- Bump **iofog-go-sdk** to **v3.9.0**
- Bump **iofog-operator** to **v3.9.0**
- Component pins: operator / controller / router **3.9.0**, NATS **2.15.0**, edgelet binary **v1.1.0** / image **1.1.0**
### Component pairing
| Component | Pin |
|-----------|-----|
| CLI | `v3.9.0` |
| operator | `3.9.0` |
| controller | `3.9.0` |
| router | `3.9.0` |
| nats | `2.15.0` |
| edgelet binary | `v1.1.0` |
| edgelet image | `ghcr.io/<registry>/edgelet:1.1.0` |

## [v3.9.0-rc.4] - 22-09-2026

### Added

- Fleet Knowledge: `deploy -f`, attach/detach, get/describe/delete
- Microservice `spec.knowledge`; `deploy --patch-knowledge` (combinable with `--patch-model`)
- Describe agent knowledge fields (`knowledgeStatus`, `activeKnowledge`, `knowledgeLastUpdate`); `get all` knowledge table

### Fixed

- Describe agent `modelLastUpdate` treated as Unix milliseconds (same RFC3339 conversion as `lastStatusTime`)
- Fat edgelet OTA: drain and verify the data plane before replacing the edgelet binary.

### Changed

- Pin **iofog-go-sdk** to **v3.9.0-rc.6**
- Describe agent status uses a stable field order and prints host fog metrics (`systemCpus`, `systemTotalMemory`, `systemTotalDisk`, OS/kernel). `cpuUsage` is cores (100 = 1 core) for agent and microservice; `systemTotalCPU` stays host utilization %.

## [v3.9.0-rc.3] - 20-09-2026

### Added

- Microservice volume mapping `scope` (`private` default, or `shared`) when `type` is `volume`.
  `deploy -f` accepts it; `describe` prints Controller’s value. Omit on write → Controller stores `private`.

### Changed

- Bump **iofog-go-sdk** to **v3.9.0-rc.4**
- Component pins: controller **3.9.0-rc.5**, edgelet binary **v1.1.0-rc.3** / image **1.1.0-rc.3**

## [v3.9.0-rc.2] - 18-09-2026

### Added

- `get` / `describe` microservice: print Controller `lastError`, `lastErrorAt`, and `restartCount`. `get` adds a compact crash summary when those fields are set; `describe` always prints them (`lastErrorAt` as a timestamp). Empty extras stay quiet on `get` for older Controllers. Distinct from current `errorMessage`.

## [v3.9.0-rc.1] - 17-09-2026

### Breaking

- Remove agent HAL/BLE fields `deviceScanFrequency`, `bluetoothEnabled`, and `abstractedHardwareEnabled`. Keep `edgeGuardFrequency`.
- Registry YAML: drop `isSecure`, `requiresCert`, and `certificate`. Use `type` (`oci` or `hf`), `ca`, and `insecure`. Email is optional.

### Added

- `deploy -f` for `kind: Model`, `RuntimeClass`, and `MicroserviceTemplate`
- `attach` / `detach` model and runtimeclass to agents by name
- `get` / `describe` / `delete` for model, runtimeclass, and microservice-template
- Microservice `spec.template` and `spec.models`; `deploy --patch-model` patches the catalog only (Controller decides rebuild)
- Describe microservice: models catalog, `podId`, and container 3.9 fields (`runAsGroup`, `entrypoint`, `tmpfs`, `devices`, …)
- Describe agent: parsed `runtimeClasses`, `availableCdiDevices`, `modelStatus`, `activeModels`, and `modelLastUpdate`
- `get all` includes a models table

### Fixed

- `get controllers` lists Running/Pending Kubernetes controller pods only (skips Failed, Succeeded, and terminating) and no longer persists those pods in namespace config

## [v3.8.3-rc.2] — September 2026

### Fixed

- `get` and NATS wide tables pad with spaces so headers such as AGENT `ENGINE` align regardless of terminal tab width
- Unprovisioned agent rows include the ENGINE column

### Security

- Bump `golang.org/x/crypto` to **v0.56.0** for **GO-2026-6354** and **GO-2026-6355** (SSH channel deadlock DoS)

## [v3.8.3-rc.1] — August 2026

v3.8.3 release candidate. Bumps Go, SDK, operator, and component pins to the v3.8.3-rc.1 line.

### Changed

- Bump Go to **1.26.6**
- Bump **iofog-go-sdk** and **iofog-operator** to **v3.8.3-rc.1**
- Component pins: operator/controller/router **3.8.3-rc.1**, NATS **2.14.5-rc.1**, edgelet binary **v1.0.3-rc.1** / image **1.0.3-rc.1**

### Component pairing

| Component | Pin |
|-----------|-----|
| CLI | `v3.8.3-rc.1` |
| operator | `3.8.3-rc.1` |
| controller | `3.8.3-rc.1` |
| router | `3.8.3-rc.1` |
| nats | `2.14.5-rc.1` |
| edgelet binary | `v1.0.3-rc.1` |
| edgelet image | `ghcr.io/<registry>/edgelet:1.0.3-rc.1` |

## [v3.8.2] — August 2026

Stable v3.8 patch release. Bumps operator and edgelet pins; improves airgap scoping, remote edgelet install orchestration, and deploy SSH preflight; clears govulncheck findings from v3.8.1.

### Added

- Per-controller `airgap` flag and platform-scoped image transfer
- SSH host-key preflight before parallel control plane deploy
- Remote edgelet install: split service start from readiness polling; isolated WASM staging path
- Edgelet release binary downloads honor `package.version`

### Changed

- Bump **iofog-operator** to **v3.8.2**; component pins: operator/controller/router **3.8.2**, NATS **2.14.3-2**, edgelet binary **v1.0.2** / image **1.0.2**
- Edgelet OTA: restart embedded containerd only when embed bundle hash changes
- Bump `go.podman.io/image/v5` to **v5.41.0** (`github.com/ProtonMail/go-crypto/openpgp` via `containers_image_openpgp` build tag)
- Bump `google.golang.org/grpc` to **v1.82.1** and `golang.org/x/text` to **v0.39.0**

### Fixed

- Airgap: normalize `arch` from `archId` for validation and image collection
- Remote edgelet manifest cleanup uses sudo on the target host
- WASM manifest reads use `ReadValidatedFile` (gosec G304 path-traversal hardening)

### Security

- Resolve **GO-2026-5932** by upgrading `go.podman.io/image/v5` to v5.41.0; remove documented govulncheck exception
- Bump `google.golang.org/grpc` for **GO-2026-6061**
- Bump `golang.org/x/text` for **GO-2026-5970**

### Component pairing

| Component | Pin |
|-----------|-----|
| CLI | `v3.8.2` |
| operator | `3.8.2` |
| controller | `3.8.2` |
| router | `3.8.2` |
| nats | `2.14.3-2` |
| edgelet binary | `v1.0.2` |
| edgelet image | `ghcr.io/<registry>/edgelet:1.0.2` |

## [v3.8.1] — July 2026

Stable v3.8 patch release. Bumps SDK, operator, and edgelet pins; adds fog node OTA semver targeting and hardens edgelet redeploy/containerd orchestration.

### Added

- `upgrade agent` / `rollback agent --semver` for targeted fog node version OTA via SDK `UpgradeNode` / `RollbackNode`
- ConfigMap `useVault` in deploy, describe, and `get configmaps`
- SSH keep-alive and streamed output for long-running remote edgelet installs
- `version --ecn`: NATS and debugger component image lines

### Changed

- Bump Go to **1.26.5**; **iofog-go-sdk** and **iofog-operator** to **v3.8.1**
- ConfigMap `immutable` is optional in YAML; updates preserve existing `immutable` / `useVault` when omitted
- Edgelet install redeploy: detect active engine and installed version; defer and deduplicate `edgelet-containerd` restarts (WASM + OTA)
- Edgelet readiness scripts: case-insensitive daemon status parsing and embedded-engine `runtime.engineReady` gate
- Offline/airgap image transfer: shared container-engine handling via airgap package

### Fixed

- Redundant `edgelet-containerd` restart on redeploy/OTA when WASM install already restarted the engine
- ConfigMap PATCH semantics when `immutable` or `useVault` are not set in deploy YAML

### Security

- Documented govulncheck exception **GO-2026-5932** (`golang.org/x/crypto/openpgp` via `go.podman.io/image/v5` image signature handling) until upstream migrates off the deprecated package; see `SECURITY.md`.

### Known limitations

- **GO-2026-5932**: CLI builds use `containers_image_openpgp` for cgo-free release binaries; `golang.org/x/crypto/openpgp` remains on the call path for airgap/offline image copy with no upstream fix available.

### Component pairing

| Component | Pin |
|-----------|-----|
| CLI | `v3.8.1` |
| operator | `3.8.1` |
| controller | `3.8.1` |
| router | `3.8.1` |
| nats | `2.14.3-1` |
| edgelet binary | `v1.0.1` |
| edgelet image | `ghcr.io/<registry>/edgelet:1.0.1` |

## [v3.8.0] — June 2026


First greenfield v3.8 release candidate. Dual-flavor build (`potctl` / `iofogctl`) from a single codebase; no in-place upgrade from potctl- or v3.7.

### Added

- Dual mirror: canonical [Datasance/potctl](https://github.com/Datasance/potctl), upstream [eclipse-iofog/iofogctl](https://github.com/eclipse-iofog/iofogctl)
- `KubernetesControlPlane`, `RemoteControlPlane`, and `LocalControlPlane` resource kinds for v3.8 deployments
- **edgelet** platform for edge node agents (replaces Java `iofog-agent`)
- Embedded auth mode (`auth.mode: embedded|external`) — no Keycloak YAML blocks
- Unified `.goreleaser.yml`; release flavor derived from GitHub repo (`Datasance/potctl` → potctl, `eclipse-iofog/iofogctl` → iofogctl)
- Package repositories: [downloads.datasance.com](https://downloads.datasance.com/) (potctl), [iofog.datasance.com](https://iofog.datasance.com/) (iofogctl)
- Config directory `~/.iofog/v3` for both flavors
- Root `NOTICE` file (no per-file copyright headers)
- GitHub Actions CI, govulncheck, and CodeQL workflows
- SDK log streaming: `DialMicroserviceLogs`, `DialSystemMicroserviceLogs`, and `DialFogLogs` with `LogSession` (requires iofog-go-sdk with log session support)
- Exec dial status callback: `DialExecOptions.OnStatusLine` surfaces agent connection progress during exec handshake

### Changed

- Build-time ldflags: `edgeletTag` / `edgeletVersion` replace `agentTag` / `agentVersion`
- Operator deploy via Kubernetes API (direct apply) — no Helm repo ldflag
- Ingress service name: `controller` (was `iofog-controller`)
- Embedded assets via `go:embed` (replaces `go.rice`)
- CI migrated from Azure Pipelines to GitHub Actions
- Remote `logs` commands use SDK WebSocket sessions instead of `internal/util/websocket`
- Exec sessions close once via idempotent `ExecSession.Close()`; shell `exit` no longer prints benign close errors
- Log `--tail` maximum aligned with Controller limit (5000)
- `exec agent` auto-provisions fog debug exec when missing, polls until the debug container is `RUNNING`, then connects

### Removed

- `FogType` field (use `systemAgent.arch`)
- Keycloak auth blocks in deployment YAML
- `agentTag` ldflag and Java agent install paths
- `HELM_REPO_BASE_URL` ldflag
- packagecloud.io install scripts and documentation
- README logo image (`iofogctl-logo.png`)
- `attach exec microservice` / `detach exec microservice` commands (Plan 17 direct exec dial)
- Unused `internal/util/websocket` and `internal/util/terminal` packages

### Security

- govulncheck and CodeQL run with the same `-tags` as release builds (`containers_image_openpgp,exclude_graphdriver_btrfs`)

### Component pairing

| Component | Pin |
|-----------|-----|
| CLI | `v3.8.0-rc.1` |
| operator | `3.8.0-rc.1` |
| controller | `3.8.0-rc.4` |
| router | `3.8.0-rc.1` |
| nats | `2.14.2-rc.2` |
| edgelet binary | `v1.0.0-rc.6` |
| edgelet image | `ghcr.io/<registry>/edgelet:1.0.0-rc.6` |

## Pre-3.8 history

## [v3.0.1] - 27 May 2022
* Updated openjdk-11 installation on Ubuntu

## [v3.0.0] - 16 May 2022
* Updated components for 3.0.0 release.

## [v3.0.0-beta8] - 29 March 2022
* Default `iofog-agent` version updated to `3.0.0-beta7`

## [v3.0.0-beta7] - 23 February 2022
* `iofog-agent` deployment updated to support `any/any` package instead of specific distros.
* Default `iofog-agent` version updated to `3.0.0-beta6`


## [v3.0.0-beta6] - 25 January 2022
* Updated operator version to 3.0.0-beta5

## [v3.0.0-beta5] - 14 January 2022
* Updated operator version to 3.0.0-beta3

## [v3.0.0-beta4] - 13 January 2022
* Updated operator version to 3.0.0-beta2


## [v3.0.0-beta3] - 29 October 2021
* Config updated to V3

## [v3.0.0-beta2] - 27 October 2021

* Use new controller routes to send YAML directly to controller for app and microservices
* Fix Docker install for ioFog Agent install procedure for systems w/o init.d
* Fix docker install for centos
* Fix java install for centos
* Add snapd Docker support in ioFog Agent install procedure

## [v3.0.0-beta1] - 10 September 2021

* Remove Microservice output from `get all` command
* Fix Debian Stretch Docker installation
* Fix Debian Buster apt update release info issue for Agent install

## [v3.0.0-alpha1] - 11 March 2021

* Add Application Template support
* Add Agent `upgrade` and `rollback` commands
* Add custom installation plugin support for Agent deploy
* Add Docker pull percentage to `iofogctl get microservices` output
* Parallelize `iofogctl get all` command to hide latency
* Add `config` field to `Agent` kind to allow custom configuration on Agent deploy
* Remove Agent configuration field from Microservice kind
* Fix bug showing `--detached` as flag for all commands
* Fix bug preventing deployment of Apps/Microservices in same YAML file as Control Plane
* Improve error output of SSH operations during deploys
* Update K8s deploy to ignore errors from irrelevant Namespaces given ioFog can be deployed w/ cluster-scope
* Update `pkg/util/ssh.go` to read keys before dialling connection

## [v2.0.1] - 2020-09-10

* Update default versions of Agent, Router, and Proxy to 2.0.1

## [v2.0.0] - 2020-08-06

### Features

* Add `iofogctl move AGENT NAMESPACE` command
* Show current Namespace with asterisk in `iofogctl get namespaces` output
* Rename `default-namespace` to `current-namespace` for `iofogctl configure` command
* Improve error handling when deploying K8s Control Plane. Operator failures are detected and reported
* Print Controller version on `iofogctl get controllers`

### Bugs

* Fix K8s Control Plane deployment to be idempotent
* Fix volume deploy not working when src dir is empty
* Fix parallel processes running iofogctl trampling over `~/.iofog/v2/config.yaml`
* Fix SSH error output
* Fix success output when detaching Agents
* Fix renaming current Namespace
* No longer reinstall Agent and its deps on remote host during Agent deployment


## [v2.0.0-rc1] - 2020-04-30

### Features

* Check agent name clash during attach command
* Update delete using file to ignore not found errors
* Update catalog item update request to update the registry

### Bugs

* Fix base64 password logic in connect
* Fix Volume to local Windows

## [v2.0.0-beta5] - 2020-04-23

### Features

* Update pipeline image defaults and add proxy and router variables
* Add force option to agent delete
* Update Application Status
* Increase timeout waiting for local deploy containers
* Check Router address on k8s deploy
* Add more retry conditions for k8s deploy
* Update K8s deploy to wait for Default Router
* Update K8s control plane to return real pod name and status
* Use separate dir for v2 config and namespaces and remove conversions
* Encode passwords and add --generate flag to connect command
* Re-order volume deployment

### Bugs

* Update operator module with Application CR fix
* Fix attach command for external Agents
* Regenerate Agent cache every time we run Agent commands
* Fix disconnect command when namespace does not exist

## [v2.0.0-beta4] - 2020-04-09

### Features

* Return error if metadata namespace and flag namespace dont match
* Remove Remote from ControlPlane and Controller kinds
* Error if nothing to execute from YAML file
* Improve url parsing when connecting to an ECN
* Increase timeout when installing Agent

### Bugs

* Fix local agent config

## [v2.0.0-beta3] - 2020-04-08

### Features

* Add ecn flag to version command
* Update header to version output
* Groom command help output
* Update flag checking in connect command
* Remove --name from kube connect command
* Remove config from msvc get
* Update Agent deploy for system Agent deploy to be idempotent
* Remove unnecessary volumes field from agent config type
* Update configure command arguments
* Allow deployment of local agent with remote Controller

### Bugs

* Fix getAddressAndPort for get controllers
* Fix failing to delete unprovisioned agents bug
* Modify local deploy output and fix disconnect on default namespace
* Fix configure k8s controlPlane
* Fix empty image names for operator
* Fix get all output
* Flush on namespace conversion and dont return _detached on GetNamespaces
* Change iofog client timeout config
* Fix get all output and add namespace to msvc/app get output

## [v2.0.0-beta2] - 2020-03-17

### Features

* Make local agent container network host, and force config to be standalone interior router
* Add delete, describe, and get functionality for volumes
* Update CRD versioning support and update logic
* Stop deleting CRDs and update CRD on deploy
* Force update CRDs on deploy
* Add agentVersion and controllerVersion link-time variables for vanilla deploys
* Set router image in deploy k8s
* Allow RouterImage to be configured for K8s deploy
* Allow update agent host using configure

### Bugs

* Fix iofogctl view

## [v2.0.0-beta] - 2020-03-12

### Features

* Add KubernetesControlPlane, RemoteControlPlane, and LocalControlPlane kinds
* Add RemoteController and LocalController kinds
* Add support for new Public Ports and Routers
* Remove Connector kind and associated procedures
* Add attach and detach Agent commands
* Add prune command
* Add configure default namespace feature
* Add Volume kind and deployment procedures
* Add move Microservices command
* Add rename Microservices command
* Update delete agent command to deprovision before deleting agent from controller

## [v1.3.0]

* Add client package to the repo
* Re-organize the repo to maintain multiple packages
  
[Unreleased]: https://github.com/eclipse-iofog/iofogctl/compare/v3.9.5...HEAD
[v3.9.5]: https://github.com/eclipse-iofog/iofogctl/compare/v3.9.4...v3.9.5
[v3.9.4]: https://github.com/eclipse-iofog/iofogctl/compare/v3.9.3...v3.9.4
[v3.9.4]: https://github.com/eclipse-iofog/iofogctl/compare/v3.9.3...v3.9.4
[v3.9.3]: https://github.com/eclipse-iofog/iofogctl/compare/v3.9.2...v3.9.3
[v3.9.2]: https://github.com/eclipse-iofog/iofogctl/compare/v3.9.1...v3.9.2
[v3.9.1]: https://github.com/eclipse-iofog/iofogctl/compare/v3.9.0...v3.9.1
[v3.9.1-rc.1]: https://github.com/eclipse-iofog/iofogctl/compare/v3.9.0...v3.9.1-rc.1
[v3.9.0]: https://github.com/eclipse-iofog/iofogctl/compare/v3.8.3-rc.1...v3.9.0
[v3.8.3-rc.1]: https://github.com/eclipse-iofog/iofogctl/compare/v3.8.2...v3.8.3-rc.1
[v3.8.2]: https://github.com/eclipse-iofog/iofogctl/compare/v3.8.1...v3.8.2
[v3.8.1]: https://github.com/eclipse-iofog/iofogctl/compare/v3.8.0...v3.8.1
[3.8.0-rc.1]: https://github.com/Datasance/potctl/releases/tag/v3.8.0-rc.1
[v3.0.0-beta8]: https://github.com/eclipse-iofog/iofogctl/compare/v3.0.0-beta7..v3.0.0-beta8
[v3.0.0-beta7]: https://github.com/eclipse-iofog/iofogctl/compare/v3.0.0-beta6..v3.0.0-beta7
[v3.0.0-beta6]: https://github.com/eclipse-iofog/iofogctl/compare/v3.0.0-beta5..v3.0.0-beta6
[v3.0.0-beta5]: https://github.com/eclipse-iofog/iofogctl/compare/v3.0.0-beta4..v3.0.0-beta5
[v3.0.0-beta4]: https://github.com/eclipse-iofog/iofogctl/compare/v3.0.0-beta3..v3.0.0-beta4
[v3.0.0-beta3]: https://github.com/eclipse-iofog/iofogctl/compare/v3.0.0-beta2..v3.0.0-beta3
[v3.0.0-beta2]: https://github.com/eclipse-iofog/iofogctl/compare/v3.0.0-beta1..v3.0.0-beta2
[v3.0.0-beta1]: https://github.com/eclipse-iofog/iofogctl/compare/v2.0.1..v3.0.0-beta1
[v2.0.0-rc1]: https://github.com/eclipse-iofog/iofogctl/compare/v2.0.0-beta4..v2.0.0-beta5
[v2.0.0-beta5]: https://github.com/eclipse-iofog/iofogctl/compare/v2.0.0-beta4..v2.0.0-beta5
[v2.0.0-beta4]: https://github.com/eclipse-iofog/iofogctl/compare/v2.0.0-beta3..v2.0.0-beta4
[v2.0.0-beta3]: https://github.com/eclipse-iofog/iofogctl/compare/v2.0.0-beta2..v2.0.0-beta3
[v2.0.0-beta2]: https://github.com/eclipse-iofog/iofogctl/compare/v2.0.0-beta..v2.0.0-beta2
[v2.0.0-beta]: https://github.com/eclipse-iofog/iofogctl/tree/v2.0.0-beta
