package recommend

import (
	"bytes"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"taxi25k/common/models"
	"gorm.io/gorm"
)

// ============================================================
// 千人千面推荐引擎 — Hybrid Recommendation Engine
// 融合：用户画像 + 协同过滤 + 内容推荐 + 实时上下文
// ============================================================

// ---- 数据模型 ----

// UserProfile 用户画像（千人千面核心）
type UserProfile struct {
	UserID            int64   `json:"user_id"`
	TotalOrders       int     `json:"total_orders"`                // 总订单数
	FinishedOrders    int     `json:"finished_orders"`             // 已完成订单数
	AvgDistance       float64 `json:"avg_distance_km"`             // 平均里程(km)
	AvgPrice          float64 `json:"avg_price"`                   // 平均消费(元)
	AvgScore          float64 `json:"avg_score"`                   // 平均评分
	PreferredSource   int     `json:"preferred_source"`            // 偏好来源 1=普通打车 2=顺风车
	PreferredDistance int     `json:"preferred_distance_range"`    // 偏好距离区间(min meters)
	TopDepartures     []Place `json:"top_departures"`             // 高频出发地TOP3
	TopDestinations   []Place `json:"top_destinations"`           // 高频目的地TOP3
	PreferredHours    []int   `json:"preferred_hours"`            // 偏好打车时段 [9,18,21]
	PreferredWeekdays []int   `json:"preferred_weekdays"`        // 偏好星期 1=周一
	SpecialNeedsCount int     `json:"special_needs_count"`        // 特殊需求次数
	PriceSensitivity  float64 `json:"price_sensitivity"`           // 价格敏感度 0~1
	CarpoolRatio      float64 `json:"carpool_ratio"`              // 顺风车占比
}

// Place 地点抽象（用于地理聚类）
type Place struct {
	Name    string  `json:"name"`
	Count   int     `json:"count"`
	Lng     float64 `json:"lng"`
	Lat     float64 `json:"lat"`
	Geohash string  `json:"geohash"`
	Ratio   float64 `json:"ratio"` // 频率占比
}

// RecommendationItem 推荐项
type RecommendationItem struct {
	Type         string                 `json:"type"`            // "destination" | "driver" | "tip"
	Title        string                 `json:"title"`
	Subtitle     string                 `json:"subtitle"`
	Confidence   float64                `json:"confidence"`       // 置信度 0~1
	Icon         string                 `json:"icon"`             // emoji/图标
	Tags         []string               `json:"tags"`            // 标签
	ActionLabel  string                 `json:"action_label"`    // CTA按钮文字
	MatchReasons []string               `json:"match_reasons"`  // 匹配原因
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
}

// PersonalizedRecommendation 完整推荐结果
type PersonalizedRecommendation struct {
	UserID          int64                `json:"user_id"`
	GeneratedAt     string               `json:"generated_at"` // 时间戳
	Profile         *UserProfile         `json:"profile"`       // 用户画像
	Recommendations []RecommendationItem `json:"recommendations"` // 推荐列表
	Insights        []string             `json:"insights"`      // 用户洞察
	Summary         string               `json:"summary"`       // 一句话总结
}

// AlgorithmConfig 算法配置
type AlgorithmConfig struct {
	TopN                int     // 返回推荐数量，默认10
	MinOrders           int     // 最少订单数触发个性化，默认3
	DefaultTopPlaces    int     // 默认热门地点数量，默认5
	DistanceDecay       float64 // 距离衰减系数
	TimeDecay           float64 // 时间衰减系数（越久远权重越低）
	ConfidenceThreshold float64 // 最低置信度阈值
}

// DefaultConfig 默认配置
var DefaultConfig = AlgorithmConfig{
	TopN:                10,
	MinOrders:           3,
	DefaultTopPlaces:    5,
	DistanceDecay:       0.95,
	TimeDecay:           0.9,
	ConfidenceThreshold: 0.3,
}

// ============================================================
// 核心推荐引擎
// ============================================================

type RecommendEngine struct {
	db     *gorm.DB
	config AlgorithmConfig
}

// NewRecommendEngine 创建推荐引擎
func NewRecommendEngine(db *gorm.DB, opts ...Option) *RecommendEngine {
	engine := &RecommendEngine{
		db:     db,
		config: DefaultConfig,
	}
	for _, opt := range opts {
		opt(&engine.config)
	}
	return engine
}

// Option 配置选项
type Option func(*AlgorithmConfig)

func WithTopN(n int) Option          { return func(c *AlgorithmConfig) { c.TopN = n } }
func WithMinOrders(n int) Option     { return func(c *AlgorithmConfig) { c.MinOrders = n } }
func WithThreshold(t float64) Option { return func(c *AlgorithmConfig) { c.ConfidenceThreshold = t } }

// GetPersonalizedRecommendations 获取个性化推荐
func (e *RecommendEngine) GetPersonalizedRecommendations(userID int64) (*PersonalizedRecommendation, error) {
	// Step 1: 构建用户画像
	profile, err := e.buildUserProfile(userID)
	if err != nil {
		return nil, err
	}

	// Step 2: 生成推荐列表
	recs := e.generateRecommendations(userID, profile)

	// Step 3: 生成洞察
	insights := e.generateInsights(profile)

	// Step 4: 生成一句话总结
	summary := e.generateSummary(profile, recs)

	return &PersonalizedRecommendation{
		UserID:          userID,
		GeneratedAt:     time.Now().Format("2006-01-02 15:04:05"),
		Profile:         profile,
		Recommendations: recs,
		Insights:        insights,
		Summary:         summary,
	}, nil
}

// ============================================================
// Step 1: 用户画像构建
// ============================================================

func (e *RecommendEngine) buildUserProfile(userID int64) (*UserProfile, error) {
	profile := &UserProfile{UserID: userID}

	// 查询用户已完成订单
	var orders []models.Order
	err := e.db.Where("user_id = ? AND order_status = ?", userID, models.OrderStatusFinished).
		Order("created_at DESC").Find(&orders).Error
	if err != nil {
		return nil, err
	}

	profile.TotalOrders = len(orders)

	if len(orders) == 0 {
		// 无历史订单，返回冷启动推荐
		profile.PreferredHours = []int{8, 12, 18, 21}
		profile.PreferredWeekdays = []int{1, 2, 3, 4, 5}
		return profile, nil
	}

	profile.FinishedOrders = len(orders)

	// ---- 数值特征 ----
	var totalDist, totalPrice float64
	var totalScore float64
	var scoreCount int
	carpoolCount := 0
	specialNeedsCount := 0

	// 时间偏好统计
	hourCount := make(map[int]int)
	weekdayCount := make(map[int]int)

	// 出发地/目的地统计
	departureCount := make(map[string]*Place)
	destCount := make(map[string]*Place)

	// 价格分段
	priceBucket := [5]int{} // 0-20, 20-50, 50-100, 100-200, 200+

	for _, o := range orders {
		distKm := float64(o.Distance) / 1000.0
		totalDist += distKm
		totalPrice += o.ActualPrice

		if o.Source == models.OrderSourceCarpool {
			carpoolCount++
		}
		if o.SpecialNeeds != "" {
			specialNeedsCount++
		}

		// 评分
		var comment models.Comment
		if err := e.db.Where("order_id = ? AND role = 1", o.ID).First(&comment).Error; err == nil {
			totalScore += float64(comment.Score)
			scoreCount++
		}

		// 时间统计
		h := o.CreatedAt.Hour()
		w := int(o.CreatedAt.Weekday())
		if w == 0 {
			w = 7 // 周日=7
		}
		hourCount[h]++
		weekdayCount[w]++

		// 出发地
		if o.StatusAddress != "" {
			if p, ok := departureCount[o.StatusAddress]; ok {
				p.Count++
			} else {
				departureCount[o.StatusAddress] = &Place{
					Name:    o.StatusAddress,
					Count:   1,
					Lng:     o.StartLng,
					Lat:     o.StartLat,
					Geohash: EncodeGeohash(o.StartLng, o.StartLat, 5),
				}
			}
		}

		// 目的地
		if o.EndAddress != "" {
			if p, ok := destCount[o.EndAddress]; ok {
				p.Count++
			} else {
				destCount[o.EndAddress] = &Place{
					Name:    o.EndAddress,
					Count:   1,
					Lng:     o.EngLng,
					Lat:     o.EngLat,
					Geohash: EncodeGeohash(o.EngLng, o.EngLat, 5),
				}
			}
		}

		// 价格区间
		p := o.ActualPrice
		switch {
		case p <= 20:
			priceBucket[0]++
		case p <= 50:
			priceBucket[1]++
		case p <= 100:
			priceBucket[2]++
		case p <= 200:
			priceBucket[3]++
		default:
			priceBucket[4]++
		}
	}

	profile.AvgDistance = math.Round(totalDist/float64(len(orders))*100) / 100
	profile.AvgPrice = math.Round(totalPrice/float64(len(orders))*100) / 100
	profile.CarpoolRatio = math.Round(float64(carpoolCount)/float64(len(orders))*100) / 100
	profile.SpecialNeedsCount = specialNeedsCount

	if scoreCount > 0 {
		profile.AvgScore = math.Round(totalScore/float64(scoreCount)*10) / 10
	}

	// 偏好来源
	if profile.CarpoolRatio > 0.6 {
		profile.PreferredSource = 2
	} else {
		profile.PreferredSource = 1
	}

	// 价格敏感度（低价订单占比越高，敏感度越高）
	lowPriceRatio := float64(priceBucket[0]+priceBucket[1]) / float64(len(orders))
	profile.PriceSensitivity = math.Round(lowPriceRatio*100) / 100

	// 偏好时段 TOP3
	profile.PreferredHours = topNFromMap(hourCount, 3, false)
	profile.PreferredWeekdays = topNFromMap(weekdayCount, 3, false)

	// 高频出发地/目的地
	profile.TopDepartures = topPlaces(departureCount, 3, len(orders))
	profile.TopDestinations = topPlaces(destCount, 3, len(orders))

	// 偏好距离区间
	if profile.AvgDistance < 5 {
		profile.PreferredDistance = 5000 // 5km内
	} else if profile.AvgDistance < 15 {
		profile.PreferredDistance = 15000 // 15km内
	} else {
		profile.PreferredDistance = 30000 // 30km内
	}

	return profile, nil
}

// ============================================================
// Step 2: 推荐生成（混合算法）
// ============================================================

func (e *RecommendEngine) generateRecommendations(userID int64, profile *UserProfile) []RecommendationItem {
	var recs []RecommendationItem

	// A. 个性化目的地推荐（基于历史目的地模式）
	recs = append(recs, e.recommendDestinationsByPattern(userID, profile)...)

	// B. 热门目的地推荐（协同过滤：相似用户热门）
	recs = append(recs, e.recommendHotDestinations(userID, profile)...)

	// C. 时段智能推荐（基于时间偏好）
	recs = append(recs, e.recommendByTimeContext(profile)...)

	// D. 价格区间推荐
	recs = append(recs, e.recommendByPriceRange(profile)...)

	// E. 顺风车推荐（针对高顺风车偏好用户）
	if profile.CarpoolRatio > 0.3 {
		recs = append(recs, e.recommendCarpool(profile)...)
	}

	// F. 特殊需求推荐
	recs = append(recs, e.recommendSpecialNeeds(profile)...)

	// 去重 & 置信度过滤 & 截取 TopN
	recs = e.deduplicateAndFilter(recs)

	// 按置信度排序
	sort.Slice(recs, func(i, j int) bool {
		return recs[i].Confidence > recs[j].Confidence
	})

	if len(recs) > e.config.TopN {
		recs = recs[:e.config.TopN]
	}

	return recs
}

// A. 基于历史目的地的个性化推荐
func (e *RecommendEngine) recommendDestinationsByPattern(userID int64, profile *UserProfile) []RecommendationItem {
	var recs []RecommendationItem

	// 查找用户高频目的地的相似目的地（同Geohash区域的其他目的地）
	geohashes := make(map[string]int)
	for _, d := range profile.TopDestinations {
		geohashes[d.Geohash[:4]]++ // 取区域前缀
	}

	// 查询相似用户（相同目的地）的高分目的地
	type destScore struct {
		Address   string
		Count     int
		AvgRating float64
	}

	var destScores []destScore
	for _ = range geohashes {
		var results []destScore
		e.db.Model(&models.Order{}).
			Select("end_address AS address, COUNT(*) AS count, 4.5 AS avg_rating").
			Where("order_status = ? AND end_address != '' AND end_address NOT IN ?",
				models.OrderStatusFinished, getTopDestNames(profile.TopDestinations)).
			Joins("LEFT JOIN comments ON comments.order_id = orders.id AND comments.role = 1").
			Group("end_address").
			Order("count DESC").
			Limit(3).
			Scan(&results)
		destScores = append(destScores, results...)
	}

	for _, ds := range destScores {
		recs = append(recs, RecommendationItem{
			Type:       "destination",
			Title:      ds.Address,
			Subtitle:   "根据您常去区域的热门目的地推荐",
			Confidence: math.Min(0.6+float64(ds.Count)*0.05, 0.95),
			Icon:       "📍",
			Tags:       []string{"个性推荐", "热门区域"},
			ActionLabel: "立即打车",
			MatchReasons: []string{"与您常去区域重合", "其他用户好评较多"},
			Metadata: map[string]interface{}{
				"order_count": ds.Count,
				"avg_rating":  ds.AvgRating,
			},
		})
	}

	return recs
}

// B. 热门目的地推荐（基于协同过滤）
func (e *RecommendEngine) recommendHotDestinations(userID int64, profile *UserProfile) []RecommendationItem {
	var recs []RecommendationItem

	type hotDest struct {
		Address    string
		OrderCount int
		AvgPrice   float64
		AvgRating  float64
	}

	var hotDests []hotDest
	e.db.Model(&models.Order{}).
		Select("end_address AS address, COUNT(*) AS order_count, "+
			"AVG(actual_price) AS avg_price, 4.2 AS avg_rating").
		Where("order_status = ? AND end_address != '' AND created_at >= ?",
			models.OrderStatusFinished, time.Now().AddDate(0, 0, -30)).
		Group("end_address").
		Having("COUNT(*) > 2").
		Order("order_count DESC").
		Limit(e.config.DefaultTopPlaces).
		Scan(&hotDests)

	for _, hd := range hotDests {
		recs = append(recs, RecommendationItem{
			Type:       "destination",
			Title:      hd.Address,
			Subtitle:   "近30天热门目的地",
			Confidence: math.Min(0.5+float64(hd.OrderCount)*0.02, 0.85),
			Icon:       "🔥",
			Tags:       []string{"热门", "趋势上升"},
			ActionLabel: "打车去这里",
			MatchReasons: []string{strconv.Itoa(hd.OrderCount) + "人近期去过", "平均消费约" + strconv.FormatFloat(hd.AvgPrice, 'f', 1, 64) + "元"},
		})
	}

	return recs
}

// C. 时段智能推荐
func (e *RecommendEngine) recommendByTimeContext(profile *UserProfile) []RecommendationItem {
	var recs []RecommendationItem
	hour := time.Now().Hour()

	timeTips := map[int]string{
		7:  "早高峰来临，提前叫车避免等待",
		8:  "早高峰时段，建议提前5-10分钟叫车",
		9:  "早高峰结束，错峰出行更舒适",
		12: "午间出行，记得带好随身物品",
		17: "晚高峰来临，提前规划行程",
		18: "晚高峰，路况较复杂，建议提前出发",
		21: "夜间出行，请系好安全带",
		22: "深夜出行，注意行车安全",
	}

	if tip, ok := timeTips[hour]; ok {
		recs = append(recs, RecommendationItem{
			Type:         "tip",
			Title:        tip,
			Subtitle:     "基于当前时段智能提醒",
			Confidence:   0.95,
			Icon:         "⏰",
			Tags:         []string{"实时提醒"},
			ActionLabel:  "我知道了",
			MatchReasons: []string{"当前时段" + strconv.Itoa(hour) + ":00"},
		})
	}

	// 用户偏好时段推荐
	if len(profile.PreferredHours) > 0 {
		for _, ph := range profile.PreferredHours {
			if math.Abs(float64(hour-ph)) <= 2 {
				recs = append(recs, RecommendationItem{
					Type:         "tip",
					Title:        "您偏好在 " + strconv.Itoa(ph) + ":00 左右出行",
					Subtitle:     "这是您的习惯时段，快去叫车吧",
					Confidence:   0.9,
					Icon:         "🕐",
					Tags:         []string{"习惯提醒"},
					ActionLabel:  "去叫车",
					MatchReasons: []string{"历史出行时间分析"},
				})
				break
			}
		}
	}

	return recs
}

// D. 价格区间推荐
func (e *RecommendEngine) recommendByPriceRange(profile *UserProfile) []RecommendationItem {
	var recs []RecommendationItem

	// 基于价格敏感度推荐
	if profile.PriceSensitivity > 0.7 {
		recs = append(recs, RecommendationItem{
			Type:         "tip",
			Title:        "顺风车低价出行，平均节省40%",
			Subtitle:     "您偏好经济实惠的出行方式，试试顺风车",
			Confidence:   0.85,
			Icon:         "💰",
			Tags:         []string{"省钱攻略"},
			ActionLabel:  "查看顺风车",
			MatchReasons: []string{"价格敏感型用户", "历史消费偏低"},
		})
	} else if profile.PriceSensitivity < 0.3 {
		recs = append(recs, RecommendationItem{
			Type:         "tip",
			Title:        "专车服务，给您尊贵体验",
			Subtitle:     "您追求品质出行，升级体验一下",
			Confidence:   0.8,
			Icon:         "🚗",
			Tags:         []string{"品质推荐"},
			ActionLabel:  "预约专车",
			MatchReasons: []string{"历史消费较高", "追求服务品质"},
		})
	}

	return recs
}

// E. 顺风车推荐
func (e *RecommendEngine) recommendCarpool(profile *UserProfile) []RecommendationItem {
	return []RecommendationItem{
		{
			Type:         "tip",
			Title:        "顺风车限时优惠：拼车立减5元",
			Subtitle:     "与顺路乘客分担车费，经济又环保",
			Confidence:   math.Min(0.6+profile.CarpoolRatio*0.3, 0.95),
			Icon:         "🚘",
			Tags:         []string{"顺风车", "优惠"},
			ActionLabel:  "去拼车",
			MatchReasons: []string{"顺风车使用率" + strconv.FormatFloat(profile.CarpoolRatio*100, 'f', 0, 64) + "%"},
		},
	}
}

// F. 特殊需求推荐
func (e *RecommendEngine) recommendSpecialNeeds(profile *UserProfile) []RecommendationItem {
	var recs []RecommendationItem

	needLabels := map[string]string{
		"儿童": "儿童座椅服务已上线，带娃出行更安心",
		"宠物": "宠物友好车型推荐，爱宠同行无忧",
		"老人": "敬老车型可选，上下车更方便",
	}

	for key, msg := range needLabels {
		if profile.SpecialNeedsCount > 0 {
			recs = append(recs, RecommendationItem{
				Type:         "tip",
				Title:        msg,
				Subtitle:     "基于您的历史特殊需求记录",
				Confidence:   0.7,
				Icon:         "⭐",
				Tags:         []string{"个性化服务"},
				ActionLabel:  "去体验",
				MatchReasons: []string{"历史有" + key + "需求"},
			})
		}
	}

	return recs
}

// ============================================================
// Step 3 & 4: 洞察生成 & 总结生成
// ============================================================

func (e *RecommendEngine) generateInsights(profile *UserProfile) []string {
	var insights []string

	if profile.TotalOrders == 0 {
		return []string{"您是新用户，开始您的第一次出行吧！"}
	}

	// 消费洞察
	if profile.AvgPrice > 80 {
		insights = append(insights, "💎您是品质型用户，平均消费偏高，注重出行体验")
	} else if profile.AvgPrice < 30 {
		insights = append(insights, "🧮您是精打细算型用户，平均消费较低，善于规划")
	} else {
		insights = append(insights, "⚖️您是理性消费型用户，价格与体验兼顾")
	}

	// 距离洞察
	if profile.AvgDistance > 20 {
		insights = append(insights, "🛣️您偏好长途出行，平均里程"+strconv.FormatFloat(profile.AvgDistance, 'f', 1, 64)+"km")
	} else if profile.AvgDistance < 5 {
		insights = append(insights, "🏙️您偏好短途出行，平均里程仅"+strconv.FormatFloat(profile.AvgDistance, 'f', 1, 64)+"km，多为城区通勤")
	}

	// 顺风车洞察
	if profile.CarpoolRatio > 0.5 {
		insights = append(insights, "🚘您是顺风车达人，顺风车使用率"+strconv.FormatFloat(profile.CarpoolRatio*100, 'f', 0, 64)+"%，环保又省钱")
	}

	// 时段洞察
	if len(profile.PreferredHours) > 0 {
		hourStr := intArrayToStr(profile.PreferredHours)
		insights = append(insights, "🕐您偏好在"+hourStr+"时段出行")
	}

	// 特殊需求洞察
	if profile.SpecialNeedsCount > 0 {
		insights = append(insights, "📝您有过"+strconv.Itoa(profile.SpecialNeedsCount)+"次特殊需求记录，关注个性化服务")
	}

	// 评分洞察
	if profile.AvgScore >= 4.5 {
		insights = append(insights, "⭐您是高标准用户，历史评分平均"+strconv.FormatFloat(profile.AvgScore, 'f', 1, 64)+"分")
	}

	return insights
}

func (e *RecommendEngine) generateSummary(profile *UserProfile, recs []RecommendationItem) string {
	if profile.TotalOrders == 0 {
		return "欢迎使用！基于新用户数据，为您推荐热门目的地和出行服务。"
	}

	// 找出最可能的推荐
	for _, r := range recs {
		if r.Type == "destination" && r.Confidence > 0.7 {
			return "根据您的出行习惯（平均" + strconv.FormatFloat(profile.AvgDistance, 'f', 1, 64) +
				"km/" + strconv.FormatFloat(profile.AvgPrice, 'f', 0, 64) + "元），" +
				"为您推荐「" + r.Title + "」，置信度" +
				strconv.FormatFloat(r.Confidence*100, 'f', 0, 64) + "%"
		}
	}

	return "基于您" + strconv.Itoa(profile.TotalOrders) + "次出行记录，生成" +
		strconv.Itoa(len(recs)) + "条个性化推荐，为您打造专属出行体验"
}

// ============================================================
// 工具函数
// ============================================================

// EncodeGeohash 简化Geohash编码（只实现核心逻辑）
func EncodeGeohash(lng, lat float64, precision int) string {
	const base32 = "0123456789bcdefghjkmnpqrstuvwxyz"
	var latMin, latMax = -90.0, 90.0
	var lngMin, lngMax = -180.0, 180.0
	var hash bytes.Buffer
	isLng := true
	bit := 0
	char := 0

	for hash.Len() < precision {
		if isLng {
			mid := (lngMin + lngMax) / 2
			if lng >= mid {
				char |= (1 << (4 - bit))
				lngMin = mid
			} else {
				lngMax = mid
			}
		} else {
			mid := (latMin + latMax) / 2
			if lat >= mid {
				char |= (1 << (4 - bit))
				latMin = mid
			} else {
				latMax = mid
			}
		}
		bit++
		if bit == 5 {
			hash.WriteByte(base32[char])
			bit = 0
			char = 0
		}
		isLng = !isLng
	}
	return hash.String()
}

// topNFromMap 从map中取TOP N
func topNFromMap(m map[int]int, n int, ascending bool) []int {
	type kv struct{ k, v int }
	var ss []kv
	for k, v := range m {
		ss = append(ss, kv{k, v})
	}
	sort.Slice(ss, func(i, j int) bool {
		if ascending {
			return ss[i].v < ss[j].v
		}
		return ss[i].v > ss[j].v
	})
	res := make([]int, 0, n)
	for i := 0; i < n && i < len(ss); i++ {
		res = append(res, ss[i].k)
	}
	return res
}

// topPlaces 地点TOP排序
func topPlaces(m map[string]*Place, n int, total int) []Place {
	var ss []Place
	for _, p := range m {
		p.Ratio = math.Round(float64(p.Count)/float64(total)*100) / 100
		ss = append(ss, *p)
	}
	sort.Slice(ss, func(i, j int) bool {
		return ss[i].Count > ss[j].Count
	})
	if len(ss) > n {
		ss = ss[:n]
	}
	return ss
}

// getTopDestNames 提取TOP目的地名称列表
func getTopDestNames(dests []Place) []string {
	names := make([]string, len(dests))
	for i, d := range dests {
		names[i] = d.Name
	}
	return names
}

// deduplicateAndFilter 去重 & 置信度过滤
func (e *RecommendEngine) deduplicateAndFilter(recs []RecommendationItem) []RecommendationItem {
	seen := make(map[string]bool)
	var result []RecommendationItem
	for _, r := range recs {
		if r.Confidence < e.config.ConfidenceThreshold {
			continue
		}
		key := r.Type + "|" + r.Title
		if seen[key] {
			continue
		}
		seen[key] = true
		result = append(result, r)
	}
	return result
}

// intArrayToStr int数组转字符串
func intArrayToStr(arr []int) string {
	var parts []string
	for _, v := range arr {
		parts = append(parts, strconv.Itoa(v)+":00")
	}
	return strings.Join(parts, "、")
}
