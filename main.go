package main

import (
	"context"
	"fmt"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"log"
	"monitor/config"
	"monitor/internal/api"
	"monitor/internal/service/scene"
	"time"
)

func main() {

	if err := config.InitConfig(); err != nil {
		log.Fatalf("无法加载配置文件: %v", err)
	}

	svc := api.NewServiceContext()
	engine := gin.Default()
	grafanaConf := config.Grafana
	iGrafanaService := scene.NewGrafanaService(&grafanaConf)
	sc := api.NewScene(iGrafanaService)
	ms := api.NewModelReq(iGrafanaService)
	lg := api.NewLedger(context.Background())
	sl := api.NewSearchRequest(context.Background())

	// 配置CORS中间件
	DataMap := make(map[string]int)
	lg.DataMap = DataMap
	engine.Use(cors.New(cors.Config{
		// 允许的域名列表
		AllowOriginFunc: func(origin string) bool {
			return true // 无限制接受任何来源
		},

		// 允许的HTTP方法
		AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"},

		// 允许的请求头
		AllowHeaders: []string{
			"Authorization",
			"Content-Type",
			"Origin",
			"Accept",
			"X-Requested-With",
			"Accept",
			"Referer", // 显式添加 Referer
			"User-Agent",
			// 添加正则表达式捕获所有请求头
			".*",
		},
		// 暴露所有响应头
		ExposeHeaders: []string{
			"Content-Length",
			"Content-Type",
			"Authorization",
			"Set-Cookie",    // 需要特殊处理的头
			"Location",      // 重定向时需要
			"Access-Token",  // 如有自定义token
			"Refresh-Token", // 如有刷新token
			// 正则表达式匹配所有响应头
			".*",
		},
		// 是否允许携带凭证
		AllowCredentials: true,

		// 预检请求缓存时间
		MaxAge: 12 * time.Hour,

		AllowWildcard: true,

		// 允许WebSockets
		AllowWebSockets: true,

		// 允许文件上传
		AllowFiles: false,
	}))
	{
		monitor := engine.Group("/apis/gpu.monitor.io/monitor/list")
		monitor.Use(api.MakeToken())
		monitor.GET("/clusterinfo", svc.ListCluster)
		monitor.GET("/clustername", svc.ListClusterName)
		monitor.GET("/nodesinfo", svc.ListNodes)
		monitor.GET("/clusterdetail", svc.ClusterDetail)
		monitor.GET("/nodedetail", svc.NodeDetail)

		scene := engine.Group("/apis/gpu.monitor.io/scene")
		scene.Use(api.MakeToken())
		scene.GET("/list", sc.CountScenes)
		scene.GET("/models", sc.CountModels)
		scene.GET("/details", sc.CountModelDetail)

		model := engine.Group("/apis/gpu.monitor.io/model")
		model.Use(api.MakeToken())
		model.GET("/list", ms.ModelCards)         //外部模型列表
		model.GET("/logs", ms.ModelLogs)          //模型对应场景详情中的Logs
		model.GET("/timerecord", ms.ModelReqTime) //模型对应场景调用次数趋势
		model.GET("/details", ms.ModelDetail)     //模型对应场景

		ledger := engine.Group("/apis/gpu.monitor.io/ledger")
		ledger.Use(api.MakeToken())
		ledger.GET("/tasklist", lg.LedgerTasksList)   //任务列表
		ledger.GET("/Preview", lg.LedgerAllInfo)      //台账预览
		ledger.GET("/download", lg.DownloadLedger)    //下载台账
		ledger.POST("/saveledger", lg.GenerateLedger) //生成台账
		ledger.POST("/savetask", lg.GenerateTask)     //生成任务

		//日志查询
		search := engine.Group("/apis/gpu.monitor.io/log")
		// 集群相关API
		search.GET("/clusters", sl.GetClusters)
		// 命名空间相关API
		search.GET("/namespaces/:cluster", sl.GetNamespaces)
		// 节点相关API
		search.GET("/nodes/:cluster", sl.GetNodes)
		// filepath相关API
		search.GET("/filepath/:cluster/:node", sl.GetFilePath)
		// 容器组相关API
		search.GET("/pods/:cluster/:namespace", sl.GetPods)
		// 容器相关API
		search.GET("/containers/:cluster/:namespace/:pod", sl.GetContainers)

		search.POST("/query", sl.PostQuery)         //模型查询
		search.POST("/histogram", sl.PostHistogram) //模型柱状图查询
		search.POST("/container/context", sl.LogContext)
		search.POST("/container/export", sl.LogExporter)
	}

	addr := fmt.Sprintf(":%d", config.GetServerConfig().Port)
	engine.Run(addr)
}
