1. 获取所有集群列表
URL: /apis/gpu.monitor.io/log/clusters
Method: GET
Response:
```aiignore
{
  "code": 200,
  "msg": "success",
  "data": {
    "items": [
      {"name": "cluster1"},
      {"name": "cluster2"}
    ],
    "pagination": {
      "total": 2,
      "page": 1,
      "pageSize": -1,
      "pages": 0
    }
  }
}
```
2. 命名空间管理接口
获取指定集群下的命名空间列表
URL: /apis/gpu.monitor.io/log/namespaces/:cluster
Method: GET
URL Parameters:
cluster: 集群名称
Response: 同集群列表响应格式，返回命名空间列表

3. 节点管理接口
获取指定集群下的节点列表
URL: /apis/gpu.monitor.io/log/nodes/:cluster
Method: GET
URL Parameters:
cluster: 集群名称
Response: 同集群列表响应格式，返回节点列表

4. 文件路径管理接口 
获取指定集群和节点下的文件路径列表
URL: /apis/gpu.monitor.io/log/filepath/:cluster/:node
Method: GET
URL Parameters:
cluster: 集群名称
node: 节点名称
Response: 同集群列表响应格式，返回文件路径列表

5. Pod 管理接口
获取指定集群和命名空间下的 Pod 列表
URL: /apis/gpu.monitor.io/log/pods/:cluster/:namespace
Method: GET
URL Parameters:
cluster: 集群名称
namespace: 命名空间名称
Response: 同集群列表响应格式，返回 Pod 列表

6. 容器管理接口
获取指定集群、命名空间和 Pod 下的容器列表
URL: /apis/gpu.monitor.io/log/containers/:cluster/:namespace/:pod
Method: GET
URL Parameters:
cluster: 集群名称
namespace: 命名空间名称
pod: Pod 名称
Response: 同集群列表响应格式，返回容器列表

7. 日志查询接口
7.1 模型日志查询
URL: /apis/gpu.monitor.io/log/query
Method: POST
Request Body
```aiignore
{
  "sorts": ["field1:asc", "field2:desc"],
  "resource": {
    "clusterFilter": ["cluster1"],
    "namespaceFilter": ["ns1"],
    "containerFilter": ["container1"],
    "podFilter": ["pod1"],
    "luceneFilter": "log_level:ERROR"
  },
  "system": {
    "logSearch": ["error"],
    "clusterFilter": ["cluster1"],
    "nodeFilter": ["node1"],
    "fileFilter": ["/var/log"],
    "luceneFilter": "system:critical"
  },
  "startTime": "2025-09-01T00:00:00Z",
  "endTime": "2025-09-02T00:00:00Z",
  "page": 1,
  "pageSize": 10
}
```

Response:
```aiignore
{
  "code": 200,
  "msg": "success",
  "data": {
    "items": [
      {
        "log": "Error occurred in module X",
        "timestamp": "2025-09-01T12:30:45Z",
        "labels": {
          "level": "ERROR",
          "cluster": "cluster1",
          "namespace": "ns1",
          "pod": "pod1",
          "container": "container1"
        }
      }
    ],
    "pagination": {
      "total": 100,
      "page": 1,
      "pageSize": 10,
      "pages": 10
    }
  }
}
```

7.2 模型日志柱状图查询
URL: /apis/gpu.monitor.io/log/histogram
Method: POST
Request Body: 同模型日志查询
Response:
```aiignore
{
  "code": 200,
  "msg": "success",
  "data": {
    "histogram": [
      {"time": "2025-09-01T12:00:00Z", "count": 15},
      {"time": "2025-09-01T13:00:00Z", "count": 23},
      {"time": "2025-09-01T14:00:00Z", "count": 8}
    ]
  }
}
```


8. 日志上下文接口
8.1 获取日志上下文
URL: /apis/gpu.monitor.io/log/container/context
Method: POST
Request Body:
```aiignore
{
"nanotimestamp":"2025-09-08T08:22:05.0Z",
"before":50,"after":50,
"system":{"cluster":"39bfc999-b778-4dd9-aad9-cb50b094f7be",
"node":"gpu-mst01","file":"containerd"},
"resource":{"cluster":"39bfc999-b778-4dd9-aad9-cb50b094f7be","pod":"sleep-7cbb6b876c-sbr86","container":"istio-proxy","namespace":"sample"},
}
```

Response:
```aiignore
{
  "code": 200,
  "msg": "success",
  "data": {
    "items": [
      {
        "log": "Error occurred in module X",
        "timestamp": "2025-09-01T12:30:45Z",
        "labels": {
          "level": "ERROR",
          "cluster": "cluster1",
          "namespace": "ns1",
          "pod": "pod1",
          "container": "container1"
        }
      }
    ],
    "pagination": {
      "total": 100,
      "page": 1,
      "pageSize": 10,
      "pages": 10
    }
  }
}
```

9. 日志导出接口
9.1 导出日志
URL: /apis/gpu.monitor.io/log/container/export
Method: POST
Request Body:
```aiignore
{
  "cluster": "cluster1",
  "namespace": "ns1",
  "pod": "pod1",
  "container": "container1",
  "startTime": "2025-09-01T00:00:00Z",
  "endTime": "2025-09-02T00:00:00Z",
  "query": "error"
}
```
Response:
```aiignore
{
  "code": 200,
  "msg": "success",
  "data": {
    "url": "https://monitor.example.com/download/exported_logs.zip"
  }
}
```