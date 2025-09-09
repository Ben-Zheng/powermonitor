package ledger

import (
	"context"
	"github.com/robfig/cron/v3"
	"log"
	"monitor/config"
	"monitor/internal/service/dao"
	"monitor/internal/service/es"
	"monitor/util"
)

// 获取每周更新数据的方法（假设您有自己的数据源）
func getWeeklyUpdates() map[string]map[string]int {
	appConfig := config.GetEsConfig()
	ec := es.NewESService(appConfig)
	from, to, err := util.GetFridayTimestamps()
	if err != nil {
		log.Println("获取定时任务时间戳失败", err)
	}
	dataMap, err := ec.Count(from, to, "success", "onAuth", "")
	if err != nil {
		log.Println("获取定时任务数据失败", err)
	}

	client := NewSceneLedger(context.Background())

	sceneManager, err := client.GetSceneInfoMap("scene")
	if err != nil {
		log.Println("获取定时任务数据失败", err)
	}

	bigMap := make(map[string]map[string]int)
	for k, v := range dataMap {
		//k：token v：[model]调用
		sceneInfo, exists := sceneManager[k]
		if !exists {
			log.Printf("警告: 未找到token %s 对应的场景信息", k)
			continue
		}

		modelName := sceneInfo.ModelName
		invoking := v[modelName]
		scene := sceneInfo.AppScenarioName

		if _, exist := bigMap[modelName]; !exist {
			bigMap[modelName] = make(map[string]int)
		}
		bigMap[modelName][scene] = int(invoking)
	}
	return bigMap
}

// 每周更新任务
func weeklyUpdateTask(dao *dao.HistoryDao) {
	log.Println("开始执行每周更新任务...")
	updates := getWeeklyUpdates()
	log.Println("=======================================获取上周历史数据")
	log.Println(updates)

	if err := dao.BatchUpdateHistoryRecords(updates); err != nil {
		log.Printf("每周更新任务失败: %v", err)
	} else {
		log.Println("每周更新任务完成")
	}
}

// 初始化定时任务
func SetupCronJob(dao *dao.HistoryDao) {
	c := cron.New()

	_, err := c.AddFunc(config.GetServerConfig().CronTime, func() {
		weeklyUpdateTask(dao)
	})
	if err != nil {
		log.Fatalf("添加定时任务失败: %v", err)
	}

	// 启动cron
	c.Start()
	log.Println("定时任务模块启动，计划每周五中午14点执行更新")

}
