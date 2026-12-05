// Package operatortest holds the fixture operator every test of this
// repository uses. The values are invented and sit on reserved example
// domains: no operator fact of the real deployment is written in the
// repository, the deployment supplies it through OPERATOR_* variables.
package operatortest

import "maps"

// Env returns a fresh environment with every required OPERATOR_* variable
// and every optional one set to the fixture values. A caller changes the
// copy to build a case: remove a key, or set it to a bad value.
func Env() map[string]string {
	return maps.Clone(fixture)
}

// RequiredEnv returns a fresh environment with only the five required
// variables set.
func RequiredEnv() map[string]string {
	env := Env()
	for _, name := range Optional {
		delete(env, name)
	}
	return env
}

// Required are the five variables the server refuses to start without.
var Required = []string{
	"OPERATOR_NAME",
	"OPERATOR_STREET",
	"OPERATOR_POSTAL_CODE",
	"OPERATOR_CITY",
	"OPERATOR_EMAIL",
}

// Optional are the seven variables an empty value leaves out of the pages.
var Optional = []string{
	"OPERATOR_COUNTRY",
	"OPERATOR_PHONE",
	"OPERATOR_REPRESENTATIVE",
	"OPERATOR_REGISTER",
	"OPERATOR_VAT_ID",
	"OPERATOR_CONTENT_RESPONSIBLE",
	"OPERATOR_DATA_PROTECTION",
}

// Email is the fixture contact address.
const Email = "contact@example.test"

var fixture = map[string]string{
	"OPERATOR_NAME":                "Example Operator",
	"OPERATOR_STREET":              "Example Street 1",
	"OPERATOR_POSTAL_CODE":         "12345",
	"OPERATOR_CITY":                "Exampletown",
	"OPERATOR_EMAIL":               Email,
	"OPERATOR_COUNTRY":             "Exampleland",
	"OPERATOR_PHONE":               "+49 30 12345678",
	"OPERATOR_REPRESENTATIVE":      "Example Representative",
	"OPERATOR_REGISTER":            "Example Register, HRA 1",
	"OPERATOR_VAT_ID":              "DE000000000",
	"OPERATOR_CONTENT_RESPONSIBLE": "Example Editor, Example Street 1, 12345 Exampletown",
	"OPERATOR_DATA_PROTECTION":     "privacy@example.test",
}
