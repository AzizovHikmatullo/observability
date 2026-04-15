# Observability Go App

## О проекте

Тестовое Go-приложение, которое демонстрирует, как правильно организовать observability (метрики + логи).

**Что делает приложение:**
- Запускает простой HTTP-сервер
- Собирает метрики запросов с помощью Prometheus
- Пишет структурированные JSON-логи
- Логи одновременно идут в консоль (stdout) и в файл `logs/app.log`
- Всё это удобно просматривается в Grafana (метрики через Prometheus, логи через Loki)

## Как запустить проект

### 1. Склонируйте проект

```bash
git clone https://github.com/AzizovHikmatullo/observability 
```

### 2. Запустите приложение

```bash
docker compose up --build
```

После запуска будут доступны следующие сервисы:

- Приложение: **http://localhost:8080**
- Prometheus: **http://localhost:9090**
- Grafana: **http://localhost:3000** (логин: `admin`, пароль: `admin`)

### 3. Проверка

Откройте в браузере:
- `http://localhost:8080` — должно показать приветственное сообщение
- `http://localhost:8080/metrics` — метрики Prometheus
- `http://localhost:3000` — Grafana

## Настройка Grafana

1. Зайдите в Grafana → **Connections** → **Data sources**
2. Добавьте два источника:
    - **Prometheus**  
      URL: `http://prometheus:9090`
    - **Loki**  
      URL: `http://loki:3100`

3. Создайте новый дашборд и добавьте панели:
    - Для метрик используй запросы вроде:
        - `http_requests_total{job="go-app"}`
        - `rate(http_requests_total[1m])`
        - `histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m]))`
    - Для логов:
        - `{service="app"}` или `{job="go-app"}`

## Важные моменты

- Логи пишутся **одновременно** в консоль и в файл `logs/app.log`
- Метрики регистрируются централизованно в `internal/observability/metrics`
- Middleware автоматически собирает метрики и логи для всех запросов