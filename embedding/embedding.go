package embedding

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"pdf_converter/config"
	"strings"
	"time"
)


func CallOpenEmbeddingAPI(text string, cfg config.Config) ([]float32, error) {
	// OpenAI APIにPOSTリクエストを送り、embeddingを取得
	// レスポンスから1536次元ベクトルをパースして返却


	if strings.TrimSpace(text) == ""{
		return nil,fmt.Errorf("empty input text")
	}
	apiKey := cfg.OpenApiKey
	url := "https://api.openai.com/v1/embeddings"

	// リクエストボディの作成
	requestBody := map[string]interface{}{
		"input": text,
		"model": cfg.EmbeddingModel, // 使用するモデル
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// APIリクエストの作成
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", apiKey))

	// リクエストの送信
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("API request failed: %w", err)
	}
	defer resp.Body.Close()

	// レスポンスの処理
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API returned non-200 status: %d, body: %s", resp.StatusCode, string(body))
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	// レスポンスからembeddingを抽出
	data, ok := result["data"].([]interface{})
	if !ok || len(data) == 0 {
		return nil, fmt.Errorf("invalid response format")
	}

	embeddingObj, ok := data[0].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid embedding format")
	}

	embeddingArr, ok := embeddingObj["embedding"].([]interface{})
	if !ok {
		return nil, fmt.Errorf("embedding not found in response")
	}

	// float32の配列に変換
	embedding := make([]float32, len(embeddingArr))
	for i, v := range embeddingArr {
		f, ok := v.(float64)
		if !ok {
			return nil, fmt.Errorf("invalid embedding value at index %d", i)
		}
		embedding[i] = float32(f)
	}

	return embedding, nil
}
