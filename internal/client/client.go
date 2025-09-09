package client

import (
	"bytes"
	"compress/gzip"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"github.com/go-resty/resty/v2"
	"golang.org/x/net/context"
	"io/ioutil"
	"log"
	"monitor/config"
	"monitor/internal/types"
	"strconv"
	"time"
)

type DCEClient struct {
	ctx    context.Context
	client *resty.Client
}

func NewDCEClient(ctx context.Context, dceURL string, skipVerify bool) *DCEClient {
	c := resty.New().
		SetRetryCount(1).
		SetRetryWaitTime(1 * time.Second).
		SetRetryMaxWaitTime(3 * time.Second).
		SetTLSClientConfig(&tls.Config{InsecureSkipVerify: skipVerify}).
		SetBaseURL(dceURL)
	return &DCEClient{client: c, ctx: ctx}
}

func getDceToken() string {
	return config.GetGrafanaQueryConfig().Token
}

// 定义接口响应结构
type ApiResponse struct {
	Code    int          `json:"code"`
	Message string       `json:"message"`
	Data    ResponseData `json:"result"`
}

type ResponseData struct {
	Current int         `json:"current"` // 当前页码
	Size    int         `json:"size"`    // 每页数量
	Pages   int         `json:"pages"`
	Total   int         `json:"total"`   // 总数据量
	Items   []TokenItem `json:"records"` // 实际数据项
}

// 定义接口请求结构
type pageParam struct {
	pageNum  int `json:"pageNum"`  // 当前页码
	pageSize int `json:"pageSize"` // 每页数量
}

type orderParam struct {
	column string `json:"column"`
	order  string `json:"order"`
}

type ReqParam struct {
	PageParam  pageParam  `json:"pageParam"`
	OrderParam orderParam `json:"orderParam"`
	queryParam queryParam `json:"queryParam"`
}

type queryParam struct {
	ShowToken bool `json:"showToken"`
}

type TokenItem struct {
	Id                 string `json:"id"`
	CallModelName      string `json:"callModelName"`
	ApisixScenarioName string `json:"apisixScenarioName"`
	AppScenarioName    string `json:"appScenarioName"`
	AppMode            string `json:"appMode"`
	CallModelId        string `json:"callModelId"`
	DevDept            string `json:"devDept"`
	DevManager         string `json:"devManager"`
	EnvAlias           string `json:"envAlias"`
	EnvName            string `json:"envName"`
	ModelName          string `json:"modelName"`
	Token              string `json:"token"`
	MaxConcurrency     int    `json:"maxConcurrency"`
	Status             string `json:"status"`
	CallMethod         string `json:"callMethod"`
}

func (c *DCEClient) GetSceneManageInfo(url string) ([]TokenItem, error) {
	var allItems []TokenItem
	currentPage := 1
	pageSize := 50 // 每页大小
	var totalPages int

	for {
		reqParam := struct {
			PageParam struct {
				PageNum  int `json:"pageNum"`
				PageSize int `json:"pageSize"`
			} `json:"pageParam"`
			OrderParam orderParam `json:"orderParam"`
			QueryParam queryParam `json:"queryParam"`
		}{
			PageParam: struct {
				PageNum  int `json:"pageNum"`
				PageSize int `json:"pageSize"`
			}{PageNum: currentPage, PageSize: pageSize},
			OrderParam: orderParam{"createTime", "decs"},
			QueryParam: queryParam{ShowToken: true},
		}

		resp, err := c.client.R().SetAuthToken(getDceToken()).
			SetBody(reqParam).Post(url)
		if err != nil {
			return nil, fmt.Errorf("请求失败: %v", err)
		}

		// 检查HTTP状态码
		if resp.StatusCode() < 200 || resp.StatusCode() >= 300 {
			return nil, fmt.Errorf("HTTP错误: 状态码 %d", resp.StatusCode())
		}

		// 解析响应
		var response ApiResponse
		if err := json.Unmarshal(resp.Body(), &response); err != nil {
			return nil, fmt.Errorf("解析JSON失败: %v, 原始响应: %s", err, string(resp.Body()))
		}

		// 检查业务状态码
		if response.Code != 0 && response.Code != 200 {
			return nil, fmt.Errorf("接口返回错误: 代码: %d, 消息: %s", response.Code, response.Message)
		}

		// 首次请求时初始化
		if currentPage == 1 {
			// 计算总页数 = 总记录数 / 每页大小
			totalPages = (response.Data.Total + pageSize - 1) / pageSize

			// 预分配切片容量
			if response.Data.Total > 0 {
				allItems = make([]TokenItem, 0, response.Data.Total)
			}

			log.Printf("总记录数: %d, 总页数: %d", response.Data.Total, totalPages)
		}

		// 添加当前页数据
		allItems = append(allItems, response.Data.Items...)
		//log.Printf("已获取第 %d 页数据，当前总数: %d", currentPage, len(allItems))

		// 检查是否还有下一页
		if currentPage >= totalPages || len(response.Data.Items) == 0 {
			break
		}

		// 更新页码
		currentPage++
	}

	return allItems, nil
}

func (c *DCEClient) MakeGetReqRange(query map[string]string, url string, step int) (*types.VectorResponse, error) {
	if step == 0 {
		step = 60
	}
	resp, err := c.client.R().SetAuthToken(getDceToken()).
		SetQueryParam("query", query["query"]).
		SetQueryParam("start", query["start"]).
		SetQueryParam("end", query["end"]).
		SetQueryParam("step", strconv.Itoa(step)).Get(url)
	if err != nil {
		log.Println(err)
	}

	respBody := resp.Body()
	var decompressed []byte
	if len(respBody) > 2 && respBody[0] == 0x1f && respBody[1] == 0x8b {
		// GZIP 魔术头匹配 → 解压
		gr, err := gzip.NewReader(bytes.NewReader(respBody))
		if err != nil {
			log.Fatal(err)
		}
		defer gr.Close()
		decompressed, err = ioutil.ReadAll(gr)
		if err != nil {
			log.Fatal(err)
		}
	} else {
		decompressed = respBody
	}
	result := &types.VectorResponse{}
	err = json.Unmarshal(decompressed, result)
	// 使用辅助函数填充缺失字段
	return result, err
}

type FilePath struct {
	Paths []string `json:"paths"`
}

func (c *DCEClient) GetFilePath(clusterName, Node string) (map[string]struct{}, error) {
	urlStr := "/apis/insight.io/v1alpha1/log/filepaths"
	resp, err := c.client.R().SetAuthToken(getDceToken()).
		SetQueryParam("clusterName", clusterName).
		SetQueryParam("node", Node).Get(urlStr)

	if err != nil {
		log.Println(err)
	}
	var response FilePath
	if err := json.Unmarshal(resp.Body(), &response); err != nil {
		return nil, fmt.Errorf("解析JSON失败: %v, 原始响应: %s", err, string(resp.Body()))
	}

	result := make(map[string]struct{})
	for i := range response.Paths {
		result[response.Paths[i]] = struct{}{}
	}
	return result, err
}

func (c *DCEClient) GetClusterName(urlStr string) []types.NameList {
	f := time.Now().Unix()
	t := time.Now().Add(-5 * time.Minute).Unix()
	nowStr := strconv.FormatInt(f, 10)
	fiveMinutesAgoStr := strconv.FormatInt(t, 10)

	query := map[string]string{
		"query": "kpanda_gpu_count",
		"start": fiveMinutesAgoStr,
		"end":   nowStr,
	}

	resp, err := c.client.R().SetAuthToken(getDceToken()).
		SetQueryParam("query", query["query"]).
		SetQueryParam("start", query["start"]).
		SetQueryParam("end", query["end"]).
		SetQueryParam("step", strconv.Itoa(60)).Get(urlStr)

	if err != nil {
		log.Println(err)
	}
	respBody := resp.Body()
	var decompressed []byte
	if len(respBody) > 2 && respBody[0] == 0x1f && respBody[1] == 0x8b {
		// GZIP 魔术头匹配 → 解压
		gr, err := gzip.NewReader(bytes.NewReader(respBody))
		if err != nil {
			log.Fatal(err)
		}
		defer gr.Close()
		decompressed, err = ioutil.ReadAll(gr)
		if err != nil {
			log.Fatal(err)
		}
	} else {
		decompressed = respBody
	}
	var result types.VectorResponse
	err = json.Unmarshal(decompressed, &result)
	nMap := make(map[string]string)
	for i := range result.Matrix {
		clustername := result.Matrix[i].Metric.ClusterName + result.Matrix[i].Metric.Cluster_Name
		cluster := result.Matrix[i].Metric.Cluster
		nMap[cluster] = clustername
	}

	nameList := make([]types.NameList, 0)
	for k, v := range nMap {
		nameList = append(nameList, types.NameList{
			Cluster:     k,
			ClusterName: v,
		})
	}

	return nameList
}

func (c *DCEClient) MakePostReqRange(query map[string]string, url string) (types.VectorResponse, error) {
	resp, err := c.client.R().SetAuthToken(getDceToken()).
		SetQueryParam("query", query["query"]).
		SetQueryParam("start", query["start"]).
		SetQueryParam("end", query["end"]).
		SetQueryParam("step", strconv.Itoa(60)).Post(url)
	if err != nil {
		log.Println(err)
	}

	respBody := resp.Body()
	var decompressed []byte
	if len(respBody) > 2 && respBody[0] == 0x1f && respBody[1] == 0x8b {
		// GZIP 魔术头匹配 → 解压
		gr, err := gzip.NewReader(bytes.NewReader(respBody))
		if err != nil {
			log.Fatal(err)
		}
		defer gr.Close()
		decompressed, err = ioutil.ReadAll(gr)
		if err != nil {
			log.Fatal(err)
		}
	} else {
		decompressed = respBody
	}
	var result types.VectorResponse
	err = json.Unmarshal(decompressed, &result)
	// 使用辅助函数填充缺失字段
	return result, err
}

// 响应结构体
type LogEntry struct {
	Log       string            `json:"log"`
	Timestamp string            `json:"timestamp"`
	Labels    map[string]string `json:"labels"`
}

type PaginationInfo struct {
	Total    int `json:"total"`
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
	Pages    int `json:"pages"`
}

type LogQueryResponse struct {
	Items      []LogEntry     `json:"items"`
	Pagination PaginationInfo `json:"pagination"`
}

type PodResponseItem struct {
	Timestamp string `json:"timestamp"`
	Count     string `json:"count"`
}

type Response struct {
	Items []PodResponseItem `json:"items"`
}

func (d *DCEClient) PostHistogramQuery(url string, requestBody types.HistogramRequestPayload) (*Response, error) {
	var result Response

	resp, err := d.client.R().SetAuthToken(getDceToken()).
		SetContext(d.ctx).
		SetHeader("Content-Type", "application/json").
		SetBody(requestBody).
		SetResult(&result).
		Post(url)

	if err != nil {
		return nil, fmt.Errorf("POST请求失败: %v", err)
	}

	if resp.StatusCode() < 200 || resp.StatusCode() >= 300 {
		return nil, fmt.Errorf("API返回错误状态码: %d, 响应: %s", resp.StatusCode(), resp.String())
	}

	return &result, nil
}

func (d *DCEClient) QueryLogs(url string, requestBody types.RequestPayload) (*LogQueryResponse, error) {
	//token := "eyJhbGciOiJSUzI1NiIsImtpZCI6IkRKVjlBTHRBLXZ4MmtQUC1TQnVGS0dCSWc1cnBfdkxiQVVqM2U3RVByWnMiLCJ0eXAiOiJKV1QifQ.eyJpYXQiOjE3NTI0NjA3NDYsImlzcyI6ImdoaXBwby5pbyIsInN1YiI6ImRiNjJjNDFjLTcyMDMtNGQzNC1iMmY1LTRjMDcwODYxNTI0NiIsInByZWZlcnJlZF91c2VybmFtZSI6ImFkbWluIiwiZ3JvdXBzIjpbXSwiaWQiOiJjMDY4OTA3MC1iN2M1LTQzMDItODU2Ny05YjQwZGNhYTBjZTYifQ.Sr84Uo6vTl1DuZwx7WdtJboVLAOH0bZrQSG8LJikqEpbrtagk-C7lQVZJ9Qet7sw9TaWPlsshx6BHfOdHDRSKvSLFYlLItUhaJykONY4eoVzGmIVEROO5KbwoPY3A1RhK26sPQ-KacVddFmzaREOtLEj0oLVf0JdgOYr_fgwgq0Io5o8u-QKumuyXwNaEsBiZMNd734a7VXq58ii2FFCKWRX_kQz_JiTXtfBDtnY8VbBj0PDaA_RaWH2JyOMLp3b1qynrU-agyw_BXKIwbTssWZulaAgFmO0KwY00xxbhGjIybK3bcsXnlY0xHAjqQiGpT4qPXeAX4i8DtoZmNPlhA"
	resp, err := d.client.R().SetAuthToken(getDceToken()).
		SetBody(requestBody).Post(url)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %v", err)
	}

	// 检查HTTP状态码
	if resp.StatusCode() < 200 || resp.StatusCode() >= 300 {
		return nil, fmt.Errorf("HTTP错误: 状态码 %d", resp.StatusCode())
	}

	// 解析响应
	var result LogQueryResponse
	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		return nil, fmt.Errorf("解析JSON失败: %v, 原始响应: %s", err, string(resp.Body()))
	}

	return &result, nil
}

type PodContextRequestBody struct {
	Before        int           `json:"before"`
	After         int           `json:"after"`
	Nanotimestamp string        `json:"nanotimestamp"`
	Resource      *ResourceInfo `json:"resource,omitempty"`
	System        *SystemInfo   `json:"system,omitempty"`
}

type ResourceInfo struct {
	Cluster   string `json:"cluster"`
	Pod       string `json:"pod"`
	Container string `json:"container"`
	Namespace string `json:"namespace"`
}

type SystemInfo struct {
	Cluster string `json:"cluster"`
	Node    string `json:"node"`
	File    string `json:"file"`
}

func (d *DCEClient) PostContextQuery(url string, requestBody PodContextRequestBody) (*LogQueryResponse, error) {
	resp, err := d.client.R().SetAuthToken(getDceToken()).
		SetBody(requestBody).Post(url)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %v", err)
	}

	// 检查HTTP状态码
	if resp.StatusCode() < 200 || resp.StatusCode() >= 300 {
		return nil, fmt.Errorf("HTTP错误: 状态码 %d", resp.StatusCode())
	}

	// 解析响应
	var result LogQueryResponse
	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		return nil, fmt.Errorf("解析JSON失败: %v, 原始响应: %s", err, string(resp.Body()))
	}

	return &result, nil
}

// 主请求结构体
type ExporterRequest struct {
	Type            string           `json:"type"`
	QueryLog        *QueryLogParams  `json:"queryLog,omitempty"`
	QueryLogContext *QueryLogContext `json:"queryLogContext,omitempty"`
	Fields          []string         `json:"fields"`
}

// 查询日志参数
type QueryLogParams struct {
	StartTime string               `json:"startTime"`
	EndTime   string               `json:"endTime"`
	Page      int                  `json:"page"`
	PageSize  int                  `json:"pageSize"`
	Sorts     []string             `json:"sorts"`
	Resource  *ResourceQueryParams `json:"resource"`
}

// 资源查询参数
type ResourceQueryParams struct {
	LogSearch       []string `json:"logSearch"`
	ClusterFilter   []string `json:"clusterFilter"`
	NamespaceFilter []string `json:"namespaceFilter"`
	WorkloadSearch  []string `json:"workloadSearch"`
	WorkloadFilter  []string `json:"workloadFilter"`
	PodSearch       []string `json:"podSearch"`
	PodFilter       []string `json:"podFilter"`
	ContainerSearch []string `json:"containerSearch"`
	ContainerFilter []string `json:"containerFilter"`
	TraceIdSearch   string   `json:"traceIdSearch"`
	LuceneFilter    string   `json:"luceneFilter"`
}

// 查询日志上下文
type QueryLogContext struct {
	StartTime     string           `json:"startTime"`
	EndTime       string           `json:"endTime"`
	Before        int              `json:"before"`
	After         int              `json:"after"`
	Nanotimestamp string           `json:"nanotimestamp"`
	Resource      *ResourceContext `json:"resource,omitempty"`
	System        *SystemContext   `json:"system,omitempty"`
}

// 资源上下文
type ResourceContext struct {
	Cluster   string `json:"cluster"`
	Pod       string `json:"pod"`
	Container string `json:"container"`
	Namespace string `json:"namespace"`
}

// 系统上下文
type SystemContext struct {
	Cluster string `json:"cluster"`
	Node    string `json:"node"`
	File    string `json:"file"`
}

// 事件上下文
type EventContext struct {
	Cluster string `json:"cluster"`
}

type ExporterResp struct {
	Url string `json:"url"`
}

func (d *DCEClient) PostExporter(url string, requestBody ExporterRequest) (*ExporterResp, error) {
	resp, err := d.client.R().SetAuthToken(getDceToken()).
		SetBody(requestBody).Post(url)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %v", err)
	}

	// 检查HTTP状态码
	if resp.StatusCode() < 200 || resp.StatusCode() >= 300 {
		return nil, fmt.Errorf("HTTP错误: 状态码 %d", resp.StatusCode())
	}

	// 解析响应
	var result ExporterResp
	if err := json.Unmarshal(resp.Body(), &result); err != nil {
		return nil, fmt.Errorf("解析JSON失败: %v, 原始响应: %s", err, string(resp.Body()))
	}

	return &result, nil
}
