package ledger

import (
	"encoding/csv"
	"fmt"
	"log"
	"monitor/config"
	"monitor/internal/service/dao"
	"strconv"
	"strings"
	"time"
)

type HistoryService struct {
	historyDao dao.IHistoryDao
}

func NewHistoryService() *HistoryService {
	cfg := config.GetDBConfig()
	db, err := dao.Connect(cfg)
	if err != nil {
		panic(err)
	}

	taskDao := dao.NewHistoryDao(db)
	go func() {
		SetupCronJob(taskDao)
	}()

	return &HistoryService{historyDao: taskDao}
}

// GetUsageReport 获取使用情况报告
func (s *HistoryService) GetUsageReport() (map[string]map[string]int, error) {
	records, err := s.historyDao.GetAllHistoryRecords()
	if err != nil {
		return nil, err
	}

	report := make(map[string]map[string]int)
	for _, record := range records {
		if _, exists := report[record.ModelName]; !exists {
			report[record.ModelName] = make(map[string]int)
		}
		report[record.ModelName][record.Scene] = record.Count
	}

	return report, nil
}

func (s *HistoryService) IsHistoryExist() bool {
	return s.historyDao.IsHistoryInitialized()
}

// initHistoryData 初始化历史数据
func (s *HistoryService) InitHistoryData() error {
	log.Println("Checking history data initialization status...")

	// 检查是否已经初始化过
	if s.IsHistoryExist() {
		log.Println("History data already initialized")
		return nil
	}

	log.Println("Initializing history data for the first time...")

	path := config.GetHistoryPath()
	records, err := parseHistoryCSV(path)
	if err != nil {
		return fmt.Errorf("parse history CSV failed: %w", err)
	}

	if len(records) == 0 {
		log.Println("No history records found in CSV data")
		return nil
	}

	// 转换为数据库模型
	var historyRecords []dao.HistoryRecord
	now := time.Now()
	for _, r := range records {
		historyRecords = append(historyRecords, dao.HistoryRecord{
			ModelName: r.ModelName,
			Scene:     r.Scene,
			Count:     r.Count,
			CommonModel: dao.CommonModel{
				CreateTime: now,
				UpdateTime: now,
				DelFlag:    0,
			},
		})
	}
	// 插入数据库
	if err := s.historyDao.InsertHistoryRecords(historyRecords); err != nil {
		return fmt.Errorf("insert history records failed: %w", err)
	}

	log.Printf("Successfully initialized %d history records", len(records))
	return nil
}

// 解析 CSV 数据
func parseHistoryCSV(HistoryCSV string) ([]config.HistoryRecord, error) {
	if HistoryCSV == "" {
		return nil, fmt.Errorf("no history CSV data available")
	}

	reader := csv.NewReader(strings.NewReader(HistoryCSV))

	// 读取所有记录
	lines, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("read CSV failed: %w", err)
	}

	// 跳过标题行，解析数据行
	var records []config.HistoryRecord
	for i, line := range lines {
		if i == 0 { // 跳过标题行
			continue
		}

		if len(line) < 3 {
			return nil, fmt.Errorf("invalid CSV format at line %d: expected 3 columns, got %d", i+1, len(line))
		}

		if strings.Contains(line[2], ",") {
			line[2] = strings.ReplaceAll(line[2], ",", "")
		}
		count, err := strconv.Atoi(line[2])
		if err != nil {
			return nil, fmt.Errorf("invalid count value at line %d: %w", i+1, err)
		}

		records = append(records, config.HistoryRecord{
			ModelName: line[0],
			Scene:     line[1],
			Count:     count,
		})
	}

	return records, nil
}
