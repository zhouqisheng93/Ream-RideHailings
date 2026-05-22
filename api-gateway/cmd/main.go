package main

import (
	"github.com/gin-gonic/gin"
	"taxi25k/api-gateway/router"
	_ "taxi25k/common/init"
)

func main() {
	r := gin.Default()
	router.Router(r)
	r.Run(":8000")
}
