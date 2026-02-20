// Copyright (c) 2023-2025 AccelByte Inc. All Rights Reserved.
// This is licensed software from AccelByte Inc, for limitations
// and restrictions contact your company contract manager.

package discord

import (
	"html/template"
	"log/slog"
	"net/http"

	"extend-discord/pkg/web"
)

// PageHandler serves the HTML pages for account linking.
type PageHandler struct {
	templates *template.Template
	basePath  string
	logger    *slog.Logger
}

// NewPageHandler creates a new page handler.
func NewPageHandler(basePath string, logger *slog.Logger) (*PageHandler, error) {
	templates, err := web.ParseTemplates()
	if err != nil {
		return nil, err
	}

	return &PageHandler{
		templates: templates,
		basePath:  basePath,
		logger:    logger,
	}, nil
}

// ConnectPageData is the data passed to the connect template.
type ConnectPageData struct {
	BasePath     string
	LinkingToken string
	DiscordID    string
}

// HandleConnect serves the connect page.
func (h *PageHandler) HandleConnect(w http.ResponseWriter, r *http.Request) {
	linkingToken := r.URL.Query().Get("token")
	discordID := r.URL.Query().Get("discord_id")

	if linkingToken == "" {
		h.renderError(w, "Missing linking token. Please try the /link command again.")
		return
	}

	data := ConnectPageData{
		BasePath:     h.basePath,
		LinkingToken: linkingToken,
		DiscordID:    discordID,
	}

	h.render(w, "connect.html", data)
}

// AlreadyLinkedPageData is the data passed to the already-linked template.
type AlreadyLinkedPageData struct {
	BasePath    string
	DiscordID   string
	DisplayName string
	UserID      string
}

// HandleAlreadyLinked serves the already-linked page.
func (h *PageHandler) HandleAlreadyLinked(w http.ResponseWriter, r *http.Request) {
	data := AlreadyLinkedPageData{
		BasePath:    h.basePath,
		DiscordID:   r.URL.Query().Get("discord_id"),
		DisplayName: r.URL.Query().Get("display_name"),
		UserID:      r.URL.Query().Get("user_id"),
	}

	h.render(w, "already-linked.html", data)
}

// SuccessPageData is the data passed to the success template.
type SuccessPageData struct {
	BasePath    string
	DiscordID   string
	DisplayName string
	Message     string
}

// HandleSuccess serves the success page.
func (h *PageHandler) HandleSuccess(w http.ResponseWriter, r *http.Request) {
	message := r.URL.Query().Get("message")
	if message == "" {
		message = "Your Discord account has been successfully linked!"
	}

	data := SuccessPageData{
		BasePath:    h.basePath,
		DiscordID:   r.URL.Query().Get("discord_id"),
		DisplayName: r.URL.Query().Get("display_name"),
		Message:     message,
	}

	h.render(w, "success.html", data)
}

// ErrorPageData is the data passed to the error template.
type ErrorPageData struct {
	BasePath string
	Message  string
}

// HandleError serves the error page.
func (h *PageHandler) HandleError(w http.ResponseWriter, r *http.Request) {
	message := r.URL.Query().Get("message")
	if message == "" {
		message = "An unexpected error occurred."
	}

	data := ErrorPageData{
		BasePath: h.basePath,
		Message:  message,
	}

	h.render(w, "error.html", data)
}

// render renders a template with the given data.
func (h *PageHandler) render(w http.ResponseWriter, name string, data interface{}) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	if err := h.templates.ExecuteTemplate(w, name, data); err != nil {
		h.logger.Error("failed to render template", "template", name, "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

// renderError renders the error page with a message.
func (h *PageHandler) renderError(w http.ResponseWriter, message string) {
	data := ErrorPageData{
		BasePath: h.basePath,
		Message:  message,
	}

	h.render(w, "error.html", data)
}
