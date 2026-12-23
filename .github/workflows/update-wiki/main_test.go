package main

import "testing"

const testBaseURL = "https://raw.githubusercontent.com/wiki/rios0rios0/guide"

func TestReplaceLinks(t *testing.T) {
	type linkTest struct{ name, input, expected string }

	// unchanged is the test of a line that must come out exactly as it went in
	unchanged := func(name, line string) linkTest {
		return linkTest{name: name, input: line, expected: line}
	}

	tests := []linkTest{
		{"link without directory path", "- [Home](Home.md)", "- [Home](Home)"},
		{"link without directory path (Onboarding)", "- [Onboarding](Onboarding.md)", "- [Onboarding](Onboarding)"},
		{"link with single directory", "- [PDCA](Agile-&-Culture/PDCA.md)", "- [PDCA](PDCA)"},
		{
			"link with nested directory",
			"- [Backend](Life-Cycle/Architecture/Backend-Design.md)",
			"- [Backend](Backend-Design)",
		},
		unchanged("external link unchanged", "- [Google](https://google.com)"),
		unchanged("external link with .md unchanged", "- [Docs](https://example.com/page.md)"),
		{
			"link with anchor keeps the anchor",
			"See [Ticket Reference](Life-Cycle/Git-Flow.md#ticket-reference).",
			"See [Ticket Reference](Git-Flow#ticket-reference).",
		},
		{
			"relative link with anchor keeps the anchor",
			"Use the [operations vocabulary](../../Code-Style.md#operations-vocabulary).",
			"Use the [operations vocabulary](Code-Style#operations-vocabulary).",
		},
		unchanged("external link with anchor unchanged", "- [Docs](https://example.com/page.md#section)"),
		unchanged("anchor-only link unchanged", "See [Writing Rules](#writing-rules)."),
		{
			"filename with parentheses and anchor",
			"- [PEP 8](Code-Style/Python/Styling-and-Formatting-(PEP-8).md#imports)",
			"- [PEP 8](Styling-and-Formatting-(PEP-8)#imports)",
		},
		{
			"multiple links on one line",
			"See [Home](Home.md) and [Tests](Life-Cycle/Tests.md) for details.",
			"See [Home](Home) and [Tests](Tests) for details.",
		},
		unchanged("link without .md unchanged", "- [Home](Home)"),
		{"link with special characters in path", "- [CI & CD](Life-Cycle/CI-&-CD.md)", "- [CI & CD](CI-&-CD)"},
		{
			"link with parentheses in filename",
			"- [PEP 8](Code-Style/Python/Styling-and-Formatting-(PEP-8).md)",
			"- [PEP 8](Styling-and-Formatting-(PEP-8))",
		},
		{
			"inline link within paragraph text",
			"Refer to the [Backend Design](Life-Cycle/Architecture/Backend-Design.md) section.",
			"Refer to the [Backend Design](Backend-Design) section.",
		},
		unchanged("wiki image syntax not affected", "[[https://example.com/image.png]]"),
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			input := tt.input

			// when
			result := replaceLinks(input)

			// then
			if result != tt.expected {
				t.Errorf("replaceLinks(%q)\n  got:  %q\n  want: %q", input, result, tt.expected)
			}
		})
	}
}

func TestReplaceImages(t *testing.T) {
	tests := []struct {
		name     string
		fileDir  string
		input    string
		expected string
	}{
		{
			name:     "image in root directory",
			fileDir:  ".",
			input:    "![](.assets/flow-view.png)",
			expected: "[[" + testBaseURL + "/.assets/flow-view.png]]",
		},
		{
			name:     "image in nested directory",
			fileDir:  "Life-Cycle/Architecture",
			input:    "![](.assets/requests_flow.png)",
			expected: "[[" + testBaseURL + "/Life-Cycle/Architecture/.assets/requests_flow.png]]",
		},
		{
			name:     "image with parent directory traversal",
			fileDir:  "Life-Cycle/Git-Flow",
			input:    "![](../.assets/feature-branches.svg)",
			expected: "[[" + testBaseURL + "/Life-Cycle/.assets/feature-branches.svg]]",
		},
		{
			name:     "image with alt text",
			fileDir:  "Life-Cycle",
			input:    "![Architecture](.assets/clean-architecture.png)",
			expected: "[[" + testBaseURL + "/Life-Cycle/.assets/clean-architecture.png|alt=Architecture]]",
		},
		{
			name:    "multiple images on one line (table row)",
			fileDir: "Life-Cycle",
			input:   "| ![](.assets/not-clean.png) | ![](.assets/clean.png) |",
			expected: "| [[" + testBaseURL + "/Life-Cycle/.assets/not-clean.png]]" +
				" | [[" + testBaseURL + "/Life-Cycle/.assets/clean.png]] |",
		},
		{
			name:     "external image URL unchanged",
			fileDir:  ".",
			input:    "![logo](https://example.com/logo.png)",
			expected: "![logo](https://example.com/logo.png)",
		},
		{
			name:     "no image in line unchanged",
			fileDir:  ".",
			input:    "This is a regular paragraph.",
			expected: "This is a regular paragraph.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// given
			input := tt.input

			// when
			result := replaceImages(input, tt.fileDir, testBaseURL)

			// then
			if result != tt.expected {
				t.Errorf("replaceImages(%q, %q)\n  got:  %q\n  want: %q", input, tt.fileDir, result, tt.expected)
			}
		})
	}
}
