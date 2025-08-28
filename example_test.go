// Copyright (c) 2025, Janoš Guljaš <janos@resenje.org>
// All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package keywords_test

import (
	"fmt"

	"resenje.org/keywords"
)

// ExampleHighlight demonstrates how to use the Highlight function
// to wrap keywords in HTML tags.
func ExampleHighlight() {
	text := "Go is a modern programming language. Learning Go is fun."
	keywordsList := []string{"go", "programming language"}
	tag := "strong"
	attributes := map[string]string{"class": "highlight"}

	matcher := keywords.NewMatcher(keywordsList)
	highlightedText := keywords.Highlight(text, matcher, tag, attributes)
	fmt.Println(highlightedText)
	// Output: <strong class="highlight">Go</strong> is a modern <strong class="highlight">programming language</strong>. Learning <strong class="highlight">Go</strong> is fun.
}

// ExampleExtract demonstrates how to use the Extract function
// to find and return keywords from a given text.
func ExampleExtract() {
	text := "The quick brown fox jumps over the lazy dog. Fox and dog are animals."
	keywordsList := []string{"fox", "dog", "quick brown"}

	matcher := keywords.NewMatcher(keywordsList)
	extracted := keywords.Extract(text, matcher)
	fmt.Println(extracted)
	// Output: [quick brown fox dog Fox dog]
}

// ExampleHighlight_caseInsensitivity demonstrates that Highlight
// is case-insensitive in matching but preserves original casing in output.
func ExampleHighlight_caseInsensitivity() {
	text := "APPLE and apple, AppLE pie."
	keywordsList := []string{"apple"}
	tag := "em"

	matcher := keywords.NewMatcher(keywordsList)
	highlightedText := keywords.Highlight(text, matcher, tag, nil)
	fmt.Println(highlightedText)
	// Output: <em>APPLE</em> and <em>apple</em>, <em>AppLE</em> pie.
}

// ExampleExtract_cyrillic demonstrates how Extract handles Cyrillic text.
func ExampleExtract_cyrillic() {
	text := "Здраво свете! Ово је тест за речи."
	keywordsList := []string{"свете", "речи"}

	matcher := keywords.NewMatcher(keywordsList)
	extracted := keywords.Extract(text, matcher)
	fmt.Println(extracted)
	// Output: [свете речи]
}

// ExampleHighlight_overlapping demonstrates how Highlight prioritizes
// the longest match when keywords overlap.
func ExampleHighlight_overlapping() {
	text := "I love keyword phrases and also just keywords."
	keywordsList := []string{"keyword", "keyword phrases"}
	tag := "mark"

	matcher := keywords.NewMatcher(keywordsList)
	highlightedText := keywords.Highlight(text, matcher, tag, nil)
	fmt.Println(highlightedText)
	// Output: I love <mark>keyword phrases</mark> and also just keywords.
}
