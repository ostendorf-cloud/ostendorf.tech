package main

import (
	"encoding/json"
	"errors"
	"html"
	"io/fs"
	"log/slog"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ostendorf-cloud/govue/operator"

	"github.com/ostendorf-cloud/ostendorf.tech/internal/frontendconfig"
	"github.com/ostendorf-cloud/ostendorf.tech/internal/operatortest"
)

// fixtureOperator is the operator of the fixture environment, loaded the way
// the server loads it.
func fixtureOperator(t *testing.T) operator.Operator {
	t.Helper()
	return loadConfig(t, nil).Operator
}

// metaContent reads the content of the operator meta tag out of a page, the
// way web/src/lib/operator.ts does, and decodes the attribute escaping.
func metaContent(t *testing.T, page string) string {
	t.Helper()
	m := regexp.MustCompile(`<meta name="operator" content="([^"]*)"`).FindStringSubmatch(page)
	if m == nil {
		t.Fatalf("the page has no operator meta tag: %.200s", page)
	}
	return html.UnescapeString(m[1])
}

// TestPrerenderedPagesCarryTheOperatorPlaceholder proves every page of the
// real build, the 404 pages included, holds the placeholder exactly once and
// no operator fact. A page without it would make the server refuse to start.
func TestPrerenderedPagesCarryTheOperatorPlaceholder(t *testing.T) {
	values := operatortest.Env()
	pages(t, func(p, page string) {
		if n := strings.Count(page, operatorPlaceholder); n != 1 {
			t.Errorf("%s holds the placeholder %d times, want once", p, n)
		}
		if !strings.Contains(page, `<meta name="operator" content="`+operatorPlaceholder+`"`) {
			t.Errorf("%s lacks the operator meta tag with the placeholder", p)
		}
		for _, name := range operatortest.Required {
			if strings.Contains(page, values[name]) {
				t.Errorf("%s carries the value of %s before the injection", p, name)
			}
		}
	})
}

// TestInjectOperatorFillsEveryPage proves each prerendered page leaves the
// injection with the operator in place of the placeholder, and that the
// operator reads back unchanged.
func TestInjectOperatorFillsEveryPage(t *testing.T) {
	want := fixtureOperator(t)
	served, err := injectOperator(want, build(t))
	if err != nil {
		t.Fatalf("injectOperator() error = %v", err)
	}
	files, err := htmlPages(served)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range files {
		raw, err := fs.ReadFile(served, p)
		if err != nil {
			t.Fatal(err)
		}
		page := string(raw)
		if strings.Contains(page, operatorPlaceholder) {
			t.Errorf("%s still holds the placeholder", p)
		}
		var got operator.Operator
		if err := json.Unmarshal([]byte(metaContent(t, page)), &got); err != nil {
			t.Fatalf("%s: operator JSON: %v", p, err)
		}
		if got != want {
			t.Errorf("%s: the injected operator differs from the loaded one", p)
		}
	}
}

// TestServedPagesCarryTheOperator proves the running server sends the
// operator on the pages the legal text lives on, on the 404 page and on the
// home page.
func TestServedPagesCarryTheOperator(t *testing.T) {
	h := server(t, nil, options{}).Handler()
	for _, path := range []string{"/de/", "/en/", "/de/imprint", "/en/privacy", "/de/terms", "/de/nope", "/en/nope"} {
		body := visit(t, h, path, nil).Body.String()
		if strings.Contains(body, operatorPlaceholder) {
			t.Errorf("GET %s still holds the placeholder", path)
		}
		var got operator.Operator
		if err := json.Unmarshal([]byte(metaContent(t, body)), &got); err != nil {
			t.Fatalf("GET %s: operator JSON: %v", path, err)
		}
		if got.Name != operatortest.Env()["OPERATOR_NAME"] || got.Email != operatortest.Email {
			t.Errorf("GET %s: operator name or email differs from the fixture", path)
		}
	}
}

// TestInjectedOperatorIsEscapedForTheAttribute proves a value with markup
// characters stays inside its attribute: the page is well formed and the
// value reads back as it was given.
func TestInjectedOperatorIsEscapedForTheAttribute(t *testing.T) {
	hostile := fixtureOperator(t)
	hostile.Name = `A<b>"B" & 'C'</b>`
	hostile.Street = `"><script>alert(1)</script>`
	page := `<head><meta name="operator" content="` + operatorPlaceholder + `"></head>`
	served, err := injectOperator(hostile, fstest.MapFS{
		"de/index.html": {Data: []byte(page)},
		"en/index.html": {Data: []byte(page)},
	})
	if err != nil {
		t.Fatalf("injectOperator() error = %v", err)
	}
	raw, err := fs.ReadFile(served, "de/index.html")
	if err != nil {
		t.Fatal(err)
	}
	injected := string(raw)
	for _, bad := range []string{"<b>", "<script>", `"B"`, "</b>"} {
		if strings.Contains(injected, bad) {
			t.Errorf("the page carries %q unescaped: %s", bad, injected)
		}
	}
	var got operator.Operator
	if err := json.Unmarshal([]byte(metaContent(t, injected)), &got); err != nil {
		t.Fatalf("operator JSON: %v", err)
	}
	if got != hostile {
		t.Errorf("the operator read back differs from the one injected")
	}
}

// TestInjectOperatorRefusesAnUnusableBuildOrOperator is the refusal to
// start at the injection: an invalid operator, a page without the
// placeholder and a build without a page each end in an error, and no error
// quotes a value.
func TestInjectOperatorRefusesAnUnusableBuildOrOperator(t *testing.T) {
	good := fixtureOperator(t)
	withPlaceholder := func() fstest.MapFS {
		return fstest.MapFS{
			"de/index.html": {Data: []byte(`<meta name="operator" content="` + operatorPlaceholder + `">`)},
		}
	}

	t.Run("zero operator", func(t *testing.T) {
		_, err := injectOperator(operator.Operator{}, withPlaceholder())
		if !errors.Is(err, operator.ErrRequired) {
			t.Fatalf("injectOperator() error = %v, want operator.ErrRequired", err)
		}
	})
	t.Run("placeholder text", func(t *testing.T) {
		bad := good
		bad.City = "[City]"
		_, err := injectOperator(bad, withPlaceholder())
		if !errors.Is(err, operator.ErrPlaceholder) {
			t.Fatalf("injectOperator() error = %v, want operator.ErrPlaceholder", err)
		}
		if strings.Contains(err.Error(), "[City]") {
			t.Errorf("the error quotes the value: %v", err)
		}
	})
	t.Run("page without the placeholder", func(t *testing.T) {
		b := withPlaceholder()
		b["en/index.html"] = &fstest.MapFile{Data: []byte(`<head></head>`)}
		_, err := injectOperator(good, b)
		if err == nil || !strings.Contains(err.Error(), "en/index.html does not carry the placeholder") {
			t.Fatalf("injectOperator() error = %v, want the page named", err)
		}
	})
	t.Run("build without a page", func(t *testing.T) {
		_, err := injectOperator(good, fstest.MapFS{"index.html": {Data: []byte("x")}})
		if err == nil || !strings.Contains(err.Error(), "no prerendered page") {
			t.Fatalf("injectOperator() error = %v, want a build without pages refused", err)
		}
	})
}

// TestNewServerRefusesWithoutAnOperator proves the server is not built from
// a build whose pages lack the placeholder, and that the process
// configuration refuses a missing or placeholder operator before that.
func TestNewServerRefusesWithoutAnOperator(t *testing.T) {
	cfg := loadConfig(t, nil)
	bare := fstest.MapFS{"de/index.html": {Data: []byte("<head></head>")}}
	if _, err := newServer(cfg, bare, slog.New(slog.DiscardHandler), options{}); err == nil {
		t.Fatal("newServer() accepted a build without the operator placeholder")
	}

	for _, tc := range []struct {
		name  string
		unset string
		value string
		want  error
	}{
		{"missing email", "OPERATOR_EMAIL", "", operator.ErrRequired},
		{"missing name", "OPERATOR_NAME", "", operator.ErrRequired},
		{"placeholder street", "OPERATOR_STREET", "TODO", operator.ErrPlaceholder},
	} {
		t.Run(tc.name, func(t *testing.T) {
			values := operatortest.Env()
			values[tc.unset] = tc.value
			_, err := frontendconfig.Load(func(k string) string { return values[k] })
			if !errors.Is(err, tc.want) {
				t.Fatalf("frontendconfig.Load() error = %v, want %v", err, tc.want)
			}
		})
	}
}

// TestRateLimitPageEscapesTheOperatorAddress proves the address in the
// rate limit page is HTML escaped like any configured value.
func TestRateLimitPageEscapesTheOperatorAddress(t *testing.T) {
	h := server(t, map[string]string{
		"OPERATOR_EMAIL":   `a&b"<x>@example.test`,
		"RATE_LIMIT_BURST": "1",
		"RATE_LIMIT_PER":   "1m",
	}, options{}).Handler()
	visit(t, h, "/en/", nil)
	body := visit(t, h, "/en/", nil).Body.String()
	if strings.Contains(body, "<x>") || strings.Contains(body, `b"<`) {
		t.Errorf("the rate limit page carries the address unescaped: %s", body)
	}
	if !strings.Contains(body, "a&amp;b&#34;&lt;x&gt;@example.test") {
		t.Errorf("the rate limit page lacks the escaped address: %s", body)
	}
}
