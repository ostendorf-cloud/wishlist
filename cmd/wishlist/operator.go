// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"io/fs"

	"github.com/ostendorf-cloud/govue/operator"

	"github.com/ostendorf-cloud/wishlist/internal/legal"
)

// operatorPlaceholder is the content of the meta tag in web/index.html. The
// build cannot know the operator, so the server writes the operator's JSON in
// place of this token when it starts.
const operatorPlaceholder = "__WISHLIST_OPERATOR__"

// operatorPages are the built files that carry the placeholder: the shell of
// the SPA and the four prerendered legal pages, which the prerender step
// writes from the same shell.
func operatorPages() []string {
	pages := []string{operator.DefaultFile}
	for _, lang := range legal.Languages {
		for _, page := range legal.Pages {
			pages = append(pages, lang+"/"+page+"/index.html")
		}
	}
	return pages
}

// withOperator returns dist with op written into every page that reads it.
// It fails when op is invalid or when a page is missing or lacks the
// placeholder, so a build that would serve an imprint without an operator
// does not start.
func withOperator(dist fs.FS, op operator.Operator) (fs.FS, error) {
	injected, err := op.Inject(dist, operatorPlaceholder, operatorPages()...)
	if err != nil {
		return nil, fmt.Errorf("inject operator: %w", err)
	}
	return injected, nil
}
