package search

import (
	"context"
	"errors"
	"log"
	"monitor/internal/client"
	"monitor/internal/service/gpu"
	"monitor/util"
)

type LogLevel int

const (
	Cluster LogLevel = iota

	//容器日志
	NameSpaceLog
	PodLog
	ContainerLog

	//节点日志
	NodeLog
	FilePath
)

// 1、调用Prometheus获取相关的参数
type ModelQuery struct {
	Ctx    context.Context
	Client *client.DCEClient
}

type LogLevelReq struct {
	Cluster   string
	Namespace string
	Pod       string
	Container string
	Node      string
}

type LogLevelResp struct {
	Info []string
}

func NewModelsQuery(ctx context.Context) *ModelQuery {
	return &ModelQuery{
		Ctx: ctx,
	}
}

func (m *ModelQuery) GetQueryOption(level LogLevel, logReq *LogLevelReq) (map[string]struct{}, error) {
	queryStr := gpu.NewQueryExpr()
	nowfrom, nowto := util.GetTenMinutesAgoTimestamps()
	details, err := queryStr.GetQueryModel(m.Ctx, nowfrom, nowto)
	if err != nil {
		log.Println(err)
	}

	levels := make(map[string]struct{}, 0)

	switch level {
	case Cluster:
		for i := range details {
			levels[details[i].ClusterName] = struct{}{}
		}
		return levels, nil

	case NameSpaceLog:
		for i := range details {
			if details[i].ClusterName == logReq.Cluster {
				levels[details[i].Namespace] = struct{}{}
			}
		}
		return levels, nil
	case PodLog:
		for i := range details {
			if details[i].Namespace == logReq.Namespace {
				levels[details[i].Pod] = struct{}{}
			}
		}
		return levels, nil
	case ContainerLog:
		for i := range details {
			if details[i].Pod == logReq.Pod {
				levels[details[i].Container] = struct{}{}
			}
		}
		return levels, nil
	case NodeLog:
		for i := range details {
			if details[i].ClusterName == logReq.Cluster {
				levels[details[i].Node] = struct{}{}
			}
		}
		return levels, nil
	case FilePath:
		//发送get请求获取数据
		resp, err := m.Client.GetFilePath(logReq.Cluster, logReq.Node)
		if err != nil {
			log.Println(err)
		}
		return resp, nil
	}
	return nil, errors.New("level not support")
}
