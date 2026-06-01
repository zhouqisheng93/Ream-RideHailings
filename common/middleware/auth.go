package middleware

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"taxi25k/common/pkg"
	"taxi25k/common/pkg/consts"
)

// MiddleWare JWT 认证中间件：解析 token 中的 userId 和 role 并注入 context
func MiddleWare() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("token")
		if token == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"code": 400,
				"data": nil,
				"msg":  "token不能为空",
			})
			c.Abort()
			return
		}
		claims, err := pkg.GetToken(token)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"code": 400,
				"data": nil,
				"msg":  "token解析失败",
			})
			c.Abort()
			return
		}

		// 从 claims 中提取 userId
		userIdStr := ""
		if uid, ok := claims["userId"]; ok {
			userIdStr = fmt.Sprintf("%v", uid)
		}
		c.Set("userId", userIdStr)

		// 从 claims 中提取 role（默认 1-乘客）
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
		c.Set("role", role)
		c.Next()
	}
}

// GetHeaderId 从 gin.Context 中获取当前登录用户ID
func GetHeaderId(c *gin.Context) int {
	userId := c.GetString("userId")
	uid, _ := strconv.Atoi(userId)
	fmt.Println("当前登录的uid:", uid)
	return uid
}

// CheckRole 校验当前用户角色是否在允许的角色列表中
func CheckRole(c *gin.Context, allowedRoles ...int) bool {
	role, exists := c.Get("role")
	if !exists {
		return false
	}
	currentRole, ok := role.(int)
	if !ok {
		return false
	}
	for _, r := range allowedRoles {
		if currentRole == r {
			return true
		}
	}
	return false
}

// PermissionMiddleware 权限校验中间件：校验用户角色是否允许访问
// allowedRoles: 允许访问的角色列表
func PermissionMiddleware(allowedRoles ...int) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !CheckRole(c, allowedRoles...) {
			role, _ := c.Get("role")
			roleName := consts.RoleName[role.(int)]
			allowedNames := make([]string, 0, len(allowedRoles))
			for _, r := range allowedRoles {
				allowedNames = append(allowedNames, consts.RoleName[r])
			}
			c.JSON(http.StatusForbidden, gin.H{
				"code":    403,
				"data":    nil,
				"msg":     fmt.Sprintf("权限不足，当前角色: %s，需要角色: %v", roleName, allowedNames),
			})
			c.Abort()
			return
		}
		c.Next()
	}
}
