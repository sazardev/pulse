package mails

import (
	"fmt"

	"go.laravel.com/mail"
)

type TeamInvitation struct {
	TeamName    string
	InviterName string
	Role        string
	URL         string
}

func (m TeamInvitation) Build() mail.Message {
	return mail.Message{
		Subject: fmt.Sprintf("%s invited you to %s", m.InviterName, m.TeamName),
		View:    "mails.team-invitation",
		Data:    m,
	}
}
