package stream

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// --- section主導のDFSストリーム生成 ---
func BuildStreamFromSections(analyzeResult map[string]interface{}) []map[string]interface{} {
	stream := []map[string]interface{}{}

	// 各リストを取得
	paragraphs, _ := analyzeResult["paragraphs"].([]interface{})
	tables, _ := analyzeResult["tables"].([]interface{})
	figures, _ := analyzeResult["figures"].([]interface{})
	sections, _ := analyzeResult["sections"].([]interface{})

	visited := map[string]bool{}
	globalOrder := 0

	var dfs func(idx int, parentPath string)
	dfs = func(idx int, parentPath string) {
		if idx < 0 || idx >= len(sections) {
			return
		}
		key := fmt.Sprintf("section_%d", idx)
		if visited[key] {
			return
		}
		visited[key] = true

		sec, _ := sections[idx].(map[string]interface{})
		elems, _ := sec["elements"].([]interface{})

		sectionPath := parentPath
		if sectionPath != "" {
			sectionPath += fmt.Sprintf("/%d", idx)
		} else {
			sectionPath = fmt.Sprintf("%d", idx)
		}

		orderInSection := 0

		for _, e := range elems {
			ref, _ := e.(string)
			parts := strings.Split(strings.TrimPrefix(ref, "/"), "/")
			if len(parts) != 2 {
				continue
			}
			kind := parts[0]
			index, _ := strconv.Atoi(parts[1])

			switch kind {
			case "paragraphs":
				if index < len(paragraphs) {
					p := paragraphs[index].(map[string]interface{})
					stream = append(stream, map[string]interface{}{
						"type":             "paragraph",
						"id":               index,
						"content":          p["content"],
						"global_order":     globalOrder,
						"section_path":     sectionPath,
						"order_in_section": orderInSection,
					})
					globalOrder++
					orderInSection++
				}

			case "tables":
				if index < len(tables) {
					t := tables[index].(map[string]interface{})
					stream = append(stream, map[string]interface{}{
						"type":             "table",
						"id":               index,
						"content":          t["content"],
						"global_order":     globalOrder,
						"section_path":     sectionPath,
						"order_in_section": orderInSection,
					})
					globalOrder++
					orderInSection++
				}

			case "figures":
				if index < len(figures) {
					f := figures[index].(map[string]interface{})
					stream = append(stream, map[string]interface{}{
						"type":             "figure",
						"id":               index,
						"content":          f["content"],
						"global_order":     globalOrder,
						"section_path":     sectionPath,
						"order_in_section": orderInSection,
					})
					globalOrder++
					orderInSection++
				}

			case "sections":
				// セクションをその場で展開（DFS再帰）
				dfs(index, sectionPath)
			}
		}
	}

	// ルートセクション（配列全体）を順に展開
	for i := range sections {
		dfs(i, "")
	}

	return stream
}


// CollectDocStream は、ページごとの analyzeResult と DFSストリームを連結し、
// 文書全体の通しストリームに整形します。
// - imageW,imageH は PNG 解像度（例: 2480x3505）
// - docID は出典ハンドル用
// - perPageStreams は BuildStreamFromSections の返り値（ページごと）
func CollectDocStream(
	allResults []map[string]interface{},
	perPageStreams [][]map[string]interface{},
	imageW, imageH int,
	docID string,
) []map[string]interface{} {

	// 念のためページ順に揃える（呼び出し側がソート済みでも二重安全）
	type pageBundle struct {
		idx     int
		result  map[string]interface{}
		stream  []map[string]interface{}
	}
	bundles := make([]pageBundle, 0, len(allResults))
	for i := range allResults {
		bundles = append(bundles, pageBundle{i, allResults[i], perPageStreams[i]})
	}
	sort.SliceStable(bundles, func(i, j int) bool { return bundles[i].idx < bundles[j].idx })

	docStream := make([]map[string]interface{}, 0, 1024)
	global := 0

	for _, b := range bundles {
		page := b.idx + 1

		// analyzeResult から paragraphs/tables/figures 配列を取る
		ar, _ := b.result["analyzeResult"].(map[string]interface{})
		paragraphs, _ := ar["paragraphs"].([]interface{})
		tables, _ := ar["tables"].([]interface{})
		figures, _ := ar["figures"].([]interface{})

		for _, it := range b.stream {
			// ① 通し番号に振り直し
			it["global_order"] = global
			global++

			// ② メタ付与
			it["doc_id"] = docID
			it["page"] = page

			// ③ polygon/bbox の付与
			kind := fmt.Sprint(it["type"]) // "paragraph"|"table"|"figure"
			idf := it["id"]
			var idx int
			switch v := idf.(type) {
			case int:
				idx = v
			case float64:
				idx = int(v)
			default:
				idx = 0
			}

			// 要素オブジェクトを拾う
			var elem map[string]interface{}
			switch kind {
			case "paragraph":
				if idx >= 0 && idx < len(paragraphs) {
					elem, _ = paragraphs[idx].(map[string]interface{})
				}
			case "table":
				if idx >= 0 && idx < len(tables) {
					elem, _ = tables[idx].(map[string]interface{})
				}
			case "figure":
				if idx >= 0 && idx < len(figures) {
					elem, _ = figures[idx].(map[string]interface{})
				}
			}

			// boundingRegions → polygon を抽出
			pxPoly, bbox := extractPolygonAndBBoxPx(elem, imageW, imageH)
			if len(pxPoly) > 0 {
				it["polygon_px"] = pxPoly
			}
			if bbox != nil {
				it["bbox_px"] = bbox // [minX,minY,maxX,maxY]
				it["source_ref"] = fmt.Sprintf("doc:%s|page:%d|bbox:%d,%d,%d,%d",
					docID, page, bbox[0], bbox[1], bbox[2], bbox[3])
			}
			// paragraph role があれば付与
			if r, ok := elem["role"].(string); ok && r != "" {
				it["role"] = r
			}

			docStream = append(docStream, it)
		}
	}

	return docStream
}

// extractPolygonAndBBoxPx は ADI 要素から polygon を取得し、px座標および bbox を返す。
// - ADIの polygon が 0..1 の正規化なら imageW,imageH を掛けて px に変換。
// - すでに px（>1 が混ざる）ならそのまま採用。
// 戻り値：polygonPx([]int)、bbox([4]int) または nil
func extractPolygonAndBBoxPx(elem map[string]interface{}, imageW, imageH int) ([]int, []int) {
	if elem == nil {
		return nil, nil
	}
	bregs, _ := elem["boundingRegions"].([]interface{})
	if len(bregs) == 0 {
		return nil, nil
	}
	br, _ := bregs[0].(map[string]interface{})
	rawPoly, _ := br["polygon"].([]interface{})
	if len(rawPoly) < 8 || len(rawPoly)%2 != 0 {
		return nil, nil
	}

	// 数値を整数px配列に変換
	px := make([]int, 0, len(rawPoly))
	for _, v := range rawPoly {
		switch t := v.(type) {
		case float64:
			px = append(px, int(t))
		case int:
			px = append(px, t)
		}
	}

	// bbox 計算
	minX, minY := 9999999, 9999999
	maxX, maxY := -9999999, -9999999
	for i := 0; i < len(px); i += 2 {
		x, y := px[i], px[i+1]
		if x < minX {
			minX = x
		}
		if y < minY {
			minY = y
		}
		if x > maxX {
			maxX = x
		}
		if y > maxY {
			maxY = y
		}
	}
	bbox := []int{minX, minY, maxX, maxY}

	return px, bbox
}