package pipeline

//アプリの処理オーケストレーション（段階的に意味抽出 etc）

import (
	"fmt"
	"log"
)

// ParagraphChunk は段落ごとの抽出構造体（中間表現）
type ParagraphChunk struct {
	ID           int
	Content      string
	DocID        string
	GlobalOrder  int
	Page         int
	SectionPath  string
	Role         string
	BBoxPx       interface{}
	SourceRef    string
}

// ExtractParagraphs は docStream から paragraph 要素のみを抽出
func ExtractParagraphs(docStream []map[string]interface{}, docID string) []ParagraphChunk {
	chunks := []ParagraphChunk{}

	for _, item := range docStream {
		// --- type 判定 ---
		t, _ := item["type"].(string)
		if t != "paragraph" {
			continue
		}

		// --- content 抽出 ---
		content, _ := item["content"].(string)
		if content == "" {
			continue // 空ならスキップ
		}

		// --- 必要なメタ情報を抽出 ---
		page, _ := item["page"].(int)
		globalOrder, _ := item["global_order"].(int)
		sectionPath, _ := item["section_path"].(string)
		role, _ := item["role"].(string)
		bboxPx := item["bbox_px"]
		sourceRef, _ := item["source_ref"].(string)

		// --- 構造体に格納 ---
		chunks = append(chunks, ParagraphChunk{
			ID:           globalOrder, // docIDと合わせて一意
			Content:      content,
			DocID:        docID,
			GlobalOrder:  globalOrder,
			Page:         page,
			SectionPath:  sectionPath,
			Role:         role,
			BBoxPx:       bboxPx,
			SourceRef:    sourceRef,
		})
	}

	log.Printf("paragraph抽出完了: %d件", len(chunks))
	return chunks
}

// IngestParagraphChunks は Embedding + DB保存フェーズ（まだコメント）
func IngestParagraphChunks(chunks []ParagraphChunk) {
	for _, c := range chunks {
		// --- Embedding生成 ---
		// vector, err := embedding.CreateEmbedding(c.Content)
		// if err != nil { ... }

		// --- DBに保存 ---
		// repository.UpsertChunk(c.DocID, c.GlobalOrder, c.Content, vector, metadata)

		fmt.Printf("[Ingest予定] %s #%d page=%d len=%d\n",
			c.DocID, c.GlobalOrder, c.Page, len(c.Content))
	}
}