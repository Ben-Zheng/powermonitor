package excel

import (
	"fmt"
	"testing"
	"time"
)

//	func TestExcelGenerator(t *testing.T) {
//		h := NewHighLevel()
//		h.generateLedger()
//	}
//
//	func TestExcelGeneratorTwo(t *testing.T) {
//		h := NewLargeInvokingexcel()
//		h.generateLedgerExcel()
//	}
//
//	func TestExcelGeneratorThree(t *testing.T) {
//		s := NewServiceLedgerDetail()
//		s.GenerateServiceLedger()
//	}
//

// 生成模拟数据
func generateMockRecords() []Record {
	// 当前时间戳

	return []Record{
		// ===== 生产环境 =====
		{
			Environment:           "生产环境",
			Model:                 "GPT-4",
			Scene:                 "智能客服系统",
			Department:            "客户服务部",
			ResponsiblePerson:     "张三",
			Concurrency:           200,
			CallVolume:            85000,
			InvokingLastWeek:      75000,
			InvokingHistory:       420000,
			InvokingChange:        10000,
			InvokingUntilThisWeek: 505000,
			EstimateInvoking:      180,
			Team:                  "AI产品团队",
			Remarks:               "稳定运行",
		},
		{
			Environment:           "生产环境",
			Model:                 "GPT-4",
			Scene:                 "智能知识库",
			Department:            "技术支持部",
			ResponsiblePerson:     "李四",
			Concurrency:           150,
			CallVolume:            62000,
			InvokingLastWeek:      58000,
			InvokingHistory:       320000,
			InvokingChange:        4000,
			InvokingUntilThisWeek: 382000,
			EstimateInvoking:      135,
			Team:                  "知识管理团队",
			Remarks:               "新增企业知识库",
		},
		{
			Environment:           "生产环境",
			Model:                 "Claude",
			Scene:                 "内容审核系统",
			Department:            "内容安全部",
			ResponsiblePerson:     "王五",
			Concurrency:           180,
			CallVolume:            120000,
			InvokingLastWeek:      110000,
			InvokingHistory:       650000,
			InvokingChange:        10000,
			InvokingUntilThisWeek: 770000,
			EstimateInvoking:      165,
			Team:                  "安全合规团队",
			Remarks:               "高峰时段负载增加",
		},
		{
			Environment:           "生产环境",
			Model:                 "Claude",
			Scene:                 "智能推荐引擎",
			Department:            "电商事业部",
			ResponsiblePerson:     "赵六",
			Concurrency:           250,
			CallVolume:            98000,
			InvokingLastWeek:      92000,
			InvokingHistory:       510000,
			InvokingChange:        6000,
			InvokingUntilThisWeek: 608000,
			EstimateInvoking:      230,
			Team:                  "推荐算法团队",
			Remarks:               "双十一预热",
		},

		// ===== 测试环境 =====
		{
			Environment:           "测试环境",
			Model:                 "GPT-4-Test",
			Scene:                 "新客服系统测试",
			Department:            "测试部",
			ResponsiblePerson:     "钱七",
			Concurrency:           50,
			CallVolume:            12000,
			InvokingLastWeek:      10000,
			InvokingHistory:       45000,
			InvokingChange:        2000,
			InvokingUntilThisWeek: 57000,
			EstimateInvoking:      45,
			Team:                  "QA团队",
			Remarks:               "功能测试阶段",
		},
		{
			Environment:           "测试环境",
			Model:                 "Claude-Test",
			Scene:                 "内容审核测试",
			Department:            "测试部",
			ResponsiblePerson:     "孙八",
			Concurrency:           40,
			CallVolume:            8000,
			InvokingLastWeek:      7500,
			InvokingHistory:       28000,
			InvokingChange:        500,
			InvokingUntilThisWeek: 36000,
			EstimateInvoking:      35,
			Team:                  "安全测试团队",
			Remarks:               "压力测试中",
		},

		// ===== 开发环境 =====
		{
			Environment:           "开发环境",
			Model:                 "LLaMA-2",
			Scene:                 "新产品原型",
			Department:            "创新实验室",
			ResponsiblePerson:     "周九",
			Concurrency:           30,
			CallVolume:            5000,
			InvokingLastWeek:      4500,
			InvokingHistory:       18000,
			InvokingChange:        500,
			InvokingUntilThisWeek: 23000,
			EstimateInvoking:      25,
			Team:                  "研发团队",
			Remarks:               "概念验证",
		},
		{
			Environment:           "开发环境",
			Model:                 "LLaMA-2",
			Scene:                 "数据分析工具",
			Department:            "数据科学部",
			ResponsiblePerson:     "吴十",
			Concurrency:           20,
			CallVolume:            3000,
			InvokingLastWeek:      2800,
			InvokingHistory:       12000,
			InvokingChange:        200,
			InvokingUntilThisWeek: 15000,
			EstimateInvoking:      18,
			Team:                  "数据产品团队",
			Remarks:               "内部测试",
		},
		{
			Environment:           "开发环境",
			Model:                 "Falcon-40B",
			Scene:                 "多语言支持",
			Department:            "国际业务部",
			ResponsiblePerson:     "郑十一",
			Concurrency:           15,
			CallVolume:            2500,
			InvokingLastWeek:      2200,
			InvokingHistory:       9500,
			InvokingChange:        300,
			InvokingUntilThisWeek: 12000,
			EstimateInvoking:      12,
			Team:                  "全球化团队",
			Remarks:               "日语支持开发",
		},
	}
}

// 生成预估支撑并发数映射
func generateEstimateMap() map[string]int {
	return map[string]int{
		"gpt-4":       180,
		"claude":      165,
		"gpt-4-test":  45,
		"claude-test": 35,
		"llama-2":     25,
		"falcon-40b":  12,
	}
}

func TestGenerateServiceLedger(t *testing.T) {
	// 创建时间段（上周五到本周五）
	from, to := getFridayTimestamps()

	// 创建ServiceLedgerDetail实例
	excelGenerator := NewServiceLedgerDetail(from, to)

	// 生成模拟数据
	mockRecords := generateMockRecords()
	estimateMap := generateEstimateMap()

	// 调用方法生成Excel
	fileName := excelGenerator.GenerateServiceLedger(mockRecords, estimateMap)

	if fileName == "" {
		t.Fatal("Excel文件生成失败")
	}

	fmt.Printf("成功生成Excel文件: %s\n", fileName)
	fmt.Println("请检查文件内容是否符合预期:")
	fmt.Println("1. 环境分组是否正确（生产环境、测试环境、开发环境）")
	fmt.Println("2. 模型分组合并是否正确（GPT-4, Claude等）")
	fmt.Println("3. 合计行计算是否正确（每个模型后有合计行）")
	fmt.Println("4. 数字格式化是否正确（带千位分隔符）")
	fmt.Println("5. 预估支撑并发数映射是否正确")
}

// 获取上周五到本周五的时间戳
func getFridayTimestamps() (int64, int64) {
	now := time.Now()
	loc := now.Location()

	// 获取本周五中午12点
	currentWeekday := int(now.Weekday())
	daysUntilFriday := (5 - currentWeekday + 7) % 7
	thisFriday := now.AddDate(0, 0, daysUntilFriday)
	thisFridayNoon := time.Date(
		thisFriday.Year(),
		thisFriday.Month(),
		thisFriday.Day(),
		12, 0, 0, 0,
		loc,
	)

	// 获取上周五中午12点
	lastFridayNoon := thisFridayNoon.AddDate(0, 0, -7)

	// 转换为13位时间戳（毫秒）
	from := lastFridayNoon.UnixNano() / int64(time.Millisecond)
	to := thisFridayNoon.UnixNano() / int64(time.Millisecond)

	return from, to
}
