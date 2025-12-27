package pdf

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
)

//PDFをpng変換

func ConvertPDFWithPdftoppm(pdfPath, outputDir string, dpi int) ([]string, error) {
	// 出力フォルダを作成
	if err := os.MkdirAll(outputDir, os.ModePerm); err != nil {
		return nil, fmt.Errorf("failed to create output directory: %w", err)
	}

	// 出力ファイルのプレフィックス（例：output/page）
	outputPrefix := filepath.Join(outputDir, "page")

	// コマンドを組み立てる
	cmd := exec.Command("pdftoppm",
		"-png",                // PNG形式で出力
		"-r", fmt.Sprint(dpi), // 解像度（例：150）
		pdfPath,
		outputPrefix,
	)

	// 実行
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("pdftoppm execution failed: %w\nOutput: %s", err, output)
	}

	// 生成されたファイル一覧を取得
	files, err := filepath.Glob(filepath.Join(outputDir, "page-*.png"))
	if err != nil {
		return nil, fmt.Errorf("failed to find generated PNG files: %w", err)
	}

	log.Printf("PDF conversion completed. Generated %d PNG files.", len(files))
	return files, nil
}