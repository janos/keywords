# **Go Keyword Matcher**

[![GoDoc](https://godoc.org/resenje.org/keywords?status.svg)](https://godoc.org/resenje.org/keywords)
[![Go](https://github.com/janos/keywords/workflows/Go/badge.svg)](https://github.com/janos/keywords/actions?query=workflow%3AGo)
[![Go Report Card](https://goreportcard.com/badge/resenje.org/keywords)](https://goreportcard.com/report/resenje.org/keywords)
[![NewReleases](https://newreleases.io/badge.svg)](https://newreleases.io/github/janos/keywords)

The keywords package provides an efficient and flexible solution for identifying and highlighting keywords and phrases within text. Built on the **Aho-Corasick algorithm**, it offers fast multi-pattern matching, Unicode support, and intelligent handling of overlaps and whole-word boundaries.

This library is ideal for applications requiring:

* Dynamic keyword highlighting in search results or content.
* Extraction of specific entities or terms from unstructured text.
* Text processing where performance with a large number of keywords is critical.

## **Features**

* **Unicode Support**: Handles multi-byte characters and various scripts (e.g., Cyrillic, Latin with diacritics) correctly.
* **Case-Insensitive Matching**: Keywords are matched without regard to case, while preserving the original casing of the matched text in the output.
* **Whole-Word Matching**: Ensures that only complete words or phrases are matched, avoiding highlighting substrings within other words (e.g., "test" won't highlight "testing").
* **Longest Match Priority**: Automatically resolves overlapping keyword matches by prioritizing the longest possible match.
* **HTML Tagging**: Easily wrap matched keywords with specified HTML tags and custom attributes for styling.
* **Keyword Extraction**: Beyond highlighting, the library can also extract a slice of the actual matched keyword strings.

## **Installation**

To install the keywords package, use go get:

```sh
go get resenje.org/keywords
```

## **Usage**

The library provides two primary functions: `NewMatcher` to preprocess your keywords, and `Highlight` or `Extract` to apply the matching logic to your text.

### **1. Building the Keyword Matcher**

First, create a Matcher by providing a slice of strings. This step constructs the Aho-Corasick Trie. It's recommended to build the matcher once and reuse it for multiple text inputs for optimal performance.


```go
package main

import (
    "fmt"

    "resenje.org/keywords"
)

func main() {
    // Define your keywords and phrases
    keywordsList := []string{
        "Aho-Corasick",
        "algorithm",
        "Go language",
        "efficiency",
        "text processing",
        "performance",
        "unicode",
    }

    // Build the matcher once
    matcher := keywords.NewMatcher(keywordsList)

    // You can now reuse 'matcher' for multiple highlighting/extraction operations
    fmt.Printf("Matcher ready with %d unique keywords (approx).\\n", len(keywordsList))
}
```

### **2. Highlighting Keywords in Text**

Use the Highlight function to wrap matched keywords in HTML tags. You can specify the tag name and an optional map of attributes.

```go
package main

import (
    "fmt"

    "resenje.org/keywords"
)

func main() {
    keywordsList := []string{"Go language", "efficient", "text processing"}
    matcher := keywords.NewMatcher(keywordsList)

    text := "This is a demonstration of Go language for efficient text processing."

    // Highlight with a <strong> tag
    highlightedText := keywords.Highlight(text, matcher, "strong", nil)
    fmt.Println("Basic highlighting:", highlightedText)
    // Output: Basic highlighting: This is a demonstration of <strong>Go language</strong> for <strong>efficient</strong> <strong>text processing</strong>.

    // Highlight with a <span> tag and custom CSS class
    attributes := map[string]string{"class": "highlighted-term", "data-category": "tech"}
    highlightedTextWithAttrs := keywords.Highlight(text, matcher, "span", attributes)
    fmt.Println("With attributes:", highlightedTextWithAttrs)
    // Output: With attributes: This is a demonstration of <span class="highlighted-term" data-category="tech">Go language</span> for <span class="highlighted-term" data-category="tech">efficient</span> <span class="highlighted-term" data-category="tech">text processing</span>.

    // Example with Unicode (Cyrillic)
    cyrillicText := "Београд је главни град Србије. Ово је ефикасно решење."
    cyrillicKeywords := []string{"београд", "ефикасно решење"}
    cyrillicMatcher := keywords.NewMatcher(cyrillicKeywords)
    cyrillicHighlighted := keywords.Highlight(cyrillicText, cyrillicMatcher, "mark", map[string]string{"lang": "sr-Cyrl"})
    fmt.Println("Cyrillic highlighting:", cyrillicHighlighted)
    // Output: Cyrillic highlighting: <mark lang="sr-Cyrl">Београд</mark> је главни град Србије. Ово је <mark lang="sr-Cyrl">ефикасно решење</mark>.
}
```

### **3. Extracting Keywords from Text**

The Extract function returns a slice of strings representing the matched keywords, preserving their original casing as found in the input text.

```go
package main

import (
    "fmt"

    "resenje.org/keywords"
)

func main() {
    keywordsList := []string{"programming", "Go", "algorithm", "data structure"}
    matcher := keywords.NewMatcher(keywordsList)

    text := "Go programming is fun! Learning algorithms and data structures is key."

    extracted := keywords.Extract(text, matcher)
    fmt.Println("Extracted keywords:", extracted)
    // Output: Extracted keywords: [Go programming algorithms data structures]

    // Example with overlapping keywords (longest match prioritized)
    overlapText := "The key to success is a keyword."
    overlapKeywords := []string{"key", "keyword"}
    overlapMatcher := keywords.NewMatcher(overlapKeywords)
    overlapExtracted := keywords.Extract(overlapText, overlapMatcher)
    fmt.Println("Overlap extraction:", overlapExtracted)
    // Output: Overlap extraction: [key keyword]
}
```

## **How it Works (Aho-Corasick Algorithm)**

The core of this library is the **Aho-Corasick algorithm**, which is highly optimized for finding all occurrences of a *finite set of patterns* (your keywords) within an *input text*.

It operates in two main phases:

1. **Trie Construction and Failure Links**:
   * All keywords are inserted into a **Trie** (prefix tree).
   * **Failure links** are then computed for each node in the Trie. A failure link for a node points to the longest proper suffix of the string ending at that node which is also a prefix of some keyword. These links are crucial for efficient backtracking during the search.
2. **Pattern Matching (Search)**:
   * The input text is processed character by character.
   * As the algorithm traverses the Trie, if a character does not lead to a valid transition, it follows the failure links until a transition is found or the root is reached.
   * When a node is reached that signifies the end of a keyword (or a node reachable via a failure link signifies a keyword), a match is registered.
   * This approach avoids redundant comparisons, leading to its impressive performance characteristics.

For whole-word matching, an additional post-processing step ensures that detected matches are not merely substrings of larger words. Overlapping matches are resolved by always selecting the longest possible match at any given position.

## **Benchmarks**

Performance is a key consideration for text processing. The keywords package includes comprehensive benchmarks to ensure its efficiency under various conditions, including different text lengths, keyword counts, and Unicode content.

To run benchmarks:

```sh
go test -bench=. -benchmem -cpuprofile cpu.prof -memprofile mem.prof
```

This will run all benchmarks and generate CPU and memory profiles for detailed analysis.

## **AI Implementation**

The initial implementation of this keyword matcher library was developed by **Google Gemini 2.5**. This generative AI model assisted in crafting the core Aho-Corasick algorithm, along with the Highlight and Extract functions, and their associated test cases and benchmarks. The code was then further reviewed and refined for open-source readiness.

The decision to open-source this code stems from its general usability, even though most of the code was not initially written by me.

## **Contributing**

Contributions are welcome! Please feel free to open an issue or submit a pull request if you have suggestions for improvements, new features, or bug fixes.

## **License**

This project is licensed under the MIT License. See the [LICENSE](https://www.google.com/search?q=LICENSE) file for details.

## **Contact**

For questions or feedback, please open an issue on the GitHub repository.
