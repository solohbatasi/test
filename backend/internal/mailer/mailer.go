package mailer

import (
	"context"
	"errors"
	"fmt"
	"net/smtp"
)

type Message struct{ To, Subject, Text string }
type Sender interface {
	Send(context.Context, Message) error
}
type Noop struct{}

func (Noop) Send(context.Context, Message) error { return nil }

type SMTP struct {
	Host                                      string
	Port                                      int
	Username, Password, FromAddress, FromName string
}

func (s SMTP) Send(ctx context.Context, m Message) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if s.Host == "" || s.FromAddress == "" {
		return errors.New("mail transport is not configured")
	}
	addr := fmt.Sprintf("%s:%d", s.Host, s.Port)
	var auth smtp.Auth
	if s.Username != "" {
		auth = smtp.PlainAuth("", s.Username, s.Password, s.Host)
	}
	body := fmt.Sprintf("From: %s <%s>\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n%s", s.FromName, s.FromAddress, m.To, m.Subject, m.Text)
	return smtp.SendMail(addr, auth, s.FromAddress, []string{m.To}, []byte(body))
}
