package api

import (
	"context"

	"github.com/mspbots/tandem/apps/api/internal/models"
)

func (h *handlers) ListConversationMembers(ctx context.Context, _ *struct{}) (*models.Output[[]models.Person], error) {
	return respond(h.services.ConversationMembers(ctx, viewer(ctx)))
}

func (h *handlers) ListConversations(ctx context.Context, in *models.ConversationsInput) (*models.Output[[]models.Conversation], error) {
	return respond(h.services.Conversations(ctx, viewer(ctx), *in))
}

func (h *handlers) GetConversation(ctx context.Context, in *models.SessionPath) (*models.Output[models.Transcript], error) {
	return respond(h.services.Transcript(ctx, viewer(ctx), *in))
}

func (h *handlers) GetThinking(ctx context.Context, in *models.TurnPath) (*models.Output[[]string], error) {
	return respond(h.services.Thinking(ctx, viewer(ctx), *in))
}
