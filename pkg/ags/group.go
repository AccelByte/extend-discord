package ags

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	groupconfigclient "github.com/AccelByte/accelbyte-go-sdk/group-sdk/pkg/groupclient/configuration"
	groupclient "github.com/AccelByte/accelbyte-go-sdk/group-sdk/pkg/groupclient/group"
	groupmemberclient "github.com/AccelByte/accelbyte-go-sdk/group-sdk/pkg/groupclient/group_member"
	"github.com/AccelByte/accelbyte-go-sdk/group-sdk/pkg/groupclientmodels"
	"github.com/AccelByte/accelbyte-go-sdk/services-api/pkg/factory"
	"github.com/AccelByte/accelbyte-go-sdk/services-api/pkg/repository"
	groupsvc "github.com/AccelByte/accelbyte-go-sdk/services-api/pkg/service/group"
	openapiclient "github.com/go-openapi/runtime/client"
)

type GroupClient struct {
	groupService         *groupsvc.GroupService
	groupMemberService   *groupsvc.GroupMemberService
	configurationService *groupsvc.ConfigurationService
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
		configurationService: &groupsvc.ConfigurationService{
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

// GetGroupConfigAdminRoleID returns the admin role ID for the given group configuration code.
func (c *GroupClient) GetGroupConfigAdminRoleID(ctx context.Context, configurationCode string) (string, error) {
	namespace, err := namespaceFromEnv()
	if err != nil {
		return "", err
	}
	configurationCode = strings.TrimSpace(configurationCode)
	if configurationCode == "" {
		return "", fmt.Errorf("configuration code is required")
	}

	params := groupconfigclient.NewGetGroupConfigurationAdminV1Params()
	params.Context = ctx
	params.Namespace = namespace
	params.ConfigurationCode = configurationCode

	resp, err := c.configurationService.GetGroupConfigurationAdminV1Short(params)
	if err != nil {
		return "", fmt.Errorf("get group configuration: %w", err)
	}
	if resp == nil || resp.GroupAdminRoleID == nil {
		return "", fmt.Errorf("group configuration has no admin role ID")
	}
	return *resp.GroupAdminRoleID, nil
}

func namespaceFromEnv() (string, error) {
	namespace := os.Getenv("AB_NAMESPACE")
	if namespace == "" {
		return "", errors.New("AB_NAMESPACE environment variable is not set")
	}
	return namespace, nil
}
