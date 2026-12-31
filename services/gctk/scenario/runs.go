package scenario

import "strings"

// Size is the number of words in a run. Words are counted as the trial that
// set the check counted them: each stretch of the letters a to z and the
// digits, once the text is lowercased, so punctuation, spacing and case do not
// change a run.
const Size = 8

// word is one word of a text and the line it starts on.
type word struct {
	text string
	line int
}

// split returns text's words.
func split(text string) []word {
	lower := strings.ToLower(text)
	var out []word
	line, start, startLine := 1, -1, 1
	for i := 0; i < len(lower); i++ {
		c := lower[i]
		if c >= 'a' && c <= 'z' || c >= '0' && c <= '9' {
			if start < 0 {
				start, startLine = i, line
			}
			continue
		}
		if start >= 0 {
			out = append(out, word{lower[start:i], startLine})
			start = -1
		}
		if c == '\n' {
			line++
		}
	}
	if start >= 0 {
		out = append(out, word{lower[start:], startLine})
	}
	return out
}

// runAt is the run of Size words that starts at ws[i], its words joined by
// one space.
func runAt(ws []word, i int) string {
	var b strings.Builder
	for j := i; j < i+Size; j++ {
		if j > i {
			b.WriteByte(' ')
		}
		b.WriteString(ws[j].text)
	}
	return b.String()
}

// hashAt is the FNV-1a hash of runAt(ws, i), made without building the run.
func hashAt(ws []word, i int) uint64 {
	const prime = 1099511628211
	h := uint64(14695981039346656037)
	for j := i; j < i+Size; j++ {
		if j > i {
			h ^= ' '
			h *= prime
		}
		w := ws[j].text
		for k := 0; k < len(w); k++ {
			h ^= uint64(w[k])
			h *= prime
		}
	}
	return h
}

// runSet is a set of runs, looked up by their hashes.
type runSet map[uint64][]string

func (s runSet) add(run string, h uint64) {
	for _, r := range s[h] {
		if r == run {
			return
		}
	}
	s[h] = append(s[h], run)
}

// match returns the run of s that starts at ws[i], and whether s holds it.
func (s runSet) match(ws []word, i int) (string, bool) {
	rs, ok := s[hashAt(ws, i)]
	if !ok {
		return "", false
	}
	run := runAt(ws, i)
	for _, r := range rs {
		if r == run {
			return run, true
		}
	}
	return "", false
}

// runsOf returns the set of text's runs.
func runsOf(text string) runSet {
	ws := split(text)
	s := runSet{}
	for i := 0; i+Size <= len(ws); i++ {
		s.add(runAt(ws, i), hashAt(ws, i))
	}
	return s
}

// scan calls found with each run of text that s holds.
func (s runSet) scan(text string, found func(run string)) {
	if len(s) == 0 {
		return
	}
	ws := split(text)
	for i := 0; i+Size <= len(ws); i++ {
		if run, ok := s.match(ws, i); ok {
			found(run)
		}
	}
}
