// Package chat implements the dAIno assistant: Claude with read-only tools when
// ANTHROPIC_API_KEY is set, otherwise (or on any API failure) a rule-based
// assistant that answers from the database.
package chat

import (
	"log/slog"
	"net/http"

	"mobizilla/backend/internal/auth"
	"mobizilla/backend/internal/httpx"
)

// Handlers serves POST /api/chat.
type Handlers struct {
	kb     *KB
	claude *Claude // nil when no API key
	limits *httpx.Limits
	log    *slog.Logger
}

// NewHandlers creates the chat handler. claude may be nil.
func NewHandlers(kb *KB, claude *Claude, limits *httpx.Limits, log *slog.Logger) *Handlers {
	return &Handlers{kb: kb, claude: claude, limits: limits, log: log}
}

// Register adds the route.
func (h *Handlers) Register(mux *http.ServeMux) {
	mux.Handle("POST /api/chat", httpx.Handler(h.chat))
}

type chatRequest struct {
	Messages []ChatMessage `json:"messages"`
}

func (h *Handlers) chat(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	sess := auth.FromContext(ctx)
	if sess == nil {
		return httpx.NewError(http.StatusForbidden, "csrf_failed", "Missing session. Reload the page and try again.")
	}
	if err := httpx.Check(h.limits.Chat, "session:"+sess.ID); err != nil {
		return err
	}
	var req chatRequest
	if err := httpx.Decode(w, r, &req, 0); err != nil {
		return err
	}
	var v httpx.Validator
	switch {
	case len(req.Messages) == 0:
		v.Fail("messages", "required", "Send at least one message")
	case len(req.Messages) > 20:
		v.Fail("messages", "too_many", "At most 20 messages per request")
	}
	for i := range req.Messages {
		m := &req.Messages[i]
		if m.Role != "user" && m.Role != "assistant" {
			v.Fail("messages", "invalid_role", "Message role must be user or assistant")
			break
		}
		c, ok := httpx.CleanText(m.Content, 1000)
		if !ok || c == "" {
			v.Fail("messages", "invalid_content", "Each message must be 1-1000 characters")
			break
		}
		m.Content = c
	}
	if err := v.Err(); err != nil {
		return err
	}
	last := req.Messages[len(req.Messages)-1]
	if last.Role != "user" {
		return httpx.Validation("The last message must be from the user", map[string]string{"messages": "last_not_user"})
	}

	if h.claude != nil {
		text, err := h.claude.Reply(ctx, req.Messages)
		if err == nil {
			httpx.WriteJSON(w, http.StatusOK, Reply{Reply: sanitizeReply(text), Suggestions: suggestionsFor(last.Content)})
			return nil
		}
		// Never log message content (may contain phone numbers); the error carries status codes only.
		h.log.Warn("claude unavailable, using fallback", "requestId", httpx.RequestIDFrom(ctx), "err", err.Error())
	}
	rep, err := h.kb.Fallback(ctx, last.Content)
	if err != nil {
		return err
	}
	if rep.Suggestions == nil {
		rep.Suggestions = []string{}
	}
	httpx.WriteJSON(w, http.StatusOK, rep)
	return nil
}
