// Copyright (c) 2023-2025 AccelByte Inc. All Rights Reserved.
// This is licensed software from AccelByte Inc, for limitations
// and restrictions contact your company contract manager.

package discord

import "encoding/json"

// InteractionType represents Discord interaction types.
type InteractionType int

const (
	InteractionTypePing               InteractionType = 1
	InteractionTypeApplicationCommand InteractionType = 2
	InteractionTypeMessageComponent   InteractionType = 3
	InteractionTypeAutocomplete       InteractionType = 4
	InteractionTypeModalSubmit        InteractionType = 5
)

// InteractionResponseType represents Discord interaction response types.
type InteractionResponseType int

const (
	InteractionResponseTypePong                     InteractionResponseType = 1
	InteractionResponseTypeChannelMessageWithSource InteractionResponseType = 4
	InteractionResponseTypeDeferredChannelMessage   InteractionResponseType = 5
	InteractionResponseTypeDeferredUpdateMessage    InteractionResponseType = 6
	InteractionResponseTypeUpdateMessage            InteractionResponseType = 7
	InteractionResponseTypeAutocompleteResult       InteractionResponseType = 8
	InteractionResponseTypeModal                    InteractionResponseType = 9
)

// Interaction represents an incoming Discord interaction.
type Interaction struct {
	ID            string           `json:"id"`
	ApplicationID string           `json:"application_id"`
	Type          InteractionType  `json:"type"`
	Data          *InteractionData `json:"data,omitempty"`
	GuildID       string           `json:"guild_id,omitempty"`
	ChannelID     string           `json:"channel_id,omitempty"`
	Member        *Member          `json:"member,omitempty"`
	User          *User            `json:"user,omitempty"`
	Token         string           `json:"token"`
	Version       int              `json:"version"`
}

// InteractionData contains command-specific data.
// For application commands (type 2), ID is the command snowflake (string).
// For component interactions (type 3), Discord sends component_type as a number
// in the same payload. Using json.RawMessage for ID handles both cases.
type InteractionData struct {
	ID            json.RawMessage         `json:"id,omitempty"`
	Name          string                  `json:"name"`
	Type          int                     `json:"type"`
	Options       []InteractionDataOption `json:"options,omitempty"`
	CustomID      string                  `json:"custom_id,omitempty"`       // For component interactions (type 3)
	ComponentType int                     `json:"component_type,omitempty"`  // For component interactions (type 3)
}

// InteractionDataOption represents a command option.
type InteractionDataOption struct {
	Name    string                  `json:"name"`
	Type    int                     `json:"type"`
	Value   interface{}             `json:"value,omitempty"`
	Options []InteractionDataOption `json:"options,omitempty"`
}

// User represents a Discord user.
type User struct {
	ID            string `json:"id"`
	Username      string `json:"username"`
	Discriminator string `json:"discriminator"`
	GlobalName    string `json:"global_name,omitempty"`
	Avatar        string `json:"avatar,omitempty"`
}

// Member represents a guild member.
type Member struct {
	User  *User    `json:"user,omitempty"`
	Nick  string   `json:"nick,omitempty"`
	Roles []string `json:"roles"`
}

// CreateRoleRequest is the request body for creating a Discord guild role.
type CreateRoleRequest struct {
	Name  string `json:"name"`
	Color int    `json:"color,omitempty"`
}

// Role represents a Discord guild role.
type Role struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Color    int    `json:"color"`
	Position int    `json:"position"`
	Managed  bool   `json:"managed"`
}

// InteractionResponse is the response sent back to Discord.
type InteractionResponse struct {
	Type InteractionResponseType  `json:"type"`
	Data *InteractionResponseData `json:"data,omitempty"`
}

// InteractionResponseData contains the response message data.
type InteractionResponseData struct {
	Content    string      `json:"content,omitempty"`
	Flags      int         `json:"flags,omitempty"`
	Components []Component `json:"components,omitempty"`
}

// ComponentType represents Discord component types.
type ComponentType int

const (
	ComponentTypeActionRow ComponentType = 1
	ComponentTypeButton    ComponentType = 2
)

// ButtonStyle represents Discord button styles.
type ButtonStyle int

const (
	ButtonStylePrimary   ButtonStyle = 1
	ButtonStyleSecondary ButtonStyle = 2
	ButtonStyleSuccess   ButtonStyle = 3
	ButtonStyleDanger    ButtonStyle = 4
	ButtonStyleLink      ButtonStyle = 5
)

// Component represents a Discord message component.
type Component struct {
	Type       ComponentType `json:"type"`
	Components []Component   `json:"components,omitempty"` // For action rows
	Style      ButtonStyle   `json:"style,omitempty"`      // For buttons
	Label      string        `json:"label,omitempty"`      // For buttons
	URL        string        `json:"url,omitempty"`        // For link buttons
	CustomID   string        `json:"custom_id,omitempty"`  // For non-link buttons
	Disabled   bool          `json:"disabled,omitempty"`
}

// MessageFlags for interaction responses.
const (
	MessageFlagEphemeral = 1 << 6 // 64 - Only visible to the user who triggered the interaction
)

// Channel represents a Discord channel (guild text, voice, category, etc.).
type Channel struct {
	ID       string `json:"id"`
	Type     int    `json:"type"`     // 0=text, 2=voice, 4=category
	GuildID  string `json:"guild_id"`
	Name     string `json:"name"`
	ParentID string `json:"parent_id,omitempty"`
}

// Embed represents a Discord embed message.
type Embed struct {
	Title       string       `json:"title,omitempty"`
	Description string       `json:"description,omitempty"`
	URL         string       `json:"url,omitempty"`
	Color       int          `json:"color,omitempty"`
	Fields      []EmbedField `json:"fields,omitempty"`
	Timestamp   string       `json:"timestamp,omitempty"` // ISO8601 format
	Footer      *EmbedFooter `json:"footer,omitempty"`
	Thumbnail   *EmbedImage  `json:"thumbnail,omitempty"`
	Image       *EmbedImage  `json:"image,omitempty"`
	Author      *EmbedAuthor `json:"author,omitempty"`
}

// EmbedField represents a field within a Discord embed.
type EmbedField struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Inline bool   `json:"inline,omitempty"`
}

// EmbedFooter represents the footer of a Discord embed.
type EmbedFooter struct {
	Text    string `json:"text"`
	IconURL string `json:"icon_url,omitempty"`
}

// EmbedImage represents an image in a Discord embed.
type EmbedImage struct {
	URL string `json:"url"`
}

// EmbedAuthor represents the author section of a Discord embed.
type EmbedAuthor struct {
	Name    string `json:"name"`
	URL     string `json:"url,omitempty"`
	IconURL string `json:"icon_url,omitempty"`
}
