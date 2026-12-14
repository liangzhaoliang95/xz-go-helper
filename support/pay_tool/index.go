/**
 * @author  zhaoliang.liang
 * @date  2024/5/10 0010 16:02
 */

package pay_tool

import (
	"context"
	"errors"
	"fmt"

	"github.com/smartwalle/alipay/v3"
)

// Config 包含支付宝客户端所需的凭据和支付参数。
type Config struct {
	AppID           string
	PrivateKey      string
	AliPayPublicKey string
	AESKey          string
	NotifyURL       string
	Subject         string
}

type PayClient struct {
	alipayClient *alipay.Client
	notifyURL    string
	subject      string
}

// NewPayClient 使用调用方提供的配置创建支付宝生产环境客户端。
func NewPayClient(config Config) (*PayClient, error) {
	if config.AppID == "" || config.NotifyURL == "" || config.Subject == "" {
		return nil, errors.New("支付宝配置需要 AppID、NotifyURL 和 Subject")
	}

	client, err := alipay.New(config.AppID, config.PrivateKey, true)
	if err != nil {
		return nil, fmt.Errorf("创建支付宝客户端: %w", err)
	}
	if err := client.LoadAliPayPublicKey(config.AliPayPublicKey); err != nil {
		return nil, fmt.Errorf("加载支付宝公钥: %w", err)
	}
	if err := client.SetEncryptKey(config.AESKey); err != nil {
		return nil, fmt.Errorf("设置支付宝接口加密密钥: %w", err)
	}

	return &PayClient{
		alipayClient: client,
		notifyURL:    config.NotifyURL,
		subject:      config.Subject,
	}, nil
}

func (client *PayClient) GetAliPayClient() *alipay.Client {
	return client.alipayClient
}

func (client *PayClient) GenPayUrl(
	orderNum string,
	amount int64,
	timeExpire string,
) (string, error) {
	var p alipay.TradePagePay
	p.NotifyURL = client.notifyURL
	p.Subject = client.subject
	p.OutTradeNo = orderNum
	p.TotalAmount = fmt.Sprintf("%.2f", float64(amount)/100)
	p.ProductCode = "FAST_INSTANT_TRADE_PAY"
	p.TimeExpire = timeExpire // yyyy-MM-dd HH:mm:ss 15分钟绝对有效期

	url, err := client.alipayClient.TradePagePay(p)
	if err != nil {
		return "", err
	}

	return url.String(), nil
}

func (client *PayClient) TradePreCreate(
	orderNum string,
	amount int64,
	timeExpire string,
) (string, error) {
	var p alipay.TradePreCreate
	p.NotifyURL = client.notifyURL
	p.Subject = client.subject
	p.OutTradeNo = orderNum
	p.TotalAmount = fmt.Sprintf("%.2f", float64(amount)/100)
	p.ProductCode = "FAST_INSTANT_TRADE_PAY"
	p.TimeExpire = timeExpire // yyyy-MM-dd HH:mm:ss 15分钟绝对有效期

	result, err := client.alipayClient.TradePreCreate(context.TODO(), p)
	if err != nil {
		return "", err
	}

	return result.QRCode, nil
}
