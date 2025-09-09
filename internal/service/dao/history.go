package dao

import (
	"errors"
	"fmt"
	"gorm.io/gorm"
	"log"
)

func init() {
	registerInjector(func(d *daoInit) {
		setupTableModel(d, &HistoryRecord{})
	})
}

type HistoryDao struct {
	DB *gorm.DB
}

func NewHistoryDao(db *gorm.DB) *HistoryDao {
	if db == nil {
		db = GetDB()
	}
	return &HistoryDao{DB: db}
}

type HistoryRecord struct {
	CommonModel
	ID        uint   `gorm:"primaryKey;autoIncrement;comment:主键ID"`
	ModelName string `gorm:"column:model_name;type:varchar(100);not null;index:idx_model;comment:模型名称"`
	Scene     string `gorm:"column:scene;type:varchar(100);not null;index:idx_scene;comment:应用场景"`
	Count     int    `gorm:"column:count;type:int;not null;default:0;comment:历史调用量"`
}

func (*HistoryRecord) TableName() string {
	return "history_records"
}

// IHistoryDao 接口
type IHistoryDao interface {
	// 获取历史记录
	GetHistoryRecord(model, scene string) (*HistoryRecord, error)

	// 更新历史记录计数
	UpdateHistoryCount(model, scene string, increment int) error

	// 获取所有历史记录
	GetAllHistoryRecords() ([]HistoryRecord, error)

	// 批量更新历史记录
	BatchUpdateHistoryRecords(updates map[string]map[string]int) error

	IsHistoryInitialized() bool

	InsertHistoryRecords(records []HistoryRecord) error
}

var _ IHistoryDao = (*HistoryDao)(nil)

func (dao *HistoryDao) GetHistoryRecord(model, scene string) (*HistoryRecord, error) {
	var record HistoryRecord
	result := dao.DB.
		Where("model_name = ? AND scene = ?", model, scene).
		First(&record)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, fmt.Errorf("get history record failed: %w", result.Error)
	}

	return &record, nil
}

func (dao *HistoryDao) UpdateHistoryCount(model, scene string, increment int) error {
	// 使用原子操作更新计数
	result := dao.DB.Model(&HistoryRecord{}).
		Where("model_name = ? AND scene = ?", model, scene).
		Update("count", gorm.Expr("count + ?", increment))

	if result.Error != nil {
		return fmt.Errorf("update history count failed: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		// 如果记录不存在，创建新记录
		newRecord := HistoryRecord{
			ModelName: model,
			Scene:     scene,
			Count:     increment,
		}
		if err := dao.DB.Create(&newRecord).Error; err != nil {
			return fmt.Errorf("create new history record failed: %w", err)
		}
	}

	return nil
}

func (dao *HistoryDao) GetAllHistoryRecords() ([]HistoryRecord, error) {
	var records []HistoryRecord
	if err := dao.DB.Find(&records).Error; err != nil {
		return nil, fmt.Errorf("get all history records failed: %w", err)
	}
	return records, nil
}

func (dao *HistoryDao) IsHistoryInitialized() bool {
	var count int64
	if err := dao.DB.Model(&HistoryRecord{}).Count(&count).Error; err != nil {
		log.Printf("Failed to check history initialization status: %v", err)
		return false
	}
	return count > 0

}
func (dao *HistoryDao) BatchUpdateHistoryRecords(updates map[string]map[string]int) error {
	// 开启事务
	tx := dao.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()
	log.Println("=======================================更新上周历史数据")
	for model, sceneCounts := range updates {
		for scene, increment := range sceneCounts {
			// 尝试更新现有记录
			result := tx.Model(&HistoryRecord{}).
				Where("model_name = ? AND scene = ?", model, scene).
				Update("count", gorm.Expr("count + ?", increment))

			if result.Error != nil {
				tx.Rollback()
				return fmt.Errorf("update failed for model %s scene %s: %w", model, scene, result.Error)
			}

			if result.RowsAffected == 0 {
				// 记录不存在，插入新记录
				newRecord := HistoryRecord{
					ModelName: model,
					Scene:     scene,
					Count:     increment,
				}
				if err := tx.Create(&newRecord).Error; err != nil {
					tx.Rollback()
					return fmt.Errorf("insert failed for model %s scene %s: %w", model, scene, err)
				}
			}
		}
	}

	return tx.Commit().Error
}

// insertHistoryRecords 插入历史记录
func (dao *HistoryDao) InsertHistoryRecords(records []HistoryRecord) error {
	if len(records) == 0 {
		return nil
	}

	// 使用事务确保数据一致性
	tx := dao.DB.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 批量插入
	chunkSize := 50 // 每次插入的记录数
	for i := 0; i < len(records); i += chunkSize {
		end := i + chunkSize
		if end > len(records) {
			end = len(records)
		}

		chunk := records[i:end]
		if err := tx.Create(&chunk).Error; err != nil {
			tx.Rollback()
			return fmt.Errorf("batch insert failed at chunk %d: %w", i/chunkSize+1, err)
		}
	}

	return tx.Commit().Error
}
