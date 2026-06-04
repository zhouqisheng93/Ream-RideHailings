package api

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	ws2 "taxi25k/common/ws"

	"taxi25k/common/pkg"
	"taxi25k/common/pkg/consts"

	"github.com/gin-gonic/gin"
)

// WsTracking WebSocket 实时状态追踪
// @Summary WS /api/v1/ws/tracking
// @Description 建立 WebSocket 长连接，向订阅端（乘客/司机）自动推送订单进度与司机位置增量。
// 客户端通过 token 查询参数认证：ws://host/api/v1/ws/tracking?token=xxx
// 连接后发送 {"type":"subscribe","order_id":123} 订阅指定订单
// 服务端自动推送：
//   - location_update: 司机位置、速度、方向
//   - order_status:   订单状态变更（已接单/行程中/已到达/已完成）
//
// 技术特性：心跳保活(15s)、断线消息补发（replay）、写缓冲限流
// @Tags Tracking
// @Param token query string true "认证Token"
// @Router /api/v1/ws/tracking [get]
func WsTracking(c *gin.Context) {
	// 1. 认证：通过 query 参数 token 鉴权
	token := c.Query("token")
	if token == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "token不能为空", "data": nil})
		return
	}

	// 从 token 解析用户ID和角色
	claims, err := pkg.GetToken(token)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "token解析失败", "data": nil})
		return
	}

	userIdStr := ""
	if uid, ok := claims["userId"]; ok {
		userIdStr = fmt.Sprintf("%v", uid)
	}
	userId, _ := strconv.Atoi(userIdStr)
	if userId <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "用户ID无效", "data": nil})
		return
	}

	// 解析角色
	role := consts.RolePassenger
	if r, ok := claims["role"]; ok {
		switch v := r.(type) {
		case float64:
			role = int(v)
		case int64:
			role = int(v)
		case string:
			role, _ = strconv.Atoi(v)
		}
	}
	_ = role // 预留用于权限控制

	// 2. 升级为 WebSocket
	conn, err := ws2.Upgrade(c.Writer, c.Request)
	if err != nil {
		log.Printf("[WS] 升级失败 userId=%d: %v", userId, err)
		return
	}

	// 3. 创建客户端并注册到 Hub
	client := ws2.NewClient(conn, userId, role, ws2.GlobalHub)
	ws2.GlobalHub.Register(client)

	// 4. 启动读写协程（blocking）
	go client.WritePump()
	client.ReadPump() // 阻塞直到断开
}

// WsHealth WebSocket 服务健康检查
// @Summary GET /api/v1/ws/health
// @Description 返回当前在线连接数、订阅分布等监控指标
// @Tags Tracking
// @Router /api/v1/ws/health [get]
func WsHealth(c *gin.Context) {
	if ws2.GlobalHub == nil {
		pkg.SuccessResponse(c, gin.H{"status": "not_initialized"})
		return
	}
	pkg.SuccessResponse(c, gin.H{
		"status":         "running",
		"online_clients": ws2.GlobalHub.GetOnlineCount(),
	})
}
