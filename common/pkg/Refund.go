package pkg

import (
	"github.com/go-pay/gopay"
	"github.com/go-pay/gopay/alipay"
	"github.com/go-pay/xlog"
	"taxi25k/common/config"
)

func Refund(out_trade_no, refund_amount string) string {
	data := config.ConfigData
	privateKey := data.PrivateKey

	client, err := alipay.NewClient(data.APPID, privateKey, false)
	if err != nil {
		xlog.Error(err)
		return ""
	}
	client.SetCharset("utf-8").
		SetSignType(alipay.RSA2)

	bm := make(gopay.BodyMap)
	bm.Set("out_trade_no", out_trade_no)
	bm.Set("refund_amount", refund_amount)
	bm.Set("refund_reason", "测试退款")
	//发起退款请求
	aliRsp, err := client.TradeRefund(config.Ctx, bm)
	if err != nil {
		xlog.Error("err:", err)
		return ""
	}
	resp := aliRsp.Response
	if resp.FundChange == "Y" {
		return "退款成功"
	}

	return "退款失败"
}
