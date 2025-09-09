package ledger

import (
	"context"
	"fmt"
	"github.com/jinzhu/copier"
	"log"
	"monitor/config"
	"monitor/internal/models"
	"monitor/internal/service/dao"
	"strings"
	"time"
)

type LedgerClass int

const (
	// 1、高性能算力及大模型部署情况
	HighLevelLedgerClass LedgerClass = 1
	//2、大模型调用情况
	LargeModelLedgerClass LedgerClass = 2
	//3、大模型支撑场景调用量
	LargeModelSupportLedgerClass LedgerClass = 3
	//4、场景调用模型量明细
	SceneDetailLedgerClass LedgerClass = 4
)

// 返回台账excel给用户下载
// 创建任务
// 获取任务列表（缓存获取元数据）
// 一周按照7天时间戳计算

type TaskDomain struct {
	LedgerData *LedgerData
	Ctx        context.Context
	taskDao    dao.ITaskDao
}

type LedgerResult struct {
	Class LedgerClass
	Data  []interface{} // 实际数据
	Err   error         // 错误信息
}

// 获取台账task列表Get
// 查询台账任务Get
// 获取数据预览post（创建task）
// 生成台账post

func NewTaskDomain(ctx context.Context) *TaskDomain {
	cfg := config.GetDBConfig()
	db, err := dao.Connect(cfg)
	taskDao := dao.NewTokenDao(db)
	if err != nil {
		panic(err)
	}
	historySer := NewHistoryService()
	err = historySer.InitHistoryData()
	if err != nil {
		log.Println(err)
	}
	ledger := NewLedgerData(ctx, historySer)

	return &TaskDomain{
		taskDao:    taskDao,
		LedgerData: ledger,
	}
}

func (t *TaskDomain) UpdateMailTypeByUUID(uuid string, mailType int) error {
	return t.taskDao.UpdateMailTypeByUUID(uuid, mailType)
}

func (t *TaskDomain) GenerateTaskItem(params models.TaskMetaRequest) error {
	var taskMeta dao.TaskMetaData
	copier.Copy(&taskMeta, &params)
	taskMeta.DataType = params.LedgerType
	taskMeta.UUID = params.Uuid
	rs := strings.Join(params.MailReceiver, ";")
	taskMeta.MailReceivers = rs
	millis := params.ExecuteAt
	ti := time.UnixMilli(millis)
	taskMeta.ExecuteAt = ti.UTC()
	err := t.taskDao.CreateTask(&taskMeta)
	log.Println("存入数据库")
	if err != nil {
		log.Println(err)
		return err
	}
	log.Println("存入数据库完成")
	return nil
}

// 获取任务列表
func (t *TaskDomain) GetTaskItems(name string, page int, pageSize int) ([]dao.TaskMetaData, int64, error) {
	//从缓存中获取到task元数据列表
	tasks, total, err := t.taskDao.GetTasksByName(name, page, pageSize)
	if err != nil {
		return nil, 0, err
	}
	return tasks, total, err
}

func (t *TaskDomain) GetTaskItemsWithTime(StartTime int64, EndTime int64, page int, pageSize int) ([]dao.TaskMetaData, int64, error) {
	//从缓存中获取到task元数据列表
	tasks, total, err := t.taskDao.GetTasksByCreateTimeRange(StartTime, EndTime, page, pageSize)
	if err != nil {
		return nil, 0, err
	}
	return tasks, total, err
}

func (t *TaskDomain) GetTaskItemsWithMailType2() ([]dao.TaskMetaData, error) {
	//从缓存中获取到task元数据列表
	tasks, err := t.taskDao.FindFutureTasksWithMailType2()
	if err != nil {
		return nil, err
	}
	return tasks, err
}

// 获取台账任务
func (t *TaskDomain) TaskItems(page int, pageSize int) ([]dao.TaskMetaData, int64, error) {
	tasks, total, err := t.taskDao.GetTaskList(page, pageSize)
	if err != nil {
		return nil, 0, err
	}
	return tasks, total, err
}

// 生成预览数据,返回数据,预览数据仅返回用户使用。
func (t *TaskDomain) GenerateLedgerData(ledgerclass LedgerClass, from, to int64) LedgerResult {
	switch ledgerclass {
	case HighLevelLedgerClass:
		data, err := t.LedgerData.MakeHighLevelModelDetail(from, to)
		if err != nil {
			log.Println(err)
		}
		var ledgerdata []interface{}
		for i := range data {
			ledgerdata = append(ledgerdata, data[i])
		}

		return LedgerResult{
			Class: HighLevelLedgerClass,
			Data:  ledgerdata,
			Err:   nil,
		}

	case LargeModelLedgerClass:
		data, err := t.LedgerData.MakeModelInvokingDetail(from, to)
		if err != nil {
			log.Println(err)
		}
		var ledgerdata []interface{}
		for i := range data {
			ledgerdata = append(ledgerdata, data[i])
		}

		return LedgerResult{
			Class: LargeModelLedgerClass,
			Data:  ledgerdata,
			Err:   nil,
		}

	case LargeModelSupportLedgerClass:
		data, err := t.LedgerData.MakeLargeInvokingDetail(from, to)
		if err != nil {
			log.Println(err)
		}
		var ledgerdata []interface{}
		for i := range data {
			ledgerdata = append(ledgerdata, data[i])
		}
		return LedgerResult{
			Class: LargeModelSupportLedgerClass,
			Data:  ledgerdata,
			Err:   nil,
		}

	case SceneDetailLedgerClass:
		data, err := t.LedgerData.MakeplatformDetail(from, to)
		if err != nil {
			fmt.Println(err)
		}
		var ledgerdata []interface{}
		for i := range data {
			ledgerdata = append(ledgerdata, data[i])
		}
		return LedgerResult{
			Class: SceneDetailLedgerClass,
			Data:  ledgerdata,
			Err:   nil,
		}
	}
	return LedgerResult{}
}

func (d *TaskDomain) GetTaskItemsWithNameAndTime(
	name string,
	from int64, to int64, page, size int,
) ([]dao.TaskMetaData, int64, error) {
	offset := (page - 1) * size
	tasks, total, err := d.taskDao.GetTaskListWithTimeAndName(name, size, offset, from, to)
	if err != nil {
		return nil, 0, err
	}
	return tasks, total, err

}
