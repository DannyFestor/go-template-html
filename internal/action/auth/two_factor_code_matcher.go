package auth

import "github.com/DannyFestor/go-template-html/internal/domain"

//go:generate go tool mockgen -source=two_factor_code_matcher.go -destination=mock_two_factor_code_matcher_test.go -package=auth -mock_names=twoFactorCodeMatcher=MockTwoFactorCodeMatcher

type twoFactorCodeMatcher interface {
	Match(secret domain.TwoFactorSecret, code string) (domain.TimeStep, bool)
}
