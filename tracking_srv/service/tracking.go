package service

import (
	"context"
	"encoding/json"
	"log"
	"strconv"
	"sync"
	"time"

	"taxi25k/common/config"
	"taxi25k/common/models"
	pbt "taxi25k/common/proto/tracking"
	"taxi25k/tracking_srv/dao"
)

var hotDataPool = sync.Pool{
	New: func() any {
		return &HotLocationData{}
	},
}

var wsPayloadPool = sync.Pool{
	New: func() any {
		return &wsLocationPayload{}
	},
}

// HotLocationData 热数据结构体，替代 map[string]interface{} 避免堆分配
type HotLocationData struct {
	DriverID     int64   `json:"driver_id"`
	Longitude    float64 `json:"longitude"`
	Latitude     float64 `json:"latitude"`
	Speed        float64 `json:"speed"`
	Direction    float64 `json:"direction"`
	Accuracy     float64 `json:"accuracy"`
	Source       int32   `json:"source"`
	OrderID      int64   `json:"order_id"`
	ReportTime   int64   `json:"report_time"`
	OnlineStatus int     `json:"online_status"`
}

// wsLocationPayload 位置推送结构体，替代 map[string]interface{} 避免堆分配
type wsLocationPayload struct {
	OrderID   int64   `json:"order_id"`
	DriverID  int64   `json:"driver_id"`
	Longitude float64 `json:"lng"`
	Latitude  float64 `json:"lat"`
	Speed     float64 `json:"speed"`
	Direction float64 `json:"direction"`
	Accuracy  float64 `json:"accuracy"`
	Status    string  `json:"status"`
}

// 热数据缓存配置
const (
	hotDataTTL       = 120 * time.Second // Redis热数据过期时间
	batchFlushSize   = 20                // 内存缓冲区满N条刷盘
	batchFlushPeriod = 5 * time.Second   // 定时刷盘间隔
)

// Service 位置追踪微服务
type Service struct {
	pbt.UnimplementedTrackingServer
	dao       *dao.TrackingDAO
	buffer    []models.TrackingRecord // 内存缓冲区
	bufferCh  chan models.TrackingRecord
	stopCh    chan struct{}
}

// NewService 创建追踪服务实例
func NewService(d *dao.TrackingDAO) *Service {
	s := &Service{
		dao:      d,
		buffer:   make([]models.TrackingRecord, 0, batchFlushSize),
		bufferCh: make(chan models.TrackingRecord, 1000),
		stopCh:   make(chan struct{}),
	}
	// 启动后台刷盘协程
	go s.batchFlushWorker()
	return s
}

// Stop 优雅关闭
func (s *Service) Stop() {
	close(s.stopCh)
	// 刷空缓冲区
	if len(s.buffer) > 0 {
		if err := s.dao.BatchInsert(s.buffer); err != nil {
			log.Printf("[追踪服务] 关闭前刷盘失败: %v", err)
		}
	}
	log.Println("[追踪服务] 已停止")
}

// redisKey 构造热数据 Redis Key，使用 strconv 避免 fmt.Sprintf 额外分配
func redisKey(driverID int64) string {
	return "tracking:latest:" + strconv.FormatInt(driverID, 10)
}

// ReportLocation 司机位置上报（HTTP → API Gateway → gRPC → tracking_srv）
// 热数据 → Redis Hash; 冷数据 → 内存缓冲区 → 定时批量写入 MySQL
func (s *Service) ReportLocation(ctx context.Context, r *pbt.ReportLocationReq) (*pbt.ReportLocationResp, error) {
	// 1. 参数校验
	if r.DriverId <= 0 {
		return &pbt.ReportLocationResp{Code: 400, Msg: "司机ID不合法"}, nil
	}
	if r.Longitude < -180 || r.Longitude > 180 || r.Latitude < -90 || r.Latitude > 90 {
		return &pbt.ReportLocationResp{Code: 400, Msg: "经纬度不合法"}, nil
	}

	now := time.Now()
	nowMs := now.UnixMilli()

	// 2. 更新热数据到 Redis（使用 struct 替代 map，减少 GC 压力）
	hotData := hotDataPool.Get().(*HotLocationData)
	hotData.DriverID = r.DriverId
	hotData.Longitude = r.Longitude
	hotData.Latitude = r.Latitude
	hotData.Speed = r.Speed
	hotData.Direction = r.Direction
	hotData.Accuracy = r.Accuracy
	hotData.Source = r.Source
	hotData.OrderID = r.OrderId
	hotData.ReportTime = nowMs
	hotData.OnlineStatus = 2
	jsonBytes, _ := json.Marshal(hotData)
	hotDataPool.Put(hotData)
	if err := config.RDB.Set(ctx, redisKey(r.DriverId), jsonBytes, hotDataTTL).Err(); err != nil {
		log.Printf("[追踪服务] Redis热数据写入失败: %v", err)
	}

	// 3. 更新司机表的当前位置（保持与现有 DriverUpdateLocation 一致）
	if err := config.DB.Model(&models.Driver{}).
		Where("id = ?", r.DriverId).
		Updates(map[string]interface{}{
			"current_lng": r.Longitude,
			"current_lat": r.Latitude,
			"updated_at":  now,
		}).Error; err != nil {
		log.Printf("[追踪服务] 更新司机位置失败: %v", err)
		// 不影响主流程
	}

	// 4. 冷数据写入缓冲区（异步批量刷盘）
	record := models.TrackingRecord{
		DriverId:   int(r.DriverId),
		OrderId:    int(r.OrderId),
		Longitude:  r.Longitude,
		Latitude:   r.Latitude,
		Speed:      r.Speed,
		Direction:  r.Direction,
		Accuracy:   r.Accuracy,
		Source:     int(r.Source),
		ReportTime: nowMs,
	}
	select {
	case s.bufferCh <- record:
	default:
		log.Printf("[追踪服务] 缓冲区已满，丢弃一条记录: driver=%d", r.DriverId)
	}

	// 5. 发布位置变更到 Redis Pub/Sub（使用 struct 替代 map，减少 GC 压力）
	if r.OrderId > 0 {
		wsPayload := wsPayloadPool.Get().(*wsLocationPayload)
		wsPayload.OrderID = r.OrderId
		wsPayload.DriverID = r.DriverId
		wsPayload.Longitude = r.Longitude
		wsPayload.Latitude = r.Latitude
		wsPayload.Speed = r.Speed
		wsPayload.Direction = r.Direction
		wsPayload.Accuracy = r.Accuracy
		wsPayload.Status = "en_route"
		wsBytes, _ := json.Marshal(wsPayload)
		wsPayloadPool.Put(wsPayload)
		if err := config.RDB.Publish(ctx, "channel:ws:location_update", wsBytes).Err(); err != nil {
			log.Printf("[追踪服务] 位置推送发布失败: %v", err)
		}
	}

	return &pbt.ReportLocationResp{Code: 0, Msg: "位置上报成功"}, nil
}

// GetLatestLocation 查询司机最新位置（优先从Redis热数据读取）
func (s *Service) GetLatestLocation(ctx context.Context, r *pbt.GetLatestLocationReq) (*pbt.GetLatestLocationResp, error) {
	if r.DriverId <= 0 {
		return &pbt.GetLatestLocationResp{Code: 400, Msg: "司机ID不合法"}, nil
	}

	// 1. 先从 Redis 热数据读取（使用 struct 替代 map，消除类型断言开销）
	val, err := config.RDB.Get(ctx, redisKey(r.DriverId)).Result()
	if err == nil && val != "" {
		var data HotLocationData
		if json.Unmarshal([]byte(val), &data) == nil {
			return &pbt.GetLatestLocationResp{
				Code: 0,
				Msg:  "查询成功",
				Location: &pbt.LocationInfo{
					DriverId:     data.DriverID,
					Longitude:    data.Longitude,
					Latitude:     data.Latitude,
					Speed:        data.Speed,
					Direction:    data.Direction,
					ReportTime:   data.ReportTime,
					OnlineStatus: int32(data.OnlineStatus),
				},
			}, nil
		}
	}

	// 2. Redis未命中 → 回源查 MySQL 最新记录
	// 同时查司机表的在线状态
	var record models.TrackingRecord
	dbErr := config.DB.Where("driver_id = ?", r.DriverId).
		Order("report_time DESC").
		First(&record).Error

	var driver models.Driver
	config.DB.Where("id = ?", r.DriverId).First(&driver)

	if dbErr != nil {
		// 连MySQL也没有 → 回退查司机表的current_lat/lng
		if driver.ID > 0 {
			return &pbt.GetLatestLocationResp{
				Code: 0,
				Msg:  "查询成功（回退数据源）",
				Location: &pbt.LocationInfo{
					DriverId:     int64(driver.ID),
					Longitude:    driver.CurrentLng,
					Latitude:     driver.CurrentLat,
					OnlineStatus: int32(driver.OnlineStatus),
				},
			}, nil
		}
		return &pbt.GetLatestLocationResp{Code: 500, Msg: "未找到该司机的位置信息"}, nil
	}

	return &pbt.GetLatestLocationResp{
		Code: 0,
		Msg:  "查询成功",
		Location: &pbt.LocationInfo{
			DriverId:     int64(record.DriverId),
			Longitude:    record.Longitude,
			Latitude:     record.Latitude,
			Speed:        record.Speed,
			Direction:    record.Direction,
			ReportTime:   record.ReportTime,
			OnlineStatus: int32(driver.OnlineStatus),
		},
	}, nil
}

// GetTrack 查询司机历史轨迹（分页从MySQL冷数据查询）
func (s *Service) GetTrack(ctx context.Context, r *pbt.GetTrackReq) (*pbt.GetTrackResp, error) {
	if r.DriverId <= 0 {
		return &pbt.GetTrackResp{Code: 400, Msg: "司机ID不合法"}, nil
	}

	page := r.Page
	if page <= 0 {
		page = 1
	}
	pageSize := r.PageSize
	if pageSize <= 0 {
		pageSize = 50
	}
	if pageSize > 200 {
		pageSize = 200
	}

	records, total, err := s.dao.GetTrackByDriver(
		int(r.DriverId),
		r.StartTime,
		r.EndTime,
		page,
		pageSize,
	)
	if err != nil {
		return &pbt.GetTrackResp{Code: 500, Msg: "查询轨迹失败: " + err.Error()}, nil
	}

	points := make([]*pbt.TrackPoint, 0, len(records))
	for _, rec := range records {
		points = append(points, &pbt.TrackPoint{
			Longitude:  rec.Longitude,
			Latitude:   rec.Latitude,
			Speed:      rec.Speed,
			Direction:  rec.Direction,
			ReportTime: rec.ReportTime,
		})
	}

	return &pbt.GetTrackResp{
		Code:   0,
		Msg:    "查询成功",
		Points: points,
		Total:  total,
	}, nil
}

// batchFlushWorker 后台协程：定时批量刷盘
func (s *Service) batchFlushWorker() {
	ticker := time.NewTicker(batchFlushPeriod)
	defer ticker.Stop()

	var batch []models.TrackingRecord

	for {
		select {
		case <-s.stopCh:
			// 刷空剩余数据
			if len(batch) > 0 {
				s.dao.BatchInsert(batch)
			}
			return

		case record := <-s.bufferCh:
			batch = append(batch, record)
			if len(batch) >= batchFlushSize {
				if err := s.dao.BatchInsert(batch); err != nil {
					log.Printf("[追踪服务] 批量写入失败: %v", err)
				}
				batch = batch[:0]
			}

		case <-ticker.C:
			if len(batch) > 0 {
				if err := s.dao.BatchInsert(batch); err != nil {
					log.Printf("[追踪服务] 定时刷盘失败: %v", err)
				} else {
					log.Printf("[追踪服务] 定时刷盘 %d 条", len(batch))
				}
				batch = batch[:0]
			}
		}
	}
}


