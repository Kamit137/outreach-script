package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const claudeAPIURL = "https://api.anthropic.com/v1/messages"
const claudeModel = "claude-sonnet-4-20250514"

// claudeRequest описывает тело запроса к Anthropic API
type claudeRequest struct {
	Model     string    `json:"model"`
	MaxTokens int       `json:"max_tokens"`
	Messages  []message `json:"messages"`
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// claudeResponse описывает ответ Anthropic API
type claudeResponse struct {
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

var apiClient = &http.Client{Timeout: 30 * time.Second}

// generatePersonalization вызывает Claude API и возвращает персонализацию
func generatePersonalization(company, site, siteText, apiKey string) string {
	prompt := buildPrompt(company, site, siteText)

	reqBody := claudeRequest{
		Model:     claudeModel,
		MaxTokens: 150,
		Messages: []message{
			{Role: "user", Content: prompt},
		},
	}

	data, err := json.Marshal(reqBody)
	if err != nil {
		fmt.Printf("  ⚠ Ошибка сериализации запроса: %v\n", err)
		return ""
	}

	req, err := http.NewRequest("POST", claudeAPIURL, bytes.NewReader(data))
	if err != nil {
		fmt.Printf("  ⚠ Ошибка создания запроса: %v\n", err)
		return ""
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := apiClient.Do(req)
	if err != nil {
		fmt.Printf("  ⚠ Ошибка запроса к API: %v\n", err)
		return ""
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("  ⚠ Ошибка чтения ответа: %v\n", err)
		return ""
	}

	var result claudeResponse
	if err := json.Unmarshal(body, &result); err != nil {
		fmt.Printf("  ⚠ Ошибка парсинга ответа: %v\n", err)
		return ""
	}

	if result.Error != nil {
		fmt.Printf("  ⚠ API вернул ошибку: %s\n", result.Error.Message)
		return ""
	}

	for _, block := range result.Content {
		if block.Type == "text" {
			text := strings.TrimSpace(block.Text)
			fmt.Printf("  ✓ Персонализация: %s\n", truncate(text, 80))
			return text
		}
	}

	return ""
}

// buildPrompt формирует промпт для персонализации
func buildPrompt(company, site, siteText string) string {
	var sb strings.Builder
	sb.WriteString("Ты помогаешь писать персонализацию для холодных B2B email-рассылок.\n\n")
	sb.WriteString(fmt.Sprintf("Компания: %s\n", company))
	sb.WriteString(fmt.Sprintf("Сайт: %s\n", site))

	if siteText != "" {
		sb.WriteString(fmt.Sprintf("Информация с сайта: %s\n\n", siteText))
	} else {
		sb.WriteString("(информация с сайта недоступна)\n\n")
	}

	sb.WriteString("Напиши 1-2 предложения персонализации для холодного письма.\n")
	sb.WriteString("Требования:\n")
	sb.WriteString("- Только конкретные факты о компании (не выдумывать)\n")
	sb.WriteString("- Звучит как написанное живым человеком, не шаблонно\n")
	sb.WriteString("- Связано с тем, что компания продаёт или как работает\n")
	sb.WriteString("- Максимум 2 предложения, не более 40 слов\n")
	sb.WriteString("- Без приветствия, без подписи — только сам факт\n")
	sb.WriteString("- На русском языке\n\n")
	sb.WriteString("Ответ: только текст персонализации, без пояснений.")

	return sb.String()
}

// truncate обрезает строку для вывода в консоль
func truncate(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n]) + "..."
}
