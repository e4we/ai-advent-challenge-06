package repl

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"ai-advent-challenge-06/internal/agent"
	"ai-advent-challenge-06/internal/config"
)

// Run запускает интерактивный REPL-цикл.
func Run(cfg *config.Config) {
	ag := agent.New(cfg)
	printBanner(cfg)

	// Graceful shutdown: перехватываем Ctrl+C и SIGTERM
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-sigCh
		fmt.Println("\n\nЗавершение сессии...")
		fmt.Println(ag.SessionStats().FormatSession())
		os.Exit(0)
	}()

	ctx := context.Background()
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("\nYou> ")
		line, err := reader.ReadString('\n')
		if err != nil {
			// EOF (Ctrl+D) — завершение
			fmt.Println("\nЗавершение сессии...")
			fmt.Println(ag.SessionStats().FormatSession())
			return
		}

		input := strings.TrimSpace(line)
		if input == "" {
			continue
		}

		// Обработка slash-команд
		if strings.HasPrefix(input, "/") {
			if handleCommand(input, ag) {
				return
			}
			continue
		}

		// Отправка запроса агенту
		fmt.Print("\nAssistant> ")
		if cfg.Streaming {
			reqStats, err := ag.SendStreaming(ctx, input, os.Stdout)
			fmt.Println() // перенос строки после стриминга
			if err != nil {
				fmt.Fprintf(os.Stderr, "Ошибка: %v\n", err)
				continue
			}
			fmt.Println(reqStats.FormatRequest())
		} else {
			text, reqStats, err := ag.Send(ctx, input)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Ошибка: %v\n", err)
				continue
			}
			fmt.Println(text)
			fmt.Println(reqStats.FormatRequest())
		}
	}
}

// handleCommand обрабатывает slash-команды.
// Возвращает true если REPL должен завершиться.
func handleCommand(input string, ag *agent.Agent) bool {
	parts := strings.Fields(input)
	if len(parts) == 0 {
		return false
	}

	switch parts[0] {
	case "/exit", "/quit":
		fmt.Println("Завершение сессии...")
		fmt.Println(ag.SessionStats().FormatSession())
		return true

	case "/clear":
		ag.ClearHistory()
		fmt.Println("История диалога очищена.")

	case "/stats":
		sess := ag.SessionStats()
		if sess.Requests == 0 {
			fmt.Println("Нет запросов в текущей сессии.")
		} else {
			fmt.Println(sess.FormatSession())
		}

	case "/help":
		printHelp()

	default:
		fmt.Printf("Неизвестная команда: %s\nВведите /help для справки.\n", parts[0])
	}

	return false
}

func printBanner(cfg *config.Config) {
	streaming := "вкл"
	if !cfg.Streaming {
		streaming = "выкл"
	}

	tempStr := "по умолчанию"
	if cfg.Temperature != nil {
		tempStr = fmt.Sprintf("%.2f", *cfg.Temperature)
	}

	sysStr := "(нет)"
	if cfg.SystemPrompt != "" {
		if len(cfg.SystemPrompt) > 40 {
			sysStr = cfg.SystemPrompt[:37] + "..."
		} else {
			sysStr = cfg.SystemPrompt
		}
	}

	fmt.Println("╔══════════════════════════════════════════╗")
	fmt.Println("║          Claude CLI Agent v1.0           ║")
	fmt.Println("╚══════════════════════════════════════════╝")
	fmt.Printf("Модель:          %s\n", cfg.Model)
	fmt.Printf("Макс. токены:    %d\n", cfg.MaxTokens)
	fmt.Printf("Температура:     %s\n", tempStr)
	fmt.Printf("Таймаут:         %s\n", cfg.Timeout)
	fmt.Printf("Стриминг:        %s\n", streaming)
	fmt.Printf("Системный пр.:   %s\n", sysStr)
	fmt.Println()
	fmt.Println("Введите запрос или /help для справки.")
}

func printHelp() {
	fmt.Println("Доступные команды:")
	fmt.Println("  /help    — показать эту справку")
	fmt.Println("  /clear   — очистить историю диалога")
	fmt.Println("  /stats   — показать статистику сессии")
	fmt.Println("  /exit    — выйти из программы")
}
