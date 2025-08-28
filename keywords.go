// Copyright (c) 2025, Janoš Guljaš <janos@resenje.org>
// All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package keywords provides utilities for efficiently finding and highlighting
// keywords and phrases within text, supporting Unicode and case-insensitivity.
// It leverages the Aho-Corasick algorithm for optimized multiple pattern matching.
package keywords

import (
	"container/list"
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
	root := newACNode()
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
				child, exists := node.children[r]
				if !exists {
					child = newACNode()
					node.children[r] = child
				}
				node = child
			}
			// Store the length of the keyword ending at this node.
			node.keywordLen = len(lowerKwRunes)
			// Add length to matches list immediately; it will be augmented by
			// failure links later.
			node.matches = append(node.matches, node.keywordLen)
			hasKeywords = true
		}
	}

	// If no valid keywords were added, return a Matcher with a nil root.
	if !hasKeywords {
		return Matcher{root: nil}
	}

	// Build Failure Links using BFS.
	queue := list.New()
	root.fail = root // Root's failure link points to itself.
	root.isProcessed = true

	// Start BFS with root's direct children.
	for _, node := range root.children {
		node.fail = root                                          // Nodes at depth 1 fail to root.
		node.matches = append(node.matches, node.fail.matches...) // Collect matches from fail link.
		node.isProcessed = true
		queue.PushBack(node)
	}

	for queue.Len() > 0 {
		currentNode := queue.Remove(queue.Front()).(*acNode)

		// Iterate through all possible transitions (runes).
		for r, nextNode := range currentNode.children {
			if nextNode.isProcessed {
				continue
			} // Avoid reprocessing.

			failureNode := currentNode.fail
			// Find the longest proper suffix of currentNode+r that is a prefix
			// of some keyword.
			for failureNode != root && failureNode.children[r] == nil {
				failureNode = failureNode.fail
			}

			if nextNodeTarget, exists := failureNode.children[r]; exists {
				nextNode.fail = nextNodeTarget
			} else {
				// No suffix found (even from root), fail back to root.
				nextNode.fail = root
			}

			// Collect matches from the failure link node.
			// Use a map to avoid duplicate lengths if multiple paths lead to
			// the same length match.
			matchSet := make(map[int]struct{})
			// Add matches from current node first (keywords ending exactly here).
			for _, m := range nextNode.matches {
				matchSet[m] = struct{}{}
			}
			// Add matches from the node pointed to by the failure link
			// (suffixes that are keywords).
			if nextNode.fail != nil {
				for _, m := range nextNode.fail.matches {
					matchSet[m] = struct{}{}
				}
			}
			// Update matches list from the set to ensure uniqueness.
			nextNode.matches = make([]int, 0, len(matchSet))
			for m := range matchSet {
				nextNode.matches = append(nextNode.matches, m)
			}

			nextNode.isProcessed = true
			queue.PushBack(nextNode)
		}
	}

	// Return Matcher with the populated root.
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
		lowerRune := unicode.ToLower(r)

		// Follow failure links until a match for lowerRune is found or root
		// is reached.
		for currentNode != matcher.root && currentNode.children[lowerRune] == nil {
			currentNode = currentNode.fail
		}

		// If a transition exists for lowerRune, take it.
		if nextNode, exists := currentNode.children[lowerRune]; exists {
			currentNode = nextNode
		}
		// Otherwise, currentNode remains where failure links led (or root if
		// no transition from root).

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
		lowerRune := unicode.ToLower(r)
		for currentNode != matcher.root && currentNode.children[lowerRune] == nil {
			currentNode = currentNode.fail
		}
		if nextNode, exists := currentNode.children[lowerRune]; exists {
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

// acNode represents a node in the Aho-Corasick Trie.
type acNode struct {
	children    map[rune]*acNode
	fail        *acNode // Failure link.
	matches     []int   // Lengths of keywords ending at this node (or via failure links).
	isProcessed bool    // Helper flag for building failure links.
	keywordLen  int     // Length of the primary keyword ending exactly at this node (if any).
}

// newACNode creates a new Aho-Corasick Trie node.
func newACNode() *acNode {
	return &acNode{
		children:    make(map[rune]*acNode),
		fail:        nil,
		matches:     nil,
		isProcessed: false,
		keywordLen:  0,
	}
}
