/**
 * @author  zhaoliang.liang
 * @date  2024/1/15 0015 13:07
 */

package email_tool

import (
	"errors"
	"github.com/liangzhaoliang95/xz-go-helper/support/logger"

	"gopkg.in/gomail.v2"
)

var config *EmailConfig

type SendEmailParams struct {
	To          string `json:"to"          binding:"required"`
	Subject     string `json:"subject"     binding:"required"`
	BodyType    string `json:"bodyType"    binding:"required"` //text/plain, text/html
	BodyContent string `json:"bodyContent" binding:"required"`
}

func SendEmail(params *SendEmailParams) error {
	if config == nil {
		return errors.New("email config is nil")
	}
	// 创建邮件对象
	m := gomail.NewMessage()

	// 设置发件人
	m.SetHeader("From", "infi@plaso.me")

	// 设置收件人
	m.SetHeader("To", params.To)

	// 设置邮件主题
	m.SetHeader("Subject", params.Subject)

	// 设置邮件正文
	m.SetBody(
		params.BodyType,
		params.BodyContent,
	)

	// 创建邮件发送器
	d := gomail.NewDialer(
		config.Host,
		config.Port,
		config.UserName,
		config.Password,
	)
	// 发送邮件
	if err := d.DialAndSend(m); err != nil {
		logger.Error("send email to %s error:%s", params.To, err)
		return err
	}
	logger.Info("send email to %s success", params.To)
	return nil
}

func InitEmailToolClient(cfg *EmailConfig) {
	config = cfg
}
