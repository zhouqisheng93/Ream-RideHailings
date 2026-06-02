package pkg

import (
	"context"
	"encoding/json"
	"fmt"
	"google.golang.org/grpc"
	"google.golang.org/grpc/encoding"
	"sync"
)

// jsonCodec 自定义JSON编码器，用于gRPC调用非protobuf消息
type jsonCodec struct{}

func (jsonCodec) Marshal(v interface{}) ([]byte, error) {
	return json.Marshal(v)
}
func (jsonCodec) Unmarshal(data []byte, v interface{}) error {
	return json.Unmarshal(data, v)
}
func (jsonCodec) Name() string {
	return "json"
}

var (
	jsonCodecOnce     sync.Once
	jsonCodecInstance = jsonCodec{}
)

// RegisterJSONCodec 注册JSON编码器到gRPC
func RegisterJSONCodec() {
	jsonCodecOnce.Do(func() {
		encoding.RegisterCodec(jsonCodecInstance)
	})
}

// JSONForceCodec 返回ForceCodec调用选项
func JSONForceCodec() grpc.CallOption {
	RegisterJSONCodec()
	return grpc.ForceCodec(jsonCodecInstance)
}

// ================ 文档消息类型定义 ================

// DriverSaveDocumentReq 保存证件请求
type DriverSaveDocumentReq struct {
	DriverId int64  `json:"driver_id"`
	DocType  string `json:"doc_type"`
	FileURL  string `json:"file_url"`
	FileName string `json:"file_name"`
	FileSize int64  `json:"file_size"`
}

// DriverSaveDocumentResp 保存证件响应
type DriverSaveDocumentResp struct {
	Code       int32  `json:"code"`
	Msg        string `json:"msg"`
	DocumentId int64  `json:"document_id"`
}

// DriverGetDocumentsReq 查询证件请求
type DriverGetDocumentsReq struct {
	DriverId int64  `json:"driver_id"`
	DocType  string `json:"doc_type"`
}

// DriverDocumentInfo 证件信息
type DriverDocumentInfo struct {
	ID           int64  `json:"id"`
	DriverId     int64  `json:"driver_id"`
	DocType      string `json:"doc_type"`
	FileURL      string `json:"file_url"`
	FileName     string `json:"file_name"`
	FileSize     int64  `json:"file_size"`
	Status       int32  `json:"status"`
	RejectReason string `json:"reject_reason"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
}

// DriverGetDocumentsResp 查询证件响应
type DriverGetDocumentsResp struct {
	Code int32                `json:"code"`
	Msg  string               `json:"msg"`
	List []DriverDocumentInfo `json:"list"`
}

// DriverAuditDocumentReq 审核证件请求
type DriverAuditDocumentReq struct {
	DocumentId   int64  `json:"document_id"`
	Status       int32  `json:"status"`
	RejectReason string `json:"reject_reason"`
}

// DriverAuditDocumentResp 审核证件响应
type DriverAuditDocumentResp struct {
	Code int32  `json:"code"`
	Msg  string `json:"msg"`
}

// ================ 服务端接口与注册 ================

// DocumentServer 文档服务接口
type DocumentServer interface {
	DriverSaveDocument(context.Context, *DriverSaveDocumentReq) (*DriverSaveDocumentResp, error)
	DriverGetDocuments(context.Context, *DriverGetDocumentsReq) (*DriverGetDocumentsResp, error)
	DriverAuditDocument(context.Context, *DriverAuditDocumentReq) (*DriverAuditDocumentResp, error)
}

// UnimplementedDocumentServer 未实现文档服务的默认实现
type UnimplementedDocumentServer struct{}

func (UnimplementedDocumentServer) DriverSaveDocument(context.Context, *DriverSaveDocumentReq) (*DriverSaveDocumentResp, error) {
	return nil, fmt.Errorf("method DriverSaveDocument not implemented")
}
func (UnimplementedDocumentServer) DriverGetDocuments(context.Context, *DriverGetDocumentsReq) (*DriverGetDocumentsResp, error) {
	return nil, fmt.Errorf("method DriverGetDocuments not implemented")
}
func (UnimplementedDocumentServer) DriverAuditDocument(context.Context, *DriverAuditDocumentReq) (*DriverAuditDocumentResp, error) {
	return nil, fmt.Errorf("method DriverAuditDocument not implemented")
}

// DocumentServiceDesc gRPC服务描述
var DocumentServiceDesc = grpc.ServiceDesc{
	ServiceName: "driver.Document",
	HandlerType: (*DocumentServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "DriverSaveDocument",
			Handler:    _Document_DriverSaveDocument_Handler,
		},
		{
			MethodName: "DriverGetDocuments",
			Handler:    _Document_DriverGetDocuments_Handler,
		},
		{
			MethodName: "DriverAuditDocument",
			Handler:    _Document_DriverAuditDocument_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "document.proto",
}

// RegisterDocumentServer 注册文档服务到gRPC服务器
func RegisterDocumentServer(s grpc.ServiceRegistrar, srv DocumentServer) {
	RegisterJSONCodec()
	s.RegisterService(&DocumentServiceDesc, srv)
}

func _Document_DriverSaveDocument_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(DriverSaveDocumentReq)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(DocumentServer).DriverSaveDocument(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/driver.Document/DriverSaveDocument",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(DocumentServer).DriverSaveDocument(ctx, req.(*DriverSaveDocumentReq))
	}
	return interceptor(ctx, in, info, handler)
}

func _Document_DriverGetDocuments_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(DriverGetDocumentsReq)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(DocumentServer).DriverGetDocuments(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/driver.Document/DriverGetDocuments",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(DocumentServer).DriverGetDocuments(ctx, req.(*DriverGetDocumentsReq))
	}
	return interceptor(ctx, in, info, handler)
}

func _Document_DriverAuditDocument_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(DriverAuditDocumentReq)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(DocumentServer).DriverAuditDocument(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: "/driver.Document/DriverAuditDocument",
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(DocumentServer).DriverAuditDocument(ctx, req.(*DriverAuditDocumentReq))
	}
	return interceptor(ctx, in, info, handler)
}

// ================ 客户端 ================

// DocumentClient 文档服务客户端接口
type DocumentClient interface {
	DriverSaveDocument(ctx context.Context, in *DriverSaveDocumentReq, opts ...grpc.CallOption) (*DriverSaveDocumentResp, error)
	DriverGetDocuments(ctx context.Context, in *DriverGetDocumentsReq, opts ...grpc.CallOption) (*DriverGetDocumentsResp, error)
	DriverAuditDocument(ctx context.Context, in *DriverAuditDocumentReq, opts ...grpc.CallOption) (*DriverAuditDocumentResp, error)
}

type documentClient struct {
	cc grpc.ClientConnInterface
}

// NewDocumentClient 创建文档服务客户端
func NewDocumentClient(cc grpc.ClientConnInterface) DocumentClient {
	return &documentClient{cc}
}

func (c *documentClient) DriverSaveDocument(ctx context.Context, in *DriverSaveDocumentReq, opts ...grpc.CallOption) (*DriverSaveDocumentResp, error) {
	RegisterJSONCodec()
	cOpts := append([]grpc.CallOption{grpc.StaticMethod(), JSONForceCodec()}, opts...)
	out := new(DriverSaveDocumentResp)
	err := c.cc.Invoke(ctx, "/driver.Document/DriverSaveDocument", in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *documentClient) DriverGetDocuments(ctx context.Context, in *DriverGetDocumentsReq, opts ...grpc.CallOption) (*DriverGetDocumentsResp, error) {
	RegisterJSONCodec()
	cOpts := append([]grpc.CallOption{grpc.StaticMethod(), JSONForceCodec()}, opts...)
	out := new(DriverGetDocumentsResp)
	err := c.cc.Invoke(ctx, "/driver.Document/DriverGetDocuments", in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *documentClient) DriverAuditDocument(ctx context.Context, in *DriverAuditDocumentReq, opts ...grpc.CallOption) (*DriverAuditDocumentResp, error) {
	RegisterJSONCodec()
	cOpts := append([]grpc.CallOption{grpc.StaticMethod(), JSONForceCodec()}, opts...)
	out := new(DriverAuditDocumentResp)
	err := c.cc.Invoke(ctx, "/driver.Document/DriverAuditDocument", in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}
