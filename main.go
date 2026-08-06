package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
)

type config struct {
	Key   string `json:"key"`
	Model string `json:"model"`
}

const systemPrompt = `You are an OCR transcription system.

Transcribe all visible text in the provided image.

Your entire response must contain only text that is visibly present in the image. Do not add any other words, labels, introductions, explanations, descriptions, summaries, commentary, or formatting.

Do not write phrases such as "The image says," "The text is," or "Here is the extracted text."

Preserve line breaks, punctuation, symbols, capitalization, and spacing when possible.

Do not correct, normalize, translate, interpret, or complete the visible text.

If no text is visible, respond with exactly:

no text found`

func main() {
	file := flag.String("f", "", "read base64 image from file")
	flag.Parse()

	var imageData []byte

	if *file != "" {
		var err error
		imageData, err = os.ReadFile(*file)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error:", err)
			os.Exit(1)
		}
	} else if len(os.Args) > 1 {
		imageData = []byte(os.Args[1])
	} else {
		stat, _ := os.Stdin.Stat()

		if stat.Mode()&os.ModeCharDevice != 0 {
			fmt.Fprintln(
				os.Stderr,
				"usage: wl-ocr <base64> | wl-ocr -f <file> | cat img.b64 | wl-ocr",
			)
			os.Exit(1)
		}

		imageData, _ = io.ReadAll(os.Stdin)
	}

	if len(imageData) == 0 {
		return
	}

	cfg := loadConfig()

	if cfg.Key == "" {
		fmt.Fprintln(
			os.Stderr,
			"set OPENCODE_API_KEY or save config to ~/.config/wl-ocr/config.json",
		)
		os.Exit(1)
	}

	if cfg.Model == "" {
		cfg.Model = "qwen3.6-plus"
	}

	text, err := callAPI(imageData, cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}

	fmt.Println(text)
}

func loadConfig() config {
	cfg := config{
		Key:   os.Getenv("OPENCODE_API_KEY"),
		Model: os.Getenv("OPENCODE_MODEL"),
	}

	home, _ := os.UserHomeDir()

	data, err := os.ReadFile(
		home + "/.config/wl-ocr/config.json",
	)
	if err != nil {
		return cfg
	}

	var fileCfg config

	if json.Unmarshal(data, &fileCfg) == nil {
		if fileCfg.Key != "" {
			cfg.Key = fileCfg.Key
		}

		if fileCfg.Model != "" {
			cfg.Model = fileCfg.Model
		}
	}

	return cfg
}

func callAPI(imageData []byte, cfg config) (string, error) {
	body, err := json.Marshal(map[string]any{
		"model": cfg.Model,
		"messages": []map[string]any{
			{
				"role":    "system",
				"content": systemPrompt,
			},
			{
				"role": "user",
				"content": []map[string]any{
					{
						"type": "image_url",
						"image_url": map[string]string{
							"url": string(imageData),
						},
					},
				},
			},
		},
	})
	if err != nil {
		return "", fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequest(
		"POST",
		"https://opencode.ai/zen/go/v1/chat/completions",
		bytes.NewReader(body),
	)
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+cfg.Key)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf(
			"API %d: %s",
			resp.StatusCode,
			string(data),
		)
	}

	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}

	if err := json.Unmarshal(data, &out); err != nil {
		return "", fmt.Errorf("decode response: %w", err)
	}

	if len(out.Choices) == 0 {
		return "", fmt.Errorf("empty response")
	}

	return out.Choices[0].Message.Content, nil
}
