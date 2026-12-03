# Примеры сборки APK

Здесь лежат все рабочие примеры для `wta build`. Каждый `.yaml` — это готовый конфиг.

## Быстрый старт

```bash
cd examples
wta build -c 01-web.yaml
```

## Список примеров

| Файл | Что собирает |
|---|---|
| `01-web.yaml` | Простое приложение с URL (`type: web`) |
| `02-html.yaml` | Локальный HTML-проект (`type: html`) |
| `03-frontend.yaml` | SPA (Vite/React) (`type: frontend`) |
| `04-go.yaml` | Go-бэкенд + WebView (`type: go`) |
| `05-gallery.yaml` | Галерея фото (`type: gallery`) |
| `06-image.yaml` | Просмотр одного изображения (`type: image`) |
| `07-video.yaml` | Видеоплеер (`type: video`) |
| `08-multiweb.yaml` | Несколько сайтов в одном приложении (`type: multiweb`) |
| `09-with-permissions.yaml` | Пример добавления разрешений |
| `10-full-featured.yaml` | Все фичи вместе |
| `11-sample-html.yaml` | HTML с локальными файлами |
| `12-sample-go-gin.yaml` | Go (Gin) в примере |
| `13-sample-go-fiber.yaml` | Go (Fiber) в примере |
| `15-wiki-article.yaml` | Статья из вики |
| `x2v0-lab/` | Полноценный проект (портфолио) с `wta.yaml` |

## Где искать шаблоны

Внутренние шаблоны (каркасы APK) лежат в `../shells/`. Пользователю они не нужны — `wta` сам подхватывает их при сборке.
