package excel

import (
	"fmt"
	"github.com/xuri/excelize/v2"
	"log"
	"monitor/util"
	"sort"
	"strconv"
	"time"
)

// ExcelColumn 定义Excel表格列

// 表格列配置

type HighLevel struct {
	StartTime string
	EndTime   string
	DataMap   map[string]int
}

func NewHighLevel(from, to int64) *HighLevel {
	// 处理日期格式
	dateLayout := "2006-01-02 15:04:05"
	// 转换开始时间
	startTime := formatTime(from, dateLayout)

	// 转换结束时间
	endTime := formatTime(to, dateLayout)
	dataMap := make(map[string]int)
	return &HighLevel{
		StartTime: startTime,
		EndTime:   endTime,
		DataMap:   dataMap,
	}
}

// formatTime 将毫秒时间戳转换为格式化字符串
func formatTime(millis int64, layout string) string {
	if millis == 0 {
		return ""
	}

	sec := millis / 1000
	nsec := (millis % 1000) * 1000000
	t := time.Unix(sec, nsec)
	return t.Format(layout)
}

func calculateComputeP(rows []DataRow) []DataRow {
	// 1. 按环境分组计算算力总和
	sumByEnv := make(map[string]float64)
	for _, row := range rows {
		// 正确：使用ComputeP字段进行累加
		sumByEnv[row.Env] += row.UsedCompute
	}

	// 2. 更新每个数据行的 ComputeP
	for i := range rows {
		// 正确：将环境总和赋值给每个行的ComputeP
		rows[i].ComputeP = sumByEnv[rows[i].Env]
	}

	return rows
}

type ExcelColumn struct {
	Name  string
	Merge bool
}

var columns = []ExcelColumn{
	{"环境", true},
	{"算力(P)", true}, // 算力列也需要合并
	{"型号", true},
	{"服务器数(台)", false},
	{"卡数(张)", false},
	{"算力(P)", false},
	{"模型", false},
	{"使用算力（P）", false},
	{"使用卡数（张）", false},
	{"预估可支持并发数（路", false},
	{"备注", false},
}

// DataRow 定义数据行结构
type DataRow struct {
	Env            string  `json:"env"`            //环境
	ComputeP       float64 `json:"computeP"`       //算力列
	Model          string  `json:"model"`          //显卡型号
	ServerNum      int     `json:"serverNum"`      //服务器数量
	CardNum        int     `json:"cardNum"`        //显卡张数
	GPUModelPvalue float64 `json:"gpuModelPvalue"` //显卡算力总和
	ModelUsed      string  `json:"modelUsed"`      //模型名称
	UsedCompute    float64 `json:"usedCompute"`    //使用算力
	UsedCard       int     `json:"usedCard"`       //使用卡数
	Remarks        string  `json:"remarks"`        //备注
	CallModelName  string  `json:"callModelName"`  //模型描述
	SupportNumber  int     `json:"supportNumber"`  // 显卡支持并发数
}

func (h *HighLevel) GenerateLedger(datas []DataRow) string {
	dataMap := make(map[string]int)
	newData := calculateComputeP(datas)
	newData = SortByProductionEnv(newData)
	f := excelize.NewFile()
	sheetName := "算力分布"
	index, err := f.NewSheet(sheetName)
	if err != nil {
		log.Fatal(err)
	}
	f.SetActiveSheet(index)
	h.writeHeader(f, sheetName)

	// 环境分组信息
	type envGroup struct {
		name  string
		start int
		end   int
	}

	// 型号分组信息
	type modelGroup struct {
		name  string
		env   string // 添加环境字段，确保型号分组在相同环境下
		start int
		end   int
	}

	// 存储所有环境分组
	var envGroups []envGroup
	currentEnv := ""
	envStart := 0

	// 存储所有型号分组
	var modelGroups []modelGroup
	currentModel := ""
	currentModelEnv := "" // 跟踪当前型号所在的环境
	modelStart := 0

	// 写入数据行
	for rowIndex, row := range newData {
		rowNum := rowIndex + 3 // 数据从第3行开始

		// 环境分组逻辑
		if row.Env != currentEnv {
			// 上一个环境组结束
			if currentEnv != "" && envStart > 0 {
				envGroups = append(envGroups, envGroup{
					name:  currentEnv,
					start: envStart,
					end:   rowNum - 1,
				})
			}
			// 开始新的环境组
			currentEnv = row.Env
			envStart = rowNum

			// 环境变化时重置型号分组
			currentModel = ""
			currentModelEnv = ""
			modelStart = 0
		}

		// 型号分组逻辑（只在相同环境内分组）
		if row.Model != currentModel || row.Env != currentModelEnv {
			// 上一个型号组结束
			if currentModel != "" && modelStart > 0 {
				modelGroups = append(modelGroups, modelGroup{
					name:  currentModel,
					env:   currentModelEnv,
					start: modelStart,
					end:   rowNum - 1,
				})
			}
			// 开始新的型号组
			currentModel = row.Model
			currentModelEnv = row.Env
			modelStart = rowNum
		}
		// 写入行数据
		dataMap[row.ModelUsed] = row.SupportNumber * row.UsedCard
		h.writeDataRow(f, sheetName, rowNum, row)
	}

	h.DataMap = dataMap
	log.Println("函数内====================================", dataMap)
	// 添加最后一个环境组
	if currentEnv != "" && envStart > 0 {
		envGroups = append(envGroups, envGroup{
			name:  currentEnv,
			start: envStart,
			end:   len(newData) + 2,
		})
	}

	// 添加最后一个型号组
	if currentModel != "" && modelStart > 0 {
		modelGroups = append(modelGroups, modelGroup{
			name:  currentModel,
			env:   currentModelEnv,
			start: modelStart,
			end:   len(newData) + 2,
		})
	}

	// 合并环境单元格（根据环境分组）
	for _, group := range envGroups {
		// 合并环境列（A列）
		startCell := fmt.Sprintf("A%d", group.start)
		endCell := fmt.Sprintf("A%d", group.end)
		if err := f.MergeCell(sheetName, startCell, endCell); err != nil {
			fmt.Printf("合并环境单元格 %s:%s 失败: %v\n", startCell, endCell, err)
		}

		// 合并算力列（B列） - 按照环境合并
		startCell = fmt.Sprintf("B%d", group.start)
		endCell = fmt.Sprintf("B%d", group.end)
		if err := f.MergeCell(sheetName, startCell, endCell); err != nil {
			fmt.Printf("合并算力单元格 %s:%s 失败: %v\n", startCell, endCell, err)
		}
	}

	// 合并型号单元格（根据型号分组）
	for _, group := range modelGroups {
		// 合并型号列（C列）
		startCell := fmt.Sprintf("C%d", group.start)
		endCell := fmt.Sprintf("C%d", group.end)
		if err := f.MergeCell(sheetName, startCell, endCell); err != nil {
			fmt.Printf("合并型号单元格 %s:%s 失败: %v\n", startCell, endCell, err)
		}

		ServerNumstartCell := fmt.Sprintf("D%d", group.start)
		ServerNumendCell := fmt.Sprintf("D%d", group.end)
		if err := f.MergeCell(sheetName, ServerNumstartCell, ServerNumendCell); err != nil {
			fmt.Printf("合并型号单元格 %s:%s 失败: %v\n", ServerNumstartCell, ServerNumendCell, err)
		}

		CardsNumstartCell := fmt.Sprintf("E%d", group.start)
		CardsNumendCell := fmt.Sprintf("E%d", group.end)
		if err := f.MergeCell(sheetName, CardsNumstartCell, CardsNumendCell); err != nil {
			fmt.Printf("合并型号单元格 %s:%s 失败: %v\n", CardsNumstartCell, CardsNumendCell, err)
		}

		ComputingstartCell := fmt.Sprintf("F%d", group.start)
		ComputingendCell := fmt.Sprintf("F%d", group.end)
		if err := f.MergeCell(sheetName, ComputingstartCell, ComputingendCell); err != nil {
			fmt.Printf("合并型号单元格 %s:%s 失败: %v\n", ComputingstartCell, ComputingendCell, err)
		}

	}

	// 5. 将 Excel 内容写入缓冲区
	timeStr := util.GetTimeMinite()
	fileName := "算力精确分布表" + timeStr + ".xlsx"
	fmt.Println("Excel文件生成成功: 新算力精确分布表.xlsx")
	filePath := fmt.Sprintf("./opt/%s", fileName)
	if err := f.SaveAs(filePath); err != nil {
		log.Fatal(err)
		return ""
	}
	return fileName
}

func (h *HighLevel) writeHeader(f *excelize.File, sheet string) {
	// 第一行表头
	header := fmt.Sprintf("%s~%s算力分布情况", h.StartTime, h.EndTime)
	f.SetCellValue(sheet, "A1", header)
	f.MergeCell(sheet, "A1", "K1")
	styleHeader1, _ := f.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Font:      &excelize.Font{Bold: true, Size: 14},
	})
	f.SetCellStyle(sheet, "A1", "K1", styleHeader1)

	headerStyle := h.createHeaderStyle(f)
	f.SetCellStyle(sheet, "A1", "K1", headerStyle)

	// 第二行表头
	colNames := []string{"环境", "算力(P)", "型号", "服务器数(台)", "卡数(张)", "算力(P)", "模型", "使用算力（P）", "使用卡数（张）", "预估可支持并发数（路）", "备注"}
	for colIdx, name := range colNames {
		col := string(rune('A'+colIdx)) + "2"
		f.SetCellValue(sheet, col, name)
	}

	styleHeader2, _ := f.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{Horizontal: "center"},
		Font:      &excelize.Font{Bold: true},
	})
	f.SetCellStyle(sheet, "A2", "K2", styleHeader2)
	f.SetCellStyle(sheet, "A2", "K2", headerStyle)
}

func (h *HighLevel) writeDataRow(f *excelize.File, sheet string, rowNum int, data DataRow) {
	rowStr := strconv.Itoa(rowNum)
	values := []interface{}{
		data.Env,
		data.ComputeP,
		data.Model,
		data.ServerNum,
		data.CardNum,
		data.GPUModelPvalue,
		data.ModelUsed,
		data.UsedCompute,
		data.UsedCard,
		data.SupportNumber * data.UsedCard,
		data.Remarks,
	}

	style, _ := f.NewStyle(&excelize.Style{
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
		},
	})

	for colIdx, val := range values {
		cell := string(rune('A'+colIdx)) + rowStr
		f.SetCellValue(sheet, cell, val)
		f.SetCellStyle(sheet, cell, cell, style)
	}
}

func (h *HighLevel) mergeCells(f *excelize.File, sheet string, data []DataRow) {
	if len(data) == 0 {
		return
	}

	// 环境列合并
	currentEnv := data[0].Env
	envStartRow := 3
	for i := 1; i <= len(data); i++ {
		if i == len(data) || data[i].Env != currentEnv {
			endRow := i + 2
			if envStartRow < endRow-1 {
				f.MergeCell(sheet, "A"+strconv.Itoa(envStartRow), "A"+strconv.Itoa(endRow-1))
			}
			if i < len(data) {
				currentEnv = data[i].Env
				envStartRow = endRow
			}
		}
	}

	// 算力列和型号列合并（按型号分组）
	currentModel := data[0].Model
	modelStartRow := 3
	computeStartRow := 3 // 算力列与型号列同步合并

	for i := 1; i <= len(data); i++ {
		// 环境发生变化时重置
		if i < len(data) && data[i].Env != data[i-1].Env {
			// 处理前一个环境的最后一组型号
			if modelStartRow < i+2-1 {
				f.MergeCell(sheet, "C"+strconv.Itoa(modelStartRow), "C"+strconv.Itoa(i+2-1))
				f.MergeCell(sheet, "B"+strconv.Itoa(computeStartRow), "B"+strconv.Itoa(i+2-1))
			}

			// 重新开始新的环境
			currentModel = data[i].Model
			modelStartRow = i + 2
			computeStartRow = i + 2
			continue
		}

		if i == len(data) || data[i].Model != currentModel { //3,4    6,6
			endRow := i + 2
			// 合并型号列

			fmt.Println(modelStartRow)
			fmt.Println(endRow)

			f.MergeCell(sheet, "C"+strconv.Itoa(modelStartRow), "C"+strconv.Itoa(endRow))
			// 合并算力列
			f.MergeCell(sheet, "B"+strconv.Itoa(computeStartRow), "B"+strconv.Itoa(endRow))

			modelStartRow = endRow
			computeStartRow = endRow

			if i < len(data) {
				currentModel = data[i].Model

			}
		}
	}
}

func (h *HighLevel) createHeaderStyle(f *excelize.File) int {
	style, _ := f.NewStyle(&excelize.Style{
		Fill: excelize.Fill{Type: "pattern", Color: []string{"#4472C4"}, Pattern: 1},
		Font: &excelize.Font{Bold: true, Color: "#FFFFFF"},
		Border: []excelize.Border{
			{Type: "left", Color: "#000000", Style: 1}, {Type: "top", Color: "#000000", Style: 1},
			{Type: "bottom", Color: "#000000", Style: 1}, {Type: "right", Color: "#000000", Style: 1},
		},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	return style
}

func SortByProductionEnv(data []DataRow) []DataRow {
	// 定义环境优先级映射
	envPriority := map[string]int{
		"生产环境": 1,
		"测试环境": 2,
		"开发环境": 3,
	}

	// 使用稳定排序进行多级排序
	sort.SliceStable(data, func(i, j int) bool {
		// 第一级：按环境优先级排序
		prioI := envPriority[data[i].Env]
		prioJ := envPriority[data[j].Env]

		if prioI != prioJ {
			return prioI < prioJ
		}

		// 第二级：环境相同时按 Model 排序
		return data[i].Model < data[j].Model
	})

	return data
}
