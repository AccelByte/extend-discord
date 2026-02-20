package workflow

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"extend-discord/pkg/ags"
)

var (
	ErrActorAlreadyInParty = errors.New("actor already in party")
	ErrActorNotInParty     = errors.New("actor is not in party")
	ErrTargetNotInParty    = errors.New("target is not in party")
	ErrPartyMismatch       = errors.New("actor and target are not in the same party")
	ErrNotPartyLeader      = errors.New("actor is not the party leader")
	ErrSelfKickNotAllowed  = errors.New("self kick is not allowed")
)

type PartyInfoReader interface {
	GetUserPartyInfo(ctx context.Context, userID string) (*ags.UserPartyInfo, error)
}

type PartyActions interface {
	JoinPartyAsUser(ctx context.Context, partyID, accessToken string) error
	LeavePartyAsUser(ctx context.Context, partyID, accessToken string) error
	KickPartyMemberAsUser(ctx context.Context, partyID, targetUserID, accessToken string) error
}

type AccessTokenProvider interface {
	GetAccessTokenForUser(ctx context.Context, userID string) (string, error)
}

type VoiceClient interface {
	DisconnectUserFromVoice(ctx context.Context, guildID, userID string) error
}

type SessionOps struct {
	partyReader   PartyInfoReader
	partyActions  PartyActions
	tokenProvider AccessTokenProvider
	voiceClient   VoiceClient
}

func NewSessionOps(
	partyReader PartyInfoReader,
	partyActions PartyActions,
	tokenProvider AccessTokenProvider,
	voiceClient VoiceClient,
) *SessionOps {
	return &SessionOps{
		partyReader:   partyReader,
		partyActions:  partyActions,
		tokenProvider: tokenProvider,
		voiceClient:   voiceClient,
	}
}

func (s *SessionOps) JoinUsersParty(ctx context.Context, actorUserID, targetUserID string) error {
	if actorUserID == "" || targetUserID == "" {
		return fmt.Errorf("actor and target user ID are required")
	}

	actorInfo, err := s.partyReader.GetUserPartyInfo(ctx, actorUserID)
	if err != nil {
		return fmt.Errorf("get actor party info: %w", err)
	}
	if actorInfo != nil && actorInfo.PartyID != "" {
		return ErrActorAlreadyInParty
	}

	targetInfo, err := s.partyReader.GetUserPartyInfo(ctx, targetUserID)
	if err != nil {
		return fmt.Errorf("get target party info: %w", err)
	}
	if targetInfo == nil || targetInfo.PartyID == "" {
		return ErrTargetNotInParty
	}

	accessToken, err := s.tokenProvider.GetAccessTokenForUser(ctx, actorUserID)
	if err != nil {
		return err
	}

	if err = s.partyActions.JoinPartyAsUser(ctx, targetInfo.PartyID, accessToken); err != nil {
		return fmt.Errorf("join party as user: %w", err)
	}
	return nil
}

func (s *SessionOps) LeaveOwnParty(ctx context.Context, actorUserID string) error {
	if actorUserID == "" {
		return fmt.Errorf("actor user ID is required")
	}

	actorInfo, err := s.partyReader.GetUserPartyInfo(ctx, actorUserID)
	if err != nil {
		return fmt.Errorf("get actor party info: %w", err)
	}
	if actorInfo == nil || actorInfo.PartyID == "" {
		return ErrActorNotInParty
	}

	accessToken, err := s.tokenProvider.GetAccessTokenForUser(ctx, actorUserID)
	if err != nil {
		return err
	}

	if err = s.partyActions.LeavePartyAsUser(ctx, actorInfo.PartyID, accessToken); err != nil {
		return fmt.Errorf("leave party as user: %w", err)
	}
	return nil
}

func (s *SessionOps) KickFromOwnParty(
	ctx context.Context,
	actorUserID, targetUserID, guildID, targetDiscordID string,
) (warning string, err error) {
	if actorUserID == "" || targetUserID == "" {
		return "", fmt.Errorf("actor and target user ID are required")
	}
	if actorUserID == targetUserID {
		return "", ErrSelfKickNotAllowed
	}

	actorInfo, err := s.partyReader.GetUserPartyInfo(ctx, actorUserID)
	if err != nil {
		return "", fmt.Errorf("get actor party info: %w", err)
	}
	if actorInfo == nil || actorInfo.PartyID == "" {
		return "", ErrActorNotInParty
	}

	targetInfo, err := s.partyReader.GetUserPartyInfo(ctx, targetUserID)
	if err != nil {
		return "", fmt.Errorf("get target party info: %w", err)
	}
	if targetInfo == nil || targetInfo.PartyID == "" {
		return "", ErrTargetNotInParty
	}
	if actorInfo.PartyID != targetInfo.PartyID {
		return "", ErrPartyMismatch
	}

	accessToken, err := s.tokenProvider.GetAccessTokenForUser(ctx, actorUserID)
	if err != nil {
		return "", err
	}

	if err = s.partyActions.KickPartyMemberAsUser(ctx, actorInfo.PartyID, targetUserID, accessToken); err != nil {
		if isPartyKickForbiddenError(err) {
			return "", ErrNotPartyLeader
		}
		return "", fmt.Errorf("kick party member as user: %w", err)
	}

	if s.voiceClient != nil && guildID != "" && targetDiscordID != "" {
		if err = s.voiceClient.DisconnectUserFromVoice(ctx, guildID, targetDiscordID); err != nil {
			return "User was removed from party, but voice disconnect failed. They may not be connected to voice.", nil
		}
	}

	return "", nil
}

func isPartyKickForbiddenError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "publicpartykickforbidden") ||
		(strings.Contains(msg, "forbidden") && strings.Contains(msg, "parties"))
}
