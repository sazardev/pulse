package mails

import (
	"fmt"

	"go.laravel.com/mail"
)

type Mentioned struct {
	Message string
	URL     string
	Actor   string
}

func (m Mentioned) Build() mail.Message {
	return mail.Message{
		Subject: fmt.Sprintf("%s mentioned you", m.Actor),
		View:    "mails.mentioned",
		Data:    m,
	}
}
