// Copyright (c) 2025 AccelByte Inc. All Rights Reserved.
// This is licensed software from AccelByte Inc, for limitations
// and restrictions contact your company contract manager.

package tournament

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Client is an HTTP client for the tournament service REST API.
type Client struct {
	baseURL    string
	namespace  string
	httpClient *http.Client
}

// NewClient creates a new tournament service HTTP client.
func NewClient(baseURL, namespace string) *Client {
	return &Client{
		baseURL:   strings.TrimRight(baseURL, "/"),
		namespace: namespace,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// Tournament represents a tournament from the API.
type Tournament struct {
	TournamentID        string    `json:"tournamentId"`
	Name                string    `json:"name"`
	Description         string    `json:"description"`
	MaxParticipants     int32     `json:"maxParticipants"`
	CurrentParticipants int32     `json:"currentParticipants"`
	Status              int32     `json:"status"`
	CreatedAt           time.Time `json:"createdAt"`
	UpdatedAt           time.Time `json:"updatedAt"`
	StartTime           time.Time `json:"startTime"`
	EndTime             time.Time `json:"endTime"`
}

func (t *Tournament) UnmarshalJSON(data []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	if err := decodeStringField(raw, &t.TournamentID, "tournamentId", "tournament_id"); err != nil {
		return fmt.Errorf("decode tournament id: %w", err)
	}
	if err := decodeStringField(raw, &t.Name, "name"); err != nil {
		return fmt.Errorf("decode tournament name: %w", err)
	}
	if err := decodeStringField(raw, &t.Description, "description"); err != nil {
		return fmt.Errorf("decode tournament description: %w", err)
	}
	if err := decodeInt32Field(raw, &t.MaxParticipants, "maxParticipants", "max_participants"); err != nil {
		return fmt.Errorf("decode max participants: %w", err)
	}
	if err := decodeInt32Field(raw, &t.CurrentParticipants, "currentParticipants", "current_participants"); err != nil {
		return fmt.Errorf("decode current participants: %w", err)
	}
	if err := decodeTimeField(raw, &t.CreatedAt, "createdAt", "created_at"); err != nil {
		return fmt.Errorf("decode createdAt: %w", err)
	}
	if err := decodeTimeField(raw, &t.UpdatedAt, "updatedAt", "updated_at"); err != nil {
		return fmt.Errorf("decode updatedAt: %w", err)
	}
	if err := decodeTimeField(raw, &t.StartTime, "startTime", "start_time"); err != nil {
		return fmt.Errorf("decode startTime: %w", err)
	}
	if err := decodeTimeField(raw, &t.EndTime, "endTime", "end_time"); err != nil {
		return fmt.Errorf("decode endTime: %w", err)
	}

	statusRaw, _ := getRawField(raw, "status")
	status, err := parseFlexibleStatus(statusRaw, tournamentStatusStringMap)
	if err != nil {
		return fmt.Errorf("parse tournament status: %w", err)
	}
	t.Status = status
	return nil
}

// TournamentParticipant represents a participant embedded in a match.
type TournamentParticipant struct {
	UserID      string `json:"userId"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
}

func (p *TournamentParticipant) UnmarshalJSON(data []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if err := decodeStringField(raw, &p.UserID, "userId", "user_id"); err != nil {
		return err
	}
	if err := decodeStringField(raw, &p.Username, "username"); err != nil {
		return err
	}
	if err := decodeStringField(raw, &p.DisplayName, "displayName", "display_name"); err != nil {
		return err
	}
	return nil
}

// Participant represents a registered participant.
type Participant struct {
	ParticipantID string    `json:"participantId"`
	UserID        string    `json:"userId"`
	Username      string    `json:"username"`
	DisplayName   string    `json:"displayName"`
	TournamentID  string    `json:"tournamentId"`
	RegisteredAt  time.Time `json:"registeredAt"`
}

func (p *Participant) UnmarshalJSON(data []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if err := decodeStringField(raw, &p.ParticipantID, "participantId", "participant_id"); err != nil {
		return err
	}
	if err := decodeStringField(raw, &p.UserID, "userId", "user_id"); err != nil {
		return err
	}
	if err := decodeStringField(raw, &p.Username, "username"); err != nil {
		return err
	}
	if err := decodeStringField(raw, &p.DisplayName, "displayName", "display_name"); err != nil {
		return err
	}
	if err := decodeStringField(raw, &p.TournamentID, "tournamentId", "tournament_id"); err != nil {
		return err
	}
	if err := decodeTimeField(raw, &p.RegisteredAt, "registeredAt", "registered_at"); err != nil {
		return err
	}
	return nil
}

// Match represents a tournament match.
type Match struct {
	MatchID        string                 `json:"matchId"`
	TournamentID   string                 `json:"tournamentId"`
	Round          int32                  `json:"round"`
	Position       int32                  `json:"position"`
	Participant1   *TournamentParticipant `json:"participant1"`
	Participant2   *TournamentParticipant `json:"participant2"`
	Winner         string                 `json:"winner"`
	Status         int32                  `json:"status"`
	NextMatchID    string                 `json:"nextMatchId"`
	SourceMatch1ID string                 `json:"sourceMatch1Id"`
	SourceMatch2ID string                 `json:"sourceMatch2Id"`
}

func (m *Match) UnmarshalJSON(data []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	if err := decodeStringField(raw, &m.MatchID, "matchId", "match_id"); err != nil {
		return fmt.Errorf("decode match id: %w", err)
	}
	if err := decodeStringField(raw, &m.TournamentID, "tournamentId", "tournament_id"); err != nil {
		return fmt.Errorf("decode tournament id: %w", err)
	}
	if err := decodeInt32Field(raw, &m.Round, "round"); err != nil {
		return fmt.Errorf("decode round: %w", err)
	}
	if err := decodeInt32Field(raw, &m.Position, "position"); err != nil {
		return fmt.Errorf("decode position: %w", err)
	}
	if err := decodeObjectField(raw, &m.Participant1, "participant1"); err != nil {
		return fmt.Errorf("decode participant1: %w", err)
	}
	if err := decodeObjectField(raw, &m.Participant2, "participant2"); err != nil {
		return fmt.Errorf("decode participant2: %w", err)
	}
	if err := decodeStringField(raw, &m.Winner, "winner"); err != nil {
		return fmt.Errorf("decode winner: %w", err)
	}
	if err := decodeStringField(raw, &m.NextMatchID, "nextMatchId", "next_match_id"); err != nil {
		return fmt.Errorf("decode next match id: %w", err)
	}
	if err := decodeStringField(raw, &m.SourceMatch1ID, "sourceMatch1Id", "source_match_1_id"); err != nil {
		return fmt.Errorf("decode source match 1 id: %w", err)
	}
	if err := decodeStringField(raw, &m.SourceMatch2ID, "sourceMatch2Id", "source_match_2_id"); err != nil {
		return fmt.Errorf("decode source match 2 id: %w", err)
	}

	statusRaw, _ := getRawField(raw, "status")
	status, err := parseFlexibleStatus(statusRaw, matchStatusStringMap)
	if err != nil {
		return fmt.Errorf("parse match status: %w", err)
	}
	m.Status = status
	return nil
}

// ListTournamentsResponse is the API response for listing tournaments.
type ListTournamentsResponse struct {
	Tournaments []Tournament `json:"tournaments"`
	TotalCount  int32        `json:"totalCount"`
}

func (r *ListTournamentsResponse) UnmarshalJSON(data []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if err := decodeObjectField(raw, &r.Tournaments, "tournaments"); err != nil {
		return err
	}
	if err := decodeInt32Field(raw, &r.TotalCount, "totalCount", "total_count"); err != nil {
		return err
	}
	return nil
}

// GetTournamentResponse is the API response for getting a tournament.
type GetTournamentResponse struct {
	Tournament Tournament `json:"tournament"`
}

// ParticipantsResponse is the API response for listing participants.
type ParticipantsResponse struct {
	Participants  []Participant `json:"participants"`
	TotalCount    int32         `json:"totalCount"`
	NextPageToken string        `json:"nextPageToken"`
}

func (r *ParticipantsResponse) UnmarshalJSON(data []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if err := decodeObjectField(raw, &r.Participants, "participants"); err != nil {
		return err
	}
	if err := decodeInt32Field(raw, &r.TotalCount, "totalCount", "total_count", "totalParticipants"); err != nil {
		return err
	}
	if err := decodeStringField(raw, &r.NextPageToken, "nextPageToken", "next_page_token"); err != nil {
		return err
	}
	return nil
}

// MatchesResponse is the API response for listing matches.
type MatchesResponse struct {
	Matches    []Match `json:"matches"`
	TotalCount int32   `json:"totalCount"`
}

func (r *MatchesResponse) UnmarshalJSON(data []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if err := decodeObjectField(raw, &r.Matches, "matches"); err != nil {
		return err
	}
	if err := decodeInt32Field(raw, &r.TotalCount, "totalCount", "total_count"); err != nil {
		return err
	}
	return nil
}

// RegisterResponse is the API response for registering.
type RegisterResponse struct {
	Participant Participant `json:"participant"`
}

func (r *RegisterResponse) UnmarshalJSON(data []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	// New shape: { "participant": { ... } }
	if err := decodeObjectField(raw, &r.Participant, "participant"); err != nil {
		return err
	}
	if r.Participant.ParticipantID != "" || r.Participant.UserID != "" || r.Participant.TournamentID != "" {
		return nil
	}

	// Legacy/alternative flat shape
	if err := decodeStringField(raw, &r.Participant.ParticipantID, "participantId", "participant_id"); err != nil {
		return err
	}
	if err := decodeStringField(raw, &r.Participant.UserID, "userId", "user_id"); err != nil {
		return err
	}
	if err := decodeStringField(raw, &r.Participant.TournamentID, "tournamentId", "tournament_id"); err != nil {
		return err
	}
	if err := decodeTimeField(raw, &r.Participant.RegisteredAt, "registeredAt", "registered_at"); err != nil {
		return err
	}
	if err := decodeStringField(raw, &r.Participant.Username, "username"); err != nil {
		return err
	}
	if err := decodeStringField(raw, &r.Participant.DisplayName, "displayName", "display_name"); err != nil {
		return err
	}
	return nil
}

// CreateTournamentRequest is the request body for creating a tournament.
type CreateTournamentRequest struct {
	Name            string `json:"name"`
	Description     string `json:"description"`
	MaxParticipants int32  `json:"maxParticipants"`
}

// SubmitResultRequest is the request body for submitting a match result.
type SubmitResultRequest struct {
	WinnerUserID string `json:"winnerUserId"`
}

var tournamentStatusStringMap = map[string]int32{
	"DRAFT":                 1,
	"CREATED":               1,
	"ACTIVE":                2,
	"OPEN":                  2,
	"OPEN_FOR_REGISTRATION": 2,
	"REGISTRATION_OPEN":     2,
	"IN_PROGRESS":           3,
	"STARTED":               3,
	"ONGOING":               3,
	"COMPLETED":             4,
	"FINISHED":              4,
	"CANCELLED":             5,
	"CANCELED":              5,
}

var matchStatusStringMap = map[string]int32{
	"SCHEDULED":   1,
	"PENDING":     1,
	"IN_PROGRESS": 2,
	"ACTIVE":      2,
	"COMPLETED":   3,
	"FINISHED":    3,
	"CANCELLED":   4,
	"CANCELED":    4,
}

func parseFlexibleStatus(raw json.RawMessage, names map[string]int32) (int32, error) {
	if len(raw) == 0 {
		return 0, nil
	}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || string(trimmed) == "null" {
		return 0, nil
	}

	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return 0, err
		}
		s = strings.TrimSpace(s)
		if s == "" {
			return 0, nil
		}
		if n, err := strconv.ParseInt(s, 10, 32); err == nil {
			return int32(n), nil
		}

		key := normalizeStatusKey(s)
		if v, ok := names[key]; ok {
			return v, nil
		}
		return 0, fmt.Errorf("unknown status string %q", s)
	}

	var num int32
	if err := json.Unmarshal(trimmed, &num); err == nil {
		return num, nil
	}
	return 0, fmt.Errorf("unsupported status value %s", string(trimmed))
}

func parseFlexibleInt32(raw json.RawMessage) (int32, error) {
	if len(raw) == 0 {
		return 0, nil
	}
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || string(trimmed) == "null" {
		return 0, nil
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return 0, err
		}
		s = strings.TrimSpace(s)
		if s == "" {
			return 0, nil
		}
		n, err := strconv.ParseInt(s, 10, 32)
		if err != nil {
			return 0, fmt.Errorf("invalid int32 string %q", s)
		}
		return int32(n), nil
	}
	var num int32
	if err := json.Unmarshal(trimmed, &num); err != nil {
		return 0, err
	}
	return num, nil
}

func getRawField(raw map[string]json.RawMessage, keys ...string) (json.RawMessage, bool) {
	for _, key := range keys {
		if value, ok := raw[key]; ok {
			return value, true
		}
	}
	return nil, false
}

func decodeStringField(raw map[string]json.RawMessage, out *string, keys ...string) error {
	value, ok := getRawField(raw, keys...)
	if !ok {
		return nil
	}
	return json.Unmarshal(value, out)
}

func decodeInt32Field(raw map[string]json.RawMessage, out *int32, keys ...string) error {
	value, ok := getRawField(raw, keys...)
	if !ok {
		return nil
	}
	parsed, err := parseFlexibleInt32(value)
	if err != nil {
		return err
	}
	*out = parsed
	return nil
}

func decodeObjectField(raw map[string]json.RawMessage, out interface{}, keys ...string) error {
	value, ok := getRawField(raw, keys...)
	if !ok || len(value) == 0 || string(bytes.TrimSpace(value)) == "null" {
		return nil
	}
	return json.Unmarshal(value, out)
}

func decodeTimeField(raw map[string]json.RawMessage, out *time.Time, keys ...string) error {
	value, ok := getRawField(raw, keys...)
	if !ok || len(value) == 0 || string(bytes.TrimSpace(value)) == "null" {
		return nil
	}

	// Accept both RFC3339 strings and numeric unix timestamps.
	trimmed := bytes.TrimSpace(value)
	if len(trimmed) > 0 && trimmed[0] == '"' {
		var timeStr string
		if err := json.Unmarshal(trimmed, &timeStr); err != nil {
			return err
		}
		timeStr = strings.TrimSpace(timeStr)
		if timeStr == "" {
			return nil
		}
		parsed, err := time.Parse(time.RFC3339, timeStr)
		if err != nil {
			return err
		}
		*out = parsed
		return nil
	}

	var unixSeconds int64
	if err := json.Unmarshal(trimmed, &unixSeconds); err != nil {
		return err
	}
	*out = time.Unix(unixSeconds, 0).UTC()
	return nil
}

func normalizeStatusKey(s string) string {
	key := strings.NewReplacer("-", "_", " ", "_").Replace(strings.ToUpper(strings.TrimSpace(s)))
	prefixes := []string{
		"TOURNAMENT_STATUS_",
		"MATCH_STATUS_",
		"STATUS_",
	}
	for _, prefix := range prefixes {
		if strings.HasPrefix(key, prefix) {
			key = strings.TrimPrefix(key, prefix)
		}
	}
	return key
}

// StatusName returns a human-readable tournament status string.
func StatusName(status int32) string {
	switch status {
	case 1:
		return "Draft"
	case 2:
		return "Open for Registration"
	case 3:
		return "In Progress"
	case 4:
		return "Completed"
	case 5:
		return "Cancelled"
	default:
		return "Unknown"
	}
}

// StatusColor returns a Discord embed color for the tournament status.
func StatusColor(status int32) int {
	switch status {
	case 1:
		return 0x95A5A6
	case 2:
		return 0x2ECC71
	case 3:
		return 0xE67E22
	case 4:
		return 0x3498DB
	case 5:
		return 0xE74C3C
	default:
		return 0x95A5A6
	}
}

// MatchStatusName returns a human-readable match status string.
func MatchStatusName(status int32) string {
	switch status {
	case 1:
		return "Scheduled"
	case 2:
		return "In Progress"
	case 3:
		return "Completed"
	case 4:
		return "Cancelled"
	default:
		return "Unknown"
	}
}

// APIError wraps non-2xx HTTP responses.
type APIError struct {
	StatusCode int
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("tournament API error (HTTP %d): %s", e.StatusCode, e.Body)
}

func (c *Client) doRequest(ctx context.Context, method, path string, body interface{}, authToken string) ([]byte, error) {
	fullURL := c.baseURL + path

	var reqBody io.Reader
	if body != nil {
		jsonBytes, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshal request body: %w", err)
		}
		reqBody = bytes.NewReader(jsonBytes)
	}

	req, err := http.NewRequestWithContext(ctx, method, fullURL, reqBody)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if authToken != "" {
		req.Header.Set("Authorization", "Bearer "+authToken)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("execute request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &APIError{StatusCode: resp.StatusCode, Body: string(respBody)}
	}

	return respBody, nil
}

// ListTournaments lists tournaments with optional status filter. Requires a user-scoped Bearer token.
func (c *Client) ListTournaments(ctx context.Context, status int32, limit, offset int32, authToken string) (*ListTournamentsResponse, error) {
	path := fmt.Sprintf("/v1/public/namespace/%s/tournaments", url.PathEscape(c.namespace))
	if status > 0 || limit > 0 || offset > 0 {
		params := url.Values{}
		if status > 0 {
			params.Set("status", fmt.Sprintf("%d", status))
		}
		if limit > 0 {
			params.Set("limit", fmt.Sprintf("%d", limit))
		}
		if offset > 0 {
			params.Set("offset", fmt.Sprintf("%d", offset))
		}
		path += "?" + params.Encode()
	}

	data, err := c.doRequest(ctx, http.MethodGet, path, nil, authToken)
	if err != nil {
		return nil, err
	}

	var resp ListTournamentsResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}
	return &resp, nil
}

// GetTournament gets a single tournament by ID. Requires a user-scoped Bearer token.
func (c *Client) GetTournament(ctx context.Context, tournamentID, authToken string) (*Tournament, error) {
	path := fmt.Sprintf("/v1/public/namespace/%s/tournaments/%s",
		url.PathEscape(c.namespace), url.PathEscape(tournamentID))

	data, err := c.doRequest(ctx, http.MethodGet, path, nil, authToken)
	if err != nil {
		return nil, err
	}

	var resp GetTournamentResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}
	return &resp.Tournament, nil
}

// Register registers a user for a tournament. Requires a user-scoped Bearer token.
func (c *Client) Register(ctx context.Context, tournamentID, authToken string) (*Participant, error) {
	path := fmt.Sprintf("/v1/public/namespace/%s/tournaments/%s/register",
		url.PathEscape(c.namespace), url.PathEscape(tournamentID))

	data, err := c.doRequest(ctx, http.MethodPost, path, struct{}{}, authToken)
	if err != nil {
		return nil, err
	}

	var resp RegisterResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}
	return &resp.Participant, nil
}

// GetParticipants lists participants of a tournament. Requires a user-scoped Bearer token.
func (c *Client) GetParticipants(ctx context.Context, tournamentID, authToken string) (*ParticipantsResponse, error) {
	path := fmt.Sprintf("/v1/public/namespace/%s/tournaments/%s/participants",
		url.PathEscape(c.namespace), url.PathEscape(tournamentID))

	data, err := c.doRequest(ctx, http.MethodGet, path, nil, authToken)
	if err != nil {
		return nil, err
	}

	var resp ParticipantsResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}
	return &resp, nil
}

// GetMatches gets all matches for a tournament. Requires a user-scoped Bearer token.
func (c *Client) GetMatches(ctx context.Context, tournamentID, authToken string) (*MatchesResponse, error) {
	path := fmt.Sprintf("/v1/public/namespace/%s/tournaments/%s/matches",
		url.PathEscape(c.namespace), url.PathEscape(tournamentID))

	data, err := c.doRequest(ctx, http.MethodGet, path, nil, authToken)
	if err != nil {
		return nil, err
	}

	var resp MatchesResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}
	return &resp, nil
}

// CreateTournament creates a new tournament. Requires admin Bearer token.
func (c *Client) CreateTournament(ctx context.Context, req *CreateTournamentRequest, authToken string) (*Tournament, error) {
	path := fmt.Sprintf("/v1/admin/namespace/%s/tournaments", url.PathEscape(c.namespace))

	data, err := c.doRequest(ctx, http.MethodPost, path, req, authToken)
	if err != nil {
		return nil, err
	}

	var resp GetTournamentResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}
	return &resp.Tournament, nil
}

// ActivateTournament activates a tournament (opens registration). Requires admin Bearer token.
func (c *Client) ActivateTournament(ctx context.Context, tournamentID, authToken string) (*Tournament, error) {
	path := fmt.Sprintf("/v1/admin/namespace/%s/tournaments/%s/activate",
		url.PathEscape(c.namespace), url.PathEscape(tournamentID))

	data, err := c.doRequest(ctx, http.MethodPost, path, struct{}{}, authToken)
	if err != nil {
		return nil, err
	}

	var resp GetTournamentResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}
	return &resp.Tournament, nil
}

// StartTournament starts a tournament (generates brackets). Requires admin Bearer token.
func (c *Client) StartTournament(ctx context.Context, tournamentID, authToken string) (*Tournament, error) {
	path := fmt.Sprintf("/v1/admin/namespace/%s/tournaments/%s/start",
		url.PathEscape(c.namespace), url.PathEscape(tournamentID))

	data, err := c.doRequest(ctx, http.MethodPost, path, struct{}{}, authToken)
	if err != nil {
		return nil, err
	}

	var resp GetTournamentResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}
	return &resp.Tournament, nil
}

// CancelTournament cancels a tournament. Requires admin Bearer token.
func (c *Client) CancelTournament(ctx context.Context, tournamentID, authToken string) (*Tournament, error) {
	path := fmt.Sprintf("/v1/admin/namespace/%s/tournaments/%s/cancel",
		url.PathEscape(c.namespace), url.PathEscape(tournamentID))

	data, err := c.doRequest(ctx, http.MethodPost, path, struct{}{}, authToken)
	if err != nil {
		return nil, err
	}

	var resp GetTournamentResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("unmarshal response: %w", err)
	}
	return &resp.Tournament, nil
}

// AdminSubmitResult submits a match result as admin. Requires admin Bearer token.
func (c *Client) AdminSubmitResult(ctx context.Context, tournamentID, matchID, winnerUserID, authToken string) error {
	path := fmt.Sprintf("/v1/admin/namespace/%s/tournaments/%s/matches/%s/result/admin",
		url.PathEscape(c.namespace), url.PathEscape(tournamentID), url.PathEscape(matchID))

	_, err := c.doRequest(ctx, http.MethodPost, path, &SubmitResultRequest{WinnerUserID: winnerUserID}, authToken)
	return err
}
