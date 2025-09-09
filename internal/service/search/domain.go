package search

import (
	"context"
	"github.com/jinzhu/copier"
	"monitor/config"
	"monitor/internal/types"

	"monitor/internal/client"
)

type Search struct {
	Client *client.DCEClient
}

func NewSearch(ctx context.Context) *Search {
	query := config.NewQueryConfig()
	client := client.NewDCEClient(ctx, config.GetGrafanaQueryConfig().ClusterBaseURL, query.InsecureSkipVerify)
	return &Search{
		Client: client,
	}
}

// 模型日志query
func (s *Search) MakeSearchQuery(url string, payload types.RequestPayload) (*client.LogQueryResponse, error) {
	resp, err := s.Client.QueryLogs(url, payload)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// 模型日志柱状图
func (s *Search) MakeSearchHistogramQuery(url string, payload types.HistogramRequestPayload) (*client.Response, error) {
	resp, err := s.Client.PostHistogramQuery(url, payload)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// 模型日志query
func (s *Search) MakeContainerSearchQuery(url string, payload types.RequestPayload) (*client.LogQueryResponse, error) {
	resp, err := s.Client.QueryLogs(url, payload)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// 模型日志query
func (s *Search) MakeContextQuery(url string, payload types.PodContextRequestBody) (*client.LogQueryResponse, error) {
	var requestBody client.PodContextRequestBody
	copier.Copy(&requestBody, payload)
	resp, err := s.Client.PostContextQuery(url, requestBody)
	if err != nil {
		return nil, err
	}
	return resp, nil
}

// 模型日志导出
func (s *Search) MakeExportReq(url string, payload client.ExporterRequest) (*client.ExporterResp, error) {
	resp, err := s.Client.PostExporter(url, payload)
	if err != nil {
		return nil, err
	}
	return resp, nil
}
