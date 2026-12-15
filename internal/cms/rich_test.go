package cms

import "testing"

func TestRichParagraphs(t *testing.T) {
	ok := coerceRichParagraphs([]any{"Hello **bold** [site](https://example.com) and [mail](mailto:a@b.co)", "  ", "- item\x00"})
	if ok.problem != "" || len(ok.value.([]string)) != 2 {
		t.Fatalf("good input rejected: %+v", ok)
	}
	for _, bad := range []string{"[x](javascript:alert(1))", "[x](//evil.test)", "[x](data:text/html,hi)"} {
		if r := coerceRichParagraphs([]any{bad}); r.problem == "" {
			t.Errorf("%q accepted", bad)
		}
	}
	if r := coerceRichParagraphs("nope"); r.problem == "" {
		t.Error("non-list accepted")
	}
}
