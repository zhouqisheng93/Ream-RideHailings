package pkg

import (
	"fmt"
	"github.com/go-pay/gopay"
	"github.com/go-pay/gopay/alipay/v3"

	"github.com/go-pay/util"
	"taxi25k/common/config"
)

func GoPay() {
	Ali := config.ConfigData.Zhi
	var err error
	config.GoPayClient, err = alipay.NewClientV3(Ali.APPID, Ali.PrivateKey, false)
	if err != nil {
		panic(err)
		return
	}
	config.GoPayClient.DebugSwitch = gopay.DebugOn
	err = config.GoPayClient.SetCert([]byte("appPublicCert.crt bytes"), []byte("alipayRootCert bytes"), []byte("alipayPublicCert.crt bytes"))
}

func AddGoPay() {
	bm := make(gopay.BodyMap)
	bm.Set("subject", "预创建创建订单").
		Set("out_trade_no", util.RandomString(32)).
		Set("total_amout", "0.01").
		Set("notify_url", "")
	rsp, err := config.GoPayClient.TradePrecreate(config.Ctx, bm)
	if err != nil {
		panic(err)
	}
	fmt.Println(rsp)
}
