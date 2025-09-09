package email

import (
	"fmt"
	"github.com/cloudwego/hertz/pkg/common/hlog"
	"github.com/go-resty/resty/v2"
	"time"
)

type EmailRequest struct {
	FilePath string `json:"filePath"`
	EsbPath  string `json:"esbPath"`
	Title    string `json:"youjbt"`
	Content  string `json:"tngznr"`
	Email    string `json:"email"`
}

type EmailClient struct {
	client *resty.Client
}

func NewEmailClient(emailUrl string) *EmailClient {
	c := resty.New().
		SetRetryCount(1).
		SetRetryWaitTime(1 * time.Second).
		SetRetryMaxWaitTime(3 * time.Second).
		SetBaseURL(emailUrl)
	return &EmailClient{client: c}
}

func (c *EmailClient) SendEmail(emailRequest EmailRequest) error {
	res, err := c.client.R().
		SetBody(emailRequest).
		SetHeader("Content-Type", "application/json").
		Post("/sendEmail")
	if !res.IsSuccess() {
		hlog.Errorf("send email failed: %s, err: %v, code: %d", string(res.Body()), err, res.StatusCode())
		return fmt.Errorf("send email failed: %s, err: %v, code: %d", string(res.Body()), err, res.StatusCode())
	}
	return nil
}

//func main() {
//	// API 地址
//	apiURL := "http://10.251.25.244:30547/sendEmail"
//
//	// 创建请求参数
//	request := EmailRequest{
//		FilePath: "/opt/report.xlsx",        // Excel 文件路径
//		EsbPath:  "test/report.xlsx",        // ESB 存储路径
//		Youjbt:   "测试邮件标题-pgc",              // 邮件标题
//		Tngznr:   "测试邮件内容-pgc，请查收附件",        // 邮件内容
//		Email:    "mdp7@mdp.spdb.com.cn",    // 收件人邮箱
//	}
//
//	// 发送邮件
//	err := SendExcelEmail(apiURL, request)
//	if err != nil {
//		log.Fatalf("发送邮件失败: %v", err)
//	}
//}
