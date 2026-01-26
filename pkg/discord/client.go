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
