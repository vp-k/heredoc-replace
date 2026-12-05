package diagnostic

import (
	"math/rand"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestPreviewPairKeepsDifferencesVisible(t *testing.T) {
	for _, tc := range []struct{ name, expected, actual string }{
		{"short", "value = 1", "\tvalue = 1"},
		{"trailing-space-after-80", strings.Repeat("a", 100), strings.Repeat("a", 100) + "  "},
		{"text-after-80", strings.Repeat("a", 100) + "X", strings.Repeat("a", 100) + "Y"},
		{"hangul", strings.Repeat("한", 100) + "기대", strings.Repeat("한", 100) + "실제"},
		{"emoji", strings.Repeat("😀", 100) + "X", strings.Repeat("😀", 100) + "Y"},
		{"empty-side", "", strings.Repeat("a", 200)},
		{"tab", strings.Repeat("a", 100) + "\t", strings.Repeat("a", 100) + " "},
		{"early-difference", "X" + strings.Repeat("a", 200), "Y" + strings.Repeat("a", 200)},
		{"identical-long", strings.Repeat("a", 200), strings.Repeat("a", 200)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			expected, actual := PreviewPair(tc.expected, tc.actual)
			if !utf8.ValidString(expected) || !utf8.ValidString(actual) || utf8.RuneCountInString(expected) > 80 || utf8.RuneCountInString(actual) > 80 {
				t.Fatalf("preview broke encoding or bounds: %q / %q", expected, actual)
			}
			if (tc.expected == tc.actual) != (expected == actual) {
				t.Fatalf("preview hid or introduced a difference: %q / %q", expected, actual)
			}
			if utf8.RuneCountInString(tc.expected) <= 80 && utf8.RuneCountInString(tc.actual) <= 80 && (expected != tc.expected || actual != tc.actual) {
				t.Fatalf("bounded pair was changed: %q / %q", expected, actual)
			}
			if a, b := PreviewPair(expected, actual); a != expected || b != actual {
				t.Fatalf("reprocessing cropped the previews: %q / %q", a, b)
			}
			if b, a := PreviewPair(tc.actual, tc.expected); a != expected || b != actual {
				t.Fatalf("previews have different windows: %q / %q", expected, actual)
			}
			if tc.name == "trailing-space-after-80" && (!strings.HasSuffix(actual, "a  ") || !strings.HasSuffix(expected, "a")) {
				t.Fatalf("trailing difference is missing: %q / %q", expected, actual)
			}
		})
	}
}

func TestPreviewPairPreservesInsertedRune(t *testing.T) {
	random := rand.New(rand.NewSource(81))
	alphabet := []rune("ab .\t\r한😀👩\u200d")
	for iteration := 0; iteration < 3000; iteration++ {
		text := make([]rune, random.Intn(500))
		for i := range text {
			text[i] = alphabet[random.Intn(len(alphabet))]
		}
		position := random.Intn(len(text) + 1)
		expected := string(text)
		actual := string(text[:position]) + "Z" + string(text[position:])
		a, b := PreviewPair(expected, actual)
		c, d := PreviewPair(a, b)
		if a == b || !strings.Contains(b, "Z") || strings.Contains(a, "Z") || !utf8.ValidString(a+b) || utf8.RuneCountInString(a) > 80 || utf8.RuneCountInString(b) > 80 || a != c || b != d {
			t.Fatalf("inserted rune lost at case %d: %q / %q", iteration, a, b)
		}
	}
}

func TestBoundedEscapedPreviews(t *testing.T) {
	for _, s := range []string{"\tvalue = 1", strings.Repeat("한😀\x00\"\\", 1000)} {
		quoted := Quote(s, 56)
		if len(quoted) > 56 {
			t.Fatalf("unbounded preview: %d", len(quoted))
		}
		if _, err := strconv.Unquote(quoted); err != nil {
			t.Fatalf("broken escaped preview: %q / %v", quoted, err)
		}
		for _, b := range []byte(quoted) {
			if b < 0x20 || b > 0x7e {
				t.Fatalf("non-ASCII preview: %q", quoted)
			}
		}
		clipped := Clip(s, 8)
		if !utf8.ValidString(clipped) || utf8.RuneCountInString(clipped) > 11 {
			t.Fatalf("bad rune clipping: %q", clipped)
		}
	}
}
