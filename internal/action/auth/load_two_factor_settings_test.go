package auth_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/DannyFestor/go-template-html/internal/action/auth"
	"github.com/DannyFestor/go-template-html/internal/domain"
)

func loadSettingsDoubles(t *testing.T) (*auth.MockTwoFactorSecretFinder, *auth.MockRecoveryCodeLister) {
	t.Helper()

	return auth.NewMockTwoFactorSecretFinder(gomock.NewController(t)),
		auth.NewMockRecoveryCodeLister(gomock.NewController(t))
}

func TestLoadTwoFactorSettingsReportsTheRecoveryCodesLeftOfAUserWithTwoFactorAuthentication(t *testing.T) {
	t.Parallel()

	left := []domain.RecoveryCode{"AAAAAAAAAA-BBBBBBBBBB", "CCCCCCCCCC-DDDDDDDDDD"}
	secrets, codes := loadSettingsDoubles(t)
	secrets.EXPECT().Find(gomock.Any(), storedAda().ID).Return(pendingSecret(), true, nil)
	codes.EXPECT().List(gomock.Any(), storedAda().ID).Return(left, nil)

	out, err := auth.NewLoadTwoFactorSettings(secrets, codes).
		Run(t.Context(), auth.LoadTwoFactorSettingsIn{UserID: storedAda().ID})

	require.NoError(t, err)
	assert.Equal(t, auth.LoadTwoFactorSettingsOut{Enabled: true, RecoveryCodes: left}, out)
}

func TestLoadTwoFactorSettingsReportsNothingToShowWhenTwoFactorAuthenticationIsOff(t *testing.T) {
	t.Parallel()

	secrets, codes := loadSettingsDoubles(t)
	secrets.EXPECT().Find(gomock.Any(), storedAda().ID).Return(nil, false, nil)

	out, err := auth.NewLoadTwoFactorSettings(secrets, codes).
		Run(t.Context(), auth.LoadTwoFactorSettingsIn{UserID: storedAda().ID})

	require.NoError(t, err)
	assert.Equal(t, auth.LoadTwoFactorSettingsOut{Enabled: false, RecoveryCodes: nil}, out)
}

func TestLoadTwoFactorSettingsFailsWhenTheSecretCannotBeLookedUp(t *testing.T) {
	t.Parallel()

	secrets, codes := loadSettingsDoubles(t)
	secrets.EXPECT().Find(gomock.Any(), gomock.Any()).Return(nil, false, errSecretsDown)

	_, err := auth.NewLoadTwoFactorSettings(secrets, codes).
		Run(t.Context(), auth.LoadTwoFactorSettingsIn{UserID: storedAda().ID})

	require.ErrorIs(t, err, errSecretsDown)
}

func TestLoadTwoFactorSettingsFailsWhenTheRecoveryCodesCannotBeListed(t *testing.T) {
	t.Parallel()

	secrets, codes := loadSettingsDoubles(t)
	secrets.EXPECT().Find(gomock.Any(), gomock.Any()).Return(pendingSecret(), true, nil)
	codes.EXPECT().List(gomock.Any(), gomock.Any()).Return(nil, errCodesDown)

	_, err := auth.NewLoadTwoFactorSettings(secrets, codes).
		Run(t.Context(), auth.LoadTwoFactorSettingsIn{UserID: storedAda().ID})

	require.ErrorIs(t, err, errCodesDown)
}
