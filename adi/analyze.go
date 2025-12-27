package adi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"pdf_converter/config"
	"time"
)

//azureでpdfから構造化

func AnalyzeWithDocumentIntelligence(pdfPath string, fileType string, config config.Config) (map[string]interface{}, error) {
	endpoint := config.AzureEndpoint
	apiKey := config.AzureApiKey

	// 古いAPIパス（Form Recognizer）
	url := fmt.Sprintf("%s/documentintelligence/documentModels/prebuilt-layout:analyze?api-version=2024-11-30", endpoint)
	file, err := os.Open(pdfPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open PDF: %w", err)
	}
	defer file.Close()

	// ✅ Content-Type をファイルタイプに応じて設定
	var contentType string
	switch fileType {
	case "pdf":
		contentType = "application/pdf"
	case "image":
		contentType = "image/png" // JPEGなら image/jpeg に変更
	default:
		return nil, fmt.Errorf("unsupported fileType: %s", fileType)
	}

	req, err := http.NewRequest("POST", url, file)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Ocp-Apim-Subscription-Key", apiKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusAccepted {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to request: %s\n%s", resp.Status, string(body))
	}

	resultURL := resp.Header.Get("Operation-Location")
	if resultURL == "" {
		return nil, fmt.Errorf("missing Operation-Location in response header")
	}

	// ポーリング
	for i := 0; i < 5; i++ {
		r, err := pollResult(resultURL, apiKey)
		if err == nil {
			status, _ := r["status"].(string)
			if status == "succeeded" {
				return r, nil
			}
			fmt.Println("Polling status:", status)
		} else {
			fmt.Printf("poll error (try %d): %v\n", i+1, err)
		}
		time.Sleep(5 * time.Second)
	}

	return nil, fmt.Errorf("failed to retrieve result within polling limit")
}

func pollResult(url, apiKey string) (map[string]interface{}, error) {
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Ocp-Apim-Subscription-Key", apiKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var data map[string]interface{}
	body, _ := io.ReadAll(resp.Body)
	json.Unmarshal(body, &data)
	return data, nil
}