package agent

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"

	"ai-advent-challenge-06/internal/config"
	"ai-advent-challenge-06/internal/stats"
)

// Agent инкапсулирует клиент Anthropic API, историю диалога и статистику сессии.
type Agent struct {
	client  anthropic.Client
	cfg     *config.Config
	history []anthropic.MessageParam
	session *stats.SessionStats
}

// New создаёт нового агента с переданной конфигурацией.
func New(cfg *config.Config) *Agent {
	client := anthropic.NewClient(option.WithAPIKey(cfg.APIKey))
	return &Agent{
		client:  client,
		cfg:     cfg,
		history: make([]anthropic.MessageParam, 0),
		session: &stats.SessionStats{},
	}
}

// Send отправляет сообщение без стриминга и возвращает текст ответа + статистику.
func (a *Agent) Send(ctx context.Context, input string) (string, *stats.RequestStats, error) {
	a.history = append(a.history, anthropic.NewUserMessage(anthropic.NewTextBlock(input)))

	reqCtx, cancel := context.WithTimeout(ctx, a.cfg.Timeout)
	defer cancel()

	params := a.buildParams()
	start := time.Now()
	resp, err := a.client.Messages.New(reqCtx, params)
	elapsed := time.Since(start)

	if err != nil {
		// Откат: убираем только что добавленное пользовательское сообщение
		a.history = a.history[:len(a.history)-1]
		return "", nil, fmtError(err)
	}

	text := extractText(resp.Content)
	a.history = append(a.history, anthropic.NewAssistantMessage(anthropic.NewTextBlock(text)))

	reqStats := stats.NewRequestStats(a.cfg.Model, elapsed, resp.Usage.InputTokens, resp.Usage.OutputTokens)
	a.session.Add(reqStats)

	return text, reqStats, nil
}

// SendStreaming отправляет сообщение со стримингом, записывая текст в writer.
func (a *Agent) SendStreaming(ctx context.Context, input string, writer io.Writer) (*stats.RequestStats, error) {
	a.history = append(a.history, anthropic.NewUserMessage(anthropic.NewTextBlock(input)))

	reqCtx, cancel := context.WithTimeout(ctx, a.cfg.Timeout)
	defer cancel()

	params := a.buildParams()
	start := time.Now()
	stream := a.client.Messages.NewStreaming(reqCtx, params)

	var inputTokens, outputTokens int64
	var sb strings.Builder

	for stream.Next() {
		event := stream.Current()
		switch e := event.AsAny().(type) {
		case anthropic.MessageStartEvent:
			inputTokens = e.Message.Usage.InputTokens
		case anthropic.ContentBlockDeltaEvent:
			switch d := e.Delta.AsAny().(type) {
			case anthropic.TextDelta:
				fmt.Fprint(writer, d.Text)
				sb.WriteString(d.Text)
			}
		case anthropic.MessageDeltaEvent:
			outputTokens = e.Usage.OutputTokens
		}
	}

	elapsed := time.Since(start)

	if err := stream.Err(); err != nil {
		a.history = a.history[:len(a.history)-1]
		return nil, fmtError(err)
	}

	a.history = append(a.history, anthropic.NewAssistantMessage(anthropic.NewTextBlock(sb.String())))

	reqStats := stats.NewRequestStats(a.cfg.Model, elapsed, inputTokens, outputTokens)
	a.session.Add(reqStats)

	return reqStats, nil
}

// ClearHistory очищает историю диалога.
func (a *Agent) ClearHistory() {
	a.history = make([]anthropic.MessageParam, 0)
}

// SessionStats возвращает накопленную статистику сессии.
func (a *Agent) SessionStats() *stats.SessionStats {
	return a.session
}

// buildParams собирает параметры запроса к API.
func (a *Agent) buildParams() anthropic.MessageNewParams {
	params := anthropic.MessageNewParams{
		Model:     anthropic.Model(a.cfg.Model),
		MaxTokens: int64(a.cfg.MaxTokens),
		Messages:  a.history,
	}
	if a.cfg.SystemPrompt != "" {
		params.System = []anthropic.TextBlockParam{
			{Text: a.cfg.SystemPrompt},
		}
	}
	if a.cfg.Temperature != nil {
		params.Temperature = anthropic.Float(*a.cfg.Temperature)
	}
	return params
}

// extractText извлекает текст из блоков контента ответа.
func extractText(content []anthropic.ContentBlockUnion) string {
	var sb strings.Builder
	for _, block := range content {
		if block.Type == "text" {
			sb.WriteString(block.Text)
		}
	}
	return sb.String()
}

// fmtError возвращает понятное сообщение об ошибках API.
func fmtError(err error) error {
	msg := err.Error()
	if strings.Contains(msg, "401") {
		return fmt.Errorf("ошибка авторизации: неверный или отсутствующий ANTHROPIC_API_KEY")
	}
	if strings.Contains(msg, "429") {
		return fmt.Errorf("превышен лимит запросов (rate limit): подождите и повторите")
	}
	if strings.Contains(msg, "529") {
		return fmt.Errorf("сервис Anthropic перегружен: попробуйте позже")
	}
	return err
}
