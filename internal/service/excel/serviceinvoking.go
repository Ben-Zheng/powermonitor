package excel

import (
	"fmt"
	"github.com/xuri/excelize/v2"
	"log"
	"monitor/util"
	"sort"
	"strings"
)

type Invoking struct {
	Environment string `json:"environment"` //环境
	Model       string `json:"model"`       // 模型名称
	Estimator   string `json:"estimator"`   //预估申请并发
	Concurrency int    `json:"concurrency"` //申请并发
	Success     int    `json:"success"`     // 成功调用次数
}

type ModelInvokingDetail struct {
	StartTime string
	EndTime   string
}

func NewModelInvokingDetail(from, to int64) *ModelInvokingDetail {
	// 处理日期格式
	dateLayout := "2006-01-02 15:04:05"
	// 转换开始时间
	startTime := formatTime(from, dateLayout)

	// 转换结束时间
	endTime := formatTime(to, dateLayout)

	return &ModelInvokingDetail{
		StartTime: startTime,
		EndTime:   endTime,
	}
}

// SortByEnv 将Invoking切片按环境排序（生产环境->测试环境->开发环境），再按模型名称排序
func SortByEnv(data []Invoking) []Invoking {
	var envOrder = map[string]int{
		"生产环境": 1,
		"测试环境": 2,
		"开发环境": 3,
	}

	// 创建副本以避免修改原始数据
	sorted := make([]Invoking, len(data))
	copy(sorted, data)

	// 排序：先按环境，再按模型名称
	sort.Slice(sorted, func(i, j int) bool {
		orderI := envOrder[sorted[i].Environment]
		orderJ := envOrder[sorted[j].Environment]

		// 如果环境中没有定义，则排在最后
		if orderI == 0 {
			orderI = 999
		}
		if orderJ == 0 {
			orderJ = 999
		}

		// 如果环境不同，按环境优先级排序
		if orderI != orderJ {
			return orderI < orderJ
		}

		// 环境相同，按模型名称排序
		return sorted[i].Model < sorted[j].Model
	})

	return sorted
}

// 生成Excel文件函数
// 生成Excel文件函数
func (m *ModelInvokingDetail) GenerateServiceInvoking(data []Invoking, dataMap map[string]int) string {
	// 1. 按环境排序数据
	sortedData := SortByEnv(data)

	// 2. 创建Excel文件
	f := excelize.NewFile()
	sheetName := "服务调用情况"
	index, err := f.NewSheet(sheetName)
	if err != nil {
		log.Printf("创建工作表失败: %v", err)
		return ""
	}
	f.SetActiveSheet(index)

	// 3. 设置列宽
	f.SetColWidth(sheetName, "A", "A", 15) // 增大环境列宽度
	f.SetColWidth(sheetName, "B", "B", 15) // 模型名称
	f.SetColWidth(sheetName, "C", "C", 18) // 预估支撑并发数
	f.SetColWidth(sheetName, "D", "D", 20) // 场景已申请并发数
	f.SetColWidth(sheetName, "E", "E", 18) // 实际调用量（笔）

	// ================= 添加主标题 =================
	mainTitle := fmt.Sprintf("%s~%s 大模型调用量情况", m.StartTime, m.EndTime)
	f.MergeCell(sheetName, "A1", "E1")
	f.SetCellValue(sheetName, "A1", mainTitle)
	mainTitleStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold:  true,
			Size:  12,
			Color: "#FFFFFF",
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"#4472C4"},
			Pattern: 1,
		},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
		},
		Border: []excelize.Border{
			{Type: "top", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
			{Type: "left", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
		},
	})
	f.SetCellStyle(sheetName, "A1", "E1", mainTitleStyle)
	f.SetRowHeight(sheetName, 1, 18) // 设置主标题行高

	// 4. 设置表头 - 现在是第二行
	headers := []string{"环境", "模型", "预估支撑并发数", "场景已申请并发数", "实际调用量（笔）"}
	for i, h := range headers {
		cell := fmt.Sprintf("%c%d", 'A'+i, 2) // 第二行
		f.SetCellValue(sheetName, cell, h)
	}

	// 设置表头样式（第二行）
	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "FFFFFF"},
		Alignment: &excelize.Alignment{Horizontal: "center"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#4472C4"}, Pattern: 1},
		Border: []excelize.Border{
			{Type: "top", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
			{Type: "left", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
		},
	})
	f.SetCellStyle(sheetName, "A2", "E2", headerStyle) // 第二行
	f.SetRowHeight(sheetName, 2, 22)                   // 设置表头行高

	// 5. 按环境和模型分组数据
	type modelGroup struct {
		Concurrency int
		Success     int
	}

	groupedData := make(map[string]map[string]*modelGroup) // env -> model -> group

	for _, item := range sortedData {
		// 处理空环境
		if item.Environment == "" {
			item.Environment = "未知环境"
		}

		// 初始化环境组
		if _, exists := groupedData[item.Environment]; !exists {
			groupedData[item.Environment] = make(map[string]*modelGroup)
		}

		// 初始化模型组
		if _, exists := groupedData[item.Environment][item.Model]; !exists {
			groupedData[item.Environment][item.Model] = &modelGroup{
				Concurrency: 0,
				Success:     0,
			}
		}

		// 累加数据
		group := groupedData[item.Environment][item.Model]
		group.Concurrency += item.Concurrency
		group.Success += item.Success
	}

	// 6. 写入分组后的数据
	totalConcurrency := 0
	totalSuccess := 0
	currentRow := 2 // 从表头后的行开始（第三行）

	// 环境分组跟踪器：记录每个环境的起始行和结束行
	envRanges := make(map[string][]int) // env -> [startRow, endRow]
	envOrder := make([]string, 0)       // 保持环境顺序

	// 获取按环境分组的模型
	for env := range groupedData {
		// 记录环境顺序
		envOrder = append(envOrder, env)
	}
	// 按环境排序
	sort.Strings(envOrder)

	// 创建居中样式（用于数字单元格）
	centerStyle, _ := f.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
		},
		Border: []excelize.Border{
			{Type: "top", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
			{Type: "left", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
		},
	})

	// 创建文本居中样式（用于文本单元格）
	textCenterStyle, _ := f.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
		},
		Border: []excelize.Border{
			{Type: "top", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
			{Type: "left", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
		},
	})

	for _, env := range envOrder {
		models := groupedData[env]
		// 记录环境起始行
		startRow := currentRow + 1

		// 对模型进行排序
		sortedModels := make([]string, 0, len(models))
		for model := range models {
			sortedModels = append(sortedModels, model)
		}
		sort.Strings(sortedModels)

		for _, model := range sortedModels {
			group := models[model]
			currentRow++

			num := 0
			if _, exist := dataMap[strings.ToLower(model)]; exist {
				num = dataMap[strings.ToLower(model)]
			}

			f.SetCellValue(sheetName, fmt.Sprintf("A%d", currentRow), env)
			f.SetCellValue(sheetName, fmt.Sprintf("B%d", currentRow), model)
			f.SetCellValue(sheetName, fmt.Sprintf("C%d", currentRow), num)
			f.SetCellValue(sheetName, fmt.Sprintf("D%d", currentRow), group.Concurrency)
			f.SetCellValue(sheetName, fmt.Sprintf("E%d", currentRow), group.Success)

			// 为所有单元格设置边框和居中
			f.SetCellStyle(sheetName, fmt.Sprintf("A%d", currentRow), fmt.Sprintf("E%d", currentRow), textCenterStyle)

			// 为数字单元格设置居中（覆盖文本居中样式）
			f.SetCellStyle(sheetName, fmt.Sprintf("C%d", currentRow), fmt.Sprintf("E%d", currentRow), centerStyle)

			// 累加总计
			totalConcurrency += group.Concurrency
			totalSuccess += group.Success
		}

		// 记录环境结束行
		endRow := currentRow
		envRanges[env] = []int{startRow, endRow}
	}

	// 合并单元格并设置样式
	mergeStyle, _ := f.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{
			Vertical:   "center",
			Horizontal: "center",
		},
		Border: []excelize.Border{
			{Type: "top", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
			{Type: "left", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
		},
	})

	for _, rangeInfo := range envRanges {
		startRow, endRow := rangeInfo[0], rangeInfo[1]

		// 只有多行时才需要合并
		if startRow < endRow {
			startCell := fmt.Sprintf("A%d", startRow)
			endCell := fmt.Sprintf("A%d", endRow)

			// 执行合并
			f.MergeCell(sheetName, startCell, endCell)

			// 设置合并后单元格的样式
			f.SetCellStyle(sheetName, startCell, endCell, mergeStyle)
		}
	}

	// 7. 添加总计行
	totalRow := currentRow + 1
	f.SetCellValue(sheetName, fmt.Sprintf("A%d", totalRow), "总计")
	f.MergeCell(sheetName, fmt.Sprintf("A%d", totalRow), fmt.Sprintf("C%d", totalRow)) // 合并总计行前三列
	f.SetCellValue(sheetName, fmt.Sprintf("D%d", totalRow), totalConcurrency)
	f.SetCellValue(sheetName, fmt.Sprintf("E%d", totalRow), totalSuccess)

	// 设置总计行样式（添加边框）
	totalStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#C1D5F8"}, Pattern: 1},
		Border: []excelize.Border{
			{Type: "top", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
			{Type: "left", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
		},
	})
	f.SetCellStyle(sheetName, fmt.Sprintf("A%d", totalRow), fmt.Sprintf("E%d", totalRow), totalStyle)

	// 8. 设置条件格式（根据成功调用次数着色）
	if currentRow > 2 {
		successRange := fmt.Sprintf("E3:E%d", currentRow) // 从第三行开始
		_ = f.SetConditionalFormat(sheetName, successRange, []excelize.ConditionalFormatOptions{
			{
				Type:     "dataBar",
				BarColor: "#5A8AC6",
				MinType:  "num",
				MinValue: "0",
				MaxType:  "num",
			},
		})
	}

	// 添加时间戳
	timeStr := util.GetTimeMinite()
	fileName := "大模型调用情况表" + timeStr + ".xlsx"
	filePath := fmt.Sprintf("./opt/%s", fileName)

	// 保存文件
	if err := f.SaveAs(filePath); err != nil {
		log.Printf("保存文件失败: %v", err)
		return ""
	}

	return fileName
}
