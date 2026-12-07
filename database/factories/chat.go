package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Conversation = factory.New(func(fake *factory.Faker) models.Conversation {
	return models.Conversation{
		Type: models.ConversationGeneral,
	}
})

var ConversationMember = factory.New(func(fake *factory.Faker) models.ConversationMember {
	return models.ConversationMember{}
})

var Message = factory.New(func(fake *factory.Faker) models.Message {
	return models.Message{
		Body: fake.Sentence(),
		Kind: models.MessageKindMessage,
	}
})

var MessageReaction = factory.New(func(fake *factory.Faker) models.MessageReaction {
	return models.MessageReaction{
		Emoji: "👍",
	}
})
