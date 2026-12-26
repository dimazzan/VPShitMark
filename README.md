<h1 align="center">VPShitMark</h1>

<p align="center"><strong>English</strong> · <a href="README.ru.md">Русский</a></p>
<p align="center">Five passes to test CPU, memory, disk, encryption, internet speed and latency under load.</p>

<p align="center">
  <img alt="Debian: 13" src="https://img.shields.io/badge/Debian-13-A81D33">
  <img alt="Arch: amd64" src="https://img.shields.io/badge/Arch-amd64-475569">
  <img alt="Time: ~50 min" src="https://img.shields.io/badge/Time-~50%20min-0369A1">
  <img alt="Metrics: 65" src="https://img.shields.io/badge/Metrics-65-0F766E">
</p>

<p align="center"><a href="https://0o0o0.ovh/"><strong>Compare VPS plans and benchmarks → 0o0o0.ovh</strong></a></p>

> [!WARNING]
> Use an idle VPS. Tests put heavy load on the server and can use **over 100 GB of traffic**.

## 🚀 Run the benchmark

Log in to your VPS as **root** and choose **one** command.

### Run without a key

Copy and paste as is. Results stay on your VPS.

```bash
curl -fsSL https://raw.githubusercontent.com/dimazzan/VPShitMark/main/benchmark.sh | bash
```

### Already have a VPShit API key?

Replace `YOUR_API_KEY` with your key. Keep the quotes. Your key may remain in shell history.

```bash
curl -fsSL https://raw.githubusercontent.com/dimazzan/VPShitMark/main/benchmark.sh | API_TOKEN='YOUR_API_KEY' bash
```

You’ll get a link to a **draft**. Nothing is published automatically.

If Ookla cannot fetch its configuration directly, prefix `bash` with `OOKLA_PROXY='http://user:pass@host:port'` (also supports `socks5h://`). Only `cli.speedtest.net:443` may use the proxy. Measurements stay direct. Use a secure channel: neither proxy protocol encrypts the password.

### Can I close SSH?

Yes. Once progress appears, close the terminal or press **Ctrl+C**. The test and any requested upload continue. Reconnect and run the **command without a key** to see progress or the finished report.

For a fresh test, replace the final `bash` with `bash -s -- --new`. To stop a test, use `bash -s -- --stop`.

## 📊 Results

Both commands print the paths to two files:

- **`result.txt`** — all five passes, medians and averages.
- **`result.json`** — keep this file unchanged for later upload.

If upload failed, replace the final `bash` in the API key command with `bash -s -- --retry`. No new test is needed.

## 📋 Requirements

- Debian 13 (amd64) with systemd and cgroup v2
- Root access, curl and IPv4 internet access
- 2 GiB free in `/var/tmp`

The [script](benchmark.sh) installs or updates the remaining packages.
