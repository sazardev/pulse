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
		Text: fmt.Sprintf(
			"%s invited you to join the %q team as %s.\n\nAccept the invitation: %s\n\nIf you weren't expecting this, ignore this email.\n",
			m.InviterName,
			m.TeamName,
			m.Role,
			m.URL,
		),
	}
}
