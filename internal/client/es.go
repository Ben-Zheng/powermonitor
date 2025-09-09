package client

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"github.com/olivere/elastic/v7"
	"io/ioutil"
	"log"
	"monitor/config"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type BasicAuthTransport struct {
	username string
	password string
}

// RoundTrip implements the RoundTripper interface
func (tr *BasicAuthTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	r.SetBasicAuth(tr.username, tr.password)
	tp := http.DefaultTransport
	tp.(*http.Transport).MaxIdleConnsPerHost = 100
	tp.(*http.Transport).TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	return tp.RoundTrip(r)
}

// newBearerTransport returns a new Transport with basic auth
func newBasicTransport(username, password string) *BasicAuthTransport {
	return &BasicAuthTransport{username: username, password: password}
}

// NewClient returns a new elasticsearch client instance
func NewEsClient(config config.ESConfig) (*ESClient, error) {
	httpClient, err := newHttpClient(config)
	if err != nil {
		return nil, err
	}

	clusterURL, err := url.Parse(config.URL)
	if err != nil {
		return nil, err
	}

	client, err := elastic.NewSimpleClient(
		elastic.SetHttpClient(httpClient),
		elastic.SetURL(config.URL),
		elastic.SetSniff(false),
		elastic.SetScheme(clusterURL.Scheme),
		elastic.SetHealthcheckTimeoutStartup(10*time.Second),
		elastic.SetHealthcheckTimeout(10*time.Second),
		// elastic.SetTraceLog(&debugLogger{}),
		// elastic.SetErrorLog(&errorLogger{}),
		// elastic.SetInfoLog(&infoLogger{}),
	)
	if err != nil {
		return nil, err
	}

	go func() {
		// 1. 生成一次性登录URL
		loginURL, err := generateKibanaLoginURLWithAPIKey()
		if err != nil {
			log.Printf("生成登录URL失败: %v\n", err)
			return
		}

		// 2. 打印生成的URL（在实际应用中，这个URL会返回给前端）
		log.Println("生成的Kibana免密登录URL:")
		log.Println(loginURL)

	}()

	return &ESClient{
		Client: client,
		Mock:   config.Mock,
	}, nil
}

// newHttpClient returns a http client
func newHttpClient(config config.ESConfig) (*http.Client, error) {
	return &http.Client{
		Transport: newBasicTransport(config.Username, config.Password),
		Timeout:   time.Second * 10,
	}, nil
}

type ESClient struct {
	Client *elastic.Client
	Mock   bool
}

// 配置变量 - 请根据您的环境修改这些值
const (
	kibanaHostPort = "https://10.251.25.244:31586"                                                                 // Kibana 地址和端口
	targetPath     = "/app/discover#/doc/c0b063d0-03d8-11f0-9213-eff31576d4e6/test-apisix?id=FjFFA5kBHnzGstTtHT3s" // 你想要跳转的目标路径
)

func generateKibanaLoginURLWithAPIKey() (string, error) {
	apiURL := fmt.Sprintf("%s/internal/security/login", kibanaHostPort)

	// 构造请求体
	requestBody := map[string]interface{}{
		"providerType": "basic",
		"providerName": "basic",
		"currentURL":   fmt.Sprintf("%s/login?next=%%2F", kibanaHostPort),
		"params": map[string]string{
			"username": "elastic",  // 这里填写API Key对应的用户名，或者有相应权限的用户名
			"password": "password", // 这里填写对应用户的密码
		},
	}
	// 注意: 某些Kibana版本或配置下，/internal/security/login 的请求体可能仍需一个用户凭证。
	// 如果API Key权限足够高，可以操作模拟登录，这里的用户名密码有时可以用一个低权限或虚拟账号（但需要测试）。
	// 另一种思路是，如果API Key是代表某个具体用户生成的，那么这里就填该用户的账号密码。

	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return "", fmt.Errorf("JSON编码失败: %w", err)
	}

	req, err := http.NewRequest("POST", apiURL, bytes.NewBuffer(jsonBody))
	if err != nil {
		return "", fmt.Errorf("创建请求失败: %w", err)
	}

	// 设置请求头 - 关键步骤：使用ApiKey认证
	req.Header.Set("Authorization", "ApiKey "+config.GetServerConfig().ApiKey) // 替换Basic Auth为ApiKey方式[2,4](@ref)
	req.Header.Set("kbn-xsrf", "true")                                         // Kibana API要求[1](@ref)
	req.Header.Set("Content-Type", "application/json")

	// 发送请求（注意：在生产环境中应妥善处理证书验证）
	client := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, // 忽略证书验证（仅测试用）
		},
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("API请求失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := ioutil.ReadAll(resp.Body)
		return "", fmt.Errorf("API返回错误状态: %s, 响应体: %s", resp.Status, string(bodyBytes))
	}

	var response struct {
		Location string `json:"location"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return "", fmt.Errorf("解析响应失败: %w", err)
	}

	// 修改返回的Location中的next参数，指向我们最终想要跳转的页面
	encodedTargetPath := url.QueryEscape(targetPath)
	finalURL := strings.Replace(response.Location, "?next=%2F", "?next="+encodedTargetPath, 1)

	return finalURL, nil
}
