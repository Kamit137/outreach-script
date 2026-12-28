package main

import (
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

var httpClient = &http.Client{
	Timeout: 10 * time.Second,
}

// fetchSiteText загружает сайт и извлекает полезный текст (meta description, заголовки, абзацы)
func fetchSiteText(site string) string {
	if site == "" {
		return ""
	}

	// Нормализуем URL
	url := site
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		url = "https://" + url
	}

	body, err := fetchURL(url)
	if err != nil {
		// Пробуем http если https не сработал
		if strings.HasPrefix(url, "https://") {
			body, err = fetchURL("http://" + strings.TrimPrefix(url, "https://"))
		}
		if err != nil {
			fmt.Printf("  ⚠ Не удалось загрузить сайт: %v\n", err)
			return ""
		}
	}

	return extractText(body)
}

// fetchURL выполняет GET-запрос и возвращает тело ответа
func fetchURL(url string) (string, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; OutreachBot/1.0)")
	req.Header.Set("Accept-Language", "ru,en;q=0.9")

	resp, err := httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	// Читаем не более 100KB — достаточно для мета-данных и заголовков
	limited := io.LimitReader(resp.Body, 100*1024)
	data, err := io.ReadAll(limited)
	if err != nil {
		return "", err
	}

	return string(data), nil
}

// extractText вытаскивает полезный текст из HTML без внешних библиотек
func extractText(html string) string {
	var parts []string

	// 1. og:description — самый информативный источник
	if val := extractMeta(html, `og:description`); val != "" {
		parts = append(parts, val)
	}

	// 2. description meta
	if val := extractMetaName(html, `description`); val != "" {
		parts = append(parts, val)
	}

	// 3. og:title
	if val := extractMeta(html, `og:title`); val != "" {
		parts = append(parts, val)
	}

	// 4. title тег
	if val := extractTag(html, `title`); val != "" {
		parts = append(parts, val)
	}

	// 5. h1 заголовок
	if val := extractTag(html, `h1`); val != "" {
		parts = append(parts, stripTags(val))
	}

	// Объединяем и обрезаем до разумного размера
	result := strings.Join(unique(parts), " | ")
	if runes := []rune(result); len(runes) > 800 {
		result = string(runes[:800])
	}
	return strings.TrimSpace(result)
}

// extractMeta вытаскивает content из <meta property="og:..." content="...">
func extractMeta(html, property string) string {
	re := regexp.MustCompile(`(?i)<meta[^>]+property\s*=\s*["']` + regexp.QuoteMeta(property) + `["'][^>]+content\s*=\s*["']([^"']+)["']`)
	if m := re.FindStringSubmatch(html); len(m) > 1 {
		return htmlDecode(m[1])
	}
	// Попробуем обратный порядок атрибутов
	re2 := regexp.MustCompile(`(?i)<meta[^>]+content\s*=\s*["']([^"']+)["'][^>]+property\s*=\s*["']` + regexp.QuoteMeta(property) + `["']`)
	if m := re2.FindStringSubmatch(html); len(m) > 1 {
		return htmlDecode(m[1])
	}
	return ""
}

// extractMetaName вытаскивает content из <meta name="..." content="...">
func extractMetaName(html, name string) string {
	re := regexp.MustCompile(`(?i)<meta[^>]+name\s*=\s*["']` + regexp.QuoteMeta(name) + `["'][^>]+content\s*=\s*["']([^"']+)["']`)
	if m := re.FindStringSubmatch(html); len(m) > 1 {
		return htmlDecode(m[1])
	}
	re2 := regexp.MustCompile(`(?i)<meta[^>]+content\s*=\s*["']([^"']+)["'][^>]+name\s*=\s*["']` + regexp.QuoteMeta(name) + `["']`)
	if m := re2.FindStringSubmatch(html); len(m) > 1 {
		return htmlDecode(m[1])
	}
	return ""
}

// extractTag вытаскивает содержимое HTML-тега
func extractTag(html, tag string) string {
	re := regexp.MustCompile(`(?i)<` + tag + `[^>]*>([\s\S]*?)<\/` + tag + `>`)
	if m := re.FindStringSubmatch(html); len(m) > 1 {
		return strings.TrimSpace(m[1])
	}
	return ""
}

// stripTags удаляет HTML-теги
func stripTags(html string) string {
	re := regexp.MustCompile(`<[^>]+>`)
	return strings.TrimSpace(re.ReplaceAllString(html, " "))
}

// htmlDecode декодирует базовые HTML-сущности
func htmlDecode(s string) string {
	replacer := strings.NewReplacer(
		"&amp;", "&",
		"&lt;", "<",
		"&gt;", ">",
		"&quot;", `"`,
		"&#39;", "'",
		"&nbsp;", " ",
	)
	return replacer.Replace(s)
}

// unique убирает дублирующиеся строки
func unique(ss []string) []string {
	seen := make(map[string]bool)
	var result []string
	for _, s := range ss {
		if s != "" && !seen[s] {
			seen[s] = true
			result = append(result, s)
		}
	}
	return result
}
