package jobs

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/httpclient"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

// NotifyWebhook posts a critical incident to an external chat webhook.
type NotifyWebhook struct {
	IncidentID int64
}

func (j NotifyWebhook) Handle(ctx context.Context) error {
	target := services.From(ctx).AlertWebhookURL
	if target == "" {
		return nil
	}

	incident, err := model.Find[models.Incident](ctx, j.IncidentID)
	if err != nil {
		return err
	}

	url := services.From(ctx).AppURL + "/incidents/" + strconv.FormatInt(incident.ID, 10)
	payload := map[string]any{
		"content": fmt.Sprintf("[%s] %s - %s", strings.ToUpper(incident.Severity), incident.Title, url),
	}

	res, err := httpclient.JSON(payload).Timeout(10*time.Second).Post(ctx, target)
	if err != nil {
		return err
	}
	if !res.Successful() {
		return fmt.Errorf("alert webhook responded with status %d", res.Status)
	}

	return nil
}
