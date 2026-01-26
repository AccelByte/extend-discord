// This is licensed software from AccelByte Inc, for limitations
// and restrictions contact your company contract manager.

package discord

import (
	"log/slog"
	"net/http"
	"net/url"
	"strings"

	"extend-discord/pkg/config"
)

// LaunchRedirectHandler handles redirecting launch URLs by key.
type LaunchRedirectHandler struct {
	configGetter func() *config.GameLaunchCloudSaveConfig
	logger       *slog.Logger
}

// NewLaunchRedirectHandler creates a new launch redirect handler.
func NewLaunchRedirectHandler(getter func() *config.GameLaunchCloudSaveConfig, logger *slog.Logger) *LaunchRedirectHandler {
	return &LaunchRedirectHandler{
		configGetter: getter,
		logger:       logger,
	}
}

// ServeHTTP redirects to the configured launch command for the provided key.
func (h *LaunchRedirectHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	if h.configGetter == nil {
		http.Error(w, "Launch config not configured", http.StatusNotFound)
		return
	}

	cfg := h.configGetter()
	if cfg == nil || !cfg.Enabled || len(cfg.LaunchCommands) == 0 {
		http.Error(w, "Launch config not enabled", http.StatusNotFound)
		return
	}

	key := strings.TrimSpace(r.URL.Query().Get("key"))
	if key == "" {
		http.Error(w, "Missing launch key", http.StatusBadRequest)
		return
	}

	launchCommand, ok := cfg.LaunchCommands[key]
	if !ok {
		http.Error(w, "Unknown launch key", http.StatusBadRequest)
		return
	}

	launchCommand = strings.TrimSpace(launchCommand)
	if launchCommand == "" {
		http.Error(w, "Empty launch command", http.StatusBadRequest)
		return
	}

	parsed, err := url.Parse(launchCommand)
	if err != nil || parsed.Scheme == "" {
		h.logger.Warn("invalid launch command", "key", key, "error", err)
		http.Error(w, "Invalid launch command", http.StatusBadRequest)
		return
	}

	http.Redirect(w, r, launchCommand, http.StatusFound)
}
