# Claude CLI Agent

Интерактивный REPL-агент для диалога с Claude через Anthropic API.
Поддерживает стриминг, multi-turn диалог и статистику запросов.

## Требования

- Go 1.21+
- Ключ Anthropic API: [console.anthropic.com](https://console.anthropic.com)

## Установка

```bash
git clone <repo>
cd ai-advent-challenge-06
go build -o agent .
```

## Быстрый старт

```bash
cp .env.example .env
# Открыть .env и вписать ANTHROPIC_API_KEY
./agent
```

## Настройка параметров

Приоритет: **CLI-флаги > env vars > .env > дефолты**.

### CLI-флаги

```bash
# Выбрать модель
./agent --model claude-opus-4-6

# Ограничить токены и задать температуру
./agent --max-tokens 2048 --temperature 0.3

# Задать таймаут (в секундах)
./agent --timeout 60

# Системный промпт
./agent --system "Отвечай только на русском языке"

# Отключить стриминг
./agent --no-streaming

# Несколько флагов сразу
./agent --model claude-sonnet-4-6 --max-tokens 8192 --temperature 0.5 --timeout 60
```

Все флаги:

| Флаг              | По умолчанию       | Описание                         |
|-------------------|--------------------|----------------------------------|
| `--model`         | `claude-haiku-4-5` | Модель                           |
| `--max-tokens`    | `512`              | Максимум токенов в ответе        |
| `--temperature`   | дефолт API         | Температура генерации (0.0–1.0)  |
| `--timeout`       | `60`               | Таймаут запроса в секундах       |
| `--system`        | `""`               | Системный промпт агента          |
| `--no-streaming`  | выкл               | Отключить потоковый вывод        |

### Через файл `.env`

```env
ANTHROPIC_API_KEY=sk-ant-...

AGENT_MODEL=claude-haiku-4-5
AGENT_MAX_TOKENS=4096
AGENT_TEMPERATURE=0.7
AGENT_TIMEOUT=120s
AGENT_SYSTEM_PROMPT=Ты помощник. Отвечай кратко и по делу.
AGENT_STREAMING=true
```

### Через переменные окружения

```bash
export ANTHROPIC_API_KEY=sk-ant-...
export AGENT_MODEL=claude-opus-4-6
./agent
```

## Все параметры окружения

| Переменная             | По умолчанию      | Описание                              |
|------------------------|-------------------|---------------------------------------|
| `ANTHROPIC_API_KEY`    | —                 | API-ключ Anthropic **(обязательно)**  |
| `AGENT_MODEL`          | `claude-haiku-4-5`| Модель                                |
| `AGENT_MAX_TOKENS`     | `512`             | Максимум токенов в ответе             |
| `AGENT_TEMPERATURE`    | дефолт API        | Температура генерации (0.0–1.0)       |
| `AGENT_TIMEOUT`        | `60s`             | Таймаут одного запроса                |
| `AGENT_SYSTEM_PROMPT`  | `""`              | Системный промпт агента               |
| `AGENT_STREAMING`      | `true`            | Потоковый вывод ответа                |

## Использование

```
╔══════════════════════════════════════════╗
║          Claude CLI Agent v1.0           ║
╚══════════════════════════════════════════╝
Модель:          claude-haiku-4-5
Макс. токены:    4096
...

You> Привет! Как дела?

Assistant> Привет! Всё отлично. Чем могу помочь?
[ 1.24s | in 12 | out 18 | total 30 | $0.0001 ]

You> /stats
Сессия: 1 запросов | 1.24s | in 12 | out 18 | total 30 | $0.0001
```

### Команды

| Команда  | Действие                        |
|----------|---------------------------------|
| `/help`  | Показать список команд          |
| `/clear` | Очистить историю диалога        |
| `/stats` | Показать статистику сессии      |
| `/exit`  | Завершить программу             |
| `Ctrl+C` | Завершить с выводом статистики  |

## Доступные модели

| Модель                 | Input $/1M | Output $/1M |
|------------------------|-----------|-------------|
| `claude-opus-4-6`      | $5.00     | $25.00      |
| `claude-sonnet-4-6`    | $3.00     | $15.00      |
| `claude-haiku-4-5`     | $1.00     | $5.00       |
