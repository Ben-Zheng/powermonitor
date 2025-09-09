package task

//
//import (
//	"context"
//	"fmt"
//	"github.com/xuri/excelize/v2"
//	"strconv"
//	"sync"
//	"testing"
//	"time"
//)
//
//func TestTaskExecutionOrder(t *testing.T) {
//	scheduler := NewDelayedTaskScheduler()
//	scheduler.Start(1) // 单工作线程保证顺序
//	defer scheduler.Stop()
//
//	// 记录任务执行顺序
//	var executionOrder []string
//	var mu sync.Mutex
//	// 添加任务（乱序添加）
//	go scheduler.Schedule("C", 10000*time.Millisecond, func(ctx context.Context) error {
//		mu.Lock()
//		defer mu.Unlock()
//		fmt.Println("执行C")
//		executionOrder = append(executionOrder, "C")
//		return nil
//	})
//
//	go scheduler.Schedule("A", 2000*time.Millisecond, func(ctx context.Context) error {
//		mu.Lock()
//		defer mu.Unlock()
//		fmt.Println("执行A")
//		executionOrder = append(executionOrder, "A")
//		return nil
//	})
//
//	go scheduler.Schedule("B", 12000*time.Millisecond, func(ctx context.Context) error {
//		mu.Lock()
//		defer mu.Unlock()
//		fmt.Println("执行B")
//		executionOrder = append(executionOrder, "B")
//		return nil
//	})
//
//	go scheduler.Schedule("F", 14000*time.Millisecond, func(ctx context.Context) error {
//		mu.Lock()
//		defer mu.Unlock()
//		fmt.Println("执行F")
//		executionOrder = append(executionOrder, "F")
//		return nil
//	})
//
//	go scheduler.Schedule("E", 20000*time.Millisecond, func(ctx context.Context) error {
//		mu.Lock()
//		defer mu.Unlock()
//		fmt.Println("执行E")
//		executionOrder = append(executionOrder, "E")
//		return nil
//	})
//
//	go scheduler.Schedule("G", 8000*time.Millisecond, func(ctx context.Context) error {
//		mu.Lock()
//		defer mu.Unlock()
//		fmt.Println("执行G")
//		executionOrder = append(executionOrder, "G")
//		return nil
//	})
//
//	// 等待所有任务完成
//	for {
//
//	}
//
//}
//
//func TestTaskExecutionExcelNew(t *testing.T) {
//	f := excelize.NewFile()
//	const sheetName = "算力分布"
//	f.NewSheet(sheetName)
//	f.SetActiveSheet(1)
//
//	// 单元格样式定义
//	titleStyle := createTitleStyle(f)
//	headerStyle := createHeaderStyle(f)
//	dataStyle := createDataStyle(f)
//	groupStyle := createGroupStyle(f)
//
//	// === 表格框架构建 ===
//	// 主标题
//	f.SetCellValue(sheetName, "A1", "算力分布情况")
//	f.MergeCell(sheetName, "A1", "H1")
//	f.SetRowHeight(sheetName, 1, 28)
//	f.SetCellStyle(sheetName, "A1", "H1", titleStyle)
//
//	// 表头行
//	f.SetCellValue(sheetName, "A2", "类型")
//	f.SetCellValue(sheetName, "B2", "环境")
//	f.SetCellValue(sheetName, "C2", "算力(P)")
//	f.SetCellValue(sheetName, "D2", "算力分布")
//	f.MergeCell(sheetName, "D2", "G2")
//	f.SetCellValue(sheetName, "H2", "模型部署分布")
//	f.SetRowHeight(sheetName, 2, 22)
//	f.SetCellStyle(sheetName, "A2", "H2", headerStyle)
//
//	// 子表头行
//	subHeaders := []string{"显卡型号", "服务器数(台)", "卡数(张)", "算力(P)", "模型", "使用算力", "使用卡数"}
//	for i, h := range subHeaders {
//		col, _ := excelize.ColumnNumberToName(i + 4) // D列开始
//		f.SetCellValue(sheetName, col+"3", h)
//	}
//	f.SetRowHeight(sheetName, 3, 22)
//	f.SetCellStyle(sheetName, "D3", "H3", headerStyle)
//
//	// === 精确数据填充（按图片内容）===
//	// 生产环境数据
//	createProductionSection(f, sheetName, dataStyle)
//
//	// 开发环境数据
//	createDevelopmentSection(f, sheetName, dataStyle)
//
//	// === 脚注与汇总信息 ===
//	f.SetCellValue(sheetName, "A26", "1.高性算力从大模型部署情况")
//	f.SetCellValue(sheetName, "A27", "2.大模型调用量情况")
//	f.SetCellValue(sheetName, "A28", "2.2模型支撑场景调用量情况")
//	f.SetCellValue(sheetName, "A29", "Sheeh")
//	f.SetCellValue(sheetName, "A30", "2.0大模型")
//
//	// 计算并添加汇总行
//	totalRow := 31
//	f.SetCellValue(sheetName, fmt.Sprintf("A%d", totalRow), "共计：")
//	f.SetCellValue(sheetName, fmt.Sprintf("B%d", totalRow), "自购算力：35.6（N）+486.5，共522.1P")
//	f.SetCellValue(sheetName, fmt.Sprintf("C%d", totalRow), "其中生产25（N）+436.5，共461.5P")
//	f.SetCellValue(sheetName, fmt.Sprintf("D%d", totalRow), "开发环境10.6（N）+50，共60.6P")
//	f.MergeCell(sheetName, fmt.Sprintf("A%d", totalRow), fmt.Sprintf("H%d", totalRow))
//	f.SetCellStyle(sheetName, fmt.Sprintf("A%d", totalRow), fmt.Sprintf("H%d", totalRow), groupStyle)
//
//	// 列宽设置（精确匹配图片宽度）
//	colWidths := []float64{8, 10, 8, 15, 12, 10, 15, 12}
//	for i, width := range colWidths {
//		col, _ := excelize.ColumnNumberToName(i + 1)
//		f.SetColWidth(sheetName, col, col, width)
//	}
//
//	// 保存文件
//	if err := f.SaveAs("算力精确分布表.xlsx"); err != nil {
//		fmt.Println("保存失败:", err)
//	} else {
//		fmt.Println("Excel文件已精确生成: 算力精确分布表.xlsx")
//	}
//}
//
//// 样式创建函数
//func createTitleStyle(f *excelize.File) int {
//	style, _ := f.NewStyle(&excelize.Style{
//		Fill:      excelize.Fill{Type: "pattern", Color: []string{"#4472C4"}, Pattern: 1},
//		Font:      &excelize.Font{Bold: true, Color: "#FFFFFF", Size: 14},
//		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
//	})
//	return style
//}
//
//func createHeaderStyle(f *excelize.File) int {
//	style, _ := f.NewStyle(&excelize.Style{
//		Fill: excelize.Fill{Type: "pattern", Color: []string{"#4472C4"}, Pattern: 1},
//		Font: &excelize.Font{Bold: true, Color: "#FFFFFF"},
//		Border: []excelize.Border{
//			{Type: "left", Color: "#000000", Style: 1}, {Type: "top", Color: "#000000", Style: 1},
//			{Type: "bottom", Color: "#000000", Style: 1}, {Type: "right", Color: "#000000", Style: 1},
//		},
//		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
//	})
//	return style
//}
//
//func createDataStyle(f *excelize.File) int {
//	style, _ := f.NewStyle(&excelize.Style{
//		Border: []excelize.Border{
//			{Type: "left", Color: "#BFBFBF", Style: 1}, {Type: "top", Color: "#BFBFBF", Style: 1},
//			{Type: "bottom", Color: "#BFBFBF", Style: 1}, {Type: "right", Color: "#BFBFBF", Style: 1},
//		},
//	})
//	return style
//}
//
//func createGroupStyle(f *excelize.File) int {
//	style, _ := f.NewStyle(&excelize.Style{
//		Font: &excelize.Font{Bold: true},
//		Fill: excelize.Fill{Type: "pattern", Color: []string{"#D9E1F2"}, Pattern: 1},
//	})
//	return style
//}
//
//// 生产环境部分创建
//func createProductionSection(f *excelize.File, sheet string, dataStyle int) {
//	// 生产主分组
//	f.SetCellValue(sheet, "A4", "生产")
//	f.MergeCell(sheet, "A4", "A13") // 合并12行
//
//	// 生产环境分类型
//	types := []struct {
//		text     string
//		startRow int
//		endRow   int
//	}{
//		{"461.5P", 4, 7},
//		{"V100", 8, 10},
//		{"A800", 11, 13},
//	}
//
//	for _, t := range types {
//		row := t.startRow
//		f.SetCellValue(sheet, fmt.Sprintf("B%d", row), t.text)
//		f.MergeCell(sheet, fmt.Sprintf("B%d", row), fmt.Sprintf("B%d", t.endRow))
//	}
//
//	// 910B型号数据（4-7行）
//	f.SetCellValue(sheet, "C4", "910B")
//	f.MergeCell(sheet, "C4", "C7")
//	f.SetCellValue(sheet, "D4", "175")
//	f.MergeCell(sheet, "D4", "D7")
//	f.SetCellValue(sheet, "E4", "1400")
//	f.MergeCell(sheet, "E4", "E7")
//	f.SetCellValue(sheet, "F4", "436.5P")
//	f.MergeCell(sheet, "F4", "F7")
//
//	models := []struct {
//		row   int
//		model string
//		power string
//		cards interface{}
//	}{
//		{4, "DeepSeek-R1-Distill-Qwen-32B", "45P", 144},
//		{5, "QwQ-32B", "7.5P", 24},
//		{6, "Qwen2-instruct-72B", "264P", 848},
//		{7, "", "", ""},
//	}
//
//	for _, m := range models {
//		f.SetCellValue(sheet, fmt.Sprintf("G%d", m.row), m.model)
//		f.SetCellValue(sheet, fmt.Sprintf("H%d", m.row), m.power)
//		f.SetCellValue(sheet, fmt.Sprintf("I%d", m.row), m.cards)
//	}
//
//	// V100型号数据（8-10行）
//	f.SetCellValue(sheet, "C8", "V100")
//	f.MergeCell(sheet, "C8", "C10")
//	f.SetCellValue(sheet, "D8", "16")
//	f.MergeCell(sheet, "D8", "D10")
//	f.SetCellValue(sheet, "E8", "128")
//	f.MergeCell(sheet, "E8", "E10")
//	f.SetCellValue(sheet, "F8", "16P")
//	f.MergeCell(sheet, "F8", "F10")
//
//	v100Models := []struct {
//		row   int
//		model string
//		power string
//		cards interface{}
//	}{
//		{8, "DeepSeek-R1-671B", "30P", 96},
//		{9, "Qwen2.5-v1-72B", "52.5P", 168},
//		{10, "Qwen3-32B", "25P", 80},
//	}
//
//	for _, m := range v100Models {
//		f.SetCellValue(sheet, fmt.Sprintf("G%d", m.row), m.model)
//		f.SetCellValue(sheet, fmt.Sprintf("H%d", m.row), m.power)
//		f.SetCellValue(sheet, fmt.Sprintf("I%d", m.row), m.cards)
//	}
//
//	// A800型号数据
//	f.SetCellValue(sheet, "C11", "A800")
//	f.SetCellValue(sheet, "D11", "14")
//	f.SetCellValue(sheet, "E11", "28")
//	f.SetCellValue(sheet, "F11", "9P")
//	f.SetCellValue(sheet, "G11", "空置（云借用）")
//	f.SetCellValue(sheet, "H11", "10P")
//	f.SetCellValue(sheet, "I11", "16P") // 注意：这里需要128张卡？但图片中是16P
//
//	// 设置合并和数据样式
//	for row := 4; row <= 13; row++ {
//		f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("I%d", row), dataStyle)
//	}
//}
//
//// 开发环境部分创建
//func createDevelopmentSection(f *excelize.File, sheet string, dataStyle int) {
//	startRow := 14
//	f.SetCellValue(sheet, fmt.Sprintf("A%d", startRow), "开发")
//	f.MergeCell(sheet, fmt.Sprintf("A%d", startRow), fmt.Sprintf("A%d", startRow+16))
//
//	devModels := []struct {
//		row   int
//		model string
//		power string
//		cards interface{}
//	}{
//		{14, "Qwen2.5-v1-32B", "8.7P", 27},
//		{15, "Qwen3-32B", "0.3P", 1},
//		{16, "大模型服务平台测试", "5P", 16},
//		{17, "Qwen2.5-v1-32B", "2.5P", 8},
//		{18, "DeepSeek-R1-671B", "5P", 16},
//		{19, "Qwen2.5-v1-72B", "2.5P", 8},
//		{20, "华为大EP方案测试", "20P", 64},
//		{21, "Qwen3-32B（云借用）", "5P", 16},
//		{22, "空置（云借用）", "5P", 16},
//		{23, "Qwen2-instruct-72B", "1P", 8},
//		{24, "大模型蒸馏验证", "1P", 8},
//		{25, "Qwen2.5-v1-32B", "0.5P", 4},
//		{26, "Qwen2.5-v1-72B", "1P", 8},
//		{27, "Qwen3-8B", "0.5P", 4},
//		{28, "Qwen3-32B", "1P", 8},
//		{29, "中小模型训练", "4P", 32},
//		{30, "产品处大模型部署", "1P", 8},
//		{31, "DeepSeek-R1-Distill-Qwen-32B（创新借用）", "0.6P", 2},
//	}
//
//	for _, m := range devModels {
//		row := startRow + m.row - 14
//		f.SetCellValue(sheet, fmt.Sprintf("G%d", row), m.model)
//		f.SetCellValue(sheet, fmt.Sprintf("H%d", row), m.power)
//		f.SetCellValue(sheet, fmt.Sprintf("I%d", row), m.cards)
//		f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("I%d", row), dataStyle)
//	}
//}
//
//func TestSchedulerBasicFunctionality(t *testing.T) {
//	scheduler := NewDelayedTaskScheduler()
//	scheduler.Start(1)
//	defer scheduler.Stop()
//
//	var wg sync.WaitGroup
//	wg.Add(1)
//
//	startTime := time.Now()
//	expectedDelay := 100 * time.Millisecond
//
//	// 测试基本任务调度
//	scheduler.Schedule("test1", expectedDelay, func(ctx context.Context) error {
//		defer wg.Done()
//		elapsed := time.Since(startTime)
//		if elapsed < expectedDelay {
//			t.Errorf("任务执行过早: 预期延迟 %v, 实际延迟 %v", expectedDelay, elapsed)
//		}
//		return nil
//	})
//
//	wg.Wait()
//}
//
//func TestSchedulerStop(t *testing.T) {
//	scheduler := NewDelayedTaskScheduler()
//	scheduler.Start(1)
//
//	// 添加一个长时间延迟的任务
//	scheduler.Schedule("never-run", 10*time.Second, func(ctx context.Context) error {
//		t.Error("此任务不应被执行")
//		return nil
//	})
//
//	// 添加一个立即执行的任务用于验证
//	ran := make(chan struct{})
//	scheduler.Schedule("should-run", 0, func(ctx context.Context) error {
//		close(ran)
//		return nil
//	})
//
//	// 等待立即任务执行
//	select {
//	case <-ran:
//	case <-time.After(100 * time.Millisecond):
//		t.Error("即时任务未执行")
//	}
//
//	// 停止调度器并验证
//	scheduler.Stop()
//
//	// 尝试添加新任务应失败
//	select {
//	case scheduler.taskQueue <- &DelayedTask{}:
//		t.Error("调度器停止后仍能添加任务")
//	default:
//		// 正常情况
//	}
//}
//
//func TestTaskOrdering(t *testing.T) {
//	scheduler := NewDelayedTaskScheduler()
//	scheduler.Start(1)
//	defer scheduler.Stop()
//
//	var (
//		mu     sync.Mutex
//		order  []string
//		wg     sync.WaitGroup
//		tasks  = []time.Duration{3000, 1000, 2000, 7000, 5000} // 毫秒
//		expect = []string{"task1", "task2", "task0", "task4", "task3"}
//	)
//
//	wg.Add(len(tasks))
//
//	for i, delay := range tasks {
//		taskID := "task" + strconv.Itoa(i)
//		scheduler.Schedule(taskID, time.Duration(delay)*time.Millisecond, func(ctx context.Context) error {
//			defer wg.Done()
//			mu.Lock()
//			defer mu.Unlock()
//			order = append(order, taskID)
//			return nil
//		})
//	}
//
//	wg.Wait()
//
//	if len(order) != len(expect) {
//		t.Fatalf("任务执行数量错误: 预期 %d, 实际 %d", len(expect), len(order))
//	}
//
//	for i := range expect {
//		if order[i] != expect[i] {
//			t.Errorf("任务顺序错误: 位置 %d 预期 %s, 实际 %s", i, expect[i], order[i])
//		}
//	}
//}

// package task
//
// import (
//
//	"context"
//	"sync"
//	"testing"
//	"time"
//
// )
//
//	func TestScheduler_ImmediateTask(t *testing.T) {
//		s := NewDelayedTaskScheduler()
//		s.Start(3)
//		defer s.Stop()
//
//		var wg sync.WaitGroup
//		wg.Add(1)
//
//		startTime := time.Now()
//		s.Schedule("immediate", 0, func(ctx context.Context) error {
//			defer wg.Done()
//			if time.Since(startTime) > 100*time.Millisecond {
//				t.Errorf("立即任务未及时执行，延迟: %v", time.Since(startTime))
//			}
//			return nil
//		})
//
//		wg.Wait()
//	}
//
//	func TestScheduler_DelayedTask(t *testing.T) {
//		s := NewDelayedTaskScheduler()
//		s.Start(3)
//		defer s.Stop()
//
//		const delay = 50 * time.Millisecond
//		tolerance := 20 * time.Millisecond // 允许的时间误差
//
//		var wg sync.WaitGroup
//		wg.Add(1)
//
//		startTime := time.Now()
//		s.Schedule("delayed", delay, func(ctx context.Context) error {
//			defer wg.Done()
//			elapsed := time.Since(startTime)
//
//			if elapsed < delay-tolerance {
//				t.Errorf("任务过早执行: 预期至少 %v, 实际 %v", delay, elapsed)
//			} else if elapsed > delay+tolerance {
//				t.Errorf("任务过晚执行: 预期最多 %v, 实际 %v", delay+tolerance, elapsed)
//			}
//			return nil
//		})
//
//		wg.Wait()
//	}
//
//	func TestScheduler_HeapPriority(t *testing.T) {
//		s := NewDelayedTaskScheduler()
//		s.Start(1) // 单工作协程确保顺序
//		defer s.Stop()
//
//		// 按倒序添加任务（长延迟先加，短延迟后加）
//		const taskCount = 5
//		var wg sync.WaitGroup
//		wg.Add(taskCount)
//
//		executionOrder := make(chan int, taskCount)
//
//		// 倒序添加：延迟从大到小
//		for i := taskCount - 1; i >= 0; i-- {
//			id := i
//			delay := time.Duration((i+1)*20) * time.Millisecond
//
//			s.Schedule(string(rune(id)), delay, func(ctx context.Context) error {
//				defer wg.Done()
//				executionOrder <- id
//				return nil
//			})
//		}
//
//		wg.Wait()
//		close(executionOrder)
//
//		// 验证执行顺序（应该按延迟从小到大）
//		expected := []int{0, 1, 2, 3, 4}
//		index := 0
//		for id := range executionOrder {
//			if id != expected[index] {
//				t.Errorf("任务执行顺序错误: 位置 %d 预期 %d 实际 %d", index, expected[index], id)
//			}
//			index++
//		}
//	}
//
//	func TestScheduler_ConcurrentScheduling(t *testing.T) {
//		s := NewDelayedTaskScheduler()
//		s.Start(10) // 多工作协程
//		defer s.Stop()
//
//		const taskCount = 100
//		var wg sync.WaitGroup
//		wg.Add(taskCount)
//
//		start := time.Now()
//		for i := 0; i < taskCount; i++ {
//			s.Schedule(string(rune(i)), time.Duration(i)*time.Millisecond, func(ctx context.Context) error {
//				defer wg.Done()
//				return nil
//			})
//		}
//
//		wg.Wait()
//		duration := time.Since(start)
//		if duration > 500*time.Millisecond {
//			t.Errorf("任务执行时间过长: %v (预期约100ms)", duration)
//		}
//	}
//
//	func TestScheduler_TaskCancellation(t *testing.T) {
//		s := NewDelayedTaskScheduler()
//		s.Start(2)
//
//		// 添加一个延迟任务
//		var executed bool
//		s.Schedule("cancel", 100*time.Millisecond, func(ctx context.Context) error {
//			executed = true
//			return nil
//		})
//
//		// 立即停止调度器
//		s.Stop()
//
//		// 等待确保任务不会执行
//		time.Sleep(200 * time.Millisecond)
//
//		if executed {
//			t.Error("已停止的调度器仍执行了任务")
//		}
//	}
//
//	func TestScheduler_CheckNowSignal(t *testing.T) {
//		s := NewDelayedTaskScheduler()
//		s.Start(3)
//		defer s.Stop()
//
//		const tasks = 5
//		const delay = 100 * time.Millisecond
//
//		var wg sync.WaitGroup
//		wg.Add(tasks)
//
//		// 添加多个延迟任务
//		for i := 0; i < tasks; i++ {
//			s.Schedule(string(rune(i)), delay, func(ctx context.Context) error {
//				wg.Done()
//				return nil
//			})
//		}
//
//		// 提前触发检查
//		time.Sleep(20 * time.Millisecond)
//		select {
//		case s.checkNow <- struct{}{}:
//			t.Log("成功发送立即检查信号")
//		default:
//			t.Error("立即检查通道阻塞")
//		}
//
//		// 验证任务是否在预定时间执行
//		done := make(chan struct{})
//		go func() {
//			wg.Wait()
//			close(done)
//		}()
//
//		select {
//		case <-done:
//			// 正常执行
//		case <-time.After(delay + 100*time.Millisecond):
//			t.Error("任务未在预定时间内完成")
//		}
//	}
//
//	func TestScheduler_MultipleTasks(t *testing.T) {
//		s := NewDelayedTaskScheduler()
//		s.Start(5)
//		defer s.Stop()
//
//		const (
//			taskCount = 10
//			minDelay  = 20 * time.Millisecond
//			maxDelay  = 100 * time.Millisecond
//		)
//
//		var wg sync.WaitGroup
//		wg.Add(taskCount)
//
//		// 记录任务执行顺序
//		executionOrder := make(chan int, taskCount)
//
//		for i := 0; i < taskCount; i++ {
//			id := i
//			delay := time.Duration(minDelay + (maxDelay-minDelay)*time.Duration(id)/taskCount)
//
//			s.Schedule(string(rune(id)), delay, func(ctx context.Context) error {
//				defer wg.Done()
//				executionOrder <- id
//				return nil
//			})
//		}
//
//		wg.Wait()
//		close(executionOrder)
//
//		// 验证执行顺序
//		receivedOrder := make([]int, 0, taskCount)
//		for id := range executionOrder {
//			receivedOrder = append(receivedOrder, id)
//		}
//
//		// 验证是否按延迟时间排序（延迟短的任务应该先执行）
//		lastID := -1
//		for _, id := range receivedOrder {
//			if id < lastID {
//				t.Errorf("任务执行顺序错误: ID %d 在 %d 之后执行", id, lastID)
//			}
//			lastID = id
//		}
//	}
//
// 协程池实现--------------------------------------------------------------------------------------------------------------
//package task
//
//import (
//	"container/heap"
//	"context"
//	"encoding/json"
//	"errors"
//	"log"
//	"os"
//	"runtime"
//	"sync"
//	"sync/atomic"
//	"time"
//)
//
//// DelayedTask 延时任务定义
//type DelayedTask struct {
//	ID         string
//	ExecuteAt  time.Time // 执行时间点
//	TaskFunc   func(ctx context.Context) error
//	Name       string
//	DataType   string
//	MailType   int
//	GenerateAt time.Time // 生成时间
//	LedgerName string
//	Valid      bool // 任务是否有效（用于去重和取消）
//}
//
//// taskHeap 任务堆实现
//type taskHeap []*DelayedTask
//
//func (h taskHeap) Len() int           { return len(h) }
//func (h taskHeap) Less(i, j int) bool { return h[i].ExecuteAt.Before(h[j].ExecuteAt) }
//func (h taskHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
//func (h *taskHeap) Push(x interface{}) {
//	*h = append(*h, x.(*DelayedTask))
//}
//func (h *taskHeap) Pop() interface{} {
//	old := *h
//	n := len(old)
//	x := old[n-1]
//	*h = old[0 : n-1]
//	return x
//}
//
//// GoroutinePool 协程池实现
//type GoroutinePool struct {
//	jobs      chan func()    // 任务函数通道
//	shutdown  chan struct{}  // 关闭信号
//	wg        sync.WaitGroup // 等待组
//	size      int            // 池大小
//	queueSize int            // 队列大小
//	metrics   *PoolMetrics   // 监控指标
//}
//
//// PoolMetrics 协程池监控指标
//type PoolMetrics struct {
//	EnqueuedJobs  atomic.Int64
//	ExecutedJobs  atomic.Int64
//	FailedJobs    atomic.Int64
//	QueueLength   atomic.Int64
//	ActiveWorkers atomic.Int64
//}
//
//// NewGoroutinePool 创建协程池
//func NewGoroutinePool(size, queueSize int) *GoroutinePool {
//	p := &GoroutinePool{
//		jobs:      make(chan func(), queueSize),
//		shutdown:  make(chan struct{}),
//		size:      size,
//		queueSize: queueSize,
//		metrics:   &PoolMetrics{},
//	}
//
//	p.wg.Add(size)
//	for i := 0; i < size; i++ {
//		go p.worker()
//	}
//	return p
//}
//
//func (p *GoroutinePool) worker() {
//	defer p.wg.Done()
//
//	for {
//		select {
//		case job := <-p.jobs:
//			p.metrics.ActiveWorkers.Add(1)
//			func() {
//				defer p.metrics.ActiveWorkers.Add(-1)
//				defer p.metrics.ExecutedJobs.Add(1)
//
//				job() // 执行任务
//			}()
//		case <-p.shutdown:
//			return
//		}
//	}
//}
//
//func (p *GoroutinePool) Submit(job func()) error {
//	select {
//	case p.jobs <- job:
//		p.metrics.EnqueuedJobs.Add(1)
//		p.metrics.QueueLength.Add(1)
//		return nil
//	case <-time.After(100 * time.Millisecond):
//		p.metrics.FailedJobs.Add(1)
//		return errors.New("协程池任务提交超时")
//	default:
//		p.metrics.FailedJobs.Add(1)
//		return errors.New("协程池队列已满")
//	}
//}
//
//func (p *GoroutinePool) Close() {
//	close(p.shutdown)
//	p.wg.Wait()
//	close(p.jobs)
//}
//
//func (p *GoroutinePool) Metrics() PoolMetrics {
//	p.metrics.QueueLength.Store(int64(len(p.jobs)))
//	return *p.metrics
//}
//
//// DelayedTaskScheduler 优化的延时任务调度器
//type DelayedTaskScheduler struct {
//	taskQueue   chan *DelayedTask // 任务输入队列
//	taskHeap    *taskHeap         // 优先级队列管理待执行任务
//	ctx         context.Context
//	cancel      context.CancelFunc
//	wg          sync.WaitGroup
//	running     atomic.Bool
//	taskMap     sync.Map       // 任务ID到任务的映射
//	checkNow    chan struct{}  // 立即检查通道
//	workerPool  *GoroutinePool // 协程池
//	persistFile string         // 持久化文件路径
//	lastPersist time.Time      // 上次持久化时间
//	metrics     *SchedulerMetrics
//}
//
//// SchedulerMetrics 调度器监控指标
//type SchedulerMetrics struct {
//	EnqueuedTasks  atomic.Int64
//	ExecutedTasks  atomic.Int64
//	CancelledTasks atomic.Int64
//	HeapSize       atomic.Int64
//}
//
//// NewDelayedTaskScheduler 创建优化后的调度器
//func NewDelayedTaskScheduler(persistFile string) *DelayedTaskScheduler {
//	ctx, cancel := context.WithCancel(context.Background())
//	th := &taskHeap{}
//	heap.Init(th)
//
//	s := &DelayedTaskScheduler{
//		taskQueue:   make(chan *DelayedTask, 10000),
//		taskHeap:    th,
//		ctx:         ctx,
//		cancel:      cancel,
//		checkNow:    make(chan struct{}, 1),
//		persistFile: persistFile,
//		metrics:     &SchedulerMetrics{},
//	}
//
//	// 初始化协程池（根据CPU核心数自动调整大小）
//	poolSize := runtime.NumCPU() * 2
//	if poolSize < 4 {
//		poolSize = 4
//	}
//	s.workerPool = NewGoroutinePool(poolSize, 10000)
//
//	// 从持久化文件恢复任务
//	if err := s.restoreTasks(); err != nil {
//		log.Printf("任务恢复失败: %v", err)
//	}
//
//	return s
//}
//
//// Start 启动调度器
//func (s *DelayedTaskScheduler) Start() {
//	if !s.running.CompareAndSwap(false, true) {
//		return
//	}
//
//	// 启动任务分发器
//	s.wg.Add(1)
//	go s.taskDispatcher()
//
//	// 启动持久化定时器
//	s.wg.Add(1)
//	go s.persistenceLoop()
//
//	// 启动监控上报
//	s.wg.Add(1)
//	go s.metricsReporter()
//}
//
//func (s *DelayedTaskScheduler) taskDispatcher() {
//	defer s.wg.Done()
//	timer := time.NewTimer(0)
//	<-timer.C
//
//	for {
//		// 获取最近任务的等待时间
//		var nextDelay time.Duration
//		if s.taskHeap.Len() > 0 {
//			task := (*s.taskHeap)[0]
//			nextDelay = time.Until(task.ExecuteAt)
//			if nextDelay < 0 {
//				nextDelay = 0
//			}
//		} else {
//			nextDelay = time.Hour
//		}
//
//		timer.Reset(nextDelay)
//
//		select {
//		case <-s.ctx.Done():
//			if !timer.Stop() {
//				<-timer.C
//			}
//			return
//
//		case newTask := <-s.taskQueue:
//			s.metrics.EnqueuedTasks.Add(1)
//
//			// 处理任务去重
//			if existing, loaded := s.taskMap.Load(newTask.ID); loaded {
//				existing.(*DelayedTask).Valid = false // 标记旧任务无效
//			}
//
//			heap.Push(s.taskHeap, newTask)
//			s.taskMap.Store(newTask.ID, newTask)
//
//			// 新任务比当前堆顶更紧急时立即触发
//			if newTask == (*s.taskHeap)[0] {
//				if !timer.Stop() {
//					<-timer.C
//				}
//			}
//
//		case <-timer.C:
//			now := time.Now()
//			for s.taskHeap.Len() > 0 {
//				task := (*s.taskHeap)[0]
//				if task.ExecuteAt.After(now) {
//					break
//				}
//
//				// 跳过无效任务
//				if !task.Valid {
//					heap.Pop(s.taskHeap)
//					s.taskMap.Delete(task.ID)
//					s.metrics.CancelledTasks.Add(1)
//					continue
//				}
//
//				// 提交任务到协程池
//				s.submitToWorkerPool(task)
//
//				// 从堆中移除
//				heap.Pop(s.taskHeap)
//				s.taskMap.Delete(task.ID)
//				s.metrics.ExecutedTasks.Add(1)
//			}
//
//		case <-s.checkNow:
//			// 直接触发到期检查
//			continue
//		}
//	}
//}
//
//func (s *DelayedTaskScheduler) submitToWorkerPool(task *DelayedTask) {
//	// 创建带超时的上下文
//	taskCtx, cancel := context.WithTimeout(s.ctx, 2*time.Minute)
//	defer cancel()
//
//	// 提交任务到协程池
//	err := s.workerPool.Submit(func() {
//		start := time.Now()
//		err := task.TaskFunc(taskCtx)
//		duration := time.Since(start)
//
//		if err != nil {
//			log.Printf("任务 %s 执行失败 (耗时 %v): %v", task.ID, duration, err)
//		} else {
//			log.Printf("成功执行任务 %s (耗时 %v)", task.ID, duration)
//		}
//	})
//
//	if err != nil {
//		log.Printf("任务 %s 提交失败: %v", task.ID, err)
//	}
//}
//
//// Schedule 添加延时任务
//func (s *DelayedTaskScheduler) Schedule(id string, delay time.Duration, task func(ctx context.Context) error) {
//	if delay < 0 {
//		delay = 0
//	}
//
//	newTask := &DelayedTask{
//		ID:        id,
//		ExecuteAt: time.Now().Add(delay),
//		TaskFunc:  task,
//		Valid:     true,
//	}
//
//	select {
//	case s.taskQueue <- newTask:
//		if delay <= 0 {
//			select {
//			case s.checkNow <- struct{}{}:
//			default:
//				// 通道已满，忽略
//			}
//		}
//	case <-time.After(100 * time.Millisecond):
//		log.Printf("任务 %s 添加超时", id)
//	}
//}
//
//// CancelTask 取消任务
//func (s *DelayedTaskScheduler) CancelTask(id string) {
//	if task, loaded := s.taskMap.Load(id); loaded {
//		task.(*DelayedTask).Valid = false
//	}
//}
//
//// persistenceLoop 持久化循环
//func (s *DelayedTaskScheduler) persistenceLoop() {
//	defer s.wg.Done()
//
//	ticker := time.NewTicker(5 * time.Minute)
//	defer ticker.Stop()
//
//	for {
//		select {
//		case <-s.ctx.Done():
//			s.persistTasks() // 退出前最后保存一次
//			return
//		case <-ticker.C:
//			s.persistTasks()
//		}
//	}
//}
//
//// persistTasks 持久化任务到文件
//func (s *DelayedTaskScheduler) persistTasks() error {
//	s.lastPersist = time.Now()
//
//	tasks := make([]DelayedTask, 0, s.taskHeap.Len())
//	for _, task := range *s.taskHeap {
//		if task.Valid {
//			tasks = append(tasks, *task)
//		}
//	}
//
//	data, err := json.Marshal(tasks)
//	if err != nil {
//		return err
//	}
//
//	return os.WriteFile(s.persistFile, data, 0644)
//}
//
//// restoreTasks 从文件恢复任务
//func (s *DelayedTaskScheduler) restoreTasks() error {
//	data, err := os.ReadFile(s.persistFile)
//	if err != nil {
//		if os.IsNotExist(err) {
//			return nil // 文件不存在不是错误
//		}
//		return err
//	}
//
//	var tasks []DelayedTask
//	if err := json.Unmarshal(data, &tasks); err != nil {
//		return err
//	}
//
//	for _, task := range tasks {
//		// 只恢复未过期的任务
//		if task.ExecuteAt.After(time.Now()) {
//			heap.Push(s.taskHeap, &task)
//			s.taskMap.Store(task.ID, &task)
//		}
//	}
//
//	log.Printf("从 %s 恢复了 %d 个任务", s.persistFile, len(tasks))
//	return nil
//}
//
//// metricsReporter 监控指标上报
//func (s *DelayedTaskScheduler) metricsReporter() {
//	defer s.wg.Done()
//
//	ticker := time.NewTicker(30 * time.Second)
//	defer ticker.Stop()
//
//	for {
//		select {
//		case <-s.ctx.Done():
//			return
//		case <-ticker.C:
//			s.reportMetrics()
//		}
//	}
//}
//
//func (s *DelayedTaskScheduler) reportMetrics() {
//	// 更新堆大小指标
//	s.metrics.HeapSize.Store(int64(s.taskHeap.Len()))
//
//	// 获取协程池指标
//	poolMetrics := s.workerPool.Metrics()
//
//	// 模拟上报监控系统（生产环境可替换为Prometheus等）
//	log.Printf("监控指标 | 任务队列: %d | 执行中: %d | 协程池: 活跃%d/队列%d",
//		s.metrics.HeapSize.Load(),
//		s.metrics.ExecutedTasks.Load(),
//		poolMetrics.ActiveWorkers.Load(),
//		poolMetrics.QueueLength.Load())
//}
//
//func (s *DelayedTaskScheduler) Stop() {
//	if !s.running.CompareAndSwap(true, false) {
//		return
//	}
//
//	s.cancel()
//
//	// 安全关闭任务队列
//	go func() {
//		for range s.taskQueue {
//			// 清空队列
//		}
//	}()
//
//	// 关闭协程池
//	s.workerPool.Close()
//
//	// 等待协程结束
//	done := make(chan struct{})
//	go func() {
//		s.wg.Wait()
//		close(done)
//	}()
//
//	select {
//	case <-done:
//		log.Println("调度器已安全停止")
//	case <-time.After(15 * time.Second):
//		log.Println("警告: 停止超时，强制退出")
//	}
//}
//
//// GetHeapSize 获取当前任务堆大小（监控用）
//func (s *DelayedTaskScheduler) GetHeapSize() int {
//	return s.taskHeap.Len()
//}
//
//// GetWorkerPoolStats 获取协程池状态（监控用）
//func (s *DelayedTaskScheduler) GetWorkerPoolStats() (active, queue int) {
//	metrics := s.workerPool.Metrics()
//	return int(metrics.ActiveWorkers.Load()), int(metrics.QueueLength.Load())
//}

//func TestTaskExecutionOrder(t *testing.T) {
//	from, to, err := GetFridayTimestamps()
//	if err != nil {
//		fmt.Printf("Error: %v\n", err)
//		return
//	}
//
//	fmt.Printf("上周五中午12点时间戳: %d\n", from)
//	fmt.Printf("本周五中午12点时间戳: %d\n", to)
//
//	// 如果需要格式化时间显示，可以使用以下代码
//	fromTime := time.Unix(from/1000, 0)
//	toTime := time.Unix(to/1000, 0)
//	fmt.Printf("上周五中午12点: %s\n", fromTime.Format("2006-01-02 15:04:05"))
//	fmt.Printf("本周五中午12点: %s\n", toTime.Format("2006-01-02 15:04:05"))
//}
