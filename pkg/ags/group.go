package ags

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	groupclient "github.com/AccelByte/accelbyte-go-sdk/group-sdk/pkg/groupclient/group"
	groupmemberclient "github.com/AccelByte/accelbyte-go-sdk/group-sdk/pkg/groupclient/group_member"
	"github.com/AccelByte/accelbyte-go-sdk/group-sdk/pkg/groupclientmodels"
	"github.com/AccelByte/accelbyte-go-sdk/services-api/pkg/factory"
	"github.com/AccelByte/accelbyte-go-sdk/services-api/pkg/repository"
	groupsvc "github.com/AccelByte/accelbyte-go-sdk/services-api/pkg/service/group"
	openapiclient "github.com/go-openapi/runtime/client"
)

type GroupClient struct {
	groupService       *groupsvc.GroupService
	groupMemberService *groupsvc.GroupMemberService
}

func NewGroupClient(tokenRepo repository.TokenRepository, configRepo repository.ConfigRepository) *GroupClient {
	client := factory.NewGroupClient(configRepo)

	return &GroupClient{
		groupService: &groupsvc.GroupService{
			Client:           client,
			ConfigRepository: configRepo,
			TokenRepository:  tokenRepo,
		},
		groupMemberService: &groupsvc.GroupMemberService{
			Client:           client,
			ConfigRepository: configRepo,
			TokenRepository:  tokenRepo,
		},
	}
}

func (c *GroupClient) GetGroupByID(ctx context.Context, groupID string) (*groupclientmodels.ModelsGroupResponseV1, error) {
	namespace, err := namespaceFromEnv()
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(groupID) == "" {
		return nil, fmt.Errorf("group ID is required")
	}

	params := groupclient.NewGetSingleGroupAdminV1Params()
	params.Context = ctx
	params.Namespace = namespace
	params.GroupID = groupID

	return c.groupService.GetSingleGroupAdminV1Short(params)
}

func (c *GroupClient) FindGroupByName(ctx context.Context, groupName string) (*groupclientmodels.ModelsGroupResponseV1, error) {
	namespace, err := namespaceFromEnv()
	if err != nil {
		return nil, err
	}
	groupName = strings.TrimSpace(groupName)
	if groupName == "" {
		return nil, fmt.Errorf("group name is required")
	}

	limit := int64(50)
	offset := int64(0)
	params := groupclient.NewGetGroupListAdminV1Params()
	params.Context = ctx
	params.Namespace = namespace
	params.GroupName = &groupName
	params.Limit = &limit
	params.Offset = &offset

	resp, err := c.groupService.GetGroupListAdminV1Short(params)
	if err != nil {
		return nil, err
	}
	if resp == nil || len(resp.Data) == 0 {
		return nil, nil
	}

	for _, group := range resp.Data {
		if group == nil || group.GroupName == nil {
			continue
		}
		if strings.EqualFold(strings.TrimSpace(*group.GroupName), groupName) {
			return group, nil
		}
	}
	return resp.Data[0], nil
}

func (c *GroupClient) ListGroupMemberUserIDs(ctx context.Context, groupID string) ([]string, error) {
	namespace, err := namespaceFromEnv()
	if err != nil {
		return nil, err
	}
	groupID = strings.TrimSpace(groupID)
	if groupID == "" {
		return nil, fmt.Errorf("group ID is required")
	}

	limit := int64(100)
	offset := int64(0)
	result := make([]string, 0, 100)

	for {
		params := groupmemberclient.NewGetGroupMembersListAdminV1Params()
		params.Context = ctx
		params.Namespace = namespace
		params.GroupID = groupID
		params.Limit = &limit
		params.Offset = &offset

		resp, err := c.groupMemberService.GetGroupMembersListAdminV1Short(params)
		if err != nil {
			return nil, err
		}
		if resp == nil || len(resp.Data) == 0 {
			break
		}

		for _, entry := range resp.Data {
			if entry == nil || entry.UserID == nil {
				continue
			}
			userID := strings.TrimSpace(*entry.UserID)
			if userID == "" {
				continue
			}
			result = append(result, userID)
		}

		if int64(len(resp.Data)) < limit {
			break
		}
		offset += limit
	}

	return result, nil
}

func (c *GroupClient) CreateGroup(
	ctx context.Context,
	accessToken string,
	groupName string,
) (*groupclientmodels.ModelsGroupResponseV1, error) {
	namespace, err := namespaceFromEnv()
	if err != nil {
		return nil, err
	}
	groupName = strings.TrimSpace(groupName)
	if groupName == "" {
		return nil, fmt.Errorf("group name is required")
	}
	accessToken = strings.TrimSpace(accessToken)
	if accessToken == "" {
		return nil, fmt.Errorf("access token is required")
	}

	configurationCode := strings.TrimSpace(os.Getenv("AB_GROUP_CONFIGURATION_CODE"))
	if configurationCode == "" {
		configurationCode = "initialConfigurationCode"
	}
	region := strings.TrimSpace(os.Getenv("AB_GROUP_REGION"))
	if region == "" {
		region = "us-west-1"
	}
	groupType := "PRIVATE"
	groupIcon := ""
	groupDescription := groupName
	groupMaxMember := int32(100)
	if raw := strings.TrimSpace(os.Getenv("AB_CLAN_GROUP_MAX_MEMBER")); raw != "" {
		if parsed, parseErr := strconv.Atoi(raw); parseErr == nil && parsed > 0 {
			groupMaxMember = int32(parsed)
		}
	}

	params := groupclient.NewCreateNewGroupPublicV1Params()
	params.Context = ctx
	params.Namespace = namespace
	params.AuthInfoWriter = openapiclient.BearerToken(accessToken)
	params.Body = &groupclientmodels.ModelsPublicCreateNewGroupRequestV1{
		ConfigurationCode: &configurationCode,
		CustomAttributes:  map[string]interface{}{},
		GroupDescription:  &groupDescription,
		GroupIcon:         &groupIcon,
		GroupMaxMember:    &groupMaxMember,
		GroupName:         &groupName,
		GroupRegion:       &region,
		GroupRules: &groupclientmodels.ModelsGroupRule{
			GroupCustomRule:      map[string]interface{}{},
			GroupPredefinedRules: []*groupclientmodels.ModelsRule{},
		},
		GroupType: &groupType,
	}

	return c.groupService.CreateNewGroupPublicV1Short(params)
}

func (c *GroupClient) GetUserGroupInfo(
	ctx context.Context,
	accessToken string,
	userID string,
) (*groupclientmodels.ModelsGetUserGroupInformationResponseV1, error) {
	namespace, err := namespaceFromEnv()
	if err != nil {
		return nil, err
	}
	accessToken = strings.TrimSpace(accessToken)
	if accessToken == "" {
		return nil, fmt.Errorf("access token is required")
	}
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return nil, fmt.Errorf("user ID is required")
	}

	params := groupmemberclient.NewGetUserGroupInformationPublicV1Params()
	params.Context = ctx
	params.Namespace = namespace
	params.UserID = userID
	params.AuthInfoWriter = openapiclient.BearerToken(accessToken)

	return c.groupMemberService.GetUserGroupInformationPublicV1Short(params)
}

func (c *GroupClient) InviteToGroup(
	ctx context.Context,
	accessToken string,
	inviteeUserID string,
) (*groupclientmodels.ModelsUserInvitationResponseV1, error) {
	namespace, err := namespaceFromEnv()
	if err != nil {
		return nil, err
	}
	accessToken = strings.TrimSpace(accessToken)
	if accessToken == "" {
		return nil, fmt.Errorf("access token is required")
	}
	inviteeUserID = strings.TrimSpace(inviteeUserID)
	if inviteeUserID == "" {
		return nil, fmt.Errorf("invitee user ID is required")
	}

	params := groupmemberclient.NewInviteGroupPublicV1Params()
	params.Context = ctx
	params.Namespace = namespace
	params.UserID = inviteeUserID
	params.AuthInfoWriter = openapiclient.BearerToken(accessToken)

	return c.groupMemberService.InviteGroupPublicV1Short(params)
}

func (c *GroupClient) AcceptGroupInvitation(
	ctx context.Context,
	accessToken string,
	groupID string,
) (*groupclientmodels.ModelsMemberRequestGroupResponseV1, error) {
	namespace, err := namespaceFromEnv()
	if err != nil {
		return nil, err
	}
	accessToken = strings.TrimSpace(accessToken)
	if accessToken == "" {
		return nil, fmt.Errorf("access token is required")
	}
	groupID = strings.TrimSpace(groupID)
	if groupID == "" {
		return nil, fmt.Errorf("group ID is required")
	}

	params := groupmemberclient.NewAcceptGroupInvitationPublicV1Params()
	params.Context = ctx
	params.Namespace = namespace
	params.GroupID = groupID
	params.AuthInfoWriter = openapiclient.BearerToken(accessToken)

	return c.groupMemberService.AcceptGroupInvitationPublicV1Short(params)
}

func (c *GroupClient) RejectGroupInvitation(
	ctx context.Context,
	accessToken string,
	groupID string,
) (*groupclientmodels.ModelsMemberRequestGroupResponseV1, error) {
	namespace, err := namespaceFromEnv()
	if err != nil {
		return nil, err
	}
	accessToken = strings.TrimSpace(accessToken)
	if accessToken == "" {
		return nil, fmt.Errorf("access token is required")
	}
	groupID = strings.TrimSpace(groupID)
	if groupID == "" {
		return nil, fmt.Errorf("group ID is required")
	}

	params := groupmemberclient.NewRejectGroupInvitationPublicV1Params()
	params.Context = ctx
	params.Namespace = namespace
	params.GroupID = groupID
	params.AuthInfoWriter = openapiclient.BearerToken(accessToken)

	return c.groupMemberService.RejectGroupInvitationPublicV1Short(params)
}

func namespaceFromEnv() (string, error) {
	namespace := os.Getenv("AB_NAMESPACE")
	if namespace == "" {
		return "", errors.New("AB_NAMESPACE environment variable is not set")
	}
	return namespace, nil
}
