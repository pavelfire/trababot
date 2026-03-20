# Trababot

Telegram-бот для сохранения ссылок на страницы и случайного выбора сохранённых ссылок для чтения.

## Возможности

- **Сохранение страниц** — отправьте боту ссылку (URL), и она будет сохранена в ваш список
- **Случайная страница** — команда `/rnd` выдаёт случайную ссылку из вашего списка (после выдачи ссылка удаляется)
- **Проверка дубликатов** — бот не сохраняет одну и ту же страницу дважды

## Команды

| Команда | Описание |
|---------|----------|
| `/start` | Приветствие и краткая справка |
| `/help` | Подробная справка по использованию |
| `/rnd` | Получить случайную сохранённую страницу (страница удаляется из списка) |

## Требования

- Go 1.21+
- Токен Telegram-бота (получить у [@BotFather](https://t.me/BotFather))

## Установка и запуск

```bash
# Клонирование репозитория
git clone <repository-url>
cd trababot

# Сборка
go build -o trababot .

# Запуск (токен обязателен)
./trababot -token-bot-token="YOUR_BOT_TOKEN"
```

## Структура проекта

```
trababot/
├── main.go                 # Точка входа
├── clients/
│   └── telegram/          # HTTP-клиент для Telegram API
├── consumer/
│   └── event-consumer/    # Обработчик событий (long polling)
├── events/
│   └── telegram/          # Обработка команд и сообщений
├── storage/
│   └── files/             # Файловое хранилище (gob)
└── lib/
    └── e/                 # Утилиты для обработки ошибок
```

## Хранилище

Сохранённые страницы хранятся в директории `storage/` в формате:
```
storage/
└── {username}/
    └── {hash}.gob    # Файл с данными страницы (URL, username)
```

## Лицензия

MIT


go build
./trababot -tg-bot-token 'dfdfd'

mkdir files_storage
https://www.youtube.com/watch?v=A6HsiFQ6UgY&list=PLFAQFisfyqlWDwouVTUztKX2wUjYQ4T3l&index=7