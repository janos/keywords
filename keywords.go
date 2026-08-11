// Copyright (c) 2025, Janoš Guljaš <janos@resenje.org>
// All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package keywords provides utilities for efficiently finding and highlighting
// keywords and phrases within text, supporting Unicode and case-insensitivity.
// It leverages the Aho-Corasick algorithm for optimized multiple pattern matching.
package keywords

import (
	"fmt"
	"sort"
	"strings"
	"unicode"
)

// Matcher holds the preprocessed Aho-Corasick data structure.
type Matcher struct {
	root *acNode
}

// NewMatcher preprocesses a list of keywords into an Aho-Corasick Trie for
// efficient searching.
//
// An empty keyword in the input slice is ignored. Keyword matching is
// case-insensitive.
//
// NewMatcher returns a Matcher struct containing the initialized Aho-Corasick
// Trie. The internal root will be nil if no valid keywords were provided.
func NewMatcher(keywords []string) Matcher {
	root := new(acNode)
	hasKeywords := false

	// Build basic Trie.
	for _, kw := range keywords {
		if kw == "" {
			continue
		}
		lowerKwRunes := []rune(strings.ToLower(kw))
		if len(lowerKwRunes) > 0 {
			node := root
			for _, r := range lowerKwRunes {
				child := node.getChild(r)
				if child == nil {
					child = new(acNode)
					node.addChild(r, child)
				}
				node = child
			}
			node.matches = append(node.matches, len(lowerKwRunes))
			hasKeywords = true
		}
	}

	// If no valid keywords were added, return a Matcher with a nil root.
	if !hasKeywords {
		return Matcher{root: nil}
	}

	// Build Failure Links using BFS.
	var queue []*acNode
	root.fail = root // Root's failure link points to itself.

	// Start BFS with root's direct children.
	for i := range root.children {
		child := root.children[i].child
		child.fail = root
		child.matches = mergeMatches(child.matches, root.fail.matches)
		queue = append(queue, child)
	}

	for len(queue) > 0 {
		currentNode := queue[0]
		queue = queue[1:]

		for i := range currentNode.children {
			r := currentNode.children[i].r
			nextNode := currentNode.children[i].child

			failureNode := currentNode.fail
			for failureNode != root && failureNode.getChild(r) == nil {
				failureNode = failureNode.fail
			}

			if target := failureNode.getChild(r); target != nil {
				nextNode.fail = target
			} else {
				nextNode.fail = root
			}

			if len(nextNode.fail.matches) > 0 {
				nextNode.matches = mergeMatches(nextNode.matches, nextNode.fail.matches)
			}
			queue = append(queue, nextNode)
		}
	}

	return Matcher{root: root}
}

// Highlight finds occurrences of whole keywords in text (case-insensitive)
// using a pre-built Matcher. It wraps matches with the specified HTML tag,
// preserving original case, and includes any provided attributes.
//
// The tag must not be an empty string. If attributes is nil, no attributes
// are added to the tag.
//
// Highlight returns a new string with whole keywords highlighted, or the
// original string if inputs are invalid or no matches are found.
func Highlight(text string, matcher Matcher, tag string, attributes map[string]string) string {
	// Input validation and edge cases.
	if tag == "" || text == "" || matcher.root == nil {
		return text
	}

	runes := []rune(text)
	textLen := len(runes)

	// Aho-Corasick search phase: find all keyword matches and their intervals.
	type matchInterval struct {
		start  int
		end    int
		length int // Store length for boundary check reference.
	}
	foundMatches := []matchInterval{}

	currentNode := matcher.root
	for i, r := range runes {
		rLower := toLowerFast(r)

		for currentNode != matcher.root && currentNode.getChild(rLower) == nil {
			currentNode = currentNode.fail
		}
		if nextNode := currentNode.getChild(rLower); nextNode != nil {
			currentNode = nextNode
		}

		// Check for all matches ending at this position (i).
		if len(currentNode.matches) > 0 {
			for _, matchLen := range currentNode.matches {
				if matchLen <= 0 {
					continue
				} // Ensure length is positive.
				startIndex := i - matchLen + 1
				if startIndex < 0 {
					continue
				} // Basic sanity check.

				foundMatches = append(foundMatches, matchInterval{
					start:  startIndex,
					end:    i + 1,
					length: matchLen,
				})
			}
		}
	}

	// Process matches for highlighting: select the longest, non-overlapping,
	// whole-word matches.
	highlightLen := make([]int, textLen) // Stores length of highlight starting at index i.

	for _, match := range foundMatches {
		start := match.start
		end := match.end
		length := match.length

		// Bounds check for safety before accessing runes.
		if start < 0 || end > textLen || start >= end {
			continue
		}

		// Check boundaries only once per potential match interval.
		precededByLetter := start > 0 && unicode.IsLetter(runes[start-1])
		followedByLetter := end < textLen && unicode.IsLetter(runes[end])

		// If it's a valid whole word.
		if !precededByLetter && !followedByLetter {
			// Check if this match is longer than any existing match marked to
			// start at the same position.
			if length > highlightLen[start] {
				// Mark the length at the start position. Longer matches found
				// later for the same start position will overwrite shorter ones.
				highlightLen[start] = length
			}
		}
	}

	// Refined Overlap Handling: Iterate through highlightLen. If
	// highlightLen[i] = L > 0, then clear any highlightLen[k] where
	// i < k < i+L. This ensures non-overlapping highlights.
	for i := range textLen {
		if l := highlightLen[i]; l > 1 { // Length > 1 needed to clear subsequent indices.
			limit := min(i+l, textLen) // Ensure we don't go past the end.
			for k := i + 1; k < limit; k++ {
				highlightLen[k] = 0 // Clear markers within the chosen highlight span.
			}
		}
	}

	// Build result string.
	var builder strings.Builder
	// Estimate buffer size, factoring in potential attribute lengths.
	attrsLenEstimate := 0
	for k, v := range attributes {
		attrsLenEstimate += len(k) + len(v) + 4 // Estimate space, key, quotes, equals.
	}
	builder.Grow(len(text) + len(foundMatches)*(len(tag)*2+5+attrsLenEstimate))

	// Build HTML tags.
	var attrsBuilder strings.Builder
	if len(attributes) > 0 {
		// Sort keys for deterministic attribute order (good practice).
		keys := make([]string, 0, len(attributes))
		for k := range attributes {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			// Use %q verb to safely quote attribute values.
			attrsBuilder.WriteString(fmt.Sprintf(" %s=%q", k, attributes[k]))
		}
	}
	attrsString := attrsBuilder.String() // E.g., ` class="foo" data-id="123"`.

	openingTag := fmt.Sprintf("<%s%s>", tag, attrsString)
	closingTag := fmt.Sprintf("</%s>", tag)

	// Iterate and construct output.
	i := 0
	for i < textLen {
		if length := highlightLen[i]; length > 0 {
			// Start of a highlighted segment.
			builder.WriteString(openingTag)
			// Append runes directly.
			endIndex := min(i+length, textLen)
			for k := i; k < endIndex; k++ {
				builder.WriteRune(runes[k])
			}
			builder.WriteString(closingTag)
			i = endIndex // Skip past the highlighted segment.
		} else {
			// Not highlighted, append single rune.
			builder.WriteRune(runes[i])
			i++
		}
	}

	return builder.String()
}

// Extract finds and returns all whole-word keywords from the text
// using a pre-built Aho-Corasick Matcher.
//
// It returns the matched keywords with their original casing from the input
// text, resolving overlaps by selecting the longest, non-overlapping match.
//
// Extract returns a slice of strings containing the identified keywords in
// the order they appear in the text. It returns an empty slice if no keywords
// are found or inputs are invalid.
func Extract(text string, matcher Matcher) []string {
	// Input validation and edge cases.
	if text == "" || matcher.root == nil {
		return []string{} // Return empty slice for invalid input.
	}

	runes := []rune(text)
	textLen := len(runes)
	extracted := []string{} // Slice to store the extracted keywords.

	// Aho-Corasick search phase.
	type matchInterval struct {
		start  int
		end    int
		length int
	}
	foundMatches := []matchInterval{}
	currentNode := matcher.root
	for i, r := range runes {
		rLower := toLowerFast(r)

		for currentNode != matcher.root && currentNode.getChild(rLower) == nil {
			currentNode = currentNode.fail
		}
		if nextNode := currentNode.getChild(rLower); nextNode != nil {
			currentNode = nextNode
		}

		if len(currentNode.matches) > 0 {
			for _, matchLen := range currentNode.matches {
				if matchLen <= 0 {
					continue
				}
				startIndex := i - matchLen + 1
				if startIndex < 0 {
					continue
				}
				foundMatches = append(foundMatches, matchInterval{
					start:  startIndex,
					end:    i + 1,
					length: matchLen,
				})
			}
		}
	}

	// Process matches for extraction: select the dominant matches.
	highlightLen := make([]int, textLen)
	for _, match := range foundMatches {
		start := match.start
		end := match.end
		length := match.length
		if start < 0 || end > textLen || start >= end {
			continue
		}

		precededByLetter := start > 0 && unicode.IsLetter(runes[start-1])
		followedByLetter := end < textLen && unicode.IsLetter(runes[end])

		if !precededByLetter && !followedByLetter {
			if length > highlightLen[start] {
				highlightLen[start] = length
			}
		}
	}

	// Refined Overlap Handling.
	for i := range textLen {
		if l := highlightLen[i]; l > 1 {
			limit := min(i+l, textLen)
			for k := i + 1; k < limit; k++ {
				highlightLen[k] = 0
			}
		}
	}

	// Iterate and collect keywords.
	i := 0
	for i < textLen {
		if length := highlightLen[i]; length > 0 {
			// A keyword to extract.
			endIndex := min(i+length, textLen) // Safety check.
			extractedKeyword := string(runes[i:endIndex])
			extracted = append(extracted, extractedKeyword)
			i = endIndex // Skip past the extracted segment.
		} else {
			i++
		}
	}

	return extracted
}

// mergeMatches combines two match slices into a unique slice.
func mergeMatches(a, b []int) []int {
	if len(b) == 0 {
		return a
	}
	if len(a) == 0 {
		res := make([]int, len(b))
		copy(res, b)
		return res
	}
	matchSet := make(map[int]struct{}, len(a)+len(b))
	for _, m := range a {
		matchSet[m] = struct{}{}
	}
	for _, m := range b {
		matchSet[m] = struct{}{}
	}
	res := make([]int, 0, len(matchSet))
	for m := range matchSet {
		res = append(res, m)
	}
	return res
}

// toLowerFast converts ASCII and Cyrillic runes to lower-case without
// calling unicode.ToLower function or accessing heavy tables.
func toLowerFast(r rune) rune {
	if r < 128 {
		if 'A' <= r && r <= 'Z' {
			return r + ('a' - 'A')
		}
		return r
	}
	if 0x0410 <= r && r <= 0x042F { // Cyrillic А-Я -> а-я
		return r + 32
	}
	if 0x0400 <= r && r <= 0x040F { // Cyrillic Ѐ-Џ -> ѐ-џ
		return r + 80
	}
	return unicode.ToLower(r)
}

// childEntry represents a transition target for a rune.
type childEntry struct {
	r     rune
	child *acNode
}

// acNode represents a node in the Aho-Corasick Trie.
type acNode struct {
	children []childEntry // Compact linear slice for cache-friendly fast transitions.
	fail     *acNode      // Failure link.
	matches  []int        // Lengths of keywords ending at this node.
}

func (n *acNode) getChild(r rune) *acNode {
	for i := range n.children {
		if n.children[i].r == r {
			return n.children[i].child
		}
	}
	return nil
}

func (n *acNode) addChild(r rune, child *acNode) {
	for i := range n.children {
		if n.children[i].r == r {
			n.children[i].child = child
			return
		}
	}
	n.children = append(n.children, childEntry{r: r, child: child})
}
