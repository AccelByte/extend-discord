// Copyright (c) 2025 AccelByte Inc. All Rights Reserved.
// This is licensed software from AccelByte Inc, for limitations
// and restrictions contact your company contract manager.

package discord

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const defaultDiscordAPIBase = "https://discord.com/api/v10"

type RoleClient struct {
	baseURL    string
	botToken   string
	httpClient *http.Client
}

func NewRoleClient(botToken string) *RoleClient {
	return &RoleClient{
		baseURL:    defaultDiscordAPIBase,
		botToken:   botToken,
		httpClient: http.DefaultClient,
	}
}

// NewRoleClientWithBaseURL creates a RoleClient with a custom base URL (for testing).
func NewRoleClientWithBaseURL(botToken, baseURL string) *RoleClient {
	return &RoleClient{
		baseURL:    baseURL,
		botToken:   botToken,
		httpClient: http.DefaultClient,
	}
}

func (c *RoleClient) GetMemberRoles(ctx context.Context, guildID, userID string) ([]string, error) {
	url := fmt.Sprintf("%s/guilds/%s/members/%s", c.baseURL, guildID, userID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bot "+c.botToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("discord get member roles failed: status=%d body=%s", resp.StatusCode, string(body))
	}

	var member Member
	if err := json.NewDecoder(resp.Body).Decode(&member); err != nil {
		return nil, err
	}

	return member.Roles, nil
}

func (c *RoleClient) AddMemberRole(ctx context.Context, guildID, userID, roleID string) error {
	url := fmt.Sprintf("%s/guilds/%s/members/%s/roles/%s", c.baseURL, guildID, userID, roleID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bot "+c.botToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("discord add role failed: status=%d body=%s", resp.StatusCode, string(body))
	}

	return nil
}

func (c *RoleClient) RemoveMemberRole(ctx context.Context, guildID, userID, roleID string) error {
	url := fmt.Sprintf("%s/guilds/%s/members/%s/roles/%s", c.baseURL, guildID, userID, roleID)
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bot "+c.botToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("discord remove role failed: status=%d body=%s", resp.StatusCode, string(body))
	}

	return nil
}

// GetGuildRoles fetches all roles for a guild.
// GET /guilds/{guildID}/roles
func (c *RoleClient) GetGuildRoles(ctx context.Context, guildID string) ([]Role, error) {
	url := fmt.Sprintf("%s/guilds/%s/roles", c.baseURL, guildID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bot "+c.botToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("discord get guild roles failed: status=%d body=%s", resp.StatusCode, string(body))
	}

	var roles []Role
	if err := json.NewDecoder(resp.Body).Decode(&roles); err != nil {
		return nil, err
	}

	return roles, nil
}

// CreateGuildRole creates a new role in a guild.
// POST /guilds/{guildID}/roles
func (c *RoleClient) CreateGuildRole(ctx context.Context, guildID string, name string, color int) (*Role, error) {
	body := CreateRoleRequest{
		Name:  name,
		Color: color,
	}
	jsonBody, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal role request: %w", err)
	}

	url := fmt.Sprintf("%s/guilds/%s/roles", c.baseURL, guildID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(jsonBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", "Bot "+c.botToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to create guild role: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("discord API error creating role (status %d): %s", resp.StatusCode, string(respBody))
	}

	var role Role
	if err := json.NewDecoder(resp.Body).Decode(&role); err != nil {
		return nil, fmt.Errorf("failed to decode role response: %w", err)
	}
	return &role, nil
}

// DeleteGuildRole deletes a role from a guild.
// DELETE /guilds/{guildID}/roles/{roleID}
func (c *RoleClient) DeleteGuildRole(ctx context.Context, guildID string, roleID string) error {
	url := fmt.Sprintf("%s/guilds/%s/roles/%s", c.baseURL, guildID, roleID)
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", "Bot "+c.botToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to delete guild role: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("discord API error deleting role (status %d): %s", resp.StatusCode, string(respBody))
	}
	return nil
}

// DeleteChannel deletes a Discord channel.
// DELETE /channels/{channelID}
// Returns nil for 204 (success) and 404 (already deleted).
func (c *RoleClient) DeleteChannel(ctx context.Context, channelID string) error {
	url := fmt.Sprintf("%s/channels/%s", c.baseURL, channelID)
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", "Bot "+c.botToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to delete channel: %w", err)
	}
	defer resp.Body.Close()

	// 200 = deleted (returns channel object), 204 = deleted, 404 = already gone
	if resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusNoContent || resp.StatusCode == http.StatusNotFound {
		return nil
	}

	respBody, _ := io.ReadAll(resp.Body)
	return fmt.Errorf("discord API error deleting channel (status %d): %s", resp.StatusCode, string(respBody))
}

// CreateDMChannel opens a DM channel with a Discord user.
// POST /users/@me/channels {"recipient_id": "<userID>"}
func (c *RoleClient) CreateDMChannel(ctx context.Context, userID string) (string, error) {
	url := fmt.Sprintf("%s/users/@me/channels", c.baseURL)

	body := map[string]string{"recipient_id": userID}
	payload, err := json.Marshal(body)
	if err != nil {
		return "", fmt.Errorf("failed to marshal DM channel request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bot "+c.botToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("discord create DM channel failed: status=%d body=%s", resp.StatusCode, string(respBody))
	}

	var channel struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&channel); err != nil {
		return "", fmt.Errorf("failed to decode DM channel response: %w", err)
	}

	return channel.ID, nil
}

// dmMessage is the request body for sending a message with components.
type dmMessage struct {
	Content    string      `json:"content"`
	Components []Component `json:"components,omitempty"`
}

// SendMessage sends a message with optional components to a Discord channel.
// POST /channels/{channelID}/messages
func (c *RoleClient) SendMessage(ctx context.Context, channelID string, content string, components []Component) error {
	url := fmt.Sprintf("%s/channels/%s/messages", c.baseURL, channelID)

	msg := dmMessage{
		Content:    content,
		Components: components,
	}
	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bot "+c.botToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("discord send message failed: status=%d body=%s", resp.StatusCode, string(respBody))
	}

	return nil
}

// GetGuildChannels returns all channels in a guild.
func (c *RoleClient) GetGuildChannels(ctx context.Context, guildID string) ([]Channel, error) {
	url := fmt.Sprintf("%s/guilds/%s/channels", c.baseURL, guildID)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bot "+c.botToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("get guild channels failed (status %d): %s", resp.StatusCode, string(body))
	}

	var channels []Channel
	if err := json.NewDecoder(resp.Body).Decode(&channels); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	return channels, nil
}

// CreateGuildChannel creates a channel in a guild.
// channelType: 2 = voice, 4 = category
func (c *RoleClient) CreateGuildChannel(ctx context.Context, guildID string, name string, channelType int, parentID string) (*Channel, error) {
	url := fmt.Sprintf("%s/guilds/%s/channels", c.baseURL, guildID)

	body := map[string]interface{}{
		"name": name,
		"type": channelType,
	}
	if parentID != "" {
		body["parent_id"] = parentID
	}

	payload, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("marshal body: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bot "+c.botToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("create channel failed (status %d): %s", resp.StatusCode, string(respBody))
	}

	var channel Channel
	if err := json.NewDecoder(resp.Body).Decode(&channel); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	return &channel, nil
}

// MoveUserToVoiceChannel moves a guild member to a voice channel.
func (c *RoleClient) MoveUserToVoiceChannel(ctx context.Context, guildID, userID, channelID string) error {
	url := fmt.Sprintf("%s/guilds/%s/members/%s", c.baseURL, guildID, userID)

	body := map[string]string{"channel_id": channelID}
	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshal body: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPatch, url, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bot "+c.botToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("move user to voice channel failed (status %d): %s", resp.StatusCode, string(respBody))
	}
	return nil
}

// DisconnectUserFromVoice disconnects a guild member from voice.
func (c *RoleClient) DisconnectUserFromVoice(ctx context.Context, guildID, userID string) error {
	url := fmt.Sprintf("%s/guilds/%s/members/%s", c.baseURL, guildID, userID)

	body := map[string]interface{}{"channel_id": nil}
	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshal body: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPatch, url, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bot "+c.botToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("disconnect user from voice failed (status %d): %s", resp.StatusCode, string(respBody))
	}

	return nil
}

// EditOriginalInteractionResponse edits the original deferred interaction response.
// PATCH /webhooks/{applicationID}/{interactionToken}/messages/@original
func (c *RoleClient) EditOriginalInteractionResponse(ctx context.Context, applicationID, interactionToken, content string) error {
	url := fmt.Sprintf("%s/webhooks/%s/%s/messages/@original", c.baseURL, applicationID, interactionToken)

	body := map[string]string{"content": content}
	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshal edit body: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPatch, url, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("edit interaction response failed (status %d): %s", resp.StatusCode, string(respBody))
	}

	return nil
}

// EditOriginalInteractionResponseWithComponents edits a deferred interaction response with content and components.
func (c *RoleClient) EditOriginalInteractionResponseWithComponents(ctx context.Context, applicationID, interactionToken, content string, components []Component) error {
	url := fmt.Sprintf("%s/webhooks/%s/%s/messages/@original", c.baseURL, applicationID, interactionToken)

	body := map[string]interface{}{
		"content":    content,
		"components": components,
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshal edit body: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPatch, url, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("edit interaction response failed (status %d): %s", resp.StatusCode, string(respBody))
	}

	return nil
}

// embedMessage is the request body for sending a message with embeds.
type embedMessage struct {
	Content string  `json:"content,omitempty"`
	Embeds  []Embed `json:"embeds"`
}

// SendEmbed sends a message with an embed to a Discord channel.
// POST /channels/{channelID}/messages
func (c *RoleClient) SendEmbed(ctx context.Context, channelID string, embed *Embed) error {
	url := fmt.Sprintf("%s/channels/%s/messages", c.baseURL, channelID)

	msg := embedMessage{
		Embeds: []Embed{*embed},
	}
	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal embed message: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bot "+c.botToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("discord send embed failed: status=%d body=%s", resp.StatusCode, string(respBody))
	}

	return nil
}

// SendMessageWithEmbed sends a message with an embed and optional components to a channel.
func (c *RoleClient) SendMessageWithEmbed(ctx context.Context, channelID string, content string, embed *Embed, components []Component) error {
	url := fmt.Sprintf("%s/channels/%s/messages", c.baseURL, channelID)

	msg := struct {
		Content    string      `json:"content,omitempty"`
		Embeds     []Embed     `json:"embeds,omitempty"`
		Components []Component `json:"components,omitempty"`
	}{
		Content:    content,
		Components: components,
	}
	if embed != nil {
		msg.Embeds = []Embed{*embed}
	}

	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshal message: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Authorization", "Bot "+c.botToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("send message failed (status %d): %s", resp.StatusCode, string(body))
	}

	return nil
}
