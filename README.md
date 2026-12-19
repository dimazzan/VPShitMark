# VPShitMark

[По-русски ↓](#по-русски)

Test your VPS in five passes: CPU, memory, disk, encryption, internet speed and latency under load.

**Debian 13 (amd64) · root · curl · ~30–45 minutes**

Use an idle VPS with systemd, cgroup v2, IPv4 internet access and 2 GiB free in `/var/tmp`. The script installs or updates required packages.

> The tests put heavy load on your server and can use over 30 GiB of traffic. Keep your SSH session open.

### Run and upload to [VPShit](https://0o0o0.ovh)

Replace `YOUR_API_KEY` with your key. Keep the quotes. The key may stay in your shell history.

```bash
curl -fsSL https://raw.githubusercontent.com/dimazzan/VPShitMark/main/benchmark.sh | API_TOKEN='YOUR_API_KEY' bash
```

You’ll get a link to a draft. Nothing is published automatically.

### Run without a key

Copy and run as is. The results stay on your VPS.

```bash
curl -fsSL https://raw.githubusercontent.com/dimazzan/VPShitMark/main/benchmark.sh | bash -s -- --no-upload
```

Both commands print the paths to `result.txt` (your report) and `result.json` (for later upload).

---

## По-русски

За пять проходов скрипт проверит процессор, память, диск, скорость шифрования и интернета, а также задержки под нагрузкой.

**Debian 13 (amd64) · root · curl · примерно 30–45 минут**

Подключитесь к свободному VPS по SSH от имени root. Нужны systemd, cgroup v2, доступ в интернет по IPv4 и 2 ГиБ свободного места в `/var/tmp`. Скрипт сам установит или обновит нужные пакеты.

> Тесты сильно нагружают сервер и могут израсходовать больше 30 ГиБ трафика. Не закрывайте SSH-сессию до конца проверки.

### Запустить и отправить результат на [VPShit](https://0o0o0.ovh)

Замените `YOUR_API_KEY` на свой ключ, оставьте кавычки и вставьте команду в терминал. Ключ может остаться в истории команд.

```bash
curl -fsSL https://raw.githubusercontent.com/dimazzan/VPShitMark/main/benchmark.sh | API_TOKEN='YOUR_API_KEY' bash
```

В конце появится ссылка на черновик. В каталоге результат автоматически не публикуется.

### Запустить без ключа

Скопируйте команду целиком и нажмите Enter. Результаты останутся на VPS.

```bash
curl -fsSL https://raw.githubusercontent.com/dimazzan/VPShitMark/main/benchmark.sh | bash -s -- --no-upload
```

В обоих случаях скрипт покажет пути к двум файлам: `result.txt` — отчёт для чтения, `result.json` — для загрузки на сайт позже.
