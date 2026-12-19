# Standalone network experiment

Experimental network benchmark for Linux amd64/arm64. No installation or root required if Linux permits ICMP ping sockets. All measurement logic is in Go (standard library only).

```bash
curl -fsSL https://raw.githubusercontent.com/dimazzan/VPShitMark/main/run.sh | bash
```

```bash
# Latency only
curl -fsSL https://raw.githubusercontent.com/dimazzan/VPShitMark/main/run.sh | bash -s -- -speed-nodes 0
# Small test (96 MiB of application payload across three endpoints)
curl -fsSL https://raw.githubusercontent.com/dimazzan/VPShitMark/main/run.sh | bash -s -- -mib 16
# JSON (progress on stderr)
curl -fsSL https://raw.githubusercontent.com/dimazzan/VPShitMark/main/run.sh | bash -s -- -json > result.json
```

The launcher downloads a precompiled, versioned Linux executable from [GitHub Releases](https://github.com/dimazzan/VPShitMark/releases/tag/network-v0.1.0), checks its SHA-256 checksum, executes it from a temporary directory and cleans up afterwards. No Go compiler, build tools, package installation or compilation on the tested VPS. Requires Bash, curl, coreutils (including sha256sum), and trusted CA certificates. If a release asset is unavailable or verification fails, the launcher exits without running anything. Run only code you trust; inspect run.sh first if desired.

## Methodology v0.1.0

- IPv4 only; approximate source city/ASN from ipinfo.io. Failure is reported and triggers a geographically spread global sample, without pretending to know source distance.
- Fetches active RIPE Atlas anchors with pagination, excludes own ASN when known, selects unique ASNs across 0–500 / 500–2000 / 2000–5000 / 5000+ km bands. Missing bands are not filled with arbitrary nearby targets. Ten ICMP echo requests per target; median, p95, mean absolute successive RTT difference and packet loss. ICMP socket permission errors are separate from loss.
- Fetches the LibreSpeed catalog, probes HTTPS endpoints, sorts by warm HTTP RTT, selects low/middle/high RTT endpoints with hostname/provider-name diversity. These are HTTP RTT strata, not geographical distances or verified independent ASNs. Failed discovery is reported.
- Four parallel HTTP streams per direction; 64 MiB total application payload per direction per server by default, 3 servers (384 MiB payload maximum, excluding TCP/TLS overhead and catalogs), 20-second cap per direction. Failed or partial transfers are marked. Upload counts completed successful HTTP requests. Fixed payload goodput is not a definitive port-speed measurement; use a larger -mib value for fast links, subject to provider limits. Do not repeatedly load public services without permission.
- Direct HTTPS, IPv4 only, no proxy or insecure TLS; public-address validation; no result telemetry. External test providers naturally see the source IP. JSON and terminal reports; no combined score yet.

Options: `-help`, `-json`, `-skip-ping`, `-speed-nodes 0..5`, `-mib 16..512` (multiple of 4), `-per-band 1..8`, `-count 3..30`, `-version`.

Not yet implemented: iPerf3, IPv6, historical RIPE Atlas baseline/normalized score, reverse measurements, loaded latency. Public endpoint performance is not independently calibrated. GeoIP may be imprecise. Exit status 1 means no successful ping or speed result.

## Releases and CI

The GitHub Actions workflow tests the Go source and builds static Linux amd64/arm64 executables with `CGO_ENABLED=0`. On successful builds from `main`, it publishes a versioned release and SHA-256 files; existing releases are not overwritten. For a new release, bump the version in `network/main.go` and `run.sh` together. The workflow can also be started manually from the Actions tab.

## Build and test (development only)

```bash
# From the repository root
cd network
GO111MODULE=off CGO_ENABLED=0 go test
GO111MODULE=off CGO_ENABLED=0 go build -o vpshitmark main.go
```
