package pkg

import (
	"fmt"
	"taxi25k/common/config"

	"github.com/smartwalle/alipay/v3"
)

/*
Author:衣欣媛
Time:5-23
Description:调用支付宝返回支付链接
*/

func Alipay(orderno string, total float64) string {
	Ali := config.ConfigData.Zhi
	var privateKey = Ali.PrivateKey // 必须，上一步中使用 RSA签名验签工具 生成的私钥
	client, err := alipay.New(Ali.APPID, privateKey, false)
	if err != nil {
		fmt.Println(err)
		return ""
	}
	var p = alipay.TradePagePay{}
	p.NotifyURL = Ali.NotifyUrl
	p.ReturnURL = Ali.ReturnUrl
	p.Subject = "网约车项目"
	p.OutTradeNo = orderno
	p.TotalAmount = fmt.Sprintf("%.2f", total)
	p.ProductCode = "FAST_INSTANT_TRADE_PAY"

	url, err := client.TradePagePay(p)
	if err != nil {
		fmt.Println(err)
	}

	// 这个 payURL 即是用于打开支付宝支付页面的 URL，可将输出的内容复制，到浏览器中访问该 URL 即可打开支付页面。
	var payURL = url.String()
	fmt.Println(payURL)
	return payURL
}
