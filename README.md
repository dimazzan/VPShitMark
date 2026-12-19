# VPShitMark

Test CPU, encryption, memory, disk, latency under load and internet speed in five passes.

**Before you start:** log in to an idle Debian 13 (amd64) VPS as root. You need curl, systemd, cgroup v2, IPv4 internet access and more than 1.5 GiB free in `/var/tmp`. The [script](benchmark.sh) installs or updates required packages.

Allow **30 minutes or more**. The tests put heavy load on the VPS and can transfer **up to 30 GiB of test data** plus overhead. Keep your SSH session open.

## Run and upload automatically

Replace **`PASTE_TOKEN_HERE`** with your API token. Keep the quotes. The VPShit address is already filled in. Paste the line into your VPS terminal and press Enter once.

**Warning:** the command includes your token and may stay in shell history. Use the hidden prompt below on shared machines.

```bash
curl -fsSL https://raw.githubusercontent.com/dimazzan/VPShitMark/main/benchmark.sh -o ~/vpshit-benchmark.sh && API_TOKEN='PASTE_TOKEN_HERE' bash ~/vpshit-benchmark.sh --site https://0o0o0.ovh
```

No more prompts from the script. When the test finishes, it uploads a **draft** and prints its ID and link. It does not publish the result in the catalog.

### Prefer to keep the token out of shell history?

Copy this line unchanged. At `API-токен:`, paste your token and press Enter. Nothing appears while you paste.

```bash
curl -fsSL https://raw.githubusercontent.com/dimazzan/VPShitMark/main/benchmark.sh -o ~/vpshit-benchmark.sh && bash ~/vpshit-benchmark.sh
```

## No token? Run the same tests without uploading results

```bash
curl -fsSL https://raw.githubusercontent.com/dimazzan/VPShitMark/main/benchmark.sh -o ~/vpshit-benchmark.sh && bash ~/vpshit-benchmark.sh --no-upload
```

Internet speed tests still run. Both commands print the path to **result.txt** (82 metrics, medians and averages) and **result.json** (for upload).

## Upload a saved result without running the tests again

On the same VPS, paste the full path to your completed `result.json` when prompted, then enter your token.

```bash
read -r -p "Path to result.json: " file && bash ~/vpshit-benchmark.sh --upload "$file"
```

Keep the original JSON and UUID unchanged. For other options, run `bash ~/vpshit-benchmark.sh --help`.

[Network-only test](network/README.md)
