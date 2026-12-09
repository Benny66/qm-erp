package services

import (
	"fmt"
	"io"
	"strings"

	"github.com/xuri/excelize/v2"
)

// ImportIssue 一行导入错误。Row 从 1 开始，与用户在 Excel 里看到的行号一致（含表头行）。
type ImportIssue struct {
	Row     int    `json:"row"`
	Message string `json:"message"`
}

func (i ImportIssue) String() string {
	return fmt.Sprintf("第 %d 行：%s", i.Row, i.Message)
}

// ReadXLSXRows 读取工作簿第一个 sheet 的全部行（含表头），去掉尾部空行。
//
// 导入统一口径：第一行为表头，数据从第二行开始；空行跳过但保留原始行号，
// 这样报错行号与用户看到的 Excel 行号一致。
func ReadXLSXRows(r io.Reader) ([][]string, error) {
	f, err := excelize.OpenReader(r)
	if err != nil {
		return nil, fmt.Errorf("无法解析 Excel：%w", err)
	}
	defer f.Close()

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, fmt.Errorf("Excel 中没有工作表")
	}
	rows, err := f.GetRows(sheets[0])
	if err != nil {
		return nil, fmt.Errorf("读取工作表失败：%w", err)
	}
	for len(rows) > 0 {
		last := rows[len(rows)-1]
		empty := true
		for _, cell := range last {
			if strings.TrimSpace(cell) != "" {
				empty = false
				break
			}
		}
		if !empty {
			break
		}
		rows = rows[:len(rows)-1]
	}
	return rows, nil
}

// NewXLSX 生成带表头样式的单表工作簿。调用方负责写响应并关闭文件。
func NewXLSX(sheet string, headers []string, rows [][]string) (*excelize.File, error) {
	if sheet == "" {
		sheet = "Sheet1"
	}
	f := excelize.NewFile()
	if err := f.SetSheetName("Sheet1", sheet); err != nil {
		return nil, err
	}

	for i, h := range headers {
		cell, err := excelize.CoordinatesToCellName(i+1, 1)
		if err != nil {
			return nil, err
		}
		if err := f.SetCellValue(sheet, cell, h); err != nil {
			return nil, err
		}
	}
	style, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
		Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"#F2F3F5"}},
	})
	if err == nil {
		lastCell, _ := excelize.CoordinatesToCellName(len(headers), 1)
		_ = f.SetCellStyle(sheet, "A1", lastCell, style)
	}

	for r, row := range rows {
		for c, val := range row {
			cell, err := excelize.CoordinatesToCellName(c+1, r+2)
			if err != nil {
				return nil, err
			}
			if err := f.SetCellValue(sheet, cell, val); err != nil {
				return nil, err
			}
		}
	}

	for i, h := range headers {
		width := 14
		if n := len([]rune(h))*2 + 4; n > width {
			width = n
		}
		col, _ := excelize.ColumnNumberToName(i + 1)
		_ = f.SetColWidth(sheet, col, col, float64(width))
	}
	return f, nil
}

// TemplateHeaders 生成导入模板：只写表头与一行示例，供前端下载。
func TemplateHeaders(sheet string, headers []string) (*excelize.File, error) {
	return NewXLSX(sheet, headers, nil)
}

// HeaderIndex 把表头行映射成「列名 → 下标」，列名去掉首尾空格。
func HeaderIndex(headers []string) map[string]int {
	idx := make(map[string]int, len(headers))
	for i, h := range headers {
		idx[strings.TrimSpace(h)] = i
	}
	return idx
}

// Cell 按列名取单元格；列不存在或行不够长时返回空串。
func Cell(row []string, idx map[string]int, key string) string {
	i, ok := idx[key]
	if !ok || i < 0 || i >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[i])
}
