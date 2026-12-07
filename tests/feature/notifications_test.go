package feature_test

import (
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestUsersCanMarkAllNotificationsRead(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	notification := client.Create(factories.UserNotification, func(n *models.UserNotification) {
		n.UserID = user.ID
	})

	client.ActingAs(&user).From("/notifications").Put("/notifications", nil).AssertRedirectBack()

	updated, err := model.Find[models.UserNotification](client.Context(), notification.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.ReadAt == nil {
		t.Error("expected the notification to be marked as read")
	}
}

func TestUsersCannotReadOthersNotifications(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	notification := client.Create(factories.UserNotification, func(n *models.UserNotification) {
		n.UserID = other.ID
	})

	client.ActingAs(&user).Put(client.Route("notifications.read", "notification", notification.ID), nil).AssertStatus(404)
}
