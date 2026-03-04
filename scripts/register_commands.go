// Copyright (c) 2025 AccelByte Inc. All Rights Reserved.
// This is licensed software from AccelByte Inc, for limitations
// and restrictions contact your company contract manager.

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

type CommandOption struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Type        int             `json:"type"`
	Required    bool            `json:"required,omitempty"`
	Options     []CommandOption `json:"options,omitempty"`
}

type Command struct {
	Name                     string          `json:"name"`
	Description              string          `json:"description"`
	Type                     int             `json:"type"`
	Options                  []CommandOption `json:"options,omitempty"`
	DefaultMemberPermissions *string         `json:"default_member_permissions,omitempty"`
}

// ptr returns a pointer to the string value.
func ptr(s string) *string {
	return &s
}

func main() {
	appID := ""
	botToken := ""
	guildID := ""

	if appID == "" || botToken == "" {
		fmt.Println("DISCORD_APPLICATION_ID and DISCORD_BOT_TOKEN are required")
		os.Exit(1)
	}

	commands := []Command{
		{
			Name:        "ping",
			Description: "Check if the bot is alive",
			Type:        1,
		},
		{
			Name:        "link",
			Description: "Link your Discord account to your game account",
			Type:        1,
		},
		{
			Name:        "sync-role",
			Description: "Sync your Discord roles with your game entitlements",
			Type:        1,
		},
		{
			Name:        "rank",
			Description: "Check ranking status",
			Type:        1,
			Options: []CommandOption{
				{
					Name:        "me",
					Description: "Check your own ranking",
					Type:        1,
				},
				{
					Name:        "user",
					Description: "Check another user's ranking",
					Type:        1,
					Options: []CommandOption{
						{
							Name:        "target",
							Description: "The user to check",
							Type:        6,
							Required:    true,
						},
					},
				},
			},
		},
		{
			Name:        "versus",
			Description: "Challenge a user to a 1v1 match",
			Type:        1,
			Options: []CommandOption{
				{
					Name:        "opponent",
					Description: "The user to challenge",
					Type:        6, // USER type
					Required:    true,
				},
			},
		},
		{
			Name:                     "match",
			Description:              "Create a match with multiple users (Admin only)",
			Type:                     1,
			DefaultMemberPermissions: ptr("0"), // "0" = no one by default, requires explicit permission
			Options: []CommandOption{
				{Name: "user1", Description: "First user", Type: 6, Required: true},
				{Name: "user2", Description: "Second user", Type: 6, Required: true},
				{Name: "user3", Description: "Third user (optional)", Type: 6, Required: false},
				{Name: "user4", Description: "Fourth user (optional)", Type: 6, Required: false},
				{Name: "user5", Description: "Fifth user (optional)", Type: 6, Required: false},
				{Name: "user6", Description: "Sixth user (optional)", Type: 6, Required: false},
				{Name: "user7", Description: "Seventh user (optional)", Type: 6, Required: false},
				{Name: "user8", Description: "Eighth user (optional)", Type: 6, Required: false},
				{Name: "user9", Description: "Ninth user (optional)", Type: 6, Required: false},
				{Name: "user10", Description: "Tenth user (optional)", Type: 6, Required: false},
			},
		},
		{
			Name:        "party",
			Description: "Party-related commands",
			Type:        1,
			Options: []CommandOption{
				{
					Name:        "create",
					Description: "Create a party and invite other players",
					Type:        1, // SUB_COMMAND
					Options: []CommandOption{
						{Name: "member1", Description: "First party member", Type: 6, Required: true},
						{Name: "member2", Description: "Second party member (optional)", Type: 6},
						{Name: "member3", Description: "Third party member (optional)", Type: 6},
						{Name: "member4", Description: "Fourth party member (optional)", Type: 6},
						{Name: "member5", Description: "Fifth party member (optional)", Type: 6},
						{Name: "member6", Description: "Sixth party member (optional)", Type: 6},
						{Name: "member7", Description: "Seventh party member (optional)", Type: 6},
						{Name: "member8", Description: "Eighth party member (optional)", Type: 6},
						{Name: "member9", Description: "Ninth party member (optional)", Type: 6},
						{Name: "member10", Description: "Tenth party member (optional)", Type: 6},
					},
				},
				{
					Name:        "join",
					Description: "Join a user's current party",
					Type:        1, // SUB_COMMAND
					Options: []CommandOption{
						{Name: "user", Description: "User whose party you want to join", Type: 6, Required: true},
					},
				},
				{
					Name:        "leave",
					Description: "Leave your current party",
					Type:        1, // SUB_COMMAND
				},
				{
					Name:        "kick",
					Description: "Kick a user from your party (Leader only)",
					Type:        1, // SUB_COMMAND
					Options: []CommandOption{
						{Name: "user", Description: "User to kick from your party", Type: 6, Required: true},
					},
				},
				{
					Name:        "invite",
					Description: "Invite a user to your current party (Leader only)",
					Type:        1, // SUB_COMMAND
					Options: []CommandOption{
						{Name: "user", Description: "User to invite to your party", Type: 6, Required: true},
					},
				},
			},
		},
		{
			Name:        "clan",
			Description: "Clan-related commands",
			Type:        1,
			Options: []CommandOption{
				{
					Name:        "request-discord-sync",
					Description: "Request Discord role sync for your clan (leader only)",
					Type:        1, // SUB_COMMAND
				},
			},
		},
		{
			Name:        "tournament",
			Description: "Tournament commands",
			Type:        1,
			Options: []CommandOption{
				{
					Name:        "list",
					Description: "List available tournaments",
					Type:        1, // SUB_COMMAND
				},
				{
					Name:        "info",
					Description: "View tournament details",
					Type:        1,
					Options: []CommandOption{
						{Name: "tournament_id", Description: "Tournament ID", Type: 3, Required: true},
					},
				},
				{
					Name:        "register",
					Description: "Register for a tournament",
					Type:        1,
					Options: []CommandOption{
						{Name: "tournament_id", Description: "Tournament ID to register for", Type: 3, Required: true},
					},
				},
				{
					Name:        "bracket",
					Description: "View tournament bracket and matchups",
					Type:        1,
					Options: []CommandOption{
						{Name: "tournament_id", Description: "Tournament ID", Type: 3, Required: true},
					},
				},
				{
					Name:        "create",
					Description: "Create a new tournament (Admin only)",
					Type:        1,
					Options: []CommandOption{
						{Name: "name", Description: "Tournament name", Type: 3, Required: true},
						{Name: "max_participants", Description: "Maximum number of participants", Type: 4, Required: true},
						{Name: "description", Description: "Tournament description", Type: 3},
					},
				},
				{
					Name:        "start",
					Description: "Manage tournament lifecycle (Admin only)",
					Type:        1,
					Options: []CommandOption{
						{Name: "tournament_id", Description: "Tournament ID", Type: 3, Required: true},
						{Name: "action", Description: "Action: activate (open registration), begin (generate brackets), cancel", Type: 3, Required: true},
					},
				},
				{
					Name:        "result",
					Description: "Submit a match result (Admin only)",
					Type:        1,
					Options: []CommandOption{
						{Name: "tournament_id", Description: "Tournament ID", Type: 3, Required: true},
						{Name: "match_id", Description: "Match ID (use /tournament bracket to find)", Type: 3, Required: true},
						{Name: "winner", Description: "The winning user", Type: 6, Required: true},
					},
				},
			},
		},
	}

	payload, err := json.Marshal(commands)
	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}

	baseURL := "https://discord.com/api/v10"
	endpoint := fmt.Sprintf("%s/applications/%s/commands", baseURL, appID)
	if guildID != "" {
		endpoint = fmt.Sprintf("%s/applications/%s/guilds/%s/commands", baseURL, appID, guildID)
	}

	req, err := http.NewRequest(http.MethodPut, endpoint, bytes.NewBuffer(payload))
	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
	req.Header.Set("Authorization", "Bot "+botToken)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "DiscordBot AccelByte, 0.1.0)")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}

	fmt.Println("Status:", resp.Status)
	if len(body) > 0 {
		fmt.Println(string(body))
	}
}
