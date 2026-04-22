package admin

import (
	"testing"

	"github.com/AccelByte/accelbyte-go-sdk/iam-sdk/pkg/iamclientmodels"
)

func TestHasAdminRole(t *testing.T) {
	t.Setenv("STUDIO_ADMIN_ROLE_ID", "7207e5a98c744efa84770792169cfb85")

	tests := []struct {
		name        string
		namespace   string
		roles       []*iamclientmodels.AccountcommonNamespaceRole
		wantAllowed bool
	}{
		{
			name:      "allows exact namespace match",
			namespace: "gamedevex",
			roles: []*iamclientmodels.AccountcommonNamespaceRole{
				{Namespace: strPtr("gamedevex"), RoleID: strPtr("7207e5a98c744efa84770792169cfb85")},
			},
			wantAllowed: true,
		},
		{
			name:      "allows configured namespace with suffix role namespace",
			namespace: "gamedevex-bytewarsdev",
			roles: []*iamclientmodels.AccountcommonNamespaceRole{
				{Namespace: strPtr("gamedevex"), RoleID: strPtr("7207e5a98c744efa84770792169cfb85")},
			},
			wantAllowed: true,
		},
		{
			name:      "allows prefix namespace match",
			namespace: "gamedevex-bytewarsdev",
			roles: []*iamclientmodels.AccountcommonNamespaceRole{
				{Namespace: strPtr("gamedevex-"), RoleID: strPtr("7207e5a98c744efa84770792169cfb85")},
			},
			wantAllowed: true,
		},
		{
			name:      "allows wildcard fallback",
			namespace: "gamedevex-bytewarsdev",
			roles: []*iamclientmodels.AccountcommonNamespaceRole{
				{Namespace: strPtr("*"), RoleID: strPtr("7207e5a98c744efa84770792169cfb85")},
			},
			wantAllowed: true,
		},
		{
			name:      "rejects different role id",
			namespace: "gamedevex-bytewarsdev",
			roles: []*iamclientmodels.AccountcommonNamespaceRole{
				{Namespace: strPtr("gamedevex"), RoleID: strPtr("942b29dfcc6741548d97e13d08be0a72")},
			},
			wantAllowed: false,
		},
		{
			name:      "rejects unrelated namespace",
			namespace: "gamedevex-bytewarsdev",
			roles: []*iamclientmodels.AccountcommonNamespaceRole{
				{Namespace: strPtr("othergame"), RoleID: strPtr("7207e5a98c744efa84770792169cfb85")},
			},
			wantAllowed: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("AB_NAMESPACE", tt.namespace)

			svc := &AuthService{adminRoleID: "7207e5a98c744efa84770792169cfb85"}
			user := &iamclientmodels.ModelUserResponseV3{NamespaceRoles: tt.roles}

			if got := svc.HasAdminRole(user); got != tt.wantAllowed {
				t.Fatalf("HasAdminRole() = %v, want %v", got, tt.wantAllowed)
			}
		})
	}
}

func strPtr(value string) *string {
	return &value
}
