package excel

import (
	"fmt"
	"log"
	"monitor/util"
	"sort"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

type Record struct {
	Environment           string `json:"environment"`           //环境
	Model                 string `json:"model"`                 //模型名称
	Scene                 string `json:"scene"`                 //场景名称
	Department            string `json:"department"`            //需求部门
	ResponsiblePerson     string `json:"responsiblePerson"`     //负责人
	Concurrency           int    `json:"concurrency"`           //申请并发
	CallVolume            int    `json:"callVolume"`            //成功调用次数
	InvokingLastWeek      int64  `json:"invokingLastWeek"`      //上周调用次数
	InvokingHistory       int64  `json:"invokingHistory"`       //历史调用次数
	InvokingChange        int64  `json:"invokingChange"`        //调用次数变动
	InvokingUntilThisWeek int64  `json:"invokingUntilThisWeek"` //截止本周调用量
	EstimateInvoking      int64  `json:"estimateInvoking"`      //预估支撑并发数
	Team                  string `json:"team"`                  //牵头团队
	Remarks               string `json:"remarks"`               //备注
}

type ServiceLedgerDetail struct {
	StartTime string
	EndTime   string
}

func NewServiceLedgerDetail(from, to int64) *ServiceLedgerDetail {
	// 处理日期格式
	dateLayout := "2006-01-02 15:04:05"

	// 转换开始时间
	startTime := formatTime(from, dateLayout)

	// 转换结束时间
	endTime := formatTime(to, dateLayout)

	return &ServiceLedgerDetail{
		StartTime: startTime,
		EndTime:   endTime,
	}
}

func FormatNumberWithCommas(n int) string {
	s := strconv.FormatInt(int64(n), 10)
	length := len(s)
	if length <= 3 {
		return s
	}
	result := ""
	for i := length - 1; i >= 0; i-- {
		result = string(s[i]) + result
		if (length-i)%3 == 0 && i != 0 {
			result = "," + result
		}
	}
	return result
}

func FormatNumberWithCommasInt64(n int64) string {
	s := strconv.FormatInt(n, 10)
	length := len(s)
	if length <= 3 {
		return s
	}
	result := ""
	for i := length - 1; i >= 0; i-- {
		result = string(s[i]) + result
		if (length-i)%3 == 0 && i != 0 {
			result = "," + result
		}
	}
	return result
}

func SortRecordsByEnvironment(records []Record) []Record {
	// 定义环境优先级映射
	envPriority := map[string]int{
		"生产环境": 1,
		"测试环境": 2,
		"开发环境": 3,
	}

	// 使用稳定排序保持同环境内的原始顺序
	sort.SliceStable(records, func(i, j int) bool {
		envI := records[i].Environment
		envJ := records[j].Environment

		// 获取环境优先级
		priorityI := envPriority[envI]
		priorityJ := envPriority[envJ]

		// 如果环境中没有定义，则排在最后
		if priorityI == 0 {
			priorityI = 999
		}
		if priorityJ == 0 {
			priorityJ = 999
		}

		// 如果环境不同，按环境优先级排序
		if priorityI != priorityJ {
			return priorityI < priorityJ
		}

		// 环境相同，按模型名称排序
		return records[i].Model < records[j].Model
	})

	return records
}

// 第四张表
// 定义分组结构体
type envGroup struct {
	name  string
	start int // 起始行号（从1开始）
	end   int // 结束行号（从1开始）
}

type modelGroup struct {
	env   string
	name  string
	start int
	end   int
}

func (s *ServiceLedgerDetail) GenerateServiceLedger(data []Record, dataMap map[string]int) string {
	// 创建新的Excel文件
	data = SortRecordsByEnvironment(data)
	f := excelize.NewFile()
	sheetName := "服务调用情况"
	index, err := f.NewSheet(sheetName)
	if err != nil {
		log.Println(err)
		return ""
	}
	f.SetActiveSheet(index)

	// ================= 1. 添加主标题 =================
	mainTitle := fmt.Sprintf("%s~%s智能平台服务调用情况表", s.StartTime, s.EndTime)
	f.MergeCell(sheetName, "A1", "N1")
	f.SetCellValue(sheetName, "A1", mainTitle)
	mainTitleStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Color: "#FFFFFF"},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"#4472C4"}, Pattern: 1},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
		},
		Border: getBorderStyle(),
	})
	f.SetCellStyle(sheetName, "A1", "N1", mainTitleStyle)

	// ================= 2. 添加表头 =================
	rowOffset := 1
	headers := []string{"环境", "模型", "预估支撑并发数", "应用场景", "开发部门", "牵头团队", "场景负责人", "场景申请并发数", "本期成功调用量(笔)", "截止本周调用总量(笔)", "上周调用量", "历史调用量(笔)", "调用变化量", "备注"}
	for col, header := range headers {
		f.SetCellValue(sheetName, s.getCell(col, 1+rowOffset), header)
	}

	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold:  true,
			Color: "FFFFFF",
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
		Border: getBorderStyle(),
	})
	f.SetCellStyle(sheetName, s.getCell(0, 1+rowOffset), s.getCell(len(headers)-1, 1+rowOffset), headerStyle)

	// ================= 3. 处理数据行 =================
	var envGroups []envGroup     // 存储环境分组信息
	var modelGroups []modelGroup // 存储模型分组信息

	// 当前行号（表头之后开始）
	currentRow := 2

	dataStyle, _ := f.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
		},
		Border: getBorderStyle(),
	})

	// 定义环境顺序
	envOrder := []string{"生产环境", "测试环境", "开发环境"}

	// 遍历环境顺序
	for _, env := range envOrder {
		// 记录当前环境的起始行
		envStart := currentRow + 1
		envEnd := envStart

		// 获取当前环境的所有记录
		var envRecords []Record
		for _, record := range data {
			if record.Environment == env {
				envRecords = append(envRecords, record)
			}
		}

		// 对当前环境的记录按模型排序
		sort.Slice(envRecords, func(i, j int) bool {
			return envRecords[i].Model < envRecords[j].Model
		})

		// 按模型分组
		currentModel := ""
		modelStart := 1

		for _, record := range envRecords {
			// 检查模型是否变化
			if record.Model != currentModel {
				// 记录前一个模型的结束行（包括合计行）
				if currentModel != "" {
					modelGroups = append(modelGroups, modelGroup{
						env:   env,
						name:  currentModel,
						start: modelStart,
						end:   currentRow + 1,
					})

					// 添加模型合计行
					currentRow++
					s.addTotalRow(f, sheetName, currentRow, modelStart, currentRow-1)

					// 更新环境结束行
					envEnd = currentRow
				}

				// 开始新模型
				currentModel = record.Model
				modelStart = currentRow + 1
			}
			numStr := "" // 预估支撑并发数
			if num, exist := dataMap[strings.ToLower(record.Model)]; exist {
				numStr = FormatNumberWithCommas(num)
			}
			currentRow++
			f.SetCellValue(sheetName, s.getCell(0, currentRow), record.Environment)
			f.SetCellValue(sheetName, s.getCell(1, currentRow), record.Model)
			f.SetCellValue(sheetName, s.getCell(2, currentRow), numStr) // 字符串
			f.SetCellValue(sheetName, s.getCell(3, currentRow), record.Scene)
			f.SetCellValue(sheetName, s.getCell(4, currentRow), record.Department)
			f.SetCellValue(sheetName, s.getCell(5, currentRow), record.Team)
			f.SetCellValue(sheetName, s.getCell(6, currentRow), record.ResponsiblePerson)
			f.SetCellValue(sheetName, s.getCell(7, currentRow), FormatNumberWithCommas(record.Concurrency))                // 字符串
			f.SetCellValue(sheetName, s.getCell(8, currentRow), FormatNumberWithCommas(record.CallVolume))                 // 字符串
			f.SetCellValue(sheetName, s.getCell(9, currentRow), FormatNumberWithCommasInt64(record.InvokingUntilThisWeek)) // 字符串
			f.SetCellValue(sheetName, s.getCell(10, currentRow), FormatNumberWithCommasInt64(record.InvokingLastWeek))     // 字符串
			f.SetCellValue(sheetName, s.getCell(11, currentRow), FormatNumberWithCommasInt64(record.InvokingHistory))      // 字符串
			f.SetCellValue(sheetName, s.getCell(12, currentRow), FormatNumberWithCommasInt64(record.InvokingChange))       // 字符串
			f.SetCellValue(sheetName, s.getCell(13, currentRow), record.Remarks)

			// 应用数据行样式
			f.SetCellStyle(sheetName, s.getCell(0, currentRow), s.getCell(13, currentRow), dataStyle)

			// 更新环境结束行
			envEnd = currentRow
		}

		// 记录最后一个模型的分组
		if currentModel != "" {
			modelGroups = append(modelGroups, modelGroup{
				env:   env,
				name:  currentModel,
				start: modelStart,
				end:   currentRow + 1,
			})

			// 添加最后一个模型合计行
			currentRow++
			s.addTotalRow(f, sheetName, currentRow, modelStart, currentRow-1)

			// 更新环境结束行
			envEnd = currentRow
		}

		// 记录当前环境的分组
		envGroups = append(envGroups, envGroup{
			name:  env,
			start: envStart,
			end:   envEnd,
		})

	}

	// ================= 4. 合并单元格 =================
	log.Println("开始合并单元格")

	// 合并环境单元格
	for _, group := range envGroups {
		if group.start < group.end {
			startCell := s.getCell(0, group.start)
			endCell := s.getCell(0, group.end)
			if err := f.MergeCell(sheetName, startCell, endCell); err != nil {
				log.Printf("合并环境单元格失败: %s:%s - %v", startCell, endCell, err)
			} else {
				log.Printf("已合并环境: %s, 行: %d-%d", group.name, group.start, group.end)
			}

			// 设置垂直居中样式
			centerStyle, _ := f.NewStyle(&excelize.Style{
				Alignment: &excelize.Alignment{
					Horizontal: "center", // 添加水平居中
					Vertical:   "center",
				},
				Border: getBorderStyle(),
			})
			f.SetCellStyle(sheetName, startCell, endCell, centerStyle)
		}
	}

	// 合并模型单元格
	for _, group := range modelGroups {
		if group.start < group.end {
			// 合并模型名称列
			startCell := s.getCell(1, group.start)
			endCell := s.getCell(1, group.end)

			if err := f.MergeCell(sheetName, startCell, endCell); err != nil {
				log.Printf("合并模型单元格失败: %s:%s - %v", startCell, endCell, err)
			} else {
				log.Printf("已合并模型: %s, 行: %d-%d", group.name, group.start, group.end)
			}

			// 合并预估支撑并发数列
			startCellEstimate := s.getCell(2, group.start)
			endCellEstimate := s.getCell(2, group.end)

			if err := f.MergeCell(sheetName, startCellEstimate, endCellEstimate); err != nil {
				log.Printf("合并模型单元格失败: %s:%s - %v", startCellEstimate, endCellEstimate, err)
			}

			// 设置垂直居中样式
			centerStyle, _ := f.NewStyle(&excelize.Style{
				Alignment: &excelize.Alignment{
					Horizontal: "center", // 添加水平居中
					Vertical:   "center",
				},
				Border: getBorderStyle(),
			})
			f.SetCellStyle(sheetName, startCell, endCell, centerStyle)
			f.SetCellStyle(sheetName, startCellEstimate, endCellEstimate, centerStyle)
		}
	}

	// ================= 5. 设置列宽 =================
	log.Println("设置列宽")
	for col := 0; col < len(headers); col++ {
		width := 15.0
		if col == 1 || col == 3 { // 模型和场景列更宽
			width = 35.0
		}
		colName, _ := excelize.ColumnNumberToName(col + 1)
		f.SetColWidth(sheetName, colName, colName, width)
	}

	// ================= 6. 保存文件 =================
	log.Println("保存文件")
	timeStr := util.GetTimeMinite()
	fileName := "智能平台服务调用情况表" + timeStr + ".xlsx"
	filePath := fmt.Sprintf("./opt/%s", fileName)

	if err := f.SaveAs(filePath); err != nil {
		log.Println(err)
		return ""
	}
	return fileName
}

func (s *ServiceLedgerDetail) addTotalRow(f *excelize.File, sheetName string, row int, startRow, endRow int) {
	totalConcurrency := 0
	totalSuccess := 0
	totalLastweek := int64(0)
	totalhistory := int64(0)
	totalChange := int64(0)
	totalIUntilTWeek := int64(0)

	for r := startRow; r <= endRow; r++ {
		// 移除逗号后转换为数字
		removeCommas := func(str string) string {
			return strings.ReplaceAll(str, ",", "")
		}

		// 处理并发数
		concurrencyCell := s.getCell(7, r)
		if str, err := f.GetCellValue(sheetName, concurrencyCell); err == nil {
			if i, err := strconv.Atoi(removeCommas(str)); err == nil {
				totalConcurrency += i
			}
		}

		// 处理成功调用次数
		successCell := s.getCell(8, r)
		if str, err := f.GetCellValue(sheetName, successCell); err == nil {
			if i, err := strconv.Atoi(removeCommas(str)); err == nil {
				totalSuccess += i
			}
		}

		// 处理截止本周调用总量
		IUntilTWeekCell := s.getCell(9, r)
		if str, err := f.GetCellValue(sheetName, IUntilTWeekCell); err == nil {
			if i, err := strconv.ParseInt(removeCommas(str), 10, 64); err == nil {
				totalIUntilTWeek += i
			}
		}

		// 处理上周调用量
		LastweekCell := s.getCell(10, r)
		if str, err := f.GetCellValue(sheetName, LastweekCell); err == nil {
			if i, err := strconv.ParseInt(removeCommas(str), 10, 64); err == nil {
				totalLastweek += i
			}
		}

		// 处理历史调用量
		historyCell := s.getCell(11, r)
		if str, err := f.GetCellValue(sheetName, historyCell); err == nil {
			if i, err := strconv.ParseInt(removeCommas(str), 10, 64); err == nil {
				totalhistory += i
			}
		}

		// 处理调用变化量
		changeCell := s.getCell(12, r)
		if str, err := f.GetCellValue(sheetName, changeCell); err == nil {
			if i, err := strconv.ParseInt(removeCommas(str), 10, 64); err == nil {
				totalChange += i
			}
		}
	}

	// 写入"总计"到场景列
	f.SetCellValue(sheetName, s.getCell(3, row), "总计")

	// 合并场景到负责人列（C列到F列）
	startMerge := s.getCell(3, row)
	endMerge := s.getCell(6, row)
	f.MergeCell(sheetName, startMerge, endMerge)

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

	// 应用样式到总计行（从环境列到成功调用量列）
	f.SetCellStyle(sheetName, s.getCell(3, row), s.getCell(13, row), totalStyle)

	//// 写入数值
	//f.SetCellValue(sheetName, s.getCell(7, row), totalConcurrency)
	//f.SetCellValue(sheetName, s.getCell(8, row), totalSuccess)
	//f.SetCellValue(sheetName, s.getCell(9, row), totalIUntilTWeek)
	//f.SetCellValue(sheetName, s.getCell(10, row), totalLastweek)
	//f.SetCellValue(sheetName, s.getCell(11, row), totalhistory)
	//f.SetCellValue(sheetName, s.getCell(12, row), totalChange)

	f.SetCellValue(sheetName, s.getCell(7, row), FormatNumberWithCommas(totalConcurrency))
	f.SetCellValue(sheetName, s.getCell(8, row), FormatNumberWithCommas(totalSuccess))
	f.SetCellValue(sheetName, s.getCell(9, row), FormatNumberWithCommasInt64(totalIUntilTWeek))
	f.SetCellValue(sheetName, s.getCell(10, row), FormatNumberWithCommasInt64(totalLastweek))
	f.SetCellValue(sheetName, s.getCell(11, row), FormatNumberWithCommasInt64(totalhistory))
	f.SetCellValue(sheetName, s.getCell(12, row), FormatNumberWithCommasInt64(totalChange))
}

// 根据列索引和行号获取单元格名称
func (s *ServiceLedgerDetail) getCell(colIndex, row int) string {
	cell, _ := excelize.CoordinatesToCellName(colIndex+1, row)
	return cell
}

// 获取边框样式
func getBorderStyle() []excelize.Border {
	return []excelize.Border{
		{Type: "left", Color: "000000", Style: 1},
		{Type: "top", Color: "000000", Style: 1},
		{Type: "bottom", Color: "000000", Style: 1},
		{Type: "right", Color: "000000", Style: 1},
	}
}
