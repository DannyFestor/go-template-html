package request

import (
	"net/url"

	"github.com/DannyFestor/go-template-html/internal/validate"
)

type Profile struct {
	Name  string
	Email string
}

func ParseProfile(form url.Values) Profile {
	return Profile{Name: Field(form, FieldName), Email: Field(form, FieldEmail)}
}

func (p Profile) Validate() validate.Errors {
	errors := validate.Errors{}

	checkName(errors, p.Name)
	checkEmail(errors, p.Email)

	return errors
}
