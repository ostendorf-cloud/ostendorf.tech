package main

import (
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"github.com/ostendorf-cloud/govue/operator"
)

// operatorPlaceholder is the token every prerendered page carries as the
// content of its operator meta tag. It is the same string as
// OPERATOR_PLACEHOLDER in web/src/lib/operator.ts, which web/scripts/
// prerender.ts writes into the head. build_test.go proves every page has it.
const operatorPlaceholder = "__OSTENDORF_TECH_OPERATOR__"

// injectOperator returns build with the operator written in place of the
// placeholder in every prerendered page, the 404 pages included. The
// operator reaches the pages only through govue's operator.Inject, which
// escapes it for a double quoted attribute and refuses an invalid operator
// and a page without the placeholder. No other file carries the operator,
// and no value is logged.
func injectOperator(o operator.Operator, build fs.FS) (fs.FS, error) {
	pages, err := htmlPages(build)
	if err != nil {
		return nil, fmt.Errorf("frontend: operator: %w", err)
	}
	served, err := o.Inject(build, operatorPlaceholder, pages...)
	if err != nil {
		return nil, fmt.Errorf("frontend: %w", err)
	}
	return served, nil
}

// htmlPages lists every HTML file under the language directories, the
// prerendered pages govue serves. An empty list is an error: a build with no
// page would serve no imprint.
func htmlPages(build fs.FS) ([]string, error) {
	var pages []string
	for _, code := range languages {
		err := fs.WalkDir(build, code, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() && strings.HasSuffix(p, ".html") {
				pages = append(pages, p)
			}
			return nil
		})
		// A language directory the build lacks has no page to list. The
		// empty result below refuses a build without any.
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("list the pages of %s: %w", code, err)
		}
	}
	if len(pages) == 0 {
		return nil, errors.New("the build has no prerendered page")
	}
	return pages, nil
}
