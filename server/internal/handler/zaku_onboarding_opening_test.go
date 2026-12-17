package handler

import (
	"strings"
	"testing"
)

// Every language the endpoint accepts must have an opening. A missing entry
// would render the empty string, and the member's first ever message from Zaku
// would be a blank bubble under three starter cards.
func TestZakuOnboardingOpeningCoversEveryAcceptedLanguage(t *testing.T) {
	for language := range zakuOnboardingLanguages {
		opening := buildZakuOnboardingOpening(language, "Zaku", "Venus")
		if strings.TrimSpace(opening) == "" {
			t.Fatalf("language %q has no opening", language)
		}
		if strings.Contains(opening, "%!") {
			t.Fatalf("language %q has a broken format verb: %s", language, opening)
		}
		if !strings.Contains(opening, "Venus") {
			t.Errorf("language %q dropped the workspace name: %s", language, opening)
		}
		if !strings.Contains(opening, "Zaku") {
			t.Errorf("language %q dropped the agent name: %s", language, opening)
		}
		if !strings.Contains(opening, "Zopn") {
			t.Errorf("language %q never names the product: %s", language, opening)
		}
	}
}

// Owners may rename Zaku, so the opening reads the agent's current display
// name. Hardcoding "Zaku" would have a renamed agent introduce itself under a
// name the member never chose.
func TestZakuOnboardingOpeningUsesTheCurrentDisplayName(t *testing.T) {
	opening := buildZakuOnboardingOpening("en", "Ada", "Venus")
	if !strings.Contains(opening, "I'm Ada,") {
		t.Fatalf("opening does not introduce the renamed agent:\n%s", opening)
	}
	if strings.Contains(opening, "Zaku") {
		t.Fatalf("opening still says Zaku after a rename:\n%s", opening)
	}
}

// A blank name is not a state the product should render around: fall back to
// the default rather than emit "I'm , your Chief of Staff".
func TestZakuOnboardingOpeningFallsBackToTheDefaultName(t *testing.T) {
	opening := buildZakuOnboardingOpening("en", "   ", "Venus")
	if !strings.Contains(opening, "I'm Zaku,") {
		t.Fatalf("blank name did not fall back to the product default:\n%s", opening)
	}
}

// Workspace names are member-typed and chat renders assistant content as
// markdown, so an unescaped name reformats Zaku's first sentence.
func TestZakuOnboardingOpeningEscapesMemberTypedNames(t *testing.T) {
	opening := buildZakuOnboardingOpening("en", "Zaku", "**Ops** `prod`")

	if strings.Contains(opening, "**Ops**") {
		t.Errorf("emphasis in the workspace name survived unescaped:\n%s", opening)
	}
	if strings.Contains(opening, "`prod`") {
		t.Errorf("a code span in the workspace name survived unescaped:\n%s", opening)
	}
	for _, want := range []string{`\*\*Ops\*\*`, "\\`prod\\`"} {
		if !strings.Contains(opening, want) {
			t.Errorf("expected %q in the escaped opening:\n%s", want, opening)
		}
	}
}

// The escaper must not double-escape its own output: a name containing a
// literal backslash stays one backslash to the reader.
func TestEscapeMarkdownInlineHandlesBackslashesFirst(t *testing.T) {
	if got := escapeMarkdownInline(`a\*b`); got != `a\\\*b` {
		t.Fatalf("escapeMarkdownInline(`a\\*b`) = %q, want %q", got, `a\\\*b`)
	}
}
