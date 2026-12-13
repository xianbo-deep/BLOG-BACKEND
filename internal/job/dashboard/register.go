package dashboard

import (
	"Blog-Backend/bootstrap"
	"context"
	"log"
	"time"

	"github.com/robfig/cron/v3"
)

func RegisterRealtimeJob(c *cron.Cron, cmp *bootstrap.Components) {
	job := cron.FuncJob(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		if err := cmp.DashboardPublisher.Publish(ctx); err != nil {
			log.Printf("定时推送看板统计失败: %v", err)
		}
	})

	wrapped := cron.NewChain(
		cron.DelayIfStillRunning(cron.DefaultLogger),
	).Then(job)

	if _, err := c.AddJob("@every 10s", wrapped); err != nil {
		log.Printf("Dashboard 定时任务注册失败: %v", err)
	}
}
