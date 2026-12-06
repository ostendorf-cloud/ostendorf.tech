package frontendconfig

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/ostendorf-cloud/govue/operator"

	"github.com/ostendorf-cloud/ostendorf.tech/internal/operatortest"
)

// env is the environment of a case: the five required OPERATOR_* variables
// of the fixture operator, which Load refuses to start without, with values
// laid over them. A value set to "" removes the variable.
func env(values map[string]string) func(string) string {
	merged := operatortest.RequiredEnv()
	for k, v := range values {
		merged[k] = v
	}
	return func(key string) string { return merged[key] }
}

func TestLoadDefaults(t *testing.T) {
	cfg, err := Load(env(nil))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.ListenAddr != DefaultListenAddr || cfg.AdminListenAddr != DefaultAdminListenAddr {
		t.Errorf("listeners = %q/%q", cfg.ListenAddr, cfg.AdminListenAddr)
	}
	if cfg.SiteURL.String() != DefaultSiteURL {
		t.Errorf("SiteURL = %v", cfg.SiteURL)
	}
	if cfg.RateLimitBurst != DefaultRateLimitBurst || cfg.RateLimitPer != DefaultRateLimitPer {
		t.Errorf("rate limit = %d/%v", cfg.RateLimitBurst, cfg.RateLimitPer)
	}
	if cfg.Umami.Enabled() {
		t.Error("Umami enabled by default")
	}
	if cfg.Development() || cfg.DevAPIProxy != "" {
		t.Error("development is on by default, want off: production never sets it")
	}
}

// TestDevelopmentFollowsTheProxySwitchOnly proves Development is true
// exactly when FRONTEND_DEV_API_PROXY is set, and no other variable turns
// it on.
func TestDevelopmentFollowsTheProxySwitchOnly(t *testing.T) {
	for _, name := range []string{"DEVELOPMENT", "DEV_API_PROXY", "ALLOW_PLAIN_HTTP"} {
		cfg, err := Load(env(map[string]string{name: "true"}))
		if err != nil {
			t.Fatalf("Load(%s) error = %v", name, err)
		}
		if cfg.Development() {
			t.Errorf("%s turned development on", name)
		}
	}
	cfg, err := Load(env(map[string]string{"FRONTEND_DEV_API_PROXY": "http://api:8080"}))
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Development() || cfg.DevAPIProxy != "http://api:8080" {
		t.Errorf("Development() = %v, DevAPIProxy = %q", cfg.Development(), cfg.DevAPIProxy)
	}
}

// validUmamiWebsiteID is the lowercase UUID shape Umami names a website by.
const validUmamiWebsiteID = "0f1e2d3c-4b5a-4968-8776-655443322110"

func TestLoadUmami(t *testing.T) {
	cfg, err := Load(env(map[string]string{
		"UMAMI_URL":        "http://umami.umami.svc.cluster.local/",
		"UMAMI_WEBSITE_ID": validUmamiWebsiteID,
		"UMAMI_TIMEOUT":    "2s",
	}))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if !cfg.Umami.Enabled() || cfg.Umami.URL != "http://umami.umami.svc.cluster.local" ||
		cfg.Umami.WebsiteID != validUmamiWebsiteID || cfg.Umami.Timeout != 2*time.Second {
		t.Errorf("Umami = %+v", cfg.Umami)
	}
}

func TestLoadRejectsInvalidUmamiPairs(t *testing.T) {
	for name, values := range map[string]map[string]string{
		"URL alone":       {"UMAMI_URL": "http://umami"},
		"ID alone":        {"UMAMI_WEBSITE_ID": validUmamiWebsiteID},
		"plain http host": {"UMAMI_URL": "http://umami.example.test", "UMAMI_WEBSITE_ID": validUmamiWebsiteID},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := Load(env(values))
			if err == nil || !strings.Contains(err.Error(), "UMAMI_") {
				t.Errorf("Load() error = %v, want one naming the UMAMI_ variable", err)
			}
		})
	}
}

// fieldErrors collects every operator.FieldError in a joined error tree.
func fieldErrors(err error) []*operator.FieldError {
	var multi interface{ Unwrap() []error }
	if errors.As(err, &multi) {
		var out []*operator.FieldError
		for _, inner := range multi.Unwrap() {
			out = append(out, fieldErrors(inner)...)
		}
		return out
	}
	var fe *operator.FieldError
	if errors.As(err, &fe) {
		return []*operator.FieldError{fe}
	}
	return nil
}

func TestLoadReadsTheOperator(t *testing.T) {
	values := operatortest.Env()
	cfg, err := Load(func(key string) string { return values[key] })
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	want := operator.Operator{
		Name:               values["OPERATOR_NAME"],
		Street:             values["OPERATOR_STREET"],
		PostalCode:         values["OPERATOR_POSTAL_CODE"],
		City:               values["OPERATOR_CITY"],
		Email:              values["OPERATOR_EMAIL"],
		Country:            values["OPERATOR_COUNTRY"],
		Phone:              values["OPERATOR_PHONE"],
		Representative:     values["OPERATOR_REPRESENTATIVE"],
		Register:           values["OPERATOR_REGISTER"],
		VATID:              values["OPERATOR_VAT_ID"],
		ContentResponsible: values["OPERATOR_CONTENT_RESPONSIBLE"],
		DataProtection:     values["OPERATOR_DATA_PROTECTION"],
	}
	if cfg.Operator != want {
		t.Errorf("Operator differs from the environment, want every field read")
	}
}

func TestLoadAcceptsTheRequiredOperatorFieldsAlone(t *testing.T) {
	cfg, err := Load(env(nil))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Operator.Phone != "" || cfg.Operator.VATID != "" || cfg.Operator.Country != "" {
		t.Error("an unset optional operator variable is not empty")
	}
}

// TestLoadRefusesAnOperatorThatIsMissingOrAPlaceholder is the refusal to
// start: Load returns an error, and no Config, for each required variable
// that is empty and for a placeholder value, with the variable named by the
// FieldError and the rule by its sentinel.
func TestLoadRefusesAnOperatorThatIsMissingOrAPlaceholder(t *testing.T) {
	cases := []struct {
		name     string
		variable string
		value    string
		want     error
	}{
		{"missing name", "OPERATOR_NAME", "", operator.ErrRequired},
		{"missing street", "OPERATOR_STREET", "", operator.ErrRequired},
		{"missing postal code", "OPERATOR_POSTAL_CODE", "", operator.ErrRequired},
		{"missing city", "OPERATOR_CITY", "", operator.ErrRequired},
		{"missing email", "OPERATOR_EMAIL", "", operator.ErrRequired},
		{"blank city", "OPERATOR_CITY", "   ", operator.ErrRequired},
		{"bracketed placeholder", "OPERATOR_STREET", "[Street]", operator.ErrPlaceholder},
		{"todo placeholder", "OPERATOR_NAME", "TODO", operator.ErrPlaceholder},
		{"not an email", "OPERATOR_EMAIL", "not-an-address", operator.ErrInvalidEmail},
		{"optional placeholder", "OPERATOR_PHONE", "[Phone]", operator.ErrPlaceholder},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := Load(env(map[string]string{tc.variable: tc.value}))
			if !errors.Is(err, tc.want) {
				t.Fatalf("Load() error = %v, want %v", err, tc.want)
			}
			var named bool
			for _, fe := range fieldErrors(err) {
				named = named || fe.Variable == tc.variable
			}
			if !named {
				t.Errorf("no FieldError names %s", tc.variable)
			}
			if cfg.Operator != (operator.Operator{}) {
				t.Error("Load returned a Config next to an error")
			}
		})
	}
}

func TestLoadRefusesWhenEveryOperatorVariableIsUnset(t *testing.T) {
	_, err := Load(func(string) string { return "" })
	if !errors.Is(err, operator.ErrRequired) {
		t.Fatalf("Load() error = %v, want operator.ErrRequired", err)
	}
	named := map[string]bool{}
	for _, fe := range fieldErrors(err) {
		named[fe.Variable] = true
	}
	for _, variable := range operatortest.Required {
		if !named[variable] {
			t.Errorf("the refusal does not name %s", variable)
		}
	}
	if len(named) != len(operatortest.Required) {
		t.Errorf("refusal names %d variables, want the %d required", len(named), len(operatortest.Required))
	}
}

// TestOperatorErrorNeverQuotesAValue keeps a pasted secret out of the log of
// a failed start: the value of a refused variable is nowhere in the error.
func TestOperatorErrorNeverQuotesAValue(t *testing.T) {
	const pasted = "hunter2-pasted-into-the-wrong-variable"
	_, err := Load(env(map[string]string{"OPERATOR_EMAIL": pasted}))
	if !errors.Is(err, operator.ErrInvalidEmail) {
		t.Fatalf("Load() error = %v, want operator.ErrInvalidEmail", err)
	}
	if strings.Contains(err.Error(), pasted) {
		t.Errorf("the error quotes the value: %v", err)
	}
}

// TestConfigPrintsNoOperatorValue proves a stray print of the whole Config
// shows no operator value, since Operator prints as a fixed text.
func TestConfigPrintsNoOperatorValue(t *testing.T) {
	values := operatortest.Env()
	cfg, err := Load(func(key string) string { return values[key] })
	if err != nil {
		t.Fatal(err)
	}
	for _, verb := range []string{"%v", "%+v", "%#v"} {
		printed := fmt.Sprintf(verb, cfg)
		for _, variable := range operatortest.Required {
			if strings.Contains(printed, values[variable]) {
				t.Errorf("%s of the Config shows the value of %s", verb, variable)
			}
		}
	}
}

func TestLoadAggregatesEveryProblem(t *testing.T) {
	_, err := Load(env(map[string]string{
		"LOG_LEVEL":       "verbose",
		"TRUSTED_PROXIES": "nope",
		"ADMIN_ADDR":      "",
		"SITE_URL":        "not a url",
		"OPERATOR_CITY":   "",
	}))
	if err == nil {
		t.Fatal("Load() = nil error")
	}
	for _, want := range []string{"LOG_LEVEL", "TRUSTED_PROXIES", "SITE_URL", "OPERATOR_CITY"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not name %s", err, want)
		}
	}
}
