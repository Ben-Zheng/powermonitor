package api

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/jinzhu/copier"
	"log"
	"math"
	"monitor/config"
	"monitor/internal/common"
	"monitor/internal/models"
	"monitor/internal/service/dao"
	"monitor/internal/service/email"
	"monitor/internal/service/excel"
	"monitor/internal/service/ledger"
	"monitor/internal/service/task"
	"monitor/internal/types"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type EmailType string

const (
	Immediately EmailType = "立即发送"
	DelaySend   EmailType = "延迟发送"
	Sended      EmailType = "已发送"
	SendInTime  EmailType = "未发送"
	NoSend      EmailType = "不发送"
)

type LedgerService struct {
	Domain        *ledger.TaskDomain
	TaskScheduler *task.DelayedTaskScheduler
	DataMap       map[string]int
}

func NewLedger(ctx context.Context) *LedgerService {
	domain := ledger.NewTaskDomain(ctx)
	//启动任务队列
	taskScheduler := task.NewDelayedTaskScheduler()
	taskScheduler.Start(5)
	tasks, err := domain.GetTaskItemsWithMailType2()
	if err != nil {
		log.Println("未执行任务加入任务队列失败", err)
	}
	if tasks != nil {
		for i := range tasks {
			task := tasks[i]
			now := time.Now().UnixMilli() // 获取当前时间的纳秒时间戳
			executed := task.ExecuteAt.UnixMilli()
			duration := time.Duration(executed-now) * time.Millisecond
			if task.LedgerName == "" {
				continue
			}
			go taskScheduler.Schedule(task.UUID, duration, func(ctx context.Context) error {
				//fileName := fmt.Sprintf("/opt/%s%s.xlsx", "test", time.Now().Format("2006-01-02 15:04:05"))
				emailHost := config.GetServerConfig().EmailHost
				client := email.NewEmailClient(emailHost)
				esbPath := fmt.Sprintf("test/%s", task.LedgerName)
				filePath := filepath.Join("/opt", task.LedgerName)
				title := strings.TrimSuffix(task.LedgerName, ".xlsx")

				emailReq := email.EmailRequest{
					FilePath: filePath,
					EsbPath:  esbPath,
					Title:    title,
					Content:  task.LedgerName,
					Email:    task.MailReceivers,
				}

				err := client.SendEmail(emailReq)
				if err != nil {
					log.Printf("send email failed: %v", err)
					return err
				}

				err = domain.UpdateMailTypeByUUID(task.UUID, 3)
				if err != nil {
					log.Println(err)
					return err
				}
				return nil
			})
		}
	}

	return &LedgerService{
		Domain:        domain,
		TaskScheduler: taskScheduler,
	}
}

// 任务列表
func (t *LedgerService) LedgerTasksList(ctx *gin.Context) {
	result := &common.Result{}
	var params models.TaskListRequest

	if err := ctx.ShouldBindQuery(&params); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid query parameters"})
		return
	}
	// 设置默认值
	if params.Page <= 0 {
		params.Page = 1
	}
	if params.Size <= 0 {
		params.Size = 10 // 默认每页10条
	}
	if params.Size > 100 {
		params.Size = 100 // 限制最大100条
	}
	tasks := make([]dao.TaskMetaData, 0)
	var total int64
	var err error
	switch {
	case params.Name != "" && params.From > 0 && params.To > 0:
		// 新加联合查询方法
		tasks, total, err = t.Domain.GetTaskItemsWithNameAndTime(
			params.Name,
			params.From,
			params.To,
			params.Page,
			params.Size,
		)
	case params.Name != "":
		tasks, total, err = t.Domain.GetTaskItems(params.Name, params.Page, params.Size)
	case params.From > 0 && params.To > 0:
		tasks, total, err = t.Domain.GetTaskItemsWithTime(params.From, params.To, params.Page, params.Size)
	default:
		tasks, total, err = t.Domain.TaskItems(params.Page, params.Size)
	}
	totalPages := int(math.Ceil(float64(total) / float64(params.Size)))

	if err != nil {
		log.Printf("Failed to get task items: %v", err)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve task data"})
		return
	}

	// 计算是否有下一页
	hasNext := params.Page < totalPages

	tasksResps := make([]types.TaskListItemResp, 0)
	for i := range tasks {
		var taskresp types.TaskListItemResp
		copier.Copy(&taskresp, &tasks[i])
		CreatetimeStr := tasks[i].CreateTime.Format("2006-1-2 15:04:05")
		ExecutetimeStr := tasks[i].ExecuteAt.Format("2006-1-2 15:04:05")
		taskresp.CreateTime = CreatetimeStr
		taskresp.ExecuteAt = ExecutetimeStr
		switch tasks[i].MailType {
		case 0:
			taskresp.LedgerStatus = fmt.Sprintf("%s", string(NoSend))
		case 3, 1:
			taskresp.LedgerStatus = fmt.Sprintf("%s(%s)", string(Sended), ExecutetimeStr)
		case 2:
			taskresp.LedgerStatus = fmt.Sprintf("未发送(计划%s)", ExecutetimeStr)
		}
		taskresp.LedgerType = tasks[i].DataType
		tasksResps = append(tasksResps, taskresp)
	}
	// 构建响应
	response := types.PagedResponseTask{
		Page:       params.Page,
		PageSize:   params.Size,
		HasNext:    hasNext,
		TotalPages: totalPages,
		TotalItems: int(total),
		Data:       tasksResps,
	}

	ctx.JSON(http.StatusOK, result.Success(gin.H{
		"data": response,
	}))
}

// 数据预览
func (t *LedgerService) LedgerAllInfo(ctx *gin.Context) {
	result := &common.Result{}
	var params models.DataGenerateReq
	if err := ctx.ShouldBindQuery(&params); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid query parameters"})
		return
	}
	ledgerType := ledger.LedgerClass(params.LedgerType)

	info := t.Domain.GenerateLedgerData(ledgerType, int64(params.From), int64(params.To))
	if info.Err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": info.Err.Error()})
		return
	}

	switch ledgerType {
	case ledger.HighLevelLedgerClass:
		var records []excel.DataRow
		for _, item := range info.Data {
			if row, ok := item.(excel.DataRow); ok {
				records = append(records, row)
			}
		}
		ctx.JSON(http.StatusOK, result.Success(gin.H{
			"data": records,
		}))
		return

	case ledger.LargeModelLedgerClass:
		var records []excel.Invoking
		for _, item := range info.Data {
			if row, ok := item.(excel.Invoking); ok {
				records = append(records, row)
			}
		}
		ctx.JSON(http.StatusOK, result.Success(gin.H{
			"data": records,
		}))
		return

	case ledger.LargeModelSupportLedgerClass:
		var records []excel.ServiceRecord
		for _, item := range info.Data {
			if row, ok := item.(excel.ServiceRecord); ok {
				records = append(records, row)
			}
		}
		ctx.JSON(http.StatusOK, result.Success(gin.H{
			"data": records,
		}))
		return

	case ledger.SceneDetailLedgerClass:
		var records []excel.Record
		for _, item := range info.Data {
			if row, ok := item.(excel.Record); ok {
				records = append(records, row)
			}
		}
		ctx.JSON(http.StatusOK, result.Success(gin.H{
			"data": records,
		}))
		return

	}
	ctx.JSON(http.StatusBadRequest, gin.H{"error": info.Err.Error()})
}

// 台账生成
func (t *LedgerService) GenerateLedger(ctx *gin.Context) {
	result := &common.Result{}
	var params models.LedgerGenerateRequest

	if err := ctx.ShouldBindJSON(&params); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid query parameters"})
		return
	}

	log.Println("GenerateLedger", params)
	// 获得post的数据，并转成excel保存到本地
	ledgerType := ledger.LedgerClass(params.LedgerType)
	var filename string
	hl := excel.NewHighLevel(params.From, params.To)
	switch ledgerType {
	case ledger.HighLevelLedgerClass:
		log.Println("保存文档")
		var records []excel.DataRow
		if err := json.Unmarshal(params.Data, &records); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid query parameters"})
			return
		}
		filename = hl.GenerateLedger(records)
		t.DataMap = hl.DataMap

	case ledger.LargeModelLedgerClass:
		log.Println("进入2")
		var records []excel.Invoking
		if err := json.Unmarshal(params.Data, &records); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid query parameters"})
			return
		}
		log.Println(records)
		h := excel.NewModelInvokingDetail(params.From, params.To)
		filename = h.GenerateServiceInvoking(records, t.DataMap)
	case ledger.LargeModelSupportLedgerClass:
		log.Println("进入3")
		var records []excel.ServiceRecord
		if err := json.Unmarshal(params.Data, &records); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid query parameters"})
			return
		}
		h := excel.NewLargeInvokingexcel(params.From, params.To)
		filename = h.GenerateLedgerExcel(records)
	case ledger.SceneDetailLedgerClass:
		log.Println("进入4")
		var records []excel.Record
		if err := json.Unmarshal(params.Data, &records); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid query parameters"})
			return
		}
		log.Println(records)
		s := excel.NewServiceLedgerDetail(params.From, params.To)
		filename = s.GenerateServiceLedger(records, t.DataMap)
	}

	var ledgerinfo types.GenerateLedgerResp
	ledgerinfo.LedgerName = filename
	ctx.JSON(http.StatusOK, result.Success(gin.H{
		"data": ledgerinfo,
	}))
}

// 任务生成
func (t *LedgerService) GenerateTask(ctx *gin.Context) {
	result := &common.Result{}
	var params models.TaskMetaRequest

	if err := ctx.ShouldBind(&params); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid query parameters"})
		return
	}
	statPeriod := formatStatPeriod(params.From, params.To)
	esbPath := fmt.Sprintf("test/%s", params.LedgerName)
	filePath := filepath.Join("/opt", params.LedgerName)

	var rs string
	id := dao.NewUUID()
	params.Uuid = id
	//1立即发送、2延迟发送
	if params.MailType == 1 || params.MailType == 2 {
		if len(params.MailReceiver) > 0 {
			rs = strings.Join(params.MailReceiver, ";")
			log.Println("邮件收件人：", rs)
		}
		now := time.Now().UnixMilli() // 获取当前时间的纳秒时间戳
		var duration time.Duration
		if params.ExecuteAt > now {
			duration = time.Duration(params.ExecuteAt-now) * time.Millisecond
		} else {
			duration = 0
		}
		go t.TaskScheduler.Schedule(id, duration, func(ctx context.Context) error {
			//fileName := fmt.Sprintf("/opt/%s%s.xlsx", "test", time.Now().Format("2006-01-02 15:04:05"))
			emailHost := config.GetServerConfig().EmailHost
			client := email.NewEmailClient(emailHost)
			log.Println("执行发送邮件")
			title := strings.TrimSuffix(params.LedgerName, ".xlsx")

			emailReq := email.EmailRequest{
				FilePath: filePath,
				EsbPath:  esbPath,
				Title:    title,
				Content:  params.LedgerName,
				Email:    rs,
			}

			err := client.SendEmail(emailReq)
			if err != nil {
				log.Printf("send email failed: %v", err)
				return err
			}
			err = t.Domain.UpdateMailTypeByUUID(id, 3)
			if err != nil {
				log.Println(err)
				return err
			}
			return nil
		})
	}
	//是否需要发送邮件，如果是，加入延时任务
	//now := time.Now().UnixMilli() // 获取当前时间的纳秒时间戳
	//var duration time.Duration
	//if params.ExecuteAt > now {
	//	duration = time.Duration(params.ExecuteAt-now) * time.Millisecond
	//} else {
	//	emailHost := config.GetServerConfig().EmailHost
	//	client := email.NewEmailClient(emailHost)
	//	emailReq := email.EmailRequest{
	//		FilePath: filePath,
	//		EsbPath:  esbPath,
	//		Title:    params.LedgerName,
	//		Content:  params.LedgerName,
	//		Email:    rs,
	//	}
	//
	//	err := client.SendEmail(emailReq)
	//	if err != nil {
	//		log.Printf("send email failed: %v", err)
	//	}
	//
	//	err = t.Domain.UpdateMailTypeByUUID(id, 3)
	//	if err != nil {
	//		log.Println(err)
	//	}
	//}
	//	go t.TaskScheduler.Schedule(id, duration, func(ctx context.Context) error {
	//		//fileName := fmt.Sprintf("/opt/%s%s.xlsx", "test", time.Now().Format("2006-01-02 15:04:05"))
	//		emailHost := config.GetServerConfig().EmailHost
	//		client := email.NewEmailClient(emailHost)
	//
	//		emailReq := email.EmailRequest{
	//			FilePath: filePath,
	//			EsbPath:  esbPath,
	//			Title:    params.LedgerName,
	//			Content:  params.LedgerName,
	//			Email:    rs,
	//		}
	//
	//		err := client.SendEmail(emailReq)
	//		if err != nil {
	//			log.Printf("send email failed: %v", err)
	//			return err
	//		}
	//
	//		err = t.Domain.UpdateMailTypeByUUID(id, 3)
	//		if err != nil {
	//			log.Println(err)
	//			return err
	//		}
	//		return nil
	//	})
	//}

	params.StatPeriod = statPeriod
	err := t.Domain.GenerateTaskItem(params)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}

	ctx.JSON(http.StatusOK, result.Success(gin.H{
		"data": "success",
	}))
}
func (t *LedgerService) DownloadLedger(ctx *gin.Context) {

	var params models.DownloadLedgerReq
	if err := ctx.ShouldBind(&params); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "Invalid query parameters"})
		return
	}
	filePath := filepath.Join("./opt", params.LedgerName)
	// 2. 检查文件是否存在
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "文件不存在",
			"path":  filePath,
		})
		return
	}
	fileName := filepath.Base(filePath)
	ctx.FileAttachment(filePath, fileName)

}

func formatStatPeriod(fromMillis, toMillis int64) string {
	// 处理零值
	if fromMillis == 0 || toMillis == 0 {
		return ""
	}

	// 转换为时间对象
	from := time.UnixMilli(fromMillis)
	to := time.UnixMilli(toMillis)

	fromStr := formatDateTimeWithoutLeadingZero(from)
	toStr := formatDateTimeWithoutLeadingZero(to)

	// 返回统计周期字符串
	return fromStr + "-" + toStr
}

func formatDateTimeWithoutLeadingZero(t time.Time) string {
	// 直接使用标准库的格式化方法
	return t.Format("2006.1.2 15:04:05") // 使用标准库的预定义格式
}
