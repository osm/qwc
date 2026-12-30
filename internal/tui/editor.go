package tui

import (
	"slices"
	"unicode"
	"unicode/utf8"

	"github.com/osm/qwc/internal/tui/keys"
)

type searchLine struct {
	draft string
	point int // rune index
}

type searchEditor struct {
	searchLine
	undo    []searchLine
	killed  string
	killing bool
	offset  int // entries back from the unsent draft
	saved   searchLine
}

func (e *searchEditor) reset() {
	*e = searchEditor{killed: e.killed}
}

func (e *searchEditor) split() (string, string) {
	r := []rune(e.draft)
	return string(r[:e.point]), string(r[e.point:])
}

func (e *searchEditor) edit(action *keys.Action, text string) {
	old := e.searchLine
	r := []rune(e.draft)
	i := e.point

	start, end := i, i
	switch action {
	case keys.LineStart:
		e.point = 0
	case keys.LineEnd:
		e.point = len(r)
	case keys.CharLeft:
		e.point = max(0, i-1)
	case keys.CharRight:
		e.point = min(len(r), i+1)
	case keys.WordLeft:
		e.point = wordStart(r, i, isWord)
	case keys.WordRight:
		e.point = wordEnd(r, i)
	case keys.Erase:
		e.point = max(0, i-1)
		r = slices.Delete(r, e.point, i)
	case keys.Delete:
		r = slices.Delete(r, i, min(i+1, len(r)))
	case keys.CutStart:
		start = 0
	case keys.CutEnd:
		end = len(r)
	case keys.CutField:
		// Ctrl+W keeps punctuation inside terms such as map:dm4.
		start = wordStart(r, i, func(c rune) bool {
			return !unicode.IsSpace(c)
		})
	case keys.CutWordLeft:
		start = wordStart(r, i, isWord)
	case keys.CutWordRight:
		end = wordEnd(r, i)
	case keys.Transpose:
		if i > 0 && len(r) >= 2 {
			j := min(i, len(r)-1)
			r[j-1], r[j] = r[j], r[j-1]
			e.point = j + 1
		}
	case keys.Undo:
		e.killing = false
		if n := len(e.undo); n > 0 {
			e.searchLine = e.undo[n-1]
			e.undo = e.undo[:n-1]
		}
		return
	case nil, keys.Yank:
		if action == keys.Yank {
			text = e.killed
		}
		insert := printable(text, 128-len(r))
		r = slices.Insert(r, i, insert...)
		e.point += len(insert)
	}

	if start < end {
		e.saveCut(string(r[start:end]), start < i)
		r = slices.Delete(r, start, end)
		e.point = start
	}
	e.killing = start < end
	e.draft = string(r)
	if e.draft != old.draft {
		e.undo = append(e.undo, old)
		e.undo = e.undo[max(0, len(e.undo)-128):]
	}
}

// Consecutive cuts form one string, in the original reading order.
func (e *searchEditor) saveCut(part string, backward bool) {
	switch {
	case !e.killing:
		e.killed = part
	case backward:
		e.killed = part + e.killed
	default:
		e.killed += part
	}
}

func printable(text string, limit int) []rune {
	var runes []rune
	for _, c := range text {
		if len(runes) >= limit {
			break
		}
		if unicode.IsPrint(c) {
			runes = append(runes, c)
		}
	}
	return runes
}

func isWord(c rune) bool {
	return unicode.IsLetter(c) || unicode.IsNumber(c)
}

func wordStart(r []rune, i int, word func(rune) bool) int {
	for i > 0 && !word(r[i-1]) {
		i--
	}
	for i > 0 && word(r[i-1]) {
		i--
	}
	return i
}

func wordEnd(r []rune, i int) int {
	for i < len(r) && !isWord(r[i]) {
		i++
	}
	for i < len(r) && isWord(r[i]) {
		i++
	}
	return i
}

type searchHistory []string

func (h searchHistory) remember(query string) searchHistory {
	if query == "" || len(h) > 0 && h[len(h)-1] == query {
		return h
	}
	h = append(h, query)
	return h[max(0, len(h)-50):]
}

func (e *searchEditor) recall(history searchHistory, step int) {
	next := e.offset + step
	if next < 0 || next > len(history) {
		return
	}
	if e.offset == 0 {
		e.saved = e.searchLine
	}
	e.offset, e.undo, e.killing = next, nil, false
	if next == 0 {
		e.searchLine = e.saved
		return
	}
	query := history[len(history)-next]
	e.searchLine = searchLine{query, utf8.RuneCountInString(query)}
}
