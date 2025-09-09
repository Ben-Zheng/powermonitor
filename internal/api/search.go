package api

import (
	"context"
	"github.com/gin-gonic/gin"
	"monitor/config"
	"monitor/internal/client"
	"monitor/internal/common"
	"monitor/internal/service/search"
	"monitor/internal/types"
	"net/http"
)

type SearchRequest struct {
	modelQuery *search.ModelQuery
	search     *search.Search
}

func NewSearchRequest(ctx context.Context) *SearchRequest {
	searchDomain := search.NewSearch(ctx)
	modelDomain := search.NewModelsQuery(ctx)
	return &SearchRequest{
		search:     searchDomain,
		modelQuery: modelDomain,
	}
}

// 定义响应结构体
type Item struct {
	Name string `json:"name"`
}

type Pagination struct {
	Total    int `json:"total"`
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
	Pages    int `json:"pages"`
}

type Response struct {
	Items      []Item     `json:"items"`
	Pagination Pagination `json:"pagination"`
}

func (s *SearchRequest) GetClusters(ctx *gin.Context) {
	result := &common.Result{}

	details, err := s.modelQuery.GetQueryOption(0, nil)

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
		return
	}
	items := make([]Item, 0)
	for i := range details {
		items = append(items, Item{Name: i})
	}
	response := Response{
		Items: items,
		Pagination: Pagination{
			Total:    len(details),
			Page:     1,
			PageSize: -1,
			Pages:    0,
		},
	}
	ctx.JSON(http.StatusOK, result.Success(gin.H{
		"data": response,
	}))
}

func (s *SearchRequest) GetNamespaces(ctx *gin.Context) {
	cluster := ctx.Param("cluster")
	details, err := s.modelQuery.GetQueryOption(1, &search.LogLevelReq{
		Cluster: cluster,
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
		return
	}

	result := &common.Result{}
	items := make([]Item, 0)
	for i := range details {
		items = append(items, Item{Name: i})
	}
	response := Response{
		Items: items,
		Pagination: Pagination{
			Total:    len(details),
			Page:     1,
			PageSize: -1,
			Pages:    0,
		},
	}
	ctx.JSON(http.StatusOK, result.Success(gin.H{
		"data": response,
	}))
}

func (s *SearchRequest) GetPods(ctx *gin.Context) {
	cluster := ctx.Param("cluster")
	namespace := ctx.Param("namespace")

	details, err := s.modelQuery.GetQueryOption(2, &search.LogLevelReq{
		Cluster:   cluster,
		Namespace: namespace,
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
		return
	}

	result := &common.Result{}
	items := make([]Item, 0)
	for i := range details {
		items = append(items, Item{Name: i})
	}
	response := Response{
		Items: items,
		Pagination: Pagination{
			Total:    len(details),
			Page:     1,
			PageSize: -1,
			Pages:    0,
		},
	}
	ctx.JSON(http.StatusOK, result.Success(gin.H{
		"data": response,
	}))
}

func (s *SearchRequest) GetContainers(ctx *gin.Context) {
	cluster := ctx.Param("cluster")
	namespace := ctx.Param("namespace")
	pod := ctx.Param("pod")

	details, err := s.modelQuery.GetQueryOption(3, &search.LogLevelReq{
		Cluster:   cluster,
		Namespace: namespace,
		Pod:       pod,
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
		return
	}

	result := &common.Result{}
	items := make([]Item, 0)
	for i := range details {
		items = append(items, Item{Name: i})
	}
	response := Response{
		Items: items,
		Pagination: Pagination{
			Total:    len(details),
			Page:     1,
			PageSize: -1,
			Pages:    0,
		},
	}
	ctx.JSON(http.StatusOK, result.Success(gin.H{
		"data": response,
	}))
}

func (s *SearchRequest) GetNodes(ctx *gin.Context) {
	cluster := ctx.Param("cluster")
	details, err := s.modelQuery.GetQueryOption(4, &search.LogLevelReq{
		Cluster: cluster,
	})

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
		return
	}
	result := &common.Result{}
	items := make([]Item, 0)
	for i := range details {
		items = append(items, Item{Name: i})
	}

	response := Response{
		Items: items,
		Pagination: Pagination{
			Total:    len(details),
			Page:     1,
			PageSize: -1,
			Pages:    0,
		},
	}
	ctx.JSON(http.StatusOK, result.Success(gin.H{
		"data": response,
	}))
}

// 待修改
func (s *SearchRequest) GetFilePath(ctx *gin.Context) {
	cluster := ctx.Param("cluster")
	node := ctx.Param("node")
	result := &common.Result{}
	s.modelQuery.Client = s.search.Client
	details, err := s.modelQuery.GetQueryOption(5, &search.LogLevelReq{
		Cluster: cluster,
		Node:    node,
	})
	
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Internal error"})
		return
	}
	items := make([]Item, 0)
	for i := range details {
		items = append(items, Item{Name: i})
	}

	response := Response{
		Items: items,
		Pagination: Pagination{
			Total:    len(details),
			Page:     1,
			PageSize: -1,
			Pages:    0,
		},
	}
	ctx.JSON(http.StatusOK, result.Success(gin.H{
		"data": response,
	}))
}

func (s *SearchRequest) PostQuery(ctx *gin.Context) {
	var payload types.RequestPayload

	// 绑定JSON请求体到结构体
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		ctx.JSON(500, gin.H{"error": "Invalid request payload"})
		return
	}
	url := config.GetServerConfig().Query
	var result common.Result
	resp, err := s.search.MakeSearchQuery(url, payload)
	if err != nil {
		ctx.JSON(500, gin.H{"error": "Invalid request payload"})
		return
	}

	ctx.JSON(http.StatusOK, result.Success(gin.H{
		"data": resp,
	}))
}

func (s *SearchRequest) PostHistogram(ctx *gin.Context) {
	var payload types.HistogramRequestPayload

	// 绑定JSON请求体到结构体
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		ctx.JSON(500, gin.H{"error": "Invalid request payload"})
		return
	}
	url := config.GetServerConfig().Query
	var result common.Result
	resp, err := s.search.MakeSearchHistogramQuery(url, payload)
	if err != nil {
		ctx.JSON(500, gin.H{"error": "Invalid request payload"})
		return
	}
	ctx.JSON(http.StatusOK, result.Success(gin.H{
		"data": resp,
	}))
}

func (s *SearchRequest) LogExporter(ctx *gin.Context) {
	var payload client.ExporterRequest

	// 绑定JSON请求体到结构体
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		ctx.JSON(500, gin.H{"error": "Invalid request payload"})
		return
	}
	url := config.GetServerConfig().Query
	var result common.Result
	resp, err := s.search.MakeExportReq(url, payload)
	if err != nil {
		ctx.JSON(500, gin.H{"error": "Invalid request payload"})
		return
	}

	ctx.JSON(http.StatusOK, result.Success(gin.H{
		"data": resp,
	}))
}

func (s *SearchRequest) LogContext(ctx *gin.Context) {
	var payload types.PodContextRequestBody

	// 绑定JSON请求体到结构体
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		ctx.JSON(500, gin.H{"error": "Invalid request payload"})
		return
	}
	url := config.GetServerConfig().Query
	var result common.Result
	resp, err := s.search.MakeContextQuery(url, payload)
	if err != nil {
		ctx.JSON(500, gin.H{"error": "Invalid request payload"})
		return
	}

	ctx.JSON(http.StatusOK, result.Success(gin.H{
		"data": resp,
	}))
}
