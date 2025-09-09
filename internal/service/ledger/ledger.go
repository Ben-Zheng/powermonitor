package ledger

import (
	"context"
	"github.com/jinzhu/copier"
	"log"
	"math"
	"monitor/internal/service/excel"
	"monitor/internal/service/gpu"
	"monitor/util"
	"strings"
)

type LedgerData struct {
	Ctx            context.Context
	modelLedger    *ModelLedger
	sceneLedger    *SceneLedger
	from           int64
	to             int64
	historyService *HistoryService
}

func NewLedgerData(ctx context.Context, history *HistoryService) *LedgerData {
	modelLedger := NewModelLedger()
	sceneLedger := NewSceneLedger(ctx)
	return &LedgerData{
		Ctx:            ctx,
		modelLedger:    modelLedger,
		sceneLedger:    sceneLedger,
		historyService: history,
	}
}

type LargeModelServiceResp struct {
	ModelName        string `json:"modelName"`
	ApplyConcurrency int64  `json:"applyConcurrency"`
	InvokingCount    int64  `json:"InvokingCount"`
	EnvName          string `json:"envName"`
	CallModelName    string `json:"callModelName"`
}

type InteResp struct {
	CallModelName      string `json:"callModelName"`
	AppScenarioName    string `json:"appScenarioName"`
	ApisixScenarioName string `json:"apisixScenarioName"`
	CallModelId        string `json:"callModelId"`
	DevDept            string `json:"devDept"`
	DevManager         string `json:"devManager"`
	EnvAlias           string `json:"envAlias"`
	EnvName            string `json:"envName"`
	ModelName          string `json:"modelName"`
	Token              string `json:"token"`
	MaxConcurrency     int64  `json:"maxConcurrency"`
	CountInvoking      int64  `json:"countInvoking"`
	TotalInvoking      int64  `json:"totalInvoking"`
	InvokingLastWeek   int64  `json:"invokingLastWeek"`
	InvokingThisWeek   int64  `json:"invokingThisWeek"`
	InvokingSuccess    int64  `json:"invokingSuccess"`
	InvokingChange     int64  `json:"invokingChange"`
	InvokingThisPeriod int64  `json:"invokingThisPeriod"`
	InvokingHistory    int64  `json:"invokingHistory"`
	InvokingUntilNow   int64  `json:"invokingUntilNow"`
	AppMode            string `json:"appMode"`
	CallMethod         string `json:"callMethod"`
}

type ModelLedgerResp struct {
	TotalPvalue    float64
	ModelName      string //显卡型号
	NodeNum        int
	Corenum        int
	Pvalue         float64
	Model          string //模型名称
	UsedPvalue     float64
	UsedCards      int
	MaxConcurrency int64
	Env            string
	CallModelName  string
	ClusterName    string
}

// 算力分布情况台账
func (l *LedgerData) GetModelComputingDetail(from, to int64) ([]ModelLedgerResp, error) {
	queryStr := gpu.NewQueryExpr()
	nowfrom, nowto := util.GetTenMinutesAgoTimestamps()
	details, err := queryStr.Getmodel_node_view(l.Ctx, nowfrom, nowto)
	if err != nil {
		return nil, err
	}
	sceneManager, err := l.sceneLedger.GetSceneInfoMap("callmodelname")

	//total算力查询废弃
	//GPU_Pvalue, err := queryStr.GetTotalNvidiaPvalue(l.Ctx, nowfrom, nowto)
	//NPU_Pvalue, err := queryStr.GetTotalAscendPvalue(l.Ctx, nowfrom, nowto)

	modelsLedgerResp := make([]ModelLedgerResp, 0)
	for i := range details {
		var modelLedgerResp ModelLedgerResp
		detail := details[i]
		modelName := detail.GPUName
		usedCards := detail.Core
		usedPvalue := detail.Pvalue
		label := detail.GPUName

		modelLedgerResp.Corenum = detail.CardsNum
		modelLedgerResp.NodeNum = detail.NodesNum
		modelLedgerResp.Pvalue = detail.Pvalue
		modelLedgerResp.TotalPvalue = detail.TotalPvalue

		lowerModelName := strings.ToLower(modelName)
		if _, exist := sceneManager[lowerModelName]; exist {
			modelLedgerResp.CallModelName = sceneManager[modelName].CallModelName
		}
		modelLedgerResp.Model = detail.Label_llm_model
		modelLedgerResp.UsedCards = usedCards
		modelLedgerResp.UsedPvalue = math.Round(usedPvalue*100) / 100
		modelLedgerResp.ModelName = label
		modelsLedgerResp = append(modelsLedgerResp, modelLedgerResp)
	}
	return modelsLedgerResp, nil
}

func sumInnerMapValues(data map[string]map[string]int64) map[string]int64 {
	result := make(map[string]int64)

	for outerKey, innerMap := range data {
		sum := int64(0)
		for _, value := range innerMap {
			sum += value
		}
		result[outerKey] = sum
	}

	return result
}

// 大模型调用量情况
func (l *LedgerData) MakeLedgerLargeModel(from int64, to int64) ([]LargeModelServiceResp, error) {
	//获取数据
	sceneManager, err := l.sceneLedger.GetSceneInfoMap("scene")
	if err != nil {
		log.Println(err)
		return nil, err
	}

	modelInfo, err := l.modelLedger.GetSuccessInvokingBySceneModel(from, to)
	if err != nil {
		log.Println(err)
		return nil, err
	}
	sceneInfo := sumInnerMapValues(modelInfo)

	modelCount := make([]LargeModelServiceResp, 0)
	for scene := range sceneInfo {
		item, exist := sceneManager[scene]
		if !exist {
			continue
		}
		var countScene int64
		var lmResp LargeModelServiceResp

		countScene = sceneInfo[scene]
		lmResp.ApplyConcurrency = item.MaxConcurrency
		lmResp.EnvName = item.EnvName
		lmResp.CallModelName = item.CallModelName
		lmResp.ModelName = item.ModelName
		lmResp.InvokingCount = countScene
		modelCount = append(modelCount, lmResp)
	}

	return modelCount, nil
}

func (l *LedgerData) MakeLedgerIntelligent(from int64, to int64) ([]InteResp, error) {
	//获取数据
	sceneManager, err := l.sceneLedger.GetSceneInfoMap("scene")
	if err != nil {
		log.Println(err)
		return nil, err
	}
	sInfo, err := l.modelLedger.GetSuccessInvokingBySceneModel(from, to)
	sceneInfo := sumInnerMapValues(sInfo)
	//InvokingMap, err := l.modelLedger.GetSuccessInvokingByModelScene(from, to)

	if err != nil {
		log.Println(err)
		return nil, err
	}
	//start, end := util.GetLastYearTimestamps()
	//invokingHistory, err := l.modelLedger.GetSuccessInvokingByModelScene(start, end)

	IntelResps := make([]InteResp, 0)
	for k, v := range sceneInfo {
		item, exist := sceneManager[k]
		if !exist {
			continue
		}
		var intellResp InteResp
		copier.Copy(&intellResp, item)
		intellResp.CountInvoking = v
		IntelResps = append(IntelResps, intellResp)

	}
	return IntelResps, nil
}

func (l *LedgerData) MakeLedgerLargeModelDetail(from int64, to int64) ([]InteResp, error) {
	//获取数据
	sceneManager, err := l.sceneLedger.GetSceneInfoMap("scene")
	if err != nil {
		log.Println(err)
		return nil, err
	}

	log.Println(sceneManager)
	//上周调用
	LastWeek_sceneInfo, err := l.modelLedger.GetLastWeekInvokingBySceneModel(from, to)
	if err != nil {
		log.Println(err)
		return nil, err
	}
	lasweekInvoking := sumInnerMapValues(LastWeek_sceneInfo)

	//start, end := util.GetLastYearTimestamps()
	//invokingHistory, err := l.modelLedger.GetSuccessInvokingBySceneModel(start, end)

	//本期调用
	s, err := l.modelLedger.GetSuccessInvokingBySceneModel(from, to)
	if err != nil {
		log.Println(err)
		return nil, err
	}
	sceneInfo := sumInnerMapValues(s)
	lmResps := make([]InteResp, 0)

	for k, v := range sceneInfo {
		item, exist := sceneManager[k]
		if !exist {
			continue
		}

		var lmResp InteResp
		lmResp.ModelName = item.ModelName
		lmResp.Token = k
		lmResp.ApisixScenarioName = item.AppScenarioName
		lmResp.DevManager = item.DevManager
		lmResp.DevDept = item.DevDept
		lmResp.EnvAlias = item.EnvAlias
		lmResp.EnvName = item.EnvName
		lmResp.ModelName = item.ModelName
		lmResp.MaxConcurrency = item.MaxConcurrency
		lmResp.AppScenarioName = item.AppScenarioName
		lmResp.AppMode = item.AppMode
		lmResp.InvokingLastWeek = lasweekInvoking[k]
		lmResp.CallModelName = item.CallModelName
		//lmResp.InvokingHistory = getInvokingHistory(invokingHistory, k, item.ModelName)
		lmResp.InvokingThisPeriod = v
		lmResp.InvokingChange = lmResp.InvokingThisPeriod - lmResp.InvokingLastWeek
		lmResps = append(lmResps, lmResp)
	}

	return lmResps, nil
}
func calculateComputeP(rows []excel.DataRow) []excel.DataRow {

	// 1. 按环境分组计算算力总和
	sumByEnv := make(map[string]float64)
	for _, row := range rows {
		sumByEnv[row.Env] += row.GPUModelPvalue
	}

	// 2. 更新每个数据行的 ComputeP
	for i := range rows {
		rows[i].ComputeP = sumByEnv[rows[i].Env]
	}

	return rows
}

// 生成下列的四种台账
// 1、高性能算力及大模型部署情况
func (l *LedgerData) MakeHighLevelModelDetail(from, to int64) ([]excel.DataRow, error) {
	ComputingModel, err := l.GetModelComputingDetail(from, to)

	if err != nil {
		log.Println(err)
		return nil, err
	}

	datas := make([]excel.DataRow, 0)
	for i := range ComputingModel {
		detail := ComputingModel[i]
		var data excel.DataRow
		//测试环境
		data.Env = "测试环境"
		data.Model = detail.ModelName
		data.ModelUsed = detail.Model
		data.CardNum = detail.Corenum
		data.GPUModelPvalue = detail.TotalPvalue
		data.ServerNum = detail.NodeNum
		data.UsedCompute = detail.UsedPvalue
		data.UsedCard = detail.UsedCards
		//if detail.CallModelName != "" {
		//	data.ModelUsed = detail.CallModelName
		//}
		datas = append(datas, data)
	}
	datas = calculateComputeP(datas)
	return datas, nil
}
func (l *LedgerData) MakeLargeInvokingDetail(from, to int64) ([]excel.ServiceRecord, error) {
	LedgerInfo, err := l.MakeLedgerIntelligent(from, to)
	if err != nil {
		log.Println(err)
		return nil, err
	}

	history, err := l.historyService.GetUsageReport()
	if err != nil {
		log.Println(err)
	}

	var callVolumehistory int
	datas := make([]excel.ServiceRecord, 0)
	for i := range LedgerInfo {
		detail := LedgerInfo[i]
		var data excel.ServiceRecord
		data.Model = detail.CallModelName
		data.Scene = detail.AppScenarioName
		data.Department = detail.DevDept
		data.ResponsiblePerson = detail.DevManager
		data.CallVolume = int(detail.CountInvoking)
		data.Concurrency = int(detail.MaxConcurrency)
		data.AppMode = detail.AppMode
		data.SerialNumber = i + 1
		data.Environment = "测试环境"
		data.CallMethod = detail.CallMethod

		if l.judginghistory(detail.CallModelName, detail.AppScenarioName, history) {
			callVolumehistory = history[detail.CallModelName][detail.AppScenarioName]
		} else {
			callVolumehistory = 0
		}
		//累计调用量
		data.CallHistory = int(detail.CountInvoking) + callVolumehistory

		datas = append(datas, data)
	}
	return datas, nil
}
func (l *LedgerData) MakeplatformDetail(from, to int64) ([]excel.Record, error) {
	LedgerInfo, err := l.MakeLedgerLargeModelDetail(from, to)
	if err != nil {
		log.Println(err)
		return nil, err
	}

	history, err := l.historyService.GetUsageReport()
	if err != nil {
		log.Println(err)
	}

	datas := make([]excel.Record, 0)
	for i := range LedgerInfo {
		detail := LedgerInfo[i]
		var data excel.Record
		data.Model = detail.CallModelName
		data.Environment = "测试环境"
		data.Department = detail.DevDept //字段部门为开发部门，当前无法获取需求部门。
		data.CallVolume = int(detail.InvokingThisPeriod)
		data.ResponsiblePerson = detail.DevManager
		data.Scene = detail.AppScenarioName
		data.Concurrency = int(detail.MaxConcurrency)
		data.InvokingLastWeek = detail.InvokingLastWeek

		if l.judginghistory(detail.CallModelName, detail.AppScenarioName, history) {
			data.InvokingHistory = int64(history[detail.CallModelName][detail.AppScenarioName])
		} else {
			data.InvokingHistory = 0
		}
		data.InvokingUntilThisWeek = detail.InvokingThisPeriod + data.InvokingHistory

		data.InvokingChange = detail.InvokingChange
		datas = append(datas, data)
	}

	return datas, nil
}

func (l *LedgerData) judginghistory(model string, scene string, history map[string]map[string]int) bool {
	if _, exist := history[model]; exist {
		if _, exist = history[model][scene]; exist {
			return true
		}
	}
	return false
}

func (l *LedgerData) MakeModelInvokingDetail(from, to int64) ([]excel.Invoking, error) {
	LedgerInfo, err := l.MakeLedgerLargeModel(from, to)
	if err != nil {
		log.Println(err)
		return nil, err
	}

	datas := make([]excel.Invoking, 0)

	for i := range LedgerInfo {
		detail := LedgerInfo[i]
		var data excel.Invoking
		data.Model = detail.CallModelName
		data.Success = int(detail.InvokingCount) //成功调用次数
		data.Environment = "测试环境"
		data.Concurrency = int(detail.ApplyConcurrency) //申请并发数
		datas = append(datas, data)
	}
	return datas, nil
}
