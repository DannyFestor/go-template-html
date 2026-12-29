package request_test

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/DannyFestor/go-template-html/internal/request"
	"github.com/DannyFestor/go-template-html/internal/validate"
)

func TestParseProfileTrimsTheNameAndEmail(t *testing.T) {
	t.Parallel()

	form := url.Values{"name": {" Ada Lovelace "}, "email": {" ada@example.com\n"}}

	assert.Equal(t, request.Profile{Name: "Ada Lovelace", Email: "ada@example.com"}, request.ParseProfile(form))
}

func TestAValidProfileHasNoErrors(t *testing.T) {
	t.Parallel()

	form := url.Values{"name": {"Ada Lovelace"}, "email": {"ada@example.com"}}

	assert.Empty(t, request.ParseProfile(form).Validate())
}

func TestAProfileWithoutNameOrEmailNamesEachMissingField(t *testing.T) {
	t.Parallel()

	assert.Equal(t,
		validate.Errors{"name": "Enter your name.", "email": "Enter your email address."},
		request.ParseProfile(url.Values{}).Validate(),
	)
}

func TestAProfileWithAMalformedEmailIsInvalid(t *testing.T) {
	t.Parallel()

	form := url.Values{"name": {"Ada Lovelace"}, "email": {"ada@"}}

	assert.Equal(t, validate.Errors{"email": "Enter a valid email address."}, request.ParseProfile(form).Validate())
}
