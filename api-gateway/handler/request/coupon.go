package request

type CouponAdd struct {
	Name             string           `form:"name" json:"name" xml:"name"  binding:"required"`
	Type             int32            `form:"type" json:"type" xml:"type" binding:"required"`
	Value            float64          `form:"value" json:"value" xml:"value" binding:"required"`
	MinAmount        float64          `form:"min_amount" json:"min_amount" xml:"min_amount" binding:"required"`
	TimeLocationRule TimeLocationRule `form:"time_location_rule" json:"time_location_rule" xml:"time_location_rule" binding:"required"`
	IssueCount       int32            `form:"issue_count" json:"issue_count" xml:"issue_count" binding:"required"`
	Status           int32            `form:"status" json:"status" xml:"status" binding:"required"`
}

type TimeRange struct {
	Start string `form:"start" json:"start" xml:"start"  binding:"required"`
	End   string `form:"end" json:"end" xml:"end"  binding:"required"`
}

type TimeLocationRule struct {
	Cities    []string    `form:"cities" json:"cities" xml:"cities"  binding:"required"`
	Areas     []string    `form:"areas" json:"areas" xml:"areas" `
	TimeRange []TimeRange `form:"time_range" json:"time_range" xml:"time_range" binding:"required,min=1"` // 时间段列表
	CarTypes  []string    `form:"car_types" json:"car_types" xml:"car_types"  binding:"required"`
}

type CouponIssue struct {
	UserID         int64  `form:"user_id" json:"user_id" xml:"user_id"  binding:"required"`
	TimeLocationID int64  `form:"time_location_id" json:"time_location_id" xml:"time_location_id" binding:"required"`
	ExpireTime     string `form:"expire_time" json:"expire_time" xml:"expire_time" binding:"required"`
	SourceType     int64  `form:"source_type" json:"source_type" xml:"source_type"  binding:"required"`
}

type CouponDisplay struct {
	UserID     int64  `form:"user_id" json:"user_id" xml:"user_id"  binding:"required"`
	Name       string `form:"name" json:"name" xml:"name"`
	SourceType int64  `form:"source_type" json:"source_type" xml:"source_type"`
}

type CouponValidate struct {
	UserID         int64   `form:"user_id" json:"user_id" xml:"user_id" binding:"required"`
	CouponRecordID int64   `form:"coupon_record_id" json:"coupon_record_id" xml:"coupon_record_id" binding:"required"`
	OrderAmount    float64 `form:"order_amount" json:"order_amount" xml:"order_amount" binding:"required"`
	StartCity      string  `form:"start_city" json:"start_city" xml:"start_city" binding:"required"`
	EndCity        string  `form:"end_city" json:"end_city" xml:"end_city" binding:"required"`
	StartArea      string  `form:"start_area" json:"start_area" xml:"start_area"`
	EndArea        string  `form:"end_area" json:"end_area" xml:"end_area"`
	CarType        string  `form:"car_type" json:"car_type" xml:"car_type" binding:"required"`
}

type CouponCollection struct {
	UserID         int64 `form:"user_id" json:"user_id" xml:"user_id" binding:"required"`
	TimeLocationID int64 `form:"time_location_id" json:"time_location_id" xml:"time_location_id" binding:"required"`
}

type CouponSharing struct {
	UserID         int64  `form:"user_id" json:"user_id" xml:"user_id" binding:"required"`
	TimeLocationID int64  `form:"time_location_id" json:"time_location_id" xml:"time_location_id" binding:"required"`
	RecipientId    int64  `form:"recipient_id" json:"recipient_id" xml:"recipient_id" binding:"required"`
	Remark         string `form:"remark" json:"remark" xml:"remark" binding:"required"`
}
