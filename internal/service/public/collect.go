package public

import (
	"Blog-Backend/consts"
	"Blog-Backend/dto/request"
	"Blog-Backend/internal/dao"
	"Blog-Backend/internal/service/admin"
	"Blog-Backend/model"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"log"
	"time"
)

type CollectService struct {
	dao       *dao.CollectDao
	publisher *admin.DashboardPublisher
}

func NewCollectService(dao *dao.CollectDao, publisher *admin.DashboardPublisher) *CollectService {
	return &CollectService{dao: dao, publisher: publisher}
}

func (s *CollectService) Collect(info request.CollectServiceDTO) error {

	visitlog := model.VisitLog{
		VisitTime:   consts.GetCurrentUTCTime(),
		ClientTime:  info.ClientTime,
		Path:        info.Path,
		Country:     info.Country,
		CountryCode: info.CountryCode,
		CountryEN:   info.CountryEN,
		CityEN:      info.CityEN,
		RegionCode:  info.RegionCode,
		RegionEN:    info.RegionEN,
		City:        info.City,
		UserAgent:   info.UserAgent,
		IP:          info.IP,
		Region:      info.Region,
		Referer:     info.Referer,
		Status:      info.Status,
		VisitorID:   info.VisitorID,
		Latency:     info.Latency,
		Medium:      info.Medium,
		Source:      info.Source,
		Device:      info.Device,
		OS:          info.OS,
		Browser:     info.Browser,
		Lat:         info.Lat,
		Lon:         info.Lon,
	}

	if err := s.dao.InsertVisitLog(visitlog); err != nil {
		return err
	}

	// 开协程，在redis操作数据
	go func() {
		bg, cancel := consts.GetTimeoutContext(context.Background(), consts.RedisOperationTimeout)
		defer cancel()
		if err := s.dao.IncrementPV(bg, info.Path); err != nil {
			log.Printf("更新 PV 失败: %v", err)
			return
		}
		if err := s.dao.IncrementUV(bg, info.Path, info.VisitorID); err != nil {
			log.Printf("更新 UV 失败: %v", err)
			return
		}
		if err := s.dao.RecordOnline(bg, info.VisitorID); err != nil {
			log.Printf("更新在线人数失败: %v", err)
			return
		}

		// 广播
		if s.publisher != nil {
			publicCtx, cancel := context.WithTimeout(context.Background(), consts.RedisOperationTimeout)
			defer cancel()
			if err := s.publisher.Publish(publicCtx); err != nil {
				log.Printf("推送看板信息失败: %v", err)
			}
		}
		_ = s.dao.RecordLatency(bg, info.Path, info.Latency)
	}()

	return nil

}

func (s *CollectService) DedupeVisitorPath(c context.Context, visitorID, path string, duration time.Duration) (bool, error) {
	// 生成哈希
	h := sha1.Sum([]byte(path))
	pathHash := hex.EncodeToString(h[:])

	key := consts.DedupePathKey + visitorID + ":" + pathHash

	return s.dao.SetNX(c, key, duration)
}
