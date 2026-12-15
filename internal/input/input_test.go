package input

import (
	"reflect"
	"testing"
)

func strs(b [][]byte) []string {
	var o []string
	for _, x := range b {
		o = append(o, string(x))
	}
	return o
}

func TestTokenizer(t *testing.T) {
	var z Tokenizer
	got := strs(z.Feed([]byte("a\x1b[A\x1b]11;rgb:2424/2727/3a3a\x07\x1b[200~x\x7fy\x1b[201~bà")))
	want := []string{"a", "\x1b[A", "\x1b]11;rgb:2424/2727/3a3a\x07", "\x1b[200~", "x\x7fy\x1b[201~", "b", "à"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestTokenizerSplitUTF8AndPaste(t *testing.T) {
	var z Tokenizer
	a := strs(z.Feed([]byte{'a', 0xc3}))
	b := strs(z.Feed([]byte{0xa0, 'o'}))
	if !reflect.DeepEqual(a, []string{"a"}) || !reflect.DeepEqual(b, []string{"à", "o"}) {
		t.Fatalf("a=%q b=%q", a, b)
	}
	p1 := strs(z.Feed([]byte("\x1b[200~ab")))
	p2 := strs(z.Feed([]byte("c\x7f\x1b[201~z")))
	if !reflect.DeepEqual(p1, []string{"\x1b[200~", "ab"}) || !reflect.DeepEqual(p2, []string{"c\x7f\x1b[201~", "z"}) {
		t.Fatalf("p1=%q p2=%q", p1, p2)
	}
}

// OpenKey: "chao" then U+202F, 3 backspaces, "ào" -> editor must see "chào".
func TestDummyFilterAcrossReads(t *testing.T) {
	var z Tokenizer
	var d DummyFilter
	var all []string
	for _, chunk := range []string{"c", "h", "a", "o", "\u202f", "\x7f", "\x7f", "\x7f", "ào"} {
		all = append(all, strs(d.Apply(z.Feed([]byte(chunk))))...)
	}
	var buf []rune
	for _, k := range all {
		if k == "\x7f" {
			buf = buf[:len(buf)-1]
		} else {
			buf = append(buf, []rune(k)...)
		}
	}
	if string(buf) != "chào" {
		t.Fatalf("got %q (keys %q)", string(buf), all)
	}
}

func TestDummyFilterOnlyOneBackspace(t *testing.T) {
	var d DummyFilter
	got := strs(d.Apply([][]byte{[]byte("\u202f"), {0x7f}, {0x7f}, []byte("x"), {0x7f}}))
	if !reflect.DeepEqual(got, []string{"\x7f", "x", "\x7f"}) {
		t.Fatalf("got %q", got)
	}
}

func TestCoalesce(t *testing.T) {
	got := strs(Coalesce([][]byte{[]byte("c"), []byte("h"), {0x7f}, {0x7f}, {0x7f}, []byte("à")}))
	if !reflect.DeepEqual(got, []string{"\x7fà"}) {
		t.Fatalf("got %q", got)
	}
}
