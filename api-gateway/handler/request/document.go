package request

// DriverUploadDocumentRequest 司机上传证件请求
type DriverUploadDocumentRequest struct {
	DriverId int    `form:"driver_id" json:"driver_id" binding:"required"`
	DocType  string `form:"doc_type"  json:"doc_type"  binding:"required"` // 证件类型
}

// DriverGetDocumentsRequest 查询司机证件请求
type DriverGetDocumentsRequest struct {
	DriverId int    `form:"driver_id" json:"driver_id" binding:"required"`
	DocType  string `form:"doc_type"  json:"doc_type"` // 可选，过滤
}

// DriverAuditDocumentRequest 审核证件请求
type DriverAuditDocumentRequest struct {
	DocumentId   int    `form:"document_id"   json:"document_id"   binding:"required"`
	Status       int    `form:"status"        json:"status"        binding:"required"` // 2-通过 3-不通过
	RejectReason string `form:"reject_reason" json:"reject_reason"`
}
