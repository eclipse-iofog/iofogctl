# potctl / iofogctl

The command-line tool for installing, configuring and operating Eclipse ioFog and Datasance PoT clusters. One code base builds two binaries: `iofogctl` (Eclipse ioFog) and `potctl` (Datasance PoT). The module path is `github.com/eclipse-iofog/iofogctl` on both mirrors.

## Layout

```
cmd/iofogctl/, cmd/potctl/   entry points, one per flavour
internal/                    one package per command: deploy, get, describe, attach, exec, logs, upgrade, rollback, ...
pkg/                         shared packages: iofog (Controller client and install), containerengine, util
assets/                      embedded install assets
docs/iofogctl_md/, docs/potctl_md/   generated Cobra docs, one tree per flavour
scripts/, script/            CI checks and release scripts (goreleaser)
test/                        tests and fixtures
```

## Build and test

- Go version: the one in `go.mod`.
- `make bootstrap` once: installs tools and the git hooks. The pre-commit hook rebuilds both binaries and regenerates both doc trees.
- Build: `make iofogctl`, `make potctl`, or `make build FLAVOR=datasance|iofog`.
- Gates (CI runs them for both flavours): `make fmt`, `make lint`, `make test-unit FLAVOR=…`, `make smoke`, `make grep-gates`, `make security-code`, `make vulncheck`.

## Rules

- Branch from `develop`; pull requests target `develop`.
- After changing `go.mod`, `go.sum` or the release build tags, run `make sbom` and commit the four SBOM files; CI runs `make sbom-check`.
- No flavour strings in `internal/`: names, registries and URLs come from build flags. `make grep-gates` fails otherwise.
- Every change works in both flavours. Run tests and smoke for `FLAVOR=iofog` and `FLAVOR=datasance`.
- Command or help text changes need regenerated docs for both binaries; the pre-commit hook does this.
- Component versions are pinned in `versions.mk`. Change them only as part of a release alignment.
- User-facing changes get a `CHANGELOG.md` entry under `[Unreleased]`: plain sentences about behaviour.
- Comments and docs stay in product terms.

## Security

Report vulnerabilities as described in `SECURITY.md`. Never commit credentials, kubeconfigs, SSH keys or tokens, including in test fixtures.
