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
	"strings"
	"time"
)

const (
	defaultDiscordAPIBase = "https://discord.com/api/v10"
	defaultRoleTimeout    = 10 * time.Second
)

type RoleClient struct {
	baseURL    string
	botToken   string
	httpClient *http.Client
}

func NewRoleClient(botToken string) *RoleClient {
	return &RoleClient{
		baseURL:    defaultDiscordAPIBase,
		botToken:   botToken,
		httpClient: &http.Client{Timeout: defaultRoleTimeout},
	}
}

// NewRoleClientWithBaseURL creates a RoleClient with a custom base URL (for testing).
func NewRoleClientWithBaseURL(botToken, baseURL string) *RoleClient {
	return &RoleClient{
		baseURL:    strings.TrimRight(baseURL, "/"),
		botToken:   botToken,
		httpClient: &http.Client{Timeout: defaultRoleTimeout},
	}
}

func (c *RoleClient) doRequest(
	ctx context.Context,
	method string,
	path string,
	payload []byte,
	withBotAuth bool,
) (int, []byte, error) {
	if c.httpClient == nil {
		c.httpClient = &http.Client{Timeout: defaultRoleTimeout}
	}

	var reqBody io.Reader
	if payload != nil {
		reqBody = bytes.NewReader(payload)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reqBody)
	if err != nil {
		return 0, nil, fmt.Errorf("create request: %w", err)
	}
	if withBotAuth {
		req.Header.Set("Authorization", "Bot "+c.botToken)
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, nil, fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, nil, fmt.Errorf("read response: %w", err)
	}
	return resp.StatusCode, respBody, nil
}

func expectStatus(action string, got int, body []byte, expected ...int) error {
	for _, code := range expected {
		if got == code {
			return nil
		}
	}
	return fmt.Errorf("%s: status=%d body=%s", action, got, string(body))
}

func (c *RoleClient) GetMemberRoles(ctx context.Context, guildID, userID string) ([]string, error) {
	statusCode, respBody, err := c.doRequest(ctx, http.MethodGet, fmt.Sprintf("/guilds/%s/members/%s", guildID, userID), nil, true)
	if err != nil {
		return nil, err
	}
	if err = expectStatus("discord get member roles failed", statusCode, respBody, http.StatusOK); err != nil {
		return nil, err
	}

	var member Member
	if err = json.Unmarshal(respBody, &member); err != nil {
		return nil, err
	}
	return member.Roles, nil
}

func (c *RoleClient) AddMemberRole(ctx context.Context, guildID, userID, roleID string) error {
	statusCode, respBody, err := c.doRequest(ctx, http.MethodPut, fmt.Sprintf("/guilds/%s/members/%s/roles/%s", guildID, userID, roleID), nil, true)
	if err != nil {
		return err
	}
	return expectStatus("discord add role failed", statusCode, respBody, http.StatusNoContent)
}

func (c *RoleClient) RemoveMemberRole(ctx context.Context, guildID, userID, roleID string) error {
	statusCode, respBody, err := c.doRequest(ctx, http.MethodDelete, fmt.Sprintf("/guilds/%s/members/%s/roles/%s", guildID, userID, roleID), nil, true)
	if err != nil {
		return err
	}
	return expectStatus("discord remove role failed", statusCode, respBody, http.StatusNoContent)
}

// GetGuildRoles fetches all roles for a guild.
// GET /guilds/{guildID}/roles
func (c *RoleClient) GetGuildRoles(ctx context.Context, guildID string) ([]Role, error) {
	statusCode, respBody, err := c.doRequest(ctx, http.MethodGet, fmt.Sprintf("/guilds/%s/roles", guildID), nil, true)
	if err != nil {
		return nil, err
	}
	if err = expectStatus("discord get guild roles failed", statusCode, respBody, http.StatusOK); err != nil {
		return nil, err
	}

	var roles []Role
	if err = json.Unmarshal(respBody, &roles); err != nil {
		return nil, err
	}

	return roles, nil
}

// CreateGuildRole creates a new role in a guild.
// POST /guilds/{guildID}/roles
func (c *RoleClient) CreateGuildRole(ctx context.Context, guildID string, name string, color int) (*Role, error) {
	reqBody := CreateRoleRequest{
		Name:  name,
		Color: color,
	}
	payload, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal role request: %w", err)
	}

	statusCode, respBody, err := c.doRequest(ctx, http.MethodPost, fmt.Sprintf("/guilds/%s/roles", guildID), payload, true)
	if err != nil {
		return nil, fmt.Errorf("failed to create guild role: %w", err)
	}
	if err = expectStatus("discord API error creating role", statusCode, respBody, http.StatusOK); err != nil {
		return nil, err
	}

	var role Role
	if err = json.Unmarshal(respBody, &role); err != nil {
		return nil, fmt.Errorf("failed to decode role response: %w", err)
	}
	return &role, nil
}

// DeleteGuildRole deletes a role from a guild.
// DELETE /guilds/{guildID}/roles/{roleID}
func (c *RoleClient) DeleteGuildRole(ctx context.Context, guildID string, roleID string) error {
	statusCode, respBody, err := c.doRequest(ctx, http.MethodDelete, fmt.Sprintf("/guilds/%s/roles/%s", guildID, roleID), nil, true)
	if err != nil {
		return fmt.Errorf("failed to delete guild role: %w", err)
	}
	return expectStatus("discord API error deleting role", statusCode, respBody, http.StatusNoContent)
}

// DeleteChannel deletes a Discord channel.
// DELETE /channels/{channelID}
// Returns nil for 204 (success) and 404 (already deleted).
func (c *RoleClient) DeleteChannel(ctx context.Context, channelID string) error {
	statusCode, respBody, err := c.doRequest(ctx, http.MethodDelete, fmt.Sprintf("/channels/%s", channelID), nil, true)
	if err != nil {
		return fmt.Errorf("failed to delete channel: %w", err)
	}
	return expectStatus("discord API error deleting channel", statusCode, respBody, http.StatusOK, http.StatusNoContent, http.StatusNotFound)
}

// CreateDMChannel opens a DM channel with a Discord user.
// POST /users/@me/channels {"recipient_id": "<userID>"}
func (c *RoleClient) CreateDMChannel(ctx context.Context, userID string) (string, error) {
	body := map[string]string{"recipient_id": userID}
	payload, err := json.Marshal(body)
	if err != nil {
		return "", fmt.Errorf("failed to marshal DM channel request: %w", err)
	}

	statusCode, respBody, err := c.doRequest(ctx, http.MethodPost, "/users/@me/channels", payload, true)
	if err != nil {
		return "", err
	}
	if err = expectStatus("discord create DM channel failed", statusCode, respBody, http.StatusOK); err != nil {
		return "", err
	}

	var channel struct {
		ID string `json:"id"`
	}
	if err = json.Unmarshal(respBody, &channel); err != nil {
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
	msg := dmMessage{
		Content:    content,
		Components: components,
	}
	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	statusCode, respBody, err := c.doRequest(ctx, http.MethodPost, fmt.Sprintf("/channels/%s/messages", channelID), payload, true)
	if err != nil {
		return err
	}
	return expectStatus("discord send message failed", statusCode, respBody, http.StatusOK)
}

// GetGuildChannels returns all channels in a guild.
func (c *RoleClient) GetGuildChannels(ctx context.Context, guildID string) ([]Channel, error) {
	statusCode, respBody, err := c.doRequest(ctx, http.MethodGet, fmt.Sprintf("/guilds/%s/channels", guildID), nil, true)
	if err != nil {
		return nil, err
	}
	if err = expectStatus("get guild channels failed", statusCode, respBody, http.StatusOK); err != nil {
		return nil, err
	}

	var channels []Channel
	if err = json.Unmarshal(respBody, &channels); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	return channels, nil
}

// CreateGuildChannel creates a channel in a guild.
// channelType: 2 = voice, 4 = category
func (c *RoleClient) CreateGuildChannel(ctx context.Context, guildID string, name string, channelType int, parentID string) (*Channel, error) {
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

	statusCode, respBody, err := c.doRequest(ctx, http.MethodPost, fmt.Sprintf("/guilds/%s/channels", guildID), payload, true)
	if err != nil {
		return nil, err
	}
	if err = expectStatus("create channel failed", statusCode, respBody, http.StatusCreated); err != nil {
		return nil, err
	}

	var channel Channel
	if err = json.Unmarshal(respBody, &channel); err != nil {
		return nil, fmt.Errorf("decode response: %w", err)
	}
	return &channel, nil
}

// MoveUserToVoiceChannel moves a guild member to a voice channel.
func (c *RoleClient) MoveUserToVoiceChannel(ctx context.Context, guildID, userID, channelID string) error {
	body := map[string]string{"channel_id": channelID}
	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshal body: %w", err)
	}

	statusCode, respBody, err := c.doRequest(ctx, http.MethodPatch, fmt.Sprintf("/guilds/%s/members/%s", guildID, userID), payload, true)
	if err != nil {
		return err
	}
	return expectStatus("move user to voice channel failed", statusCode, respBody, http.StatusOK, http.StatusNoContent)
}

// DisconnectUserFromVoice disconnects a guild member from voice.
func (c *RoleClient) DisconnectUserFromVoice(ctx context.Context, guildID, userID string) error {
	body := map[string]interface{}{"channel_id": nil}
	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshal body: %w", err)
	}

	statusCode, respBody, err := c.doRequest(ctx, http.MethodPatch, fmt.Sprintf("/guilds/%s/members/%s", guildID, userID), payload, true)
	if err != nil {
		return err
	}
	return expectStatus("disconnect user from voice failed", statusCode, respBody, http.StatusOK, http.StatusNoContent)
}

// EditOriginalInteractionResponse edits the original deferred interaction response.
// PATCH /webhooks/{applicationID}/{interactionToken}/messages/@original
func (c *RoleClient) EditOriginalInteractionResponse(ctx context.Context, applicationID, interactionToken, content string) error {
	body := map[string]string{"content": content}
	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshal edit body: %w", err)
	}

	statusCode, respBody, err := c.doRequest(ctx, http.MethodPatch, fmt.Sprintf("/webhooks/%s/%s/messages/@original", applicationID, interactionToken), payload, false)
	if err != nil {
		return err
	}
	return expectStatus("edit interaction response failed", statusCode, respBody, http.StatusOK)
}

// EditOriginalInteractionResponseWithComponents edits a deferred interaction response with content and components.
func (c *RoleClient) EditOriginalInteractionResponseWithComponents(ctx context.Context, applicationID, interactionToken, content string, components []Component) error {
	body := map[string]interface{}{
		"content":    content,
		"components": components,
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("marshal edit body: %w", err)
	}

	statusCode, respBody, err := c.doRequest(ctx, http.MethodPatch, fmt.Sprintf("/webhooks/%s/%s/messages/@original", applicationID, interactionToken), payload, false)
	if err != nil {
		return err
	}
	return expectStatus("edit interaction response failed", statusCode, respBody, http.StatusOK)
}

// embedMessage is the request body for sending a message with embeds.
type embedMessage struct {
	Content string  `json:"content,omitempty"`
	Embeds  []Embed `json:"embeds"`
}

// SendEmbed sends a message with an embed to a Discord channel.
// POST /channels/{channelID}/messages
func (c *RoleClient) SendEmbed(ctx context.Context, channelID string, embed *Embed) error {
	msg := embedMessage{
		Embeds: []Embed{*embed},
	}
	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal embed message: %w", err)
	}

	statusCode, respBody, err := c.doRequest(ctx, http.MethodPost, fmt.Sprintf("/channels/%s/messages", channelID), payload, true)
	if err != nil {
		return err
	}
	return expectStatus("discord send embed failed", statusCode, respBody, http.StatusOK)
}

// SendMessageWithEmbed sends a message with an embed and optional components to a channel.
func (c *RoleClient) SendMessageWithEmbed(ctx context.Context, channelID string, content string, embed *Embed, components []Component) error {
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

	statusCode, respBody, err := c.doRequest(ctx, http.MethodPost, fmt.Sprintf("/channels/%s/messages", channelID), payload, true)
	if err != nil {
		return err
	}
	return expectStatus("send message failed", statusCode, respBody, http.StatusOK)
}
