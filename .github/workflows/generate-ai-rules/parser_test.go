package main

import "testing"

func TestStripImages(t *testing.T) {
	runTransformTests(t, stripImages, []transformTest{
		{
			name:     "standalone image line removed",
			input:    "before\n![](.assets/flow.png)\nafter",
			expected: "before\n\nafter",
		},
		{
			name:     "image with alt text removed",
			input:    "![Architecture](.assets/arch.png)",
			expected: "",
		},
		unchanged("external image preserved", "![logo](https://example.com/logo.png)"),
		{
			name:     "table row with only images becomes empty and is removed",
			input:    "| header1 | header2 |\n|:---:|:---:|\n| ![](.assets/a.png) | ![](.assets/b.png) |",
			expected: "| header1 | header2 |\n|:---:|:---:|",
		},
		unchanged("text without images unchanged", "This is a regular paragraph."),
		{
			name:     "mixed line keeps text removes image",
			input:    "See this diagram: ![diagram](.assets/d.png) for details",
			expected: "See this diagram:  for details",
		},
	})
}

func TestStripReferences(t *testing.T) {
	runTransformTests(t, stripReferences, []transformTest{
		{
			name:     "removes references section at end",
			input:    "# Title\n\nContent here.\n\n## References\n\n- [Link](https://example.com)\n- [Other](https://other.com)\n",
			expected: "# Title\n\nContent here.\n",
		},
		unchanged("no references section unchanged", "# Title\n\nContent only.\n"),
		{
			name:     "references with extra whitespace",
			input:    "Content.\n\n## References\n\n- link\n",
			expected: "Content.\n",
		},
	})
}

func TestStripFootnotes(t *testing.T) {
	runTransformTests(t, stripFootnotes, []transformTest{
		{
			name:     "inline footnote references removed",
			input:    "Clean Architecture[^1] is important[^2].",
			expected: "Clean Architecture is important.",
		},
		{
			name:     "footnote definition lines removed",
			input:    "Text here.\n\n[^1]: Some reference link\n[^2]: Another reference\n",
			expected: "Text here.\n\n\n\n",
		},
		unchanged("no footnotes unchanged", "Regular text without footnotes."),
	})
}

func TestTransformLinks(t *testing.T) {
	runTransformTests(t, transformLinks, []transformTest{
		{
			name:     "internal link converted to text",
			input:    "See the [Backend Design](Life-Cycle/Architecture/Backend-Design.md) section.",
			expected: "See the Backend Design section.",
		},
		{
			name:     "relative parent link converted",
			input:    "Refer to [Code Style](../Code-Style.md) guide.",
			expected: "Refer to Code Style guide.",
		},
		unchanged("external link unchanged", "See [Effective Go](https://go.dev/doc/effective_go) for details."),
		unchanged("external .md link unchanged", "See [Docs](https://example.com/page.md) here."),
		{
			name:     "multiple internal links",
			input:    "See [A](a.md) and [B](b.md) here.",
			expected: "See A and B here.",
		},
		{
			name:     "link with parentheses in filename",
			input:    "See [PEP 8](Code-Style/Python/Styling-and-Formatting-(PEP-8).md).",
			expected: "See PEP 8.",
		},
	})
}

func TestStripSubPageLinks(t *testing.T) {
	runTransformTests(t, stripSubPageLinks, []transformTest{
		{
			name:     "bullet list of internal links removed",
			input:    "Overview:\n\n- [Conventions](GoLang/GoLang-Conventions.md)\n- [Testing](GoLang/GoLang-Testing.md)\n\nNext section.",
			expected: "Overview:\n\n\n\n\nNext section.",
		},
		{
			name:     "bullet with trailing description removed",
			input:    "- [Backend Design](Architecture/Backend-Design.md) -- Layers and actors\n",
			expected: "\n",
		},
		unchanged("external link bullet preserved", "- [Google](https://google.com)\n"),
		unchanged("inline link not affected", "See the [Backend Design](Architecture/Backend-Design.md) section.\n"),
	})
}

func TestCollapseWhitespace(t *testing.T) {
	runTransformTests(t, collapseWhitespace, []transformTest{
		{
			name:     "multiple blank lines collapsed to single blank line",
			input:    "line1\n\n\n\n\nline2",
			expected: "line1\n\nline2\n",
		},
		{
			name:     "three newlines collapsed to two",
			input:    "line1\n\n\nline2",
			expected: "line1\n\nline2\n",
		},
		{
			name:     "trailing whitespace trimmed",
			input:    "content\n\n\n",
			expected: "content\n",
		},
	})
}

func TestMergeContents(t *testing.T) {
	tests := []struct {
		name     string
		input    []string
		expected string
	}{
		{
			name:     "two contents merged with separator",
			input:    []string{"# Part 1\n\nContent A.\n", "# Part 2\n\nContent B.\n"},
			expected: "# Part 1\n\nContent A.\n\n---\n\n# Part 2\n\nContent B.\n",
		},
		{
			name:     "empty contents skipped",
			input:    []string{"Content A.\n", "", "  \n", "Content B.\n"},
			expected: "Content A.\n\n---\n\nContent B.\n",
		},
		{
			name:     "single content no separator",
			input:    []string{"# Only Part\n\nContent.\n"},
			expected: "# Only Part\n\nContent.\n",
		},
		{
			name:     "all empty returns empty",
			input:    []string{"", "  "},
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			input := tt.input

			// when
			result := mergeContents(input)

			// then
			if result != tt.expected {
				t.Errorf("mergeContents()\n  got:  %q\n  want: %q", result, tt.expected)
			}
		})
	}
}

func TestTransformContent(t *testing.T) {
	runTransformTests(t, transformContent, []transformTest{
		{
			name: "full pipeline on realistic content",
			input: `# Go

> **TL;DR:** Use Dig for DI, golangci-lint for linting.

## Overview

See sub-pages for specific topics:

- [Conventions](GoLang/GoLang-Conventions.md)
- [Testing](GoLang/GoLang-Testing.md)

## Go Proverbs

The [Go Proverbs](https://go-proverbs.github.io/) capture the design philosophy.

![](.assets/proverbs.png)

Clean Architecture[^1] is key.

[^1]: Reference link

## References

- [Effective Go](https://go.dev/doc/effective_go)
`,
			expected: `# Go

> **TL;DR:** Use Dig for DI, golangci-lint for linting.

## Overview

See sub-pages for specific topics:

## Go Proverbs

The [Go Proverbs](https://go-proverbs.github.io/) capture the design philosophy.

Clean Architecture is key.
`,
		},
	})
}

// transformTest is a piece of Markdown and what a transformation must make of it.
type transformTest struct {
	name     string
	input    string
	expected string
}

// unchanged is the test of content that a transformation must leave as it is.
func unchanged(name, content string) transformTest {
	return transformTest{name: name, input: content, expected: content}
}

// runTransformTests checks what transform makes of the input of every test.
// Both t.Helper calls are needed for a failure to point at the calling test.
func runTransformTests(t *testing.T, transform func(string) string, tests []transformTest) {
	t.Helper()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Helper()
			// given
			input := tt.input

			// when
			result := transform(input)

			// then
			if result != tt.expected {
				t.Errorf("unexpected content\n  got:  %q\n  want: %q", result, tt.expected)
			}
		})
	}
}
