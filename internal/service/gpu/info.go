package gpu

import (
	"context"
	"fmt"
	"log"
	"math"
	"monitor/config"
	"monitor/internal/types"
	"monitor/util"
	"strings"
)

type PvalueDetailResp struct {
	NodesNum    int
	Pvalue      float64
	TotalPvalue float64
	Cards       int
}

type QueryExpr struct {
}

func NewQueryExpr() *QueryExpr {
	return &QueryExpr{}
}
func GetClusterType(ctx context.Context, clusterId string, fromstamp, tostamp int64) string {
	client := NewQueryGrafana(fromstamp, tostamp, ctx, config.GetGrafanaQueryConfig().ClusterBaseURL)
	result, err := client.Getinfo("kpanda_gpu_count")
	if err != nil {
		fmt.Println(err)
	}
	clusterMap := make(map[string]string)
	for i := range result.Matrix {
		mode := result.Matrix[i].Metric.Mode
		cluster := result.Matrix[i].Metric.Cluster
		clusterMap[cluster] = mode
	}
	return clusterMap[clusterId]
}

func (q *QueryExpr) GetTotalNvidiaPvalue(ctx context.Context, from, to int64) (map[string]*PvalueDetailResp, error) {
	client := NewQueryGrafana(from, to, ctx, config.GetGrafanaQueryConfig().ClusterBaseURL)
	expr := q.makeExprTotalCoreGPU()
	result, err := client.Getinfo(expr)

	if err != nil {
		log.Println(err)
		return nil, err
	}
	if result == nil || len(result.Matrix) == 0 {
		return nil, err
	}

	infoMap := make(map[string]*PvalueDetailResp)
	for i := range result.Matrix {
		data := util.ExtractValues(result.Matrix[i].Values)
		avgData, _ := util.CalculateMedian(data)
		label := result.Matrix[i].Metric.ModelName
		ruleMap := client.GetRule()

		if _, exists := infoMap[label]; !exists {
			infoMap[label] = &PvalueDetailResp{}
		}

		addPvalue := float64(avgData) * ruleMap[strings.ToLower(label)]
		infoMap[label].Pvalue += addPvalue
		infoMap[label].NodesNum++
		infoMap[label].Cards += avgData
	}
	return infoMap, nil
}

func (q *QueryExpr) GetTotalAscendPvalue(ctx context.Context, from, to int64) (map[string]*PvalueDetailResp, error) {
	client := NewQueryGrafana(from, to, ctx, config.GetGrafanaQueryConfig().ClusterBaseURL)
	expr := q.makeExprTotalCoreNPU()
	result, err := client.Getinfo(expr)

	if err != nil {
		log.Println(err)
		return nil, err
	}
	if result == nil || len(result.Matrix) == 0 {
		return nil, err
	}
	infoMap := make(map[string]*PvalueDetailResp)
	for i := range result.Matrix {
		data := util.ExtractValues(result.Matrix[i].Values)
		avgData, _ := util.CalculateMedian(data)
		label := result.Matrix[i].Metric.Model_Name
		ruleMap := client.GetRule()

		if _, exists := infoMap[label]; !exists {
			infoMap[label] = &PvalueDetailResp{}
		}

		addPvalue := float64(avgData) * ruleMap[strings.ToLower(label)]
		infoMap[label].Pvalue += addPvalue
		infoMap[label].NodesNum++
		infoMap[label].Cards += avgData
	}
	return infoMap, nil
}
func mergeModelNodeViews(modelViewDetails []types.ModelNodeViewDetails) []types.ModelNodeViewDetails {
	// 创建合并用的map，键为Label_llm_model+Resource的组合
	mergeMap := make(map[string]types.ModelNodeViewDetails)

	for _, item := range modelViewDetails {
		// 创建唯一键（Label_llm_model + Resource）
		key := item.Label_llm_model + "|" + item.Resource

		// 检查是否已存在相同键值的条目
		if existing, found := mergeMap[key]; found {
			// 累加Core和Pvalue
			existing.Core += item.Core
			existing.Pvalue += item.Pvalue
			mergeMap[key] = existing
		} else {
			// 首次出现，直接存入map
			mergeMap[key] = item
		}
	}

	log.Println(mergeMap)
	// 将map转换回切片
	result := make([]types.ModelNodeViewDetails, 0, len(mergeMap))
	for _, v := range mergeMap {
		result = append(result, v)
	}

	return result
}

func (q *QueryExpr) getNpuMap(ctx context.Context, fromstamp, tostamp int64) map[string]string {
	client := NewQueryGrafana(fromstamp, tostamp, ctx, config.GetGrafanaQueryConfig().ClusterBaseURL)
	nodeMap := make(map[string]string)
	ntypeExpr := q.makeExprModelType("npu")
	nGPUType, err := client.Getinfo(ntypeExpr)
	log.Println(err)
	for i := range nGPUType.Matrix {
		info := nGPUType.Matrix[i]
		node := info.Metric.Node
		tInfo := info.Metric.Model_Name
		nodeMap[node] = tInfo
	}
	return nodeMap
}

func (q *QueryExpr) getGpuMap(ctx context.Context, fromstamp, tostamp int64) map[string]string {
	client := NewQueryGrafana(fromstamp, tostamp, ctx, config.GetGrafanaQueryConfig().ClusterBaseURL)
	nodeMap := make(map[string]string)
	//分别获取节点的gpu型号
	gtypeExpr := q.makeExprModelType("gpu")
	GPUType, err := client.Getinfo(gtypeExpr)
	log.Println(err)
	for i := range GPUType.Matrix {
		info := GPUType.Matrix[i]
		node := info.Metric.Node
		tInfo := info.Metric.ModelName
		nodeMap[node] = tInfo
	}
	return nodeMap
}
func mergeMaps(map1, map2 map[string]string) map[string]string {
	merged := make(map[string]string)

	// 将第一个map的所有键值对添加到新map中
	for k, v := range map1 {
		merged[k] = v
	}

	// 将第二个map的所有键值对添加到新map中
	// 如果存在相同的键，第二个map的值会覆盖第一个map的值
	for k, v := range map2 {
		merged[k] = v
	}

	return merged
}

func (q *QueryExpr) GetQueryModel(ctx context.Context, fromstamp, tostamp int64) ([]types.PodQuery, error) {

	expr := q.makeExprchip_info_model_core_utilization()
	client := NewQueryGrafana(fromstamp, tostamp, ctx, config.GetGrafanaQueryConfig().ClusterBaseURL)
	//client.SetStep(10080)
	result, err := client.Getinfo(expr)
	if err != nil {
		log.Println(err)
		return nil, err
	}
	podQuerys := make([]types.PodQuery, 0)

	for i := range result.Matrix {
		var modelQuery types.PodQuery
		info := result.Matrix[i]
		modelQuery.Label_llm_model = info.Metric.Label_llm_model
		modelQuery.ClusterName = info.Metric.ClusterName
		modelQuery.Resource = info.Metric.Resource
		modelQuery.Namespace = info.Metric.Namespace
		modelQuery.Container = info.Metric.Container
		podQuerys = append(podQuerys, modelQuery)
	}
	return podQuerys, nil
}

func (q *QueryExpr) Getmodel_node_view(ctx context.Context, fromstamp, tostamp int64) ([]types.ModelNodeViewDetails, error) {
	npuMap := q.getNpuMap(ctx, fromstamp, tostamp)
	gpuMap := q.getGpuMap(ctx, fromstamp, tostamp)
	nodeMap := mergeMaps(gpuMap, npuMap)

	expr := q.makeExprchip_info_model_core_utilization()
	client := NewQueryGrafana(fromstamp, tostamp, ctx, config.GetGrafanaQueryConfig().ClusterBaseURL)
	//client.SetStep(10080)
	result, err := client.Getinfo(expr)
	if err != nil {
		log.Println(err)
		return nil, err
	}
	modelViewDetails := make([]types.ModelNodeViewDetails, 0)
	log.Println("========================================", len(result.Matrix))
	totalPMap := make(map[string]float64, 0)
	totalNodes := make(map[string]map[string]struct{})
	totalCards := make(map[string]int, 0)

	for i := range result.Matrix {
		var model_view_detail types.ModelNodeViewDetails

		modelName := result.Matrix[i].Metric.Label_llm_model
		node := result.Matrix[i].Metric.Node

		data := util.ExtractValues(result.Matrix[i].Values)
		mediaData, _ := util.CalculateMedian(data)

		model_view_detail.Label_llm_model = modelName
		model_view_detail.Core = mediaData
		model_view_detail.Resource = result.Matrix[i].Metric.Resource
		gpuName := nodeMap[node]
		ruleMap := client.GetRule()
		pvalue := ruleMap[strings.ToLower(gpuName)] * float64(mediaData)
		model_view_detail.Pvalue = math.Round(pvalue*100) / 100
		model_view_detail.GPUName = gpuName
		modelViewDetails = append(modelViewDetails, model_view_detail)

		if _, exist := totalPMap[gpuName]; !exist {
			totalPMap[gpuName] = pvalue
		} else {
			totalPMap[gpuName] += pvalue
		}

		if _, exist := totalCards[gpuName]; !exist {
			totalCards[gpuName] = mediaData
		} else {
			totalCards[gpuName] += mediaData
		}

		if _, exist := totalNodes[gpuName]; !exist {
			totalNodes[gpuName] = make(map[string]struct{})
		} else {
			totalNodes[gpuName][node] = struct{}{}
		}
	}
	log.Println(modelViewDetails)
	modelViewDetails = mergeModelNodeViews(modelViewDetails)

	for i := range modelViewDetails {
		modelViewDetails[i].TotalPvalue = totalPMap[modelViewDetails[i].GPUName]
		modelViewDetails[i].CardsNum = totalCards[modelViewDetails[i].GPUName]
		modelViewDetails[i].NodesNum = len(totalNodes[modelViewDetails[i].GPUName])
	}
	return modelViewDetails, nil
}

func (q *QueryExpr) makeTotalExpr(modelName, info, level, kind, clusterId, nodeId string) string {
	var model string
	var expr string
	if strings.Contains(modelName, "Nvidia") {
		model = "DCGM_FI_DEV_FB_TOTAL"
	} else if strings.Contains(modelName, "Ascend") {
		model = "npu_chip_info_hbm_total_memory"
		info = strings.ReplaceAll(info, "modelName", "model_name")
	}
	if level == "all" {
		expr = fmt.Sprintf("%s by (%s) (%s{cluster!=\"\"})", kind, info, model)
	} else if level == "cluster" {
		expr = fmt.Sprintf("%s by (%s) (%s{cluster=\"%s\"})", kind, info, model, clusterId)
	} else if level == "node" {
		expr = fmt.Sprintf("%s by (%s) (%s{cluster=\"%s\",node=\"%s\"})", kind, info, model, clusterId, nodeId)
	} else if level == "allnode" {
		expr = fmt.Sprintf("%s by (%s) (%s{cluster=\"%s\",node!=\"\"})", kind, info, model, clusterId)
	}
	return expr
}

func (q *QueryExpr) makeUsedExpr(modelName, info, level, kind, clusterId, nodeId string) string {
	var model string
	var expr string
	if strings.Contains(modelName, "Nvidia") {
		model = "DCGM_FI_DEV_FB_USED"
	} else if strings.Contains(modelName, "Ascend") {
		model = "npu_chip_info_hbm_used_memory"
		info = strings.ReplaceAll(info, "modelName", "model_name")
	}

	if level == "all" {
		expr = fmt.Sprintf("%s by (%s) (%s{cluster!=\"\"})", kind, info, model)

	} else if level == "cluster" {
		expr = fmt.Sprintf("%s by (%s) (%s{cluster=\"%s\"})", kind, info, model, clusterId)

	} else if level == "node" {
		expr = fmt.Sprintf("%s by (%s) (%s{cluster=\"%s\",node=\"%s\"})", kind, info, model, clusterId, nodeId)

	} else if level == "allnode" {
		expr = fmt.Sprintf("%s by (%s) (%s{cluster=\"%s\",node!=\"\"})", kind, info, model, clusterId)
	}
	return expr
}

func (q *QueryExpr) makeExprKpandaCluster(modelName string, clusterId string) string {
	var expr string
	if modelName == "clusters" {
		expr = fmt.Sprintf("kpanda_gpu_allocated")
	} else if modelName == "cluster" {
		expr = fmt.Sprintf("kpanda_gpu_allocated{cluster=\"%s\"}", clusterId)
	}
	return expr
}

func (q *QueryExpr) makeExprKpandaNode(clusterId string, node string) string {
	expr := fmt.Sprintf("kpanda_gpu_allocated{cluster=\"%s\",node=\"%s\"}", clusterId, node)
	return expr
}

func (q *QueryExpr) makeExprKpandainfo_utilization(clusterId string, node string) string {
	expr := fmt.Sprintf("kpanda_gpu_pod_utilization{cluster=\"%s\",node=\"%s\"}", clusterId, node)
	return expr
}

func (q *QueryExpr) makeExprchip_info_utilization(clusterId string, node string) string {
	expr := fmt.Sprintf("npu_chip_info_utilization{cluster=\"%s\",node=\"%s\"}", clusterId, node)
	return expr
}

func (q *QueryExpr) makeExprchip_info_model_core_utilization() string {
	expr := fmt.Sprintf("kube_pod_container_resource_requests{resource=~\"huawei_com_Ascend.*|nvidia_com_gpu.*\"} " +
		" * on(namespace, pod) group_left(label_llm_model, node, host_ip) (kube_pod_info * on(namespace, pod) group_left(label_llm_model) kube_pod_labels{label_llm_model!=\"\"})")
	return expr
}

func (q *QueryExpr) makeExprModelType(modelType string) string {
	var expr string
	if modelType == "gpu" {
		expr = fmt.Sprintf("DCGM_FI_DEV_FB_USED")
	} else {
		expr = fmt.Sprintf("npu_chip_info_hbm_used_memory")
	}
	return expr
}
func (q *QueryExpr) makeExprTotalCoreGPU() string {
	expr := fmt.Sprintf("count by (modelName,node)(DCGM_FI_DEV_FB_TOTAL)")
	return expr
}

func (q *QueryExpr) makeExprTotalCoreNPU() string {
	expr := fmt.Sprintf("count by (model_name,node)(npu_chip_info_hbm_total_memory)")
	return expr
}
