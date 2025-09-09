package excel

import (
	"fmt"
	"github.com/xuri/excelize/v2"
	"log"
	"monitor/config"
	"monitor/util"
	"os"
	"sort"
	"strings"
)

// 添加格式化函数
//func FormatNumberWithCommas(n int) string {
//	s := strconv.Itoa(n)
//	length := len(s)
//	if length <= 3 {
//		return s
//	}
//	result := ""
//	for i := length - 1; i >= 0; i-- {
//		result = string(s[i]) + result
//		if (length-i)%3 == 0 && i != 0 {
//			result = "," + result
//		}
//	}
//	return result
//}

// ServiceRecord 定义服务调用记录结构
type ServiceRecord struct {
	Environment       string `json:"environment"`       //环境
	SerialNumber      int    `json:"serialNumber"`      //序号
	Scene             string `json:"scene"`             //场景名称
	AppMode           string `json:"appMode"`           //应用模式
	Department        string `json:"department"`        //开发部门
	CallMethod        string `json:"callMethod"`        //调用方式
	ResponsiblePerson string `json:"responsiblePerson"` //负责人
	Model             string `json:"model"`             // 调用模型
	Concurrency       int    `json:"concurrency"`       //申请并发
	CallVolume        int    `json:"callVolume"`        //本期调用
	CallHistory       int    `json:"callHistory"`       //累计调用
	Team              string `json:"team"`
}

type LargeInvokingexcel struct {
	StartTime string
	EndTime   string
}

func NewLargeInvokingexcel(from, to int64) *LargeInvokingexcel {
	// 处理日期格式
	dateLayout := "2006-01-02 15:04:05"
	// 转换开始时间
	startTime := formatTime(from, dateLayout)

	// 转换结束时间
	endTime := formatTime(to, dateLayout)

	return &LargeInvokingexcel{
		StartTime: startTime,
		EndTime:   endTime,
	}
}

// 智能平台大模型服务调用情况表
func (l *LargeInvokingexcel) GenerateLedgerExcel(newData []ServiceRecord) string {
	log.Println("进入到保存文件")
	// 创建新的Excel文件
	newData = SortServiceRecords(newData)
	f := excelize.NewFile()
	sheet := "服务调用情况"
	f.SetSheetName("Sheet1", sheet)

	// 设置主标题（合并A1:J1）
	mainHeader := fmt.Sprintf("%s~%s智能平台大模型服务调用情况表", l.StartTime, l.EndTime)
	f.SetCellValue(sheet, "A1", mainHeader)
	if err := f.MergeCell(sheet, "A1", "M1"); err != nil {
		fmt.Println("合并标题单元格失败:", err)
		os.Exit(1)
	}

	headerStyle := l.createHeaderStyle(f)
	f.SetCellStyle(sheet, "A1", "A1", headerStyle)
	// 设置表头行
	headers := []string{
		"环境", "序号", "场景（不合并）", "场景", "开发部门", "牵头团队", "场景负责人", // 新增"场景（不合并）"列
		"所属应用模式", "调用方式", "调用模型", "申请并发(路)", "本期调用量(笔)", "累计调用量(笔)",
	}

	// 写入表头
	for col, header := range headers {
		cell := fmt.Sprintf("%c%d", 'A'+col, 2)
		f.SetCellValue(sheet, cell, header)
	}
	f.SetCellStyle(sheet, "A2", "M2", headerStyle) // 修复：设置为L2
	// 设置数据样式
	dataStyle, err := f.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
		},
		Border: []excelize.Border{
			{Type: "left", Color: "000000", Style: 1},
			{Type: "top", Color: "000000", Style: 1},
			{Type: "bottom", Color: "000000", Style: 1},
			{Type: "right", Color: "000000", Style: 1},
		},
	})
	if err != nil {
		fmt.Println("创建数据样式失败:", err)
		os.Exit(1)
	}

	// 场景分组信息
	type sceneGroup struct {
		name  string
		start int // 起始行号（从1开始）
		end   int // 结束行号（从1开始）
	}

	// 存储所有场景分组
	var sceneGroups []sceneGroup
	currentScene := ""
	sceneStart := 0

	// 环境分组信息
	type envGroup struct {
		name  string
		start int
		end   int
	}

	// 存储所有环境分组
	var envGroups []envGroup
	currentEnv := ""
	envStart := 0

	serialNum := 0
	// 写入数据行
	totalConcurr := 0
	totalCallVolume := 0
	totalAllCallVolume := 0
	transfer := config.GetTransfer()
	log.Println("============================transfer", transfer)
	for rowIndex, record := range newData {
		rowNum := rowIndex + 3 // 数据从第3行开始

		// 环境分组逻辑
		if record.Environment != currentEnv {
			// 上一个环境组结束
			if currentEnv != "" && envStart > 0 {
				envGroups = append(envGroups, envGroup{
					name:  currentEnv,
					start: envStart,
					end:   rowNum - 1,
				})
			}
			// 开始新的环境组
			currentEnv = record.Environment
			envStart = rowNum
		}

		// 场景分组逻辑
		if record.Scene != currentScene {
			serialNum += 1
			// 上一个场景组结束
			if currentScene != "" && sceneStart > 0 {
				sceneGroups = append(sceneGroups, sceneGroup{
					name:  currentScene,
					start: sceneStart,
					end:   rowNum - 1,
				})
			}
			// 开始新的场景组
			currentScene = record.Scene
			sceneStart = rowNum
		}
		totalConcurr += record.Concurrency
		totalCallVolume += record.CallVolume
		allvolumne := record.CallHistory + record.CallVolume
		totalAllCallVolume += allvolumne

		// 写入行数据 - 所有数字字段格式化为带逗号的字符串
		f.SetCellValue(sheet, fmt.Sprintf("A%d", rowNum), record.Environment)
		f.SetCellValue(sheet, fmt.Sprintf("B%d", rowNum), serialNum)
		f.SetCellValue(sheet, fmt.Sprintf("C%d", rowNum), record.Scene)
		f.SetCellValue(sheet, fmt.Sprintf("D%d", rowNum), record.Scene)
		f.SetCellValue(sheet, fmt.Sprintf("E%d", rowNum), record.Department)
		f.SetCellValue(sheet, fmt.Sprintf("F%d", rowNum), record.Team)
		f.SetCellValue(sheet, fmt.Sprintf("G%d", rowNum), record.ResponsiblePerson)
		if _, exist := transfer[strings.ToLower(record.AppMode)]; exist {
			f.SetCellValue(sheet, fmt.Sprintf("H%d", rowNum), transfer[strings.ToLower(record.AppMode)])
		} else {
			f.SetCellValue(sheet, fmt.Sprintf("H%d", rowNum), record.AppMode)
		}

		if _, exist := transfer[strings.ToLower(record.CallMethod)]; exist {
			f.SetCellValue(sheet, fmt.Sprintf("I%d", rowNum), transfer[strings.ToLower(record.CallMethod)])
		} else {
			f.SetCellValue(sheet, fmt.Sprintf("I%d", rowNum), record.CallMethod)
		}
		f.SetCellValue(sheet, fmt.Sprintf("J%d", rowNum), record.Model)
		f.SetCellValue(sheet, fmt.Sprintf("K%d", rowNum), FormatNumberWithCommas(record.Concurrency)) // 格式化并发数
		f.SetCellValue(sheet, fmt.Sprintf("L%d", rowNum), FormatNumberWithCommas(record.CallVolume))  // 格式化调用量
		f.SetCellValue(sheet, fmt.Sprintf("M%d", rowNum), FormatNumberWithCommas(record.CallHistory)) // 格式化历史调用量

		// 应用数据样式 - 修复：设置为L列
		f.SetCellStyle(sheet, fmt.Sprintf("A%d", rowNum), fmt.Sprintf("M%d", rowNum), dataStyle)
	}

	// 添加最后一个环境组
	if currentEnv != "" && envStart > 0 {
		envGroups = append(envGroups, envGroup{
			name:  currentEnv,
			start: envStart,
			end:   len(newData) + 2,
		})
	}

	// 添加最后一个场景组
	if currentScene != "" && sceneStart > 0 {
		sceneGroups = append(sceneGroups, sceneGroup{
			name:  currentScene,
			start: sceneStart,
			end:   len(newData) + 2,
		})
	}

	// 合并环境单元格（根据环境分组）
	for _, group := range envGroups {
		// 只有当组内有多行时才需要合并
		if group.start < group.end {
			startCell := fmt.Sprintf("A%d", group.start)
			endCell := fmt.Sprintf("A%d", group.end)
			if err := f.MergeCell(sheet, startCell, endCell); err != nil {
				fmt.Printf("合并环境单元格 %s:%s 失败: %v\n", startCell, endCell, err)
			}
		}
	}

	// 合并场景单元格（根据场景分组）
	for _, group := range sceneGroups {
		// 只有当组内有多行时才需要合并
		if group.start < group.end {
			// 合并场景列
			startCell := fmt.Sprintf("D%d", group.start)
			endCell := fmt.Sprintf("D%d", group.end)
			if err := f.MergeCell(sheet, startCell, endCell); err != nil {
				fmt.Printf("合并场景单元格 %s:%s 失败: %v\n", startCell, endCell, err)
			}

			// 合并开发部门列
			startCell = fmt.Sprintf("E%d", group.start)
			endCell = fmt.Sprintf("E%d", group.end)
			if err := f.MergeCell(sheet, startCell, endCell); err != nil {
				fmt.Printf("合并开发部门单元格 %s:%s 失败: %v\n", startCell, endCell, err)
			}

			// 合并中心列
			startCell = fmt.Sprintf("F%d", group.start)
			endCell = fmt.Sprintf("F%d", group.end)
			if err := f.MergeCell(sheet, startCell, endCell); err != nil {
				fmt.Printf("合并中心单元格 %s:%s 失败: %v\n", startCell, endCell, err)
			}

			// 合并负责人列
			startCell = fmt.Sprintf("G%d", group.start)
			endCell = fmt.Sprintf("G%d", group.end)
			if err := f.MergeCell(sheet, startCell, endCell); err != nil {
				fmt.Printf("合并负责人单元格 %s:%s 失败: %v\n", startCell, endCell, err)
			}

			// 合并调用频度列
			startCell = fmt.Sprintf("H%d", group.start)
			endCell = fmt.Sprintf("H%d", group.end)
			if err := f.MergeCell(sheet, startCell, endCell); err != nil {
				fmt.Printf("合并调用频度单元格 %s:%s 失败: %v\n", startCell, endCell, err)
			}

			// 合并序号列
			startCell = fmt.Sprintf("B%d", group.start)
			endCell = fmt.Sprintf("B%d", group.end)
			if err := f.MergeCell(sheet, startCell, endCell); err != nil {
				fmt.Printf("合并调用频度单元格 %s:%s 失败: %v\n", startCell, endCell, err)
			}
		}
	}
	// 设置总计行样式（浅蓝色背景，加粗，居中）
	totalStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"#C1D5F8"},
			Pattern: 1,
		},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
		},
		Border: getBorderStyle(),
	})

	// 总计行
	totalRow := len(newData) + 3
	f.SetCellValue(sheet, fmt.Sprintf("A%d", totalRow), "总计")
	startCell := fmt.Sprintf("A%d", totalRow)
	endCell := fmt.Sprintf("J%d", totalRow)
	f.MergeCell(sheet, startCell, endCell)

	// 计算三列的总和值 - 格式化合计值
	f.SetCellValue(sheet, fmt.Sprintf("K%d", totalRow), FormatNumberWithCommas(totalConcurr))
	f.SetCellValue(sheet, fmt.Sprintf("L%d", totalRow), FormatNumberWithCommas(totalCallVolume))
	f.SetCellValue(sheet, fmt.Sprintf("M%d", totalRow), FormatNumberWithCommas(totalAllCallVolume))

	// 设置总计行样式
	f.SetCellStyle(sheet, fmt.Sprintf("A%d", totalRow), fmt.Sprintf("M%d", totalRow), totalStyle)

	// 设置列宽（根据实际情况调整）
	f.SetColWidth(sheet, "A", "A", 10) // 环境
	f.SetColWidth(sheet, "B", "B", 6)  // 序号
	f.SetColWidth(sheet, "C", "C", 35) // 场景
	f.SetColWidth(sheet, "D", "D", 15) // 开发部门
	f.SetColWidth(sheet, "E", "E", 20) // 中心
	f.SetColWidth(sheet, "F", "F", 20) // 负责人
	f.SetColWidth(sheet, "G", "G", 10) // 调用频度
	f.SetColWidth(sheet, "H", "H", 30) // 调用模型
	f.SetColWidth(sheet, "I", "I", 15) // 申请并发(页)
	f.SetColWidth(sheet, "J", "J", 15) // 本期调用量
	f.SetColWidth(sheet, "K", "K", 15)
	f.SetColWidth(sheet, "L", "L", 15)
	f.SetColWidth(sheet, "M", "M", 15)

	// 保存文件
	timeStr := util.GetTimeMinite()
	fileName := "智能平台大模型服务调用情况表" + timeStr + ".xlsx"
	filePath := fmt.Sprintf("./opt/%s", fileName)
	log.Println("保存文件")
	if err := f.SaveAs(filePath); err != nil {
		log.Println(err)
		return ""
	}
	return fileName
}

func (l *LargeInvokingexcel) createHeaderStyle(f *excelize.File) int {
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

func SortServiceRecords(records []ServiceRecord) []ServiceRecord {
	// 定义环境优先级映射
	envPriority := map[string]int{
		"生产环境": 1,
		"测试环境": 2,
		"开发环境": 3,
	}

	// 使用稳定排序保持同环境同场景内的原始顺序
	sort.SliceStable(records, func(i, j int) bool {
		// 先按环境优先级排序
		if envPriority[records[i].Environment] != envPriority[records[j].Environment] {
			return envPriority[records[i].Environment] < envPriority[records[j].Environment]
		}

		// 相同环境下按场景名称排序
		if records[i].Scene != records[j].Scene {
			return records[i].Scene < records[j].Scene
		}

		// 相同环境相同场景下按序号排序
		return records[i].SerialNumber < records[j].SerialNumber
	})

	return records
}
