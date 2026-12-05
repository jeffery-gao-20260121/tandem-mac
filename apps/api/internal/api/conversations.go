package api

import (
	"context"

	"github.com/mspbots/tandem/apps/api/internal/models"
)

func (h *handlers) ListConversationMembers(ctx context.Context, in *models.ReviewablesInput) (*models.Listing[models.Page[models.Person]], error) {
	page, err := h.services.ConversationMembers(ctx, viewer(ctx), *in)
	return listed(page, in.Format, "conversation-members", err)
}

func (h *handlers) ListConversations(ctx context.Context, in *models.ConversationsInput) (*models.Listing[models.Page[models.Conversation]], error) {
	page, err := h.services.Conversations(ctx, viewer(ctx), *in)
	return listed(page, in.Format, "conversations", err)
}

func (h *handlers) GetConversation(ctx context.Context, in *models.SessionPath) (*models.Output[models.Transcript], error) {
	return respond(h.services.Transcript(ctx, viewer(ctx), *in))
}

func (h *handlers) GetThinking(ctx context.Context, in *models.TurnPath) (*models.Output[[]string], error) {
	return respond(h.services.Thinking(ctx, viewer(ctx), *in))
}

func (h *handlers) DeleteSession(ctx context.Context, in *models.SessionPath) (*struct{}, error) {
	return nil, h.services.DeleteSession(ctx, viewer(ctx), *in)
}
