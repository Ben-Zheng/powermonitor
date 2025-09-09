package api

import (
	"fmt"
	"testing"
	"time"
)

func TestPath(t *testing.T) {
	//res := formatStatPeriod(1755619200000, 1755705600000)
	now := time.Now().UnixMilli() // 获取当前时间的纳秒时间戳
	fmt.Println(now)
}
