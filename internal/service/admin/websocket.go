package admin

import (
	"Blog-Backend/consts"
	"Blog-Backend/dto/response"
	"Blog-Backend/internal/dao"
	"Blog-Backend/internal/ws"
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

const (
	dashBoardStatsType = "dashboard_stats"
)

type DashboardPublisher struct {
	mu         sync.Mutex
	hub        *ws.Hub
	dao        *dao.DashboardDao
	lastDate   string
	lastPV     int64
	lastUV     int64
	lastOnline int64
	hasLast    bool
}

func NewPublisher(db *gorm.DB, rdb *redis.Client, hub *ws.Hub) *DashboardPublisher {
	return &DashboardPublisher{
		hub: hub,
		dao: dao.NewDashboardDao(db, rdb),
	}
}

func (p *DashboardPublisher) Publish(ctx context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	uv, pv, err := p.dao.GetTodayPVUV(ctx)
	if err != nil {
		return err
	}

	online, err := p.dao.GetOnlineCount(ctx)
	if err != nil {
		return err
	}

	date := consts.GetTodayDate()
	if p.hasLast && date == p.lastDate && pv == p.lastPV && uv == p.lastUV && online == p.lastOnline {
		return err
	}

	event := response.DashboardStatsEvent{
		Type:        dashBoardStatsType,
		Timestamp:   time.Now().Unix(),
		PV:          pv,
		UV:          uv,
		OnlineCount: online,
	}
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}

	p.hub.Broadcast(data)
	p.lastPV, p.lastUV, p.lastDate, p.lastOnline = pv, uv, date, online
	p.hasLast = true
	return nil
}
