package auth

import (
	"context"
	"fmt"
)

type PresentTwoFactorSetup struct {
	issuer  string
	tokens  setupTokenOpener
	encoder twoFactorSetupEncoder
	qr      qrEncoder
}

type PresentTwoFactorSetupIn struct {
	Account string
	Token   string
}

type PresentTwoFactorSetupOut struct {
	Token    string
	SetupKey string
	QRCode   string
}

func NewPresentTwoFactorSetup(
	issuer string,
	tokens setupTokenOpener,
	encoder twoFactorSetupEncoder,
	qr qrEncoder,
) *PresentTwoFactorSetup {
	return &PresentTwoFactorSetup{issuer: issuer, tokens: tokens, encoder: encoder, qr: qr}
}

func (p *PresentTwoFactorSetup) Run(_ context.Context, in PresentTwoFactorSetupIn) (PresentTwoFactorSetupOut, error) {
	secret, err := p.tokens.Open(in.Token)
	if err != nil {
		return PresentTwoFactorSetupOut{}, ErrInvalidSetupToken
	}

	qrCode, err := p.qr.DataURI(p.encoder.URI(p.issuer, in.Account, secret))
	if err != nil {
		return PresentTwoFactorSetupOut{}, fmt.Errorf("draw the setup QR code of %s: %w", in.Account, err)
	}

	return PresentTwoFactorSetupOut{Token: in.Token, SetupKey: p.encoder.SetupKey(secret), QRCode: qrCode}, nil
}
