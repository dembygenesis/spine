package api_test

import (
	"context"
	"testing"

	"github.com/dembygenesis/spine/internal/api"
	"github.com/dembygenesis/spine/internal/model"
	"github.com/dembygenesis/spine/internal/testfactory"
	"github.com/dembygenesis/spine/internal/testsuite"
	"github.com/stretchr/testify/require"
)

func TestStorageAccessRole(t *testing.T) {
	tests := []struct {
		name    string
		args    func(th *testsuite.Helper) (userID, orgID string)
		want    string
		wantErr error
	}{
		{
			name: "success-reads-the-role-from-the-seat",
			args: func(th *testsuite.Helper) (string, string) {
				m := testfactory.NewWith(th, testfactory.OrganizationMemberFactory{
					Subject: &model.OrganizationMember{
						Role: model.RoleAdmin,
					},
				}).Subject
				return m.UserID, m.OrganizationID
			},
			want: model.RoleAdmin,
		},
		{
			name: "error-a-seat-in-another-org-is-no-seat",
			args: func(th *testsuite.Helper) (string, string) {
				mine := testfactory.New[testfactory.OrganizationMemberFactory](th).Subject
				theirs := testfactory.New[testfactory.OrgFactory](th).Subject
				return mine.UserID, theirs.ID
			},
			wantErr: api.ErrNoSeat,
		},
		{
			name: "error-a-removed-seat-is-no-seat-on-the-next-call",
			args: func(th *testsuite.Helper) (string, string) {
				m := testfactory.New[testfactory.OrganizationMemberFactory](th).Subject
				_, err := th.BackendAppDb().Exec(`DELETE FROM organization_members WHERE id = $1`, m.ID)
				require.NoError(th.T, err)
				return m.UserID, m.OrganizationID
			},
			wantErr: api.ErrNoSeat,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			th := testsuite.New(t)
			t.Cleanup(th.UseBackendDB())

			access, err := api.NewStorageAccess(th.BackendAppDb())
			require.NoError(t, err)
			userID, orgID := tt.args(th)

			got, err := access.Role(context.Background(), userID, orgID)
			require.ErrorIs(t, err, tt.wantErr)
			require.Equal(t, tt.want, got)
		})
	}
}
