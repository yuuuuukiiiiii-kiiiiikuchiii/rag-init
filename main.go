package main

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"pdf_converter/adi"
	"pdf_converter/config"
	"pdf_converter/iohelper"
	"pdf_converter/pdf"
	"pdf_converter/stream"

	"log"

	"os"
)

//---------------------------------------------------------------------------
//実行

func main() {

	cfg, err := config.LoadConfig(".")
	if err != nil {
		log.Fatal("cannot load config:", err)
	}

	// 画像サイズ（あなたの環境: 2480x3505, 300dpi）
	const imageW = 2480
	const imageH = 3505

	// ドキュメントID（出典ハンドルや出力ファイル名プレフィックスに使う）
	docID, err := iohelper.ComputeDocID(cfg.PdfPath)
	if err != nil {
		log.Fatalf("docID生成に失敗: %v", err)
	}

	// 1. PDFをPNG画像に変換
	fmt.Println("=== PDF→PNG変換開始 ===")
	imageFiles, err := pdf.ConvertPDFWithPdftoppm(cfg.PdfPath, cfg.OutPutDir, cfg.Dpi)
	if err != nil {
		log.Fatalf("PDF変換失敗: %v", err)
	}

	// 2. 各PNG画像をDocument Intelligenceで解析
	fmt.Println("\n=== Document Intelligence解析開始 ===")
	allResults := make([]map[string]interface{}, 0)
	perPageStreams := make([][]map[string]interface{}, 0, len(imageFiles))

	for i, imageFile := range imageFiles {
		fmt.Printf("\nページ %d (%s) を解析中...\n", i+1, filepath.Base(imageFile))

		data, err := adi.AnalyzeWithDocumentIntelligence(imageFile, "image", cfg)
		if err != nil {
			log.Printf("ページ %d の解析失敗: %v", i+1, err)
			continue
		}

		// 各ページの結果を保存
		allResults = append(allResults, data)

		// 監査用: ページごとの生JSONを保存（任意）
		pageJSON := filepath.Join(cfg.OutPutDir, fmt.Sprintf("%s_page-%d.json", docID, i+1))
		if err := iohelper.SaveToJSONFile(data, pageJSON); err != nil {
			log.Printf("ページ %d のファイル保存失敗: %v", i+1, err)
		}

		// 読み順ストリーム（ページ単位）
		if ar, ok := data["analyzeResult"].(map[string]interface{}); ok {
			seq := stream.BuildStreamFromSections(ar)
			// 軽いログ（任意）
			for _, item := range seq {
				fmt.Printf("[%02d] type=%s id=%v section=%v\n",
					toInt(item["global_order"]), item["type"], item["id"], item["section_path"])
			}
			perPageStreams = append(perPageStreams, seq)
		}
	}

	// 3) 後処理：通し採番＋メタ付与 → 文書全体ストリーム生成
	fmt.Println("\n=== 文書ストリーム（通し採番＋メタ付与） ===")
	docStream := stream.CollectDocStream(allResults, perPageStreams, imageW, imageH, docID)

	// 4) 文書全体ストリームを 1 本の JSON に保存
	outJSON := filepath.Join(cfg.OutPutDir, fmt.Sprintf("%s_stream.json", docID))
	f, err := os.Create(outJSON)
	if err != nil {
		log.Fatalf("ストリームJSON作成失敗: %v", err)
	}
	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	if err := enc.Encode(docStream); err != nil {
		log.Fatalf("ストリームJSON出力失敗: %v", err)
	}
	_ = f.Close()

	fmt.Printf("\n=== 完了 ===\n")
	fmt.Printf("docID: %s\n", docID)
	fmt.Printf("生成: %s（要素数: %d）\n", outJSON, len(docStream))
}

func toInt(v interface{}) int {
	switch t := v.(type) {
	case int:
		return t
	case int32:
		return int(t)
	case int64:
		return int(t)
	case float64:
		return int(t)
	default:
		return 0
	}
}
