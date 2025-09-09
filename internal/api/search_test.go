package api

import (
	"context"
	"encoding/json"
	"log"
	"monitor/internal/client"
	"monitor/internal/service/search"
	"monitor/internal/types"
	"testing"
)

func TestPaths(t *testing.T) {

	client := client.NewDCEClient(context.Background(), "http://10.29.142.81", true)
	url := "/apis/insight.io/v1alpha1/log/query"
	jsonData := `{"system":{"clusterFilter":["39bfc999-b778-4dd9-aad9-cb50b094f7be"],"nodeFilter":["gpu-mst01"],"fileFilter":["/var/log/syslog"]},"startTime":"2025-09-07T08:22:11.000Z","endTime":"2025-09-08T08:22:11.000Z","page":1,"pageSize":10,"sorts":["timestamp,desc"]}`

	// 解析JSON到结构体
	var payload types.RequestPayload
	err := json.Unmarshal([]byte(jsonData), &payload)
	if err != nil {
		panic(err)
	}
	//payload.Resource = nil
	search := &search.Search{
		Client: client,
	}
	resp, err := search.MakeContainerSearchQuery(url, payload)
	if err != nil {
		log.Println(err)
	}
	log.Println(resp)
}
