package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func main() {
	stat, _ := os.Stdin.Stat()
	if (stat.Mode() & os.ModeCharDevice) != 0 {
		fmt.Fprintln(os.Stderr, "pipe a PNG: cat img.png | img-to-text")
		os.Exit(1)
	}
	png, _ := io.ReadAll(os.Stdin)
	if len(png) == 0 {
		return
	}
	key := loadKey()
	if key == "" {
		fmt.Fprintln(os.Stderr, "set OPENCODE_API_KEY or save key to ~/.config/img-to-text/key")
		os.Exit(1)
	}

	a := app.New()
	w := a.NewWindow("img-to-text")
	w.Resize(fyne.NewSize(350, 40))

	spinner := widget.NewActivity()
	spinner.Start()
	loadingLabel := widget.NewLabel("Processing...")
	loading := container.NewHBox(loadingLabel, spinner)

	resultEntry := widget.NewEntry()
	copyBtn := widget.NewButton("Copy", func() {
		cmd := exec.Command("wl-copy")
		cmd.Stdin = strings.NewReader(resultEntry.Text)
		cmd.Run()
	})
	result := container.NewBorder(nil, nil, nil, copyBtn, resultEntry)
	result.Hide()

	noText := container.NewCenter(widget.NewLabel("No text found."))
	noText.Hide()

	w.SetContent(container.NewMax(loading, result, noText))

	go func() {
		text, err := callAPI(png, key)
		loading.Hide()
		if err != nil {
			resultEntry.SetText(fmt.Sprintf("Error: %v", err))
			result.Show()
			return
		}
		if t := strings.TrimSpace(text); t == "" || strings.EqualFold(t, "no text found") || strings.EqualFold(t, "no text") {
			noText.Show()
			return
		}
		resultEntry.SetText(text)
		result.Show()
	}()

	w.ShowAndRun()
}

func loadKey() string {
	if k := os.Getenv("OPENCODE_API_KEY"); k != "" {
		return k
	}
	home, _ := os.UserHomeDir()
	data, err := os.ReadFile(home + "/.config/img-to-text/key")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

func callAPI(png []byte, key string) (string, error) {
	body, _ := json.Marshal(map[string]any{
		"model": "qwen3.6-plus",
		"messages": []map[string]any{{
			"role": "user",
			"content": []map[string]any{
				{"type": "image_url", "image_url": map[string]string{"url": "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)}},
				{"type": "text", "text": "Extract all text visible in this image. If no text is present, respond with exactly 'no text found'."},
			},
		}},
	})

	req, err := http.NewRequest("POST", "https://opencode.ai/zen/go/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+key)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("API %d: %s", resp.StatusCode, string(data))
	}

	var out struct {
		Choices []struct {
			Message struct{ Content string }
		} `json:"choices"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return "", err
	}
	if len(out.Choices) == 0 {
		return "", fmt.Errorf("empty response")
	}
	return out.Choices[0].Message.Content, nil
}
