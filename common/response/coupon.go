package response

type CouponDisplay struct {
	ObtainTime       string  `json:"obtain_time"`
	ExpireTime       string  `json:"expire_time"`
	SourceType       string  `json:"source_type"`
	Name             string  `json:"name"`
	Value            string  `json:"value"`
	MinAmount        float64 `json:"min_amount"`
	TimeLocationRule string  `json:"time_location_rule"`
}
