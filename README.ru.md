<h1 align="center">VPShitMark</h1>

<p align="center"><a href="README.md">English</a> · <strong>Русский</strong></p>
<p align="center">Пять проходов: процессор, память, диск, шифрование, скорость интернета и задержки под нагрузкой.</p>

<p align="center">
  <img alt="Debian: 13" src="https://img.shields.io/badge/Debian-13-A81D33">
  <img alt="Архитектура: amd64" src="https://img.shields.io/badge/%D0%90%D1%80%D1%85%D0%B8%D1%82%D0%B5%D0%BA%D1%82%D1%83%D1%80%D0%B0-amd64-475569">
  <img alt="Время: 30–45 мин" src="https://img.shields.io/badge/%D0%92%D1%80%D0%B5%D0%BC%D1%8F-30%E2%80%9345%20%D0%BC%D0%B8%D0%BD-0369A1">
  <img alt="Метрики: 82" src="https://img.shields.io/badge/%D0%9C%D0%B5%D1%82%D1%80%D0%B8%D0%BA%D0%B8-82-0F766E">
</p>

<p align="center"><a href="https://0o0o0.ovh/"><strong>Сравнить тарифы VPS и результаты тестов → 0o0o0.ovh</strong></a></p>

> [!WARNING]
> Запускайте на свободном VPS. Тесты сильно нагружают сервер и могут израсходовать **больше 30 ГиБ трафика**.

## 🚀 Запуск

Подключитесь к VPS под **root** и выберите **одну** команду.

### Без ключа

Скопируйте команду без изменений. Результаты останутся на VPS.

```bash
curl -fsSL https://raw.githubusercontent.com/dimazzan/VPShitMark/main/benchmark.sh | bash
```

### Есть API-ключ VPShit?

Замените `YOUR_API_KEY` на свой ключ. Кавычки оставьте. Ключ может остаться в истории команд.

```bash
curl -fsSL https://raw.githubusercontent.com/dimazzan/VPShitMark/main/benchmark.sh | API_TOKEN='YOUR_API_KEY' bash
```

В конце появится ссылка на **черновик**. В каталог результат автоматически не попадёт.

### Можно закрыть SSH?

Да. Когда появится прогресс, можно закрыть терминал или нажать **Ctrl+C**. Тест и выбранная отправка продолжатся. Вернитесь на VPS и повторите **команду без ключа** — увидите прогресс или готовый отчёт.

Для нового теста замените `bash` в конце команды на `bash -s -- --new`. Для остановки — на `bash -s -- --stop`.

## 📊 Результаты

В обоих случаях скрипт покажет пути к двум файлам:

- **`result.txt`** — отчёт за пять проходов с медианами и средними значениями.
- **`result.json`** — сохраните без изменений, если захотите загрузить результат позже.

Если отправка не удалась, замените `bash` в команде с ключом на `bash -s -- --retry`. Повторять тест не нужно.

## 📋 Что понадобится

- Debian 13 (amd64) с systemd и cgroup v2
- Права root, curl и доступ в интернет по IPv4
- 2 ГиБ свободного места в `/var/tmp`

Остальные пакеты [скрипт](benchmark.sh) установит или обновит сам.
