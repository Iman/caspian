# AGENTS.md

Caspian (Caspian-BYOC) is a Wi-Fi hotspot gateway written in Go. Connected
devices go through a proxy config that the user supplies. It runs on Linux,
Raspberry Pi, macOS and Windows. The Go module is `caspianbyoc.org/caspian`.

Read [CONTRIBUTING.md](CONTRIBUTING.md) before you change anything: it holds
the project's rules for tests, evidence, documentation and commit messages.
Names, paths, ports and the two-process split are fixed in
[docs/LAYOUT.md](docs/LAYOUT.md).

## Folders

| Path | Contents |
|---|---|
| `cmd/caspian/` | The single binary; subcommands select the role |
| `internal/panel/`, `internal/privsvc/` | Web panel (unprivileged); privileged service |
| `internal/netcfg/`, `internal/hotspot/` | Routes and firewall; access point, DHCP, DNS |
| `internal/link/`, `internal/xcfg/`, `internal/engine/` | Config parsing and engine |
| `internal/methods/`, `internal/outbound/` | Further connection methods |
| `internal/snispoof/`, `internal/state/` | Anti-DPI controls; saved state |
| `test/`, `scripts/` | Test suites; gate, smoke, regression, wiki check |
| `packaging/`, `tools/` | Installers and units; .NET helpers for Windows |
| `third_party/`, `docs/` | Vendored code and licences; guides and wiki sources |

## Build and test

CI uses Go 1.27.

    go build -o /tmp/caspian ./cmd/caspian
    go vet ./...
    gofmt -l cmd internal test tools       # must print nothing
    go test -count=1 ./internal/link/      # one package
    bash scripts/smoke.sh                  # fast subset; not the gate
    python3 scripts/check-wiki.py          # wiki editions match
    bash packaging/test-install.sh         # installer tests

CI runs the gate on every push and pull request. It takes longer and must exit
0. Do not pipe it: a pipeline reports the status of its last command. CI also
runs the HTTP and browser suites (Node 24).

    bash scripts/gate.sh
    npm ci --prefix test/cucumber/api && npm ci --prefix test/cucumber/web
    bash test/cucumber/run-all.sh

Release builds are defined in `.github/workflows/release.yml`. The macOS image
is built on macOS with `bash packaging/darwin/build-dmg.sh VERSION ARCH`. For
Windows, see [docs/WINDOWS-BUILD.md](docs/WINDOWS-BUILD.md).

## Conventions

- Source files carry an `SPDX-License-Identifier` header.
- No emoji, ANSI escape codes or em dashes, including in commit messages,
  branch names and tags.
- Update English and Persian documentation together.
- Golden files are rewritten with `bash scripts/golden-update.sh`. Read the
  diff before you commit it.
- Coverage floors are in `scripts/gate.sh`. Do not lower one to pass.
- Do not add attribution trailers for tools or assistants.

## Never commit

The repository is public. History keeps what a later commit deletes.

- Proxy configs, share links, subscription addresses or server names.
- Passwords, hotspot passphrases, keys, certificates, user ids, `state.json`.
- Packet captures, logs, or anything from `local/`.
- A real public IP address or a real MAC address, Wi-Fi network name, personal
  hostname, device serial number or machine id.

In fixtures, use MAC addresses that start `02:00:5e` and IPv4 addresses from the
RFC 5737 ranges (192.0.2.0/24, 198.51.100.0/24, 203.0.113.0/24). The scan in
`test/goldenscan/` checks committed fixtures. It does not replace your own
reading of the diff. See also `.gitignore`.

## Licence and contributor agreement

- Licence: AGPL-3.0-or-later ([LICENSE](LICENSE)), with additional terms under
  section 7 of the AGPL in [NOTICE](NOTICE). The name and logo are covered by
  [TRADEMARK.md](TRADEMARK.md).
- [CLA.md](CLA.md): you keep your copyright and grant the author a licence that
  includes sublicensing under the AGPL and under other terms. A pull request
  accepts it with this line, which the person contributing must agree to:
  "I have read CLA.md and I agree to it."
- Code taken from elsewhere must arrive with its licence text and origin.

Security reports: [SECURITY.md](SECURITY.md).
