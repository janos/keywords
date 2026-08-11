// Copyright (c) 2025, Janoš Guljaš <janos@resenje.org>
// All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package keywords_test

import (
	"fmt"
	"reflect"
	"testing"

	"resenje.org/keywords"
)

// TestHighlight tests the Highlight function with various scenarios.
func TestHighlight(t *testing.T) {
	type testCase struct {
		name           string
		text           string
		keywords       []string
		tag            string
		attributes     map[string]string
		expectedOutput string
	}

	runTest := func(t *testing.T, tc testCase) {
		t.Helper()
		matcher := keywords.NewMatcher(tc.keywords)
		actualOutput := keywords.Highlight(tc.text, matcher, tc.tag, tc.attributes)
		if actualOutput != tc.expectedOutput {
			t.Errorf("Highlight() failed:\nInput Text: %q\nKeywords:   %v\nTag:        %q\nAttributes: %v\nExpected:   %q\nActual:     %q",
				tc.text, tc.keywords, tc.tag, tc.attributes, tc.expectedOutput, actualOutput)
		}
	}

	testCases := []testCase{
		{
			name:           "Basic highlighting, no attributes",
			text:           "This is a Test String with test keywords.",
			keywords:       []string{"test", "string"},
			tag:            "strong",
			attributes:     nil, // Test nil attributes map.
			expectedOutput: "This is a <strong>Test</strong> <strong>String</strong> with <strong>test</strong> keywords.",
		},
		{
			name:           "Highlighting with class attribute",
			text:           "Highlight me.",
			keywords:       []string{"highlight"},
			tag:            "span",
			attributes:     map[string]string{"class": "important"},
			expectedOutput: `<span class="important">Highlight</span> me.`,
		},
		{
			name:           "Highlighting with multiple classes in attribute",
			text:           "Highlight me too.",
			keywords:       []string{"highlight", "me"},
			tag:            "em",
			attributes:     map[string]string{"class": "class1 class2"},
			expectedOutput: `<em class="class1 class2">Highlight</em> <em class="class1 class2">me</em> too.`,
		},
		{
			name:           "Highlighting with multiple attributes",
			text:           "Data point.",
			keywords:       []string{"data point"},
			tag:            "div",
			attributes:     map[string]string{"class": "data", "data-id": "123", "title": "A data point"},
			expectedOutput: `<div class="data" data-id="123" title="A data point">Data point</div>.`,
		},
		{
			name:           "Empty attributes map",
			text:           "Highlight word.",
			keywords:       []string{"word"},
			tag:            "b",
			attributes:     map[string]string{}, // Test empty attributes map.
			expectedOutput: "Highlight <b>word</b>.",
		},

		{
			name:           "Case insensitivity and preservation",
			text:           "Keyword KEYWORD keyword",
			keywords:       []string{"keyword"},
			tag:            "b",
			attributes:     map[string]string{"class": "kw"},
			expectedOutput: `<b class="kw">Keyword</b> <b class="kw">KEYWORD</b> <b class="kw">keyword</b>`,
		},

		{
			name:           "Overlapping keywords (longest match first)",
			text:           "The key is the keyword.",
			keywords:       []string{"key", "keyword"},
			tag:            "mark",
			attributes:     nil,
			expectedOutput: "The <mark>key</mark> is the <mark>keyword</mark>.",
		},
		{
			name:           "Overlapping keywords 2 (longest match first)",
			text:           "An apple a day.",
			keywords:       []string{"a", "apple"},
			tag:            "i",
			attributes:     map[string]string{"class": "fruit"},
			expectedOutput: `An <i class="fruit">apple</i> <i class="fruit">a</i> day.`,
		},
		{
			name:           "Adjacent keywords with overlap preference",
			text:           "onetwothree",
			keywords:       []string{"one", "two", "onetwo"},
			tag:            "b",
			attributes:     nil,
			expectedOutput: "onetwothree",
		},

		{
			name:           "Cyrillic text and keywords",
			text:           "Пример текста на Кирилици са Кључним речима.",
			keywords:       []string{"кирилици", "кључним"},
			tag:            "mark",
			attributes:     map[string]string{"class": "highlight cyrillic", "lang": "sr-Cyrl"},
			expectedOutput: `Пример текста на <mark class="highlight cyrillic" lang="sr-Cyrl">Кирилици</mark> са <mark class="highlight cyrillic" lang="sr-Cyrl">Кључним</mark> речима.`,
		},
		{
			name:           "Unicode general (multi-byte chars)",
			text:           "Crème brûlée is French.",
			keywords:       []string{"crème brûlée", "french"},
			tag:            "span",
			attributes:     map[string]string{"class": "food"},
			expectedOutput: `<span class="food">Crème brûlée</span> is <span class="food">French</span>.`,
		},

		{
			name:           "Substring match (should not highlight)",
			text:           "testing the tester",
			keywords:       []string{"test"},
			tag:            "b",
			attributes:     nil,
			expectedOutput: "testing the tester",
		},
		{
			name:           "Whole word match",
			text:           "this is a test",
			keywords:       []string{"test"},
			tag:            "b",
			attributes:     nil,
			expectedOutput: "this is a <b>test</b>",
		},
		{
			name:           "Whole word match with punctuation",
			text:           "A test. Another test!",
			keywords:       []string{"test"},
			tag:            "em",
			attributes:     nil,
			expectedOutput: "A <em>test</em>. Another <em>test</em>!",
		},
		{
			name:           "Whole word match with hyphen (not letter)",
			text:           "This is test-driven.",
			keywords:       []string{"test"},
			tag:            "strong",
			attributes:     nil,
			expectedOutput: "This is <strong>test</strong>-driven.",
		},
		{
			name:           "Whole word match with underscore (not letter)",
			text:           "Use test_data.",
			keywords:       []string{"test"},
			tag:            "span",
			attributes:     nil,
			expectedOutput: "Use <span>test</span>_data.",
		},
		{
			name:           "Whole word match with apostrophe (not letter)",
			text:           "The test's results.",
			keywords:       []string{"test"},
			tag:            "mark",
			attributes:     nil,
			expectedOutput: "The <mark>test</mark>'s results.",
		},
		{
			name:           "Keyword adjacent to number (should highlight)",
			text:           "Use test1 data.",
			keywords:       []string{"test"},
			tag:            "code",
			attributes:     nil,
			expectedOutput: "Use <code>test</code>1 data.",
		},

		{
			name:           "Basic phrase match",
			text:           "Please highlight this phrase for me.",
			keywords:       []string{"this phrase"},
			tag:            "span",
			attributes:     map[string]string{"class": "phrase"},
			expectedOutput: `Please highlight <span class="phrase">this phrase</span> for me.`,
		},
		{
			name:           "Phrase match with case variation",
			text:           "Highlight This Phrase please.",
			keywords:       []string{"this phrase"},
			tag:            "mark",
			attributes:     nil,
			expectedOutput: `Highlight <mark>This Phrase</mark> please.`,
		},
		{
			name:           "Phrase match surrounded by punctuation",
			text:           "Start. this phrase! End.",
			keywords:       []string{"this phrase"},
			tag:            "b",
			attributes:     nil,
			expectedOutput: `Start. <b>this phrase</b>! End.`,
		},
		{
			name:           "Phrase containing shorter keyword (longest match)",
			text:           "We want this phrase highlighted.",
			keywords:       []string{"this phrase", "phrase"},
			tag:            "strong",
			attributes:     nil,
			expectedOutput: `We want <strong>this phrase</strong> highlighted.`,
		},
		{
			name:           "Phrase preceded by letter (no match)",
			text:           "donothighlightthis phrase",
			keywords:       []string{"this phrase"},
			tag:            "em",
			attributes:     nil,
			expectedOutput: "donothighlightthis phrase",
		},
		{
			name:           "Phrase followed by letter (no match)",
			text:           "highlight this phraseology",
			keywords:       []string{"this phrase"},
			tag:            "u",
			attributes:     nil,
			expectedOutput: "highlight this phraseology",
		},
		{
			name:           "Cyrillic phrase match",
			text:           "Ово је кључна фраза у тексту.",
			keywords:       []string{"кључна фраза"},
			tag:            "mark",
			attributes:     map[string]string{"class": "cyrillic-phrase"},
			expectedOutput: `Ово је <mark class="cyrillic-phrase">кључна фраза</mark> у тексту.`,
		},
		{
			name:           "Multiple phrase matches",
			text:           "First phrase here, and second phrase there.",
			keywords:       []string{"first phrase", "second phrase"},
			tag:            "span",
			attributes:     nil,
			expectedOutput: `<span>First phrase</span> here, and <span>second phrase</span> there.`,
		},

		{
			name:           "Empty keywords slice",
			text:           "Text with no keywords provided.",
			keywords:       []string{},
			tag:            "strong",
			attributes:     nil,
			expectedOutput: "Text with no keywords provided.",
		},
		{
			name:           "Nil keywords slice",
			text:           "Text with nil keywords.",
			keywords:       nil,
			tag:            "strong",
			attributes:     nil,
			expectedOutput: "Text with nil keywords.",
		},
		{
			name:           "Keywords slice with empty string",
			text:           "Highlight word.",
			keywords:       []string{"word", ""},
			tag:            "em",
			attributes:     nil,
			expectedOutput: "Highlight <em>word</em>.",
		},
		{
			name:           "Empty tag",
			text:           "Text with empty tag.",
			keywords:       []string{"tag"},
			tag:            "",
			attributes:     nil,
			expectedOutput: "Text with empty tag.",
		},
		{
			name:           "Empty input text",
			text:           "",
			keywords:       []string{"hello"},
			tag:            "strong",
			attributes:     nil,
			expectedOutput: "",
		},
		{
			name:           "No matches found",
			text:           "This text has no matching words.",
			keywords:       []string{"zebra", "aardvark"},
			tag:            "em",
			attributes:     map[string]string{"class": "nomatch"},
			expectedOutput: "This text has no matching words.",
		},
		{
			name:           "Keyword at start",
			text:           "Start keyword then text.",
			keywords:       []string{"start"},
			tag:            "span",
			attributes:     map[string]string{"class": "start-class"},
			expectedOutput: `<span class="start-class">Start</span> keyword then text.`,
		},
		{
			name:           "Keyword at end",
			text:           "Text then keyword End",
			keywords:       []string{"end"},
			tag:            "span",
			attributes:     map[string]string{"class": "end-class"},
			expectedOutput: `Text then keyword <span class="end-class">End</span>`,
		},
		{
			name:           "Adjacent keywords",
			text:           "OneTwo Three",
			keywords:       []string{"one", "two"},
			tag:            "strong",
			attributes:     nil,
			expectedOutput: "OneTwo Three",
		},
		{
			name:           "Keyword with hyphen",
			text:           "This is state-of-the-art.",
			keywords:       []string{"state-of-the-art"},
			tag:            "b",
			attributes:     nil,
			expectedOutput: "This is <b>state-of-the-art</b>.",
		},
		{
			name:           "Keyword with apostrophe",
			text:           "It's the keyword's turn.",
			keywords:       []string{"keyword's"},
			tag:            "i",
			attributes:     nil,
			expectedOutput: "It's the <i>keyword's</i> turn.",
		},
		{
			name:           "Keyword with underscore",
			text:           "Check the key_word.",
			keywords:       []string{"key_word"},
			tag:            "em",
			attributes:     nil,
			expectedOutput: "Check the <em>key_word</em>.",
		},
		{
			name:           "Text is only keywords",
			text:           "KEY ONE KEY TWO",
			keywords:       []string{"key", "one", "two"},
			tag:            "span",
			attributes:     nil,
			expectedOutput: "<span>KEY</span> <span>ONE</span> <span>KEY</span> <span>TWO</span>",
		},
		{
			name:           "Very short text - match",
			text:           "Go",
			keywords:       []string{"go"},
			tag:            "strong",
			attributes:     nil,
			expectedOutput: "<strong>Go</strong>",
		},
		{
			name:           "Very short text - no match",
			text:           "No",
			keywords:       []string{"go"},
			tag:            "strong",
			attributes:     nil,
			expectedOutput: "No",
		},
		{
			name:           "Prefix keyword only exists as whole word",
			text:           "Use thekeyword key.",
			keywords:       []string{"key", "keyword"}, // Only "key" exists as whole word.
			tag:            "mark",
			attributes:     nil,
			expectedOutput: "Use thekeyword <mark>key</mark>.",
		},
	}

	// Iterate through the defined test cases.
	for _, tc := range testCases {
		// Use t.Run() to create a subtest for each case.
		t.Run(tc.name, func(t *testing.T) {
			runTest(t, tc) // Use the helper to run the test.
		})
	}
}

// TestExtract tests the Extract function with various scenarios.
func TestExtract(t *testing.T) {
	type testCase struct {
		name             string
		text             string
		keywords         []string
		expectedKeywords []string
	}

	runTest := func(t *testing.T, tc testCase) {
		t.Helper()
		matcher := keywords.NewMatcher(tc.keywords)
		actualKeywords := keywords.Extract(tc.text, matcher)
		if !reflect.DeepEqual(actualKeywords, tc.expectedKeywords) {
			t.Errorf("Extract() failed for test '%s':\nInput Text: %q\nKeywords:   %v\nExpected:   %v\nActual:     %v",
				tc.name, tc.text, tc.keywords, tc.expectedKeywords, actualKeywords)
		}
	}

	testCases := []testCase{
		{
			name:             "No matches",
			text:             "Hello world.",
			keywords:         []string{"test", "go"},
			expectedKeywords: []string{},
		},
		{
			name:             "Simple single matches",
			text:             "This is a Test.",
			keywords:         []string{"test", "is"},
			expectedKeywords: []string{"is", "Test"},
		},
		{
			name:             "Case preservation",
			text:             "Keyword KEYWORD keyword",
			keywords:         []string{"keyword"},
			expectedKeywords: []string{"Keyword", "KEYWORD", "keyword"},
		},
		{
			name:             "Phrase match",
			text:             "Find this KEYWORD PHRASE.",
			keywords:         []string{"keyword phrase"},
			expectedKeywords: []string{"KEYWORD PHRASE"},
		},
		{
			name:             "Overlapping keywords - longest chosen",
			text:             "The keyword is key.",
			keywords:         []string{"key", "keyword"},
			expectedKeywords: []string{"keyword", "key"},
		},
		{
			name:             "Overlapping keywords - phrase vs word",
			text:             "Use the keyword phrases.",
			keywords:         []string{"keyword", "keyword phrases"},
			expectedKeywords: []string{"keyword phrases"},
		},
		{
			name:             "Cyrillic matches",
			text:             "Пример текста са Кључним речима и речима.",
			keywords:         []string{"кључним речима", "речима", "текста"},
			expectedKeywords: []string{"текста", "Кључним речима", "речима"},
		},
		{
			name:             "Whole word only",
			text:             "testing the test and tester",
			keywords:         []string{"test"},
			expectedKeywords: []string{"test"},
		},
		{
			name:             "Matches at start and end",
			text:             "Start middle End",
			keywords:         []string{"start", "end", "middle"},
			expectedKeywords: []string{"Start", "middle", "End"},
		},
		{
			name:             "Empty text",
			text:             "",
			keywords:         []string{"test"},
			expectedKeywords: []string{},
		},
		{
			name:             "Empty keywords",
			text:             "Some text here.",
			keywords:         []string{},
			expectedKeywords: []string{},
		},
		{
			name:             "Nil keywords",
			text:             "Some text here.",
			keywords:         nil,
			expectedKeywords: []string{},
		},
		{
			name:             "Multiple occurrences",
			text:             "Test one, test two, test three.",
			keywords:         []string{"test"},
			expectedKeywords: []string{"Test", "test", "test"},
		},
		{
			name:             "Adjacent non-overlapping phrases",
			text:             "first phrase second phrase",
			keywords:         []string{"first phrase", "second phrase"},
			expectedKeywords: []string{"first phrase", "second phrase"},
		},
		{
			name:             "Keyword with hyphen",
			text:             "This is state-of-the-art.",
			keywords:         []string{"state-of-the-art"},
			expectedKeywords: []string{"state-of-the-art"},
		},
		{
			name:             "Keyword with apostrophe",
			text:             "It's the keyword's turn.",
			keywords:         []string{"keyword's"},
			expectedKeywords: []string{"keyword's"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			runTest(t, tc)
		})
	}
}

// benchmarkResult is a package-level variable to store the result of the
// benchmark function. This prevents the compiler from optimizing away the
// function call.
var benchmarkResult string

// benchmarkResultSlice is a package-level variable for Extract benchmarks
// to prevent compiler optimization.
var benchmarkResultSlice []string

// benchmarkMatcher is a package-level variable for NewMatcher benchmarks
// to prevent compiler optimization.
var benchmarkMatcher keywords.Matcher

// BenchmarkHighlight measures the performance of the Highlight function.
func BenchmarkHighlight(b *testing.B) {
	text := `
This is a sample text document used for benchmarking the Highlight function.
It contains several keywords and keyword phrases that we intend to highlight.
For example, we want to find 'keyword phrases' and also single 'keywords'.
Some keywords like 'benchmarking' should not be highlighted if 'bench' is a keyword.
We also include Cyrillic text: Пример текста на Кирилици са Кључним речима.
And some Unicode like Crème brûlée. The goal is to simulate a realistic workload.
This text needs to be long enough to provide meaningful benchmark results for the function.
Repeating a keyword: keyword. Repeating a phrase: keyword phrases.
Testing edge case: test. Testing another: test! Final test?
`
	keywordsList := []string{
		"highlight", "keyword phrases", "keywords", "function", "benchmarking", "bench",
		"кирилици", "кључним речима", "crème brûlée", "sample text", "realistic workload",
		"test", "missing keyword", "document",
	}
	tag := "mark"
	attributes := map[string]string{
		"class":       "highlighted benchmark-term",
		"data-source": "benchmark",
	}

	// Pre-build the matcher outside the loop.
	matcher := keywords.NewMatcher(keywordsList)

	b.ReportAllocs() // Report memory allocations per operation.

	for b.Loop() {
		// Call the function under test using the pre-built matcher and attributes map.
		result := keywords.Highlight(text, matcher, tag, attributes)
		benchmarkResult = result // Prevent optimization.
	}
}

// BenchmarkHighlightShortText measures performance of Highlight with short text.
func BenchmarkHighlightShortText(b *testing.B) {
	text := "Highlight keyword phrases and keywords."
	keywordsList := []string{"highlight", "keyword phrases", "keywords"}
	tag := "strong"
	attributes := map[string]string{"class": "short"}

	matcher := keywords.NewMatcher(keywordsList)

	b.ReportAllocs()

	for b.Loop() {
		benchmarkResult = keywords.Highlight(text, matcher, tag, attributes)
	}
}

// BenchmarkHighlightManyKeywords measures performance of Highlight with many keywords.
func BenchmarkHighlightManyKeywords(b *testing.B) {
	text := `Short text, but many keywords to check. This keyword and that keyword and another keyword.`
	keywordsList := make([]string, 0, 100)
	keywordsList = append(keywordsList, "keyword", "text", "check")
	for i := range 97 {
		keywordsList = append(keywordsList, fmt.Sprintf("word%d", i))
	}
	tag := "em"
	attributes := map[string]string{"class": "many"}

	matcher := keywords.NewMatcher(keywordsList)

	b.ReportAllocs()

	for b.Loop() {
		benchmarkResult = keywords.Highlight(text, matcher, tag, attributes)
	}
}

// BenchmarkHighlightCyrillic measures performance of Highlight with Cyrillic text and keywords.
func BenchmarkHighlightCyrillic(b *testing.B) {
	text := `Београд је главни и највећи град Србије. Смештен је на ушћу Саве у Дунав, на раскршћу путева Источне и Западне Европе. Град има богату историју која сеже хиљадама година уназад, ова историја је веома важна. Данас је Београд важан културни, економски и административни центар региона. Многи научници и уметници стварали су у овом граду. Универзитет у Београду је један од најстаријих и највећих на Балкану, а образовање је темељ друштва. Посетиоци могу истражити Калемегданску тврђаву, чувену Скадарлију, Храм Светог Саве и бројне музеје широм града. Ноћни живот Београда је такође веома познат и динамичан. Клима је умерено-континентална са четири годишња доба. Развој града и његова инфраструктура су у сталном процесу модернизације, што доноси нове изазове али и прилике за даљи развој. Српски језик примарно користи ћирилично писмо, као што је овај текст написан. Важно је очувати богато културно наслеђе за будуће генерације које долазе. Наука и технологија су кључни за напредак модерног друштва. Ово је пример текста са преко сто педесет речи. Понављамо неке речи као град, Београд, историја и култура да би имали шта да тражимо као кључне речи. Историја и култура су важне теме за разумевање. Реке Дунав и Сава дефинишу географију и живот града Београда. Србија тежи европским интеграцијама и унапређењу стандарда.`
	keywordsList := []string{
		"београд", "град", "србије", "саве", "дунав", "историја", "културни",
		"центар", "универзитет", "образовање", "тврђаву", "скадарлију",
		"храм светог саве", "музеје", "живот", "клима", "развој",
		"ћирилично писмо", "наука", "технологија",
		"планина", "море", "село", "воз", "аеродром", "индустрија", "позориште",
		"фестивал", "спорт", "фудбал", "кошарка", "музика", "филм", "уметност",
		"политика", "здравство", "туризам", "екологија", "пољопривреда", "архитектура",
	}
	tag := "span"
	attributes := map[string]string{"class": "cyrillic-term", "lang": "sr-Cyrl"}

	matcher := keywords.NewMatcher(keywordsList)

	b.ReportAllocs()

	for b.Loop() {
		benchmarkResult = keywords.Highlight(text, matcher, tag, attributes)
	}
}

// BenchmarkNewMatcher measures the performance of building a Matcher.
func BenchmarkNewMatcher(b *testing.B) {
	keywordsList := []string{
		"highlight", "keyword phrases", "keywords", "function", "benchmarking", "bench",
		"crème brûlée", "sample text", "realistic workload",
		"test", "missing keyword", "document",
	}

	b.ReportAllocs()

	for b.Loop() {
		benchmarkMatcher = keywords.NewMatcher(keywordsList)
	}
}

// BenchmarkNewMatcherCyrillic measures the performance of building a Matcher with Cyrillic keywords.
func BenchmarkNewMatcherCyrillic(b *testing.B) {
	keywordsList := []string{
		"београд", "град", "србије", "саве", "дунав", "историја", "културни",
		"центар", "универзитет", "образовање", "тврђаву", "скадарлију",
		"храм светог саве", "музеје", "живот", "клима", "развој",
		"ћирилично писмо", "наука", "технологија",
		"планина", "море", "село", "воз", "аеродром", "индустрија", "позориште",
		"фестивал", "спорт", "фудбал", "кошарка", "музика", "филм", "уметност",
		"политика", "здравство", "туризам", "екологија", "пољопривреда", "архитектура",
	}

	b.ReportAllocs()

	for b.Loop() {
		benchmarkMatcher = keywords.NewMatcher(keywordsList)
	}
}

// BenchmarkExtractCyrillic measures performance of Extract with Cyrillic text and keywords.
func BenchmarkExtractCyrillic(b *testing.B) {
	text := `Београд је главни и највећи град Србије. Смештен је на ушћу Саве у Дунав, на раскршћу путева Источне и Западне Европе. Град има богату историју која сеже хиљадама година уназад, ова историја је веома важна. Данас је Београд важан културни, економски и административни центар региона. Многи научници и уметници стварали су у овом граду. Универзитет у Београду је један од најстаријих и највећих на Балкану, а образовање је темељ друштва. Посетиоци могу истражити Калемегданску тврђаву, чувену Скадарлију, Храм Светог Саве и бројне музеје широм града. Ноћни живот Београда је такође веома познат и динамичан. Клима је умерено-континентална са четири годишња доба. Развој града и његова инфраструктура су у сталном процесу модернизације, што доноси нове изазове али и прилике за даљи развој. Српски језик примарно користи ћирилично писмо, као што је овај текст написан. Важно је очувати богато културно наслеђе за будуће генерације које долазе. Наука и технологија су кључни за напредак модерног друштва. Ово је пример текста са преко сто педесет речи. Понављамо неке речи као град, Београд, историја и култура да би имали шта да тражимо као кључне речи. Историја и култура су важне теме за разумевање. Реке Дунав и Сава дефинишу географију и живот града Београда. Србија тежи европским интеграцијама и унапређењу стандарда.`
	keywordsList := []string{
		"београд", "град", "србије", "саве", "дунав", "историја", "културни",
		"центар", "универзитет", "образовање", "тврђаву", "скадарлију",
		"храм светог саве", "музеје", "живот", "клима", "развој",
		"ћирилично писмо", "наука", "технологија",
		"планина", "море", "село", "воз", "аеродром", "индустрија", "позориште",
		"фестивал", "спорт", "фудбал", "кошарка", "музика", "филм", "уметност",
		"политика", "здравство", "туризам", "екологија", "пољопривреда", "архитектура",
	}
	matcher := keywords.NewMatcher(keywordsList)

	b.ReportAllocs()

	for b.Loop() {
		benchmarkResultSlice = keywords.Extract(text, matcher)
	}
}
