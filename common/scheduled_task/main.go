package main

import (
	"github.com/robfig/cron/v3"
	"log"
	"os"
	"os/signal"
	"syscall"
	_ "taxi25k/common/init"
	"taxi25k/common/scheduled_task/Daily_order_generation"
)

const DailyTime = "0 0 12 * * *"

// 定时任务接口
func main() {

	c := cron.New(cron.WithSeconds())

	_, err := c.AddFunc(DailyTime, Daily_order_generation.PushDailyOrderSummary)
	if err != nil {
		log.Println("定时任务注册失败")
	}

	c.Start()
	quit := make(chan os.Signal, 1)
	// kill (no params) by default sends syscall.SIGTERM
	// kill -2 is syscall.SIGINT
	// kill -9 is syscall.SIGKILL but can't be caught, so don't need add it
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	<-quit

	defer c.Stop()
}
