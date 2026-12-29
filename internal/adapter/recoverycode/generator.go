package recoverycode

import (
	"crypto/rand"

	"github.com/DannyFestor/go-template-html/internal/domain"
)

const groupChars = 10

type Generator struct{}

func (Generator) NewSet() []domain.RecoveryCode {
	codes := make([]domain.RecoveryCode, 0, domain.RecoveryCodeSetSize)
	for range domain.RecoveryCodeSetSize {
		codes = append(codes, newCode())
	}

	return codes
}

func newCode() domain.RecoveryCode {
	random := rand.Text()

	return domain.RecoveryCode(random[:groupChars] + "-" + random[groupChars:2*groupChars])
}
