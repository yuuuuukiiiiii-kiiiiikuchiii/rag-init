package iohelper

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
)

//JSON保存・ログ出力などのI/Oユーティリティ

// JSON形式で整形出力する関数
func PrintFormattedJSON(data map[string]interface{}, pageNum int) {
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		log.Printf("JSON形式への変換エラー: %v", err)
		return
	}

	fmt.Printf("\n=== ページ %d の整形されたJSON出力 ===\n", pageNum)
	fmt.Println(string(jsonData))
}

// JSONファイルに保存する関数
func SaveToJSONFile(data map[string]interface{}, filename string) error {
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("JSON形式への変換エラー: %w", err)
	}

	err = os.WriteFile(filename, jsonData, 0644)
	if err != nil {
		return fmt.Errorf("ファイル保存エラー: %w", err)
	}

	fmt.Printf("JSONファイルを保存しました: %s\n", filename)
	return nil
}

// ComputeDocID は PDF ファイルの内容ハッシュから docID を作る。
// 同一ファイルなら同じIDになるので監査や再処理に便利。
func ComputeDocID(pdfPath string) (string, error) {
	f, err := os.Open(pdfPath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha1.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	sum := h.Sum(nil)
	// 先頭16バイト相当を短縮IDとして返す（可読性重視）
	return hex.EncodeToString(sum)[:16] + "-" + filepath.Base(pdfPath), nil
}
