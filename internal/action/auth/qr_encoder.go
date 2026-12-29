package auth

//go:generate go tool mockgen -source=qr_encoder.go -destination=mock_qr_encoder_test.go -package=auth -mock_names=qrEncoder=MockQREncoder

type qrEncoder interface {
	DataURI(content string) (string, error)
}
