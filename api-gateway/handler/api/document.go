package api

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"taxi25k/api-gateway/handler/request"
	"taxi25k/common/config"
	"taxi25k/common/pkg"

	"github.com/gin-gonic/gin"
)

type uploadDocResp struct {
	DocumentId int64  `json:"document_id"`
	FileURL    string `json:"file_url"`
	FileName   string `json:"file_name"`
	FileSize   int64  `json:"file_size"`
	Status     string `json:"status"`
}

// getDocumentClient 创建文档gRPC客户端
func getDocumentClient() pkg.DocumentClient {
	return pkg.NewDocumentClient(config.DriverConn)
}

// DriverUploadDocument 司机上传证件文件
// 接收multipart/form-data，包含文件 + driver_id + doc_type
func DriverUploadDocument(c *gin.Context) {
	// 1. 获取上传文件
	file, err := c.FormFile("file")
	if err != nil {
		pkg.FailResponse(c, "请选择要上传的证件文件")
		return
	}

	// 2. 获取参数
	driverIdStr := c.PostForm("driver_id")
	docType := c.PostForm("doc_type")
	if driverIdStr == "" || docType == "" {
		pkg.FailResponse(c, "参数缺失: driver_id 和 doc_type 为必填")
		return
	}
	driverId, err := strconv.ParseInt(driverIdStr, 10, 64)
	if err != nil {
		pkg.FailResponse(c, "driver_id 格式错误")
		return
	}

	// 3. 校验文件大小（最大10MB）
	if file.Size > 10*1024*1024 {
		pkg.FailResponse(c, "文件大小不能超过10MB")
		return
	}

	// 4. 校验文件扩展名
	ext := strings.ToLower(filepath.Ext(file.Filename))
	allowedExts := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".pdf": true, ".bmp": true}
	if !allowedExts[ext] {
		pkg.FailResponse(c, "不支持的文件格式，仅支持 jpg/jpeg/png/pdf/bmp")
		return
	}

	// 5. 构造七牛云存储路径
	// 格式: documents/{driver_id}/{doc_type}_{timestamp}{ext}
	key := fmt.Sprintf("documents/%d/%s_%d%s", driverId, docType, time.Now().UnixMilli(), ext)

	// 6. 上传文件到七牛云（调用第三方存储服务）
	uploader := pkg.NewQiniuUploader()
	fileURL, err := uploader.UploadFile(file, key)
	if err != nil {
		pkg.FailResponse(c, "文件上传到云存储失败: "+err.Error())
		return
	}

	// 7. 通过gRPC调用driver-srv保存证件记录
	docClient := getDocumentClient()
	resp, err := docClient.DriverSaveDocument(c, &pkg.DriverSaveDocumentReq{
		DriverId: driverId,
		DocType:  docType,
		FileURL:  fileURL,
		FileName: file.Filename,
		FileSize: file.Size,
	})
	if err != nil {
		pkg.FailResponse(c, "保存证件记录失败: "+err.Error())
		return
	}
	if resp.Code != 200 {
		pkg.FailResponse(c, resp.Msg)
		return
	}

	pkg.SuccessResponse(c, uploadDocResp{
		DocumentId: resp.DocumentId,
		FileURL:    fileURL,
		FileName:   file.Filename,
		FileSize:   file.Size,
		Status:     resp.Msg,
	})
}

// DriverGetDocuments 查询司机的证件列表
func DriverGetDocuments(c *gin.Context) {
	var form request.DriverGetDocumentsRequest
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数缺失")
		return
	}

	docClient := getDocumentClient()
	resp, err := docClient.DriverGetDocuments(c, &pkg.DriverGetDocumentsReq{
		DriverId: int64(form.DriverId),
		DocType:  form.DocType,
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	}
	if resp.Code != 200 {
		pkg.FailResponse(c, resp.Msg)
		return
	}

	pkg.SuccessResponse(c, resp.List)
}

// DriverAuditDocument 审核司机证件
func DriverAuditDocument(c *gin.Context) {
	var form request.DriverAuditDocumentRequest
	if err := c.ShouldBind(&form); err != nil {
		pkg.FailResponse(c, "请求参数缺失")
		return
	}

	docClient := getDocumentClient()
	resp, err := docClient.DriverAuditDocument(c, &pkg.DriverAuditDocumentReq{
		DocumentId:   int64(form.DocumentId),
		Status:       int32(form.Status),
		RejectReason: form.RejectReason,
	})
	if err != nil {
		pkg.FailResponse(c, err.Error())
		return
	}
	if resp.Code != 200 {
		pkg.FailResponse(c, resp.Msg)
		return
	}

	pkg.SuccessResponse(c, resp)
}
