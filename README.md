# VPShitMark

Check how fast your VPS is and whether it slows down under load. Five passes measure CPU, encryption, memory, disk, system latency and network speed against three external LibreSpeed servers.

**Before you start:** use an idle Debian 13 VPS (amd64) with root access, curl, systemd, cgroup v2 and IPv4 internet access. Leave more than 1.5 GiB free in `/var/tmp`. The script installs or updates required packages.

Allow about 30 minutes or more. The tests put heavy load on the server and can transfer up to **30 GiB of test data**, plus setup and protocol overhead. Check your traffic allowance first.

## Run without an account

Review [benchmark.sh](benchmark.sh), then run these commands as root:

```bash
curl -fsSLo benchmark.sh https://raw.githubusercontent.com/dimazzan/VPShitMark/main/benchmark.sh
bash benchmark.sh --no-upload
```

This keeps your results on the VPS. Internet speed tests still run.

The script prints the exact folder under `/var/tmp/vpshit-0/`. Open **result.txt** for 82 metrics across all five passes, medians and averages. Keep **result.json** unchanged for upload.

## Send results to VPShit

Run `bash benchmark.sh` and enter your API token when prompted, or set `API_TOKEN` beforehand. The script runs a new test and saves a **draft** on [VPShit](https://0o0o0.ovh). It does not publish the result.

Already have a completed run? Use the path printed by the script to upload it without rerunning the tests:

```bash
bash benchmark.sh --upload /path/to/result.json
```

Use `--manual` to confirm setup and upload, or `--help` for all options.

Looking for the separate [network-only test](network/README.md)?
