/**
 * @author  zhaoliang.liang
 * @date  2024/5/10 0010 16:02
 */

package pay_tool

import (
	"config"
	"context"
	"fmt"

	"github.com/smartwalle/alipay/v3"
)

type PayClient struct {
	AppId        string
	PrivateKey   string
	AesKey       string
	alipayClient *alipay.Client
}

var payClientInstance *PayClient

func (_this *PayClient) GetAliPayClient() *alipay.Client {
	return _this.alipayClient
}

func (_this *PayClient) GenPayUrl(
	orderNum string,
	amount int64,
	timeExpire string,
) (string, error) {
	var p = alipay.TradePagePay{}
	p.NotifyURL = "https://" + config.Config.DOMAIN + "/infi/iss/nc/bill/alipayCallback" // 异步通知地址
	//p.ReturnURL = "http://xxx"
	p.Subject = "英飞websdk充值"
	p.OutTradeNo = orderNum
	p.TotalAmount = fmt.Sprintf("%.2f", float64(amount)/100)
	p.ProductCode = "FAST_INSTANT_TRADE_PAY"
	p.TimeExpire = timeExpire // yyyy-MM-dd HH:mm:ss 15分钟绝对有效期

	var url, er = _this.alipayClient.TradePagePay(p)
	if er != nil {
		return "", er
	}

	// 这个 payURL 即是用于打开支付宝支付页面的 URL，可将输出的内容复制，到浏览器中访问该 URL 即可打开支付页面。
	var payURL = url.String()
	return payURL, nil
}

func (_this *PayClient) TradePreCreate(
	orderNum string,
	amount int64,
	timeExpire string,
) (string, error) {
	var p = alipay.TradePreCreate{}
	p.NotifyURL = "https://" + config.Config.DOMAIN + "/infi/iss/nc/bill/alipayCallback" // 异步通知地址
	//p.ReturnURL = "http://xxx"
	p.Subject = "英飞websdk充值"
	p.OutTradeNo = orderNum
	p.TotalAmount = fmt.Sprintf("%.2f", float64(amount)/100)
	p.ProductCode = "FAST_INSTANT_TRADE_PAY"
	p.TimeExpire = timeExpire // yyyy-MM-dd HH:mm:ss 15分钟绝对有效期

	var url, er = _this.alipayClient.TradePreCreate(context.TODO(), p)
	if er != nil {
		return "", er
	}

	// 这个 payURL 即是用于打开支付宝支付页面的 URL，可将输出的内容复制，到浏览器中访问该 URL 即可打开支付页面。
	return url.QRCode, nil
}

func InitAliPayClient() {
	var client, err = alipay.New(config.Config.AliPayConfig.AppId, config.Config.AliPayConfig.PrivateKey, true)
	if err != nil {
		panic(fmt.Sprintf("InitAliPayClient New error: %s", err))
	}

	// 加载支付宝公钥
	if err = client.LoadAliPayPublicKey(config.Config.AliPayConfig.AliPubKey); err != nil {
		panic(fmt.Sprintf("InitAliPayClient LoadAliPayPublicKey error: %s", err))
	}

	if err = client.SetEncryptKey(config.Config.AliPayConfig.AesKey); err != nil {
		panic(fmt.Sprintf("InitAliPayClient SetEncryptKey error: %s", err))
	}

	payClientInstance = &PayClient{
		alipayClient: client,
	}
}

func GetPayClient() *PayClient {
	if payClientInstance == nil {
		InitAliPayClient()
	}
	return payClientInstance
}
