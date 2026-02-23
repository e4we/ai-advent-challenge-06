# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Принципы работы

- Язык общения: **русский**
- Имею право не соглашаться с решениями пользователя. Если решение ведёт к костылю, дыре в безопасности или техдолгу — обязан возразить и предложить альтернативу.
- **Качество и security > скорость.** Не принимать "потом поправим", "сойдёт для MVP", "это временно".
- **Долгосрочная польза > быстрый результат.** Выбирать решения, которые масштабируются и поддерживаются.
- Если пользователь настаивает на костыльном решении — чётко обозначить риски и зафиксировать в Report.

## Инварианты стека (нельзя нарушать)

Выбор технологий фиксирован. Предлагать или использовать альтернативы ЗАПРЕЩЕНО.

- Язык: Go

## Project Status

CLI-агент реализован. Структура проекта:

```
ai-advent-challenge-06/
  go.mod / go.sum           # Go-модуль, зависимость: anthropic-sdk-go v1.26.0
  main.go                   # Точка входа: config.Load() → repl.Run()
  .env.example              # Шаблон конфигурации
  .gitignore                # Игнорирует .env, бинарники
  internal/
    config/
      dotenv.go             # Собственный парсер .env (без внешних библиотек)
      config.go             # Загрузка конфигурации из .env + env vars
    agent/
      agent.go              # Agent: клиент, история, Send/SendStreaming
    stats/
      stats.go              # RequestStats, SessionStats, форматирование
    pricing/
      pricing.go            # Таблица цен моделей, расчёт стоимости
    repl/
      repl.go               # REPL-цикл, slash-команды, graceful shutdown
```

## Запуск

```bash
cp .env.example .env
# отредактировать .env, вписать ANTHROPIC_API_KEY
go build -o agent.exe .
./agent.exe
```

## Переменные окружения

| Переменная | Дефолт | Описание |
|-----------|--------|---------|
| `ANTHROPIC_API_KEY` | — (обязательная) | API-ключ |
| `AGENT_MODEL` | `claude-haiku-4-5` | Модель |
| `AGENT_MAX_TOKENS` | `4096` | Макс токенов ответа |
| `AGENT_TEMPERATURE` | nil (дефолт API) | Температура |
| `AGENT_TIMEOUT` | `120s` | Таймаут запроса |
| `AGENT_SYSTEM_PROMPT` | `""` | Системный промпт |
| `AGENT_STREAMING` | `true` | Стриминг вкл/выкл |
