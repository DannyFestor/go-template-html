package appkey

type Purpose string

const (
	PurposeTOTPSecret         Purpose = "totp-secret"
	PurposeTOTPSetup          Purpose = "totp-setup"
	PurposeRecoveryCode       Purpose = "recovery-code"
	PurposeRecoveryCodeDigest Purpose = "recovery-code-digest"
	PurposeSignedURL          Purpose = "signed-url"
	//nolint:gosec // A derivation label, not a credential.
	PurposeCredentialFingerprint Purpose = "credential-fingerprint"
)

func Purposes() []Purpose {
	return []Purpose{
		PurposeTOTPSecret,
		PurposeTOTPSetup,
		PurposeRecoveryCode,
		PurposeRecoveryCodeDigest,
		PurposeSignedURL,
		PurposeCredentialFingerprint,
	}
}
