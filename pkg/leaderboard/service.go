// Copyright (c) 2025 AccelByte Inc. All Rights Reserved.
// This is licensed software from AccelByte Inc, for limitations
// and restrictions contact your company contract manager.

package leaderboard

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"extend-discord/pkg/ags"
	"extend-discord/pkg/config"
	"extend-discord/pkg/discord"
)

const (
	defaultEmbedColor   = 5814783 // Discord blue
	defaultTopN         = 10
	defaultEmbedTitle   = "Leaderboard Rankings"
	defaultEntryFormat  = "{rank}. {mention} - {score} pts"
	defaultHeaderText   = ""
	defaultFooterText   = ""
)

// userInfo contains resolved user information for a leaderboard entry.
type userInfo struct {
	DisplayName string
	DiscordID   string // Empty if not linked
}

// Service handles posting leaderboard updates to Discord.
type Service struct {
	leaderboardClient *ags.LeaderboardClient
	iamClient         *ags.IAMClient
	discordClient     *discord.RoleClient
	configManager     *config.Manager
	logger            *slog.Logger
}

// NewService creates a new leaderboard post service.
func NewService(
	leaderboardClient *ags.LeaderboardClient,
	iamClient *ags.IAMClient,
	discordClient *discord.RoleClient,
	configManager *config.Manager,
	logger *slog.Logger,
) *Service {
	return &Service{
		leaderboardClient: leaderboardClient,
		iamClient:         iamClient,
		discordClient:     discordClient,
		configManager:     configManager,
		logger:            logger,
	}
}

// PostLeaderboardUpdate fetches the leaderboard rankings and posts them to Discord.
func (s *Service) PostLeaderboardUpdate(ctx context.Context) error {
	// Get leaderboard post config
	cfg := s.configManager.GetLeaderboardPostConfig()
	if cfg == nil {
		return fmt.Errorf("leaderboard post config not set")
	}

	if cfg.LeaderboardID == "" {
		return fmt.Errorf("leaderboard ID not configured")
	}
	if cfg.ChannelID == "" {
		return fmt.Errorf("Discord channel ID not configured")
	}

	topN := cfg.TopN
	if topN <= 0 {
		topN = defaultTopN
	}

	namespace := s.configManager.GetNamespace()

	s.logger.Info("fetching leaderboard rankings",
		"leaderboard_id", cfg.LeaderboardID,
		"cycle_id", cfg.CycleID,
		"namespace", namespace,
		"top_n", topN)

	// Fetch leaderboard rankings (cycle or all-time)
	var entries []ags.LeaderboardEntry
	var err error
	if cfg.CycleID != "" {
		entries, err = s.leaderboardClient.GetCycleRankings(ctx, namespace, cfg.LeaderboardID, cfg.CycleID, int64(topN))
	} else {
		entries, err = s.leaderboardClient.GetAllTimeRankings(ctx, namespace, cfg.LeaderboardID, int64(topN))
	}
	if err != nil {
		return fmt.Errorf("failed to fetch leaderboard rankings: %w", err)
	}

	if len(entries) == 0 {
		s.logger.Info("no leaderboard entries found, skipping post")
		return nil
	}

	// Resolve user info (display names and Discord IDs)
	userInfoMap := s.resolveUserInfo(ctx, entries, cfg.MentionLinked)

	// Build embed
	embed := s.buildEmbed(cfg, entries, userInfoMap)

	// Post to Discord
	s.logger.Info("posting leaderboard to Discord",
		"channel_id", cfg.ChannelID,
		"entries", len(entries))

	if err := s.discordClient.SendEmbed(ctx, cfg.ChannelID, embed); err != nil {
		return fmt.Errorf("failed to post leaderboard to Discord: %w", err)
	}

	s.logger.Info("leaderboard posted successfully",
		"channel_id", cfg.ChannelID,
		"entries", len(entries))

	return nil
}

// resolveUserInfo fetches display names and optionally Discord IDs for users.
func (s *Service) resolveUserInfo(ctx context.Context, entries []ags.LeaderboardEntry, fetchDiscordIDs bool) map[string]*userInfo {
	userInfoMap := make(map[string]*userInfo)

	for _, entry := range entries {
		if entry.UserID == "" {
			continue
		}

		info := &userInfo{}

		// Fetch user details from IAM
		user, err := s.iamClient.GetUserByID(ctx, entry.UserID)
		if err != nil {
			s.logger.Warn("failed to fetch user details",
				"user_id", entry.UserID,
				"error", err)
			info.DisplayName = truncateUserID(entry.UserID)
		} else if user != nil {
			if user.UniqueDisplayName != "" {
				info.DisplayName = user.UniqueDisplayName
			} else if user.DisplayName != nil && *user.DisplayName != "" {
				info.DisplayName = *user.DisplayName
			} else if user.UserName != "" {
				info.DisplayName = user.UserName
			} else {
				info.DisplayName = truncateUserID(entry.UserID)
			}
		} else {
			info.DisplayName = truncateUserID(entry.UserID)
		}

		// Fetch Discord ID if enabled
		if fetchDiscordIDs {
			discordID, err := s.iamClient.GetUserDiscordID(ctx, entry.UserID)
			if err != nil {
				s.logger.Warn("failed to fetch Discord ID",
					"user_id", entry.UserID,
					"error", err)
			} else if discordID != "" {
				info.DiscordID = discordID
				s.logger.Debug("resolved Discord ID",
					"user_id", entry.UserID,
					"discord_id", discordID)
			}
		}

		userInfoMap[entry.UserID] = info
	}

	return userInfoMap
}

// buildEmbed constructs a Discord embed from leaderboard entries.
func (s *Service) buildEmbed(
	cfg *config.LeaderboardPostConfig,
	entries []ags.LeaderboardEntry,
	userInfoMap map[string]*userInfo,
) *discord.Embed {
	title := cfg.EmbedTitle
	if title == "" {
		title = defaultEmbedTitle
	}

	color := cfg.EmbedColor
	if color == 0 {
		color = defaultEmbedColor
	}

	// Get format settings
	entryFormat := cfg.EntryFormat
	if entryFormat == "" {
		entryFormat = defaultEntryFormat
	}

	// Check if we should use code block (default true for backwards compatibility)
	useCodeBlock := cfg.UseCodeBlock
	if cfg.EntryFormat == "" && cfg.HeaderText == "" && cfg.FooterText == "" {
		// If no custom formatting is set, use legacy code block format
		useCodeBlock = true
	}

	var sb strings.Builder

	// Add header text
	if cfg.HeaderText != "" {
		sb.WriteString(cfg.HeaderText)
		sb.WriteString("\n\n")
	}

	if useCodeBlock && cfg.EntryFormat == "" {
		// Legacy code block format for backwards compatibility
		sb.WriteString("```\n")
		sb.WriteString(fmt.Sprintf("%-4s %-20s %10s\n", "Rank", "Player", "Score"))
		sb.WriteString(strings.Repeat("-", 36))
		sb.WriteString("\n")

		for _, entry := range entries {
			info := userInfoMap[entry.UserID]
			name := ""
			if info != nil {
				name = info.DisplayName
			}
			if name == "" {
				name = truncateUserID(entry.UserID)
			}
			// Truncate name if too long
			if len(name) > 18 {
				name = name[:15] + "..."
			}
			sb.WriteString(fmt.Sprintf("%-4d %-20s %10.0f\n", entry.Rank, name, entry.Point))
		}
		sb.WriteString("```")
	} else {
		// Custom format with template
		for _, entry := range entries {
			info := userInfoMap[entry.UserID]
			name := ""
			mention := ""

			if info != nil {
				name = info.DisplayName
				if info.DiscordID != "" {
					mention = fmt.Sprintf("<@%s>", info.DiscordID)
				} else {
					mention = name
				}
			}
			if name == "" {
				name = truncateUserID(entry.UserID)
				mention = name
			}

			// Apply template
			line := entryFormat
			line = strings.ReplaceAll(line, "{rank}", fmt.Sprintf("%d", entry.Rank))
			line = strings.ReplaceAll(line, "{mention}", mention)
			line = strings.ReplaceAll(line, "{name}", name)
			line = strings.ReplaceAll(line, "{score}", fmt.Sprintf("%.0f", entry.Point))

			sb.WriteString(line)
			sb.WriteString("\n")
		}
	}

	// Add footer text if custom
	if cfg.FooterText != "" {
		sb.WriteString("\n")
		sb.WriteString(cfg.FooterText)
	}

	footerText := fmt.Sprintf("Leaderboard: %s", cfg.LeaderboardID)
	if cfg.CycleID != "" {
		footerText = fmt.Sprintf("Leaderboard: %s | Cycle: %s", cfg.LeaderboardID, cfg.CycleID)
	}
	if cfg.FooterText != "" {
		footerText = cfg.FooterText
	}

	embed := &discord.Embed{
		Title:       title,
		Description: sb.String(),
		Color:       color,
		Timestamp:   time.Now().UTC().Format(time.RFC3339),
		Footer: &discord.EmbedFooter{
			Text: footerText,
		},
	}

	return embed
}

// truncateUserID returns a shortened version of the user ID for display.
func truncateUserID(userID string) string {
	if len(userID) <= 8 {
		return userID
	}
	return userID[:8] + "..."
}
