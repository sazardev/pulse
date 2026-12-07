package commands

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/model"

	"app/models"
)

// IssueAPIToken creates a bearer token for a user and prints it once.
type IssueAPIToken struct{}

func (*IssueAPIToken) Name() string        { return "token:issue" }
func (*IssueAPIToken) Description() string { return "Issue an API token for a user by email" }

func (*IssueAPIToken) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "EMAIL", Description: "The email of the user", Required: true},
	}
}

func (*IssueAPIToken) Run(ctx context.Context, c *console.Console) error {
	if len(c.Args) == 0 {
		return errors.New("the EMAIL argument is required")
	}

	user, err := model.Query[models.User]().Where("email", "=", c.Args[0]).First(ctx)
	if err != nil {
		return err
	}

	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return err
	}

	token := base64.RawURLEncoding.EncodeToString(raw)
	sum := sha256.Sum256([]byte(token))

	apiToken := models.APIToken{
		UserID: user.ID,
		Name:   "CLI token",
		Token:  hex.EncodeToString(sum[:]),
	}
	if err := model.Create(ctx, &apiToken); err != nil {
		return err
	}

	c.Line(token)

	return nil
}
