// Package input tokenizes terminal input and filters Vietnamese IME artifacts.
package input

import (
	"bytes"
	"regexp"
	"unicode/utf8"
)

var (
	csiRe    = regexp.MustCompile(`^\x1b\[[0-?]*[ -/]*[@-~]`)
	ss3Re    = regexp.MustCompile(`^\x1bO[\x20-\x7e]`)
	strSeqRe = regexp.MustCompile(`^\x1b[\]P_^X](?s:.*?)(?:\x07|\x1b\\)`)

	pasteStart = []byte("\x1b[200~")
	pasteEnd   = []byte("\x1b[201~")
	nnbsp      = []byte("\u202f") // OpenKey's dummy character
)

func isBackspace(t []byte) bool {
	return len(t) == 1 && (t[0] == 0x7f || t[0] == 0x08)
}

// Tokenizer splits raw stdin bytes into keys. Escape sequences, OSC/DCS/APC
// replies and bracketed pastes stay whole. It keeps state between reads.
type Tokenizer struct {
	inPaste bool
	carry   []byte // incomplete trailing UTF-8 bytes
}

func (z *Tokenizer) Feed(data []byte) [][]byte {
	if len(z.carry) > 0 {
		data = append(z.carry, data...)
		z.carry = nil
	}
	var out [][]byte
	i, n := 0, len(data)
	for i < n {
		if z.inPaste {
			j := bytes.Index(data[i:], pasteEnd)
			if j < 0 {
				out = append(out, data[i:])
				break
			}
			end := i + j + len(pasteEnd)
			out = append(out, data[i:end])
			i = end
			z.inPaste = false
			continue
		}
		c := data[i]
		if c == 0x1b {
			rest := data[i:]
			if bytes.HasPrefix(rest, pasteStart) {
				out = append(out, data[i:i+len(pasteStart)])
				i += len(pasteStart)
				z.inPaste = true
				continue
			}
			if m := firstMatch(rest); m > 0 {
				out = append(out, data[i:i+m])
				i += m
			} else if i+1 < n && data[i+1] != 0x1b {
				// Alt+key: ESC followed by one character
				j := i + 2
				for j < n && data[j]&0xC0 == 0x80 {
					j++
				}
				out = append(out, data[i:j])
				i = j
			} else {
				out = append(out, data[i:i+1])
				i++
			}
			continue
		}
		if c < 0x20 || c == 0x7f {
			out = append(out, data[i:i+1])
			i++
			continue
		}
		// printable: one UTF-8 character; hold back a truncated one
		if !utf8.FullRune(data[i:]) {
			z.carry = append([]byte(nil), data[i:]...)
			break
		}
		_, size := utf8.DecodeRune(data[i:])
		out = append(out, data[i:i+size])
		i += size
	}
	return out
}

func firstMatch(b []byte) int {
	for _, re := range []*regexp.Regexp{csiRe, ss3Re, strSeqRe} {
		if loc := re.FindIndex(b); loc != nil {
			return loc[1]
		}
	}
	return 0
}

// DummyFilter drops OpenKey's U+202F placeholder and the one backspace that
// is meant to delete it. Without this, a TUI that never inserts U+202F still
// applies every backspace and eats one real character.
type DummyFilter struct{ pending bool }

func (f *DummyFilter) Apply(toks [][]byte) [][]byte {
	out := toks[:0:0]
	for _, t := range toks {
		switch {
		case bytes.Equal(t, nnbsp):
			f.pending = true
		case f.pending && isBackspace(t):
			f.pending = false
		default:
			f.pending = false
			out = append(out, t)
		}
	}
	return out
}

func isPrintable(t []byte) bool {
	return len(t) > 0 && t[0] >= 0x20 && t[0] != 0x7f && t[0] != 0x1b
}

// Coalesce cancels "char then backspace" pairs and joins the rest.
func Coalesce(toks [][]byte) [][]byte {
	var out [][]byte
	for _, t := range toks {
		if isBackspace(t) && len(out) > 0 && isPrintable(out[len(out)-1]) {
			out = out[:len(out)-1]
		} else {
			out = append(out, t)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return [][]byte{bytes.Join(out, nil)}
}
