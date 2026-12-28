---
title: Remote ControlPlane fields
description: Field reference for remote kind ControlPlane YAML. Global settings and the controllers list on platform train v3.9.
audience: operator
---

# Remote ControlPlane fields

Reference for remote `kind: ControlPlane`. Deploy flow is on [Remote](https://docs.datasance.com/learn/control-plane/remote). Several hosts are on [Multi-controller HA](https://docs.datasance.com/learn/control-plane/remote-ha).

```yaml
apiVersion: datasance.com/v3 # required, string
kind: ControlPlane # required, string
metadata:
  name: remote-cp # required, string
  namespace: my-ecn # no, string
spec:
  endpoint: https://controller.example.com:51121 # recommended, string. Must match controller.publicUrl when both are set
  ca: LS0tLS1CRUdJTiBDRVJUSUZJQ0FURS0tLS0t # no, string. Base64 PEM. CLI trust
  iofogUser:
    email: admin@example.com # required, string
    password: "ChangeMe!12345" # no, string
  controller:
    publicUrl: https://controller.example.com:51121 # no, string
    trustProxy: false # no, bool
    consoleUrl: https://controller.example.com:8008 # no, string
    consolePort: 8008 # no, int, default 8008
    logLevel: info # no, string
    pidBaseDir: /home/runner # no, string
    package:
      image: ghcr.io/datasance/controller:{{PLATFORM_TRAIN}} # no, string. Default controller:{{PLATFORM_TRAIN}} on the Datasance registry
      registry: registry.example.com # no, string. Set with username and password
      username: pull-user # no, string
      password: pull-token # no, string
      email: ops@example.com # no, string
  auth: # required, object. Keep the fields for one mode
    mode: embedded # required, embedded or external
    insecureAllowHttp: false # no, bool
    insecureAllowBootstrapLog: false # no, bool
    bootstrap:
      username: bootstrap-user # required if embedded, string
      password: "ChangeMe!12345" # required if embedded, string
    issuerUrl: https://idp.example.com # required if external, string. Remove when mode is embedded
    issuerCa: LS0tLS1CRUdJTiBDRVJUSUZJQ0FURS0tLS0t # no, string. External mode only. Base64 PEM CA or bundle. Omit for a public CA
    client:
      id: cli # required if external, string
      secret: client-secret # required if external, string
    rateLimit:
      enabled: false # no, bool
      maxRequestsPerWindow: 100 # no, int
      windowMs: 60000 # no, int
    sessionStore:
      type: memory # no, string
      ttlMs: 3600000 # no, int
      secret: session-secret # no, string
    tokenTtl:
      accessTokenTtlSeconds: 3600 # no, int
      refreshTokenTtlSeconds: 86400 # no, int
    oidcTtl:
      interactionTtlSeconds: 600 # no, int
      grantTtlSeconds: 600 # no, int
      sessionTtlSeconds: 3600 # no, int
      idTokenTtlSeconds: 3600 # no, int
  database: # required when there are several controllers
    provider: postgres # string. postgres or mysql
    host: db.example.com # string
    port: 5432 # int
    user: pot # string
    password: db-password # string
    databaseName: pot # string
    ssl: false # no, bool
    ca: LS0tLS1CRUdJTiBDRVJUSUZJQ0FURS0tLS0t # no, string. Base64 PEM
  routerSiteCA: # no, object
    tlsCert: LS0tLS1CRUdJTiBDRVJUSUZJQ0FURS0tLS0t # string. Base64 PEM
    tlsKey: LS0tLS1CRUdJTiBSU0EgUFJJVkFURSBLRVktLS0tLQ # string. Base64 PEM
  routerLocalCA:
    tlsCert: LS0tLS1CRUdJTiBDRVJUSUZJQ0FURS0tLS0t # string
    tlsKey: LS0tLS1CRUdJTiBSU0EgUFJJVkFURSBLRVktLS0tLQ # string
  natsSiteCA:
    tlsCert: LS0tLS1CRUdJTiBDRVJUSUZJQ0FURS0tLS0t # string
    tlsKey: LS0tLS1CRUdJTiBSU0EgUFJJVkFURSBLRVktLS0tLQ # string
  natsLocalCA:
    tlsCert: LS0tLS1CRUdJTiBDRVJUSUZJQ0FURS0tLS0t # string
    tlsKey: LS0tLS1CRUdJTiBSU0EgUFJJVkFURSBLRVktLS0tLQ # string
  tls: # no, object. cert and key are set together
    ca: LS0tLS1CRUdJTiBDRVJUSUZJQ0FURS0tLS0t # string. Base64 PEM
    cert: LS0tLS1CRUdJTiBDRVJUSUZJQ0FURS0tLS0t # string. Base64 PEM
    key: LS0tLS1CRUdJTiBSU0EgUFJJVkFURSBLRVktLS0tLQ # string. Base64 PEM
  systemMicroservices: # no, object. Keys amd64, arm64, arm, riscv64
    router:
      amd64: ghcr.io/datasance/router:{{PLATFORM_TRAIN}}
      arm64: ghcr.io/datasance/router:{{PLATFORM_TRAIN}}
      arm: ghcr.io/datasance/router:{{PLATFORM_TRAIN}}
      riscv64: ghcr.io/datasance/router:{{PLATFORM_TRAIN}}
    nats:
      amd64: ghcr.io/datasance/nats:2.15.2
      arm64: ghcr.io/datasance/nats:2.15.2
      arm: ghcr.io/datasance/nats:2.15.2
      riscv64: ghcr.io/datasance/nats:2.15.2
  nats:
    enabled: true # no, bool
  events:
    auditEnabled: false # no, bool
    retentionDays: 30 # no, int
    cleanupInterval: 3600 # no, int. Seconds
    captureIpAddress: false # no, bool
  vault: # no, object. Keep the provider block that matches provider
    enabled: false # no, bool
    provider: hashicorp # no, string
    basePath: secret/data/ecn # no, string. Stored as written
    hashicorp:
      address: https://vault.example.com # string
      token: vault-token # string
      mount: secret # string
    aws:
      region: us-east-1 # string
      accessKeyId: <access-key-id> # string
      accessKey: <secret-access-key> # string
    azure:
      url: https://example.vault.azure.net # string
      tenantId: <tenant-id> # string
      clientId: <client-id> # string
      clientSecret: <client-secret> # string
    google:
      projectId: <project-id> # string
      credentials: "<service-account-json>" # string
  airgap: false # no, bool
  controllers: # required, list. At least one
    - name: ctrl-1 # required, string. DNS-like lowercase alphanumeric
      host: 10.0.0.10 # required, string
      ssh:
        user: ubuntu # required, string
        keyFile: ~/.ssh/id_rsa # required, string
        port: 22 # no, int, default 22
      systemAgent: {} # required, object. {} is allowed
      tls: # no, object. Overrides global spec.tls for this host
        ca: LS0tLS1CRUdJTiBDRVJUSUZJQ0FURS0tLS0t # string
        cert: LS0tLS1CRUdJTiBDRVJUSUZJQ0FURS0tLS0t # string
        key: LS0tLS1CRUdJTiBSU0EgUFJJVkFURSBLRVktLS0tLQ # string
      airgap: false # no, bool
    - name: ctrl-2 # required, string
      host: 10.0.0.11 # required, string
      ssh:
        user: ubuntu # required, string
        keyFile: ~/.ssh/id_rsa # required, string
        port: 22 # no, int, default 22
      systemAgent: # required, object
        config:
          arch: amd64 # required when config is set, string. Required for airgap
          host: 10.0.0.11 # no, string. Default is the controller host above
          deploymentType: native # no, string. native or container
        package: {} # no, object
        scripts: {} # no, object
      airgap: false # no, bool
```

## Not deployed

These fields come back from describe. Leave them out of the file you pass to deploy.

```yaml
controllers:
  - endpoint: https://10.0.0.10:51121 # filled after deploy. Not part of the first deploy file
```

At parse time, a document kind `RemoteController` maps to `Controller` for [add-on](https://docs.datasance.com/learn/control-plane/controller-add-on) deploys only.

`metadata.controlPlaneType` is rejected. Use `kind: ControlPlane`.

## Global spec fields

### `spec.endpoint`

| Type | Required | Notes |
| ---- | -------- | ----- |
| string (URL) | Recommended | CLI API wait target. Must match `controller.publicUrl` when both are set. |

### `spec.ca`

Base64 PEM. CLI trust for the Controller API. Not sent to Edgelet. See [Securing a remote control plane](https://docs.datasance.com/learn/security/control-plane-remote).

### `spec.iofogUser`

| Field | Required |
| ----- | -------- |
| `email` | Yes |
| `password` | No. Complexity rules apply when set. The CLI may prompt. |

### `spec.controller`

Same controller block as local: `publicUrl`, `trustProxy`, `consoleUrl`, `consolePort`, `logLevel`, `pidBaseDir`, and `package` for the image and a private registry.

The stored control plane must include this block before a [Controller add-on](https://docs.datasance.com/learn/control-plane/controller-add-on) is allowed.

| Field | Notes |
| ----- | ----- |
| `publicUrl` | Public URL embedded for Edgelet |
| `trustProxy` | |
| `consoleUrl` | EdgeOps Console URL |
| `consolePort` | Default 8008 |
| `logLevel` | |
| `pidBaseDir` | |
| `package.image` | Controller image. Default for this train is `controller:{{PLATFORM_TRAIN}}` on the Datasance registry. See [Default image pins](https://docs.datasance.com/learn/control-plane#default-image-pins-v390). |
| `package.registry` | Registry hostname for a private pull |
| `package.username` | Required together with registry and password |
| `package.password` | |
| `package.email` | Optional |

When any of registry, username, or password is set, all three are required.

### `spec.auth` (required)

Global auth for every host. The same block is copied into each translated Edgelet manifest.

| Field | Type | Required | Notes |
| ----- | ---- | -------- | ----- |
| `mode` | `embedded` or `external` | Yes | |
| `insecureAllowHttp` | bool | No | Trials |
| `insecureAllowBootstrapLog` | bool | No | Trials |
| `bootstrap.username` | string | Yes if embedded | |
| `bootstrap.password` | string | Yes if embedded | Required in YAML at deploy. At least 12 characters, one uppercase letter, one special character. |
| `issuerUrl` | string | Yes if external | |
| `issuerCa` | string | No | External mode. Base64 PEM CA or bundle for a private issuer. Copied into each Edgelet manifest as `spec.auth.issuerCa`. Ignored when mode is embedded |
| `client.id` | string | Yes if external | |
| `client.secret` | string | Yes if external | |
| `rateLimit.*` | object | No | |
| `sessionStore.*` | object | No | |
| `tokenTtl.*` | object | No | |
| `oidcTtl.*` | object | No | |

Translated to Edgelet `spec.auth` on each `edgelet deploy -f`. Environment names are in [Edgelet control plane](https://docs.datasance.com/learn/edgelet/control-plane).

| Mode | CLI on the initial ControlPlane deploy |
| ---- | -------------------------------------- |
| `embedded` | After all hosts: bootstrap once and create `iofogUser` if it is missing |
| `external` | Skips embedded user bootstrap |

The Controller add-on does not run auth or embedded user setup again. It reuses stored `spec.auth`.

Keycloak-shaped `auth.url` and realm fields are retired.

| Block | Fields |
| ----- | ------ |
| `rateLimit` | `enabled`, `maxRequestsPerWindow`, `windowMs` |
| `sessionStore` | `type`, `ttlMs`, `secret` |
| `tokenTtl` | `accessTokenTtlSeconds`, `refreshTokenTtlSeconds` |
| `oidcTtl` | `interactionTtlSeconds`, `grantTtlSeconds`, `sessionTtlSeconds`, `idTokenTtlSeconds` |

### `spec.database`

| Situation | Rule |
| --------- | ---- |
| One controller | Optional. SQLite on Edgelet when omitted. |
| Several controllers | Required. Full external database (`postgres` or `mysql`). |

Fields: `provider`, `host`, `port`, `user`, `password`, `databaseName`, optional `ssl`, optional `ca` (base64 PEM).

### Global CA blocks

Each block is a site certificate:

| Field | Format |
| ----- | ------ |
| `tlsCert` | base64 PEM |
| `tlsKey` | base64 PEM |

| YAML key | Controller secret / CA name |
| -------- | --------------------------- |
| `routerSiteCA` | `router-site-ca` |
| `routerLocalCA` | `default-router-local-ca` |
| `natsSiteCA` | `nats-site-ca` |
| `natsLocalCA` | `default-nats-local-ca` |

Uploaded once after deploy through the Controller API when any block is set. See [Securing a remote control plane](https://docs.datasance.com/learn/security/control-plane-remote).

### `spec.tls` (global)

| Field | Format |
| ----- | ------ |
| `ca`, `cert`, `key` | base64 PEM. `cert` and `key` are set together. |

Default Controller listener TLS for every host, unless a controller row overrides it.

### `spec.systemMicroservices`

Architecture to image map for `router` and `nats`. Keys: `amd64`, `arm64`, `arm`, `riscv64`. potctl fills missing entries from the build-time router and NATS images (`router:{{PLATFORM_TRAIN}}`, `nats:2.15.2`).

### `spec.nats`

| Field | Notes |
| ----- | ----- |
| `enabled` | Deploy the NATS system microservice when true |

### `spec.events`

`auditEnabled`, `retentionDays`, `cleanupInterval`, `captureIpAddress`.

### `spec.vault`

Same vault block as Kubernetes and local. Provider blocks are validated when vault is enabled.

| Field | Description |
| ----- | ----------- |
| `enabled` | Enable vault integration |
| `provider` | `hashicorp`, `openbao`, `vault`, `aws`, `aws-secrets-manager`, `azure`, `azure-key-vault`, `google`, or `google-secret-manager` |
| `basePath` | Base path inside the vault. On Edgelet this value is stored as written. |
| `hashicorp.address`, `hashicorp.token`, `hashicorp.mount` | HashiCorp, OpenBao, or Vault |
| `aws.region`, `aws.accessKeyId`, `aws.accessKey` | AWS Secrets Manager |
| `azure.url`, `azure.tenantId`, `azure.clientId`, `azure.clientSecret` | Azure Key Vault |
| `google.projectId`, `google.credentials` | Google Secret Manager |

Kubernetes expands `$namespace` in `basePath`. Remote Edgelet does not. See [KubernetesControlPlane fields](kubernetes-control-plane.md#specvault).

### `spec.airgap`

When true, every controller that is air-gapped (global or per host) needs `systemAgent.config.arch`. See [Airgap](https://docs.datasance.com/learn/control-plane/remote-ha#airgap).

## `spec.controllers[]` (required, at least one)

| Field | Required | Description |
| ----- | -------- | ----------- |
| `name` | Yes | DNS-like lowercase alphanumeric. Unique in this control plane. |
| `host` | Yes | SSH target |
| `ssh.user` | Yes | |
| `ssh.keyFile` | Yes | Path to the private key |
| `ssh.port` | No | Default 22 |
| `systemAgent` | Yes | The block must exist. `{}` is allowed. |
| `tls` | No | Overrides global `spec.tls` for this host only |
| `airgap` | No | Per-host airgap. Inherits the global flag when this is false. |
| `endpoint` | No | Filled after deploy for that host's API URL |

### `controllers[].systemAgent`

| Field | Notes |
| ----- | ----- |
| `config.arch` | Required when `config` is set. Required for airgap. |
| `config.host` | Address where other Agents reach the router and NATS server of this host. Default is `controllers[].host`, the SSH target. When that is a loopback or bind address (`127.0.0.1`, `localhost`, `0.0.0.0`), the host of `controller.publicUrl` and then of `endpoint` is used, without the port. Set it when Agents cannot reach the SSH target, for example a private or VPN address. |
| `config.deploymentType` | `native` or `container` |
| `package`, `scripts` | Edgelet install options |

If `systemAgent.config` is present, `arch` is required and must be a valid architecture.

## Translation to Edgelet

- Edgelet `metadata.name` comes from the deploy options (CLI namespace and control plane metadata).
- Global `spec.tls`, or the per-controller override, becomes Edgelet `spec.tls.base64`.
- Global CA blocks do not appear in Edgelet YAML. They are Controller API objects only.

The user file uses the flavor `apiVersion`. The file Edgelet applies is `apiVersion: edgelet.iofog.org/v1`, `kind: ControlPlane`. See [Edgelet control plane](https://docs.datasance.com/learn/edgelet/control-plane).

## Validation summary

| Rule | |
| ---- | --- |
| At least one controller | |
| Unique controller names | |
| SSH user, key file, and host on every controller | |
| `systemAgent` present on every controller | |
| `endpoint` and `publicUrl` are valid URLs and match when both are set | |
| More than one controller requires `database` | |
| Private `controller.package` requires registry, username, and password | |
| `ca`, CA blocks, and `tls` are valid base64 | |
| Same file: `ControlPlane` and `Controller` must not share a name or host | |

Examples: [Remote](https://docs.datasance.com/learn/control-plane/remote) and [Controller add-on](https://docs.datasance.com/learn/control-plane/controller-add-on).
