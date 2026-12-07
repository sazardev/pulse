package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// GeneralConversation finds or creates the team's general chat.
func GeneralConversation(ctx context.Context, team *models.Team, creatorID int64) (*models.Conversation, error) {
	conversation, err := model.Query[models.Conversation]().
		Where("team_id", "=", team.ID).
		Where("type", "=", models.ConversationGeneral).
		First(ctx)
	if err == nil {
		return &conversation, nil
	}
	if !db.IsNotFound(err) {
		return nil, err
	}

	conversation = models.Conversation{
		TeamID:    team.ID,
		CreatedBy: creatorID,
		Type:      models.ConversationGeneral,
	}
	if err := model.Create(ctx, &conversation); err != nil {
		return nil, err
	}

	return &conversation, nil
}
