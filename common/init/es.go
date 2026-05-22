package init

import (
	"fmt"
	"github.com/olivere/elastic/v7"
	"taxi25k/common/config"
)

func EsInit() {
	r1 := config.ConfigData.Es
	var err error
	config.EsClient, err = elastic.NewClient(elastic.SetURL(r1.Host), elastic.SetSniff(false))
	if err != nil {
		// Handle error
		panic(err)
	}
	fmt.Println("es连接成功")
}
