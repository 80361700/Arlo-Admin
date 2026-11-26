package sms

import (
	"context"
	"fmt"
)

// DisabledSender 短信关闭：不发送
type DisabledSender struct{}

func (s *DisabledSender) Name() string { return "off" }

func (s *DisabledSender) Send(_ context.Context, phone, code string) error {
	return fmt.Errorf("短信服务未开启")
}
