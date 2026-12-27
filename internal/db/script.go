package db

import (
	"slices"
	"strings"
)

type tokenKind int

const (
	tokenBlank tokenKind = iota
	tokenWord
	tokenSemicolon
	tokenOther
)

var routineKinds = []string{"TRIGGER", "PROCEDURE", "FUNCTION", "EVENT"}

func (d Dialect) SplitScript(script string) []string {
	var stmts []string
	var words []string
	start, block, afterSemicolon, closed := 0, false, false, false

	flush := func(end int) {
		if len(words) > 0 {
			stmts = append(stmts, strings.TrimSpace(script[start:end]))
		}
		words, block, afterSemicolon, closed = nil, false, false, false
	}
	for i := 0; i < len(script); {
		end, kind := d.token(script, i)
		switch kind {
		case tokenSemicolon:
			if !block || closed {
				flush(i)
				start = end
			} else {
				afterSemicolon = true
			}
		case tokenWord:
			w := strings.ToUpper(script[i:end])
			if w == "BEGIN" && len(words) > 0 && words[0] == "CREATE" && slices.ContainsFunc(words, isRoutineKind) {
				block = true
			}
			closed = block && afterSemicolon && w == "END"
			afterSemicolon = false
			if len(words) < 32 {
				words = append(words, w)
			}
		case tokenOther:
			afterSemicolon, closed = false, false
			if len(words) == 0 {
				words = append(words, "")
			}
		}
		i = end
	}
	flush(len(script))
	return stmts
}

func isRoutineKind(w string) bool { return slices.Contains(routineKinds, w) }

func (d Dialect) LeadingWords(sql string, n int) []string {
	var words []string
	for i := 0; i < len(sql) && len(words) < n; {
		end, kind := d.token(sql, i)
		switch kind {
		case tokenWord:
			words = append(words, strings.ToUpper(sql[i:end]))
		case tokenOther:
			if sql[i:end] != "(" {
				return words
			}
		case tokenSemicolon:
			return words
		}
		i = end
	}
	return words
}

func (d Dialect) token(s string, i int) (int, tokenKind) {
	rest := s[i:]
	switch c := s[i]; {
	case c == ';':
		return i + 1, tokenSemicolon
	case strings.IndexByte(" \t\r\n\f\v", c) >= 0:
		return i + 1, tokenBlank
	case strings.HasPrefix(rest, "--") && (d != DialectMySQL || len(rest) == 2 || rest[2] <= ' '),
		c == '#' && d == DialectMySQL:
		if n := strings.IndexByte(rest, '\n'); n >= 0 {
			return i + n, tokenBlank
		}
		return len(s), tokenBlank
	case strings.HasPrefix(rest, "/*"):
		return i + d.commentLen(rest), tokenBlank
	case c == '\'':
		return i + quotedLen(rest, d == DialectMySQL), tokenOther
	case c == '"', c == '`' && d != DialectPostgres:
		return i + quotedLen(rest, c == '"' && d == DialectMySQL), tokenOther
	case c == '$' && d == DialectPostgres:
		return i + dollarLen(rest), tokenOther
	case isWordByte(c):
		end := i + 1
		for end < len(s) && (isWordByte(s[end]) || s[end] == '$') {
			end++
		}
		if d == DialectPostgres && end < len(s) && s[end] == '\'' && strings.EqualFold(s[i:end], "e") {
			return end + quotedLen(s[end:], true), tokenOther
		}
		return end, tokenWord
	}
	return i + 1, tokenOther
}

func isWordByte(c byte) bool {
	return c == '_' || c >= 0x80 || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func quotedLen(s string, backslash bool) int {
	for i := 1; i < len(s); i++ {
		switch {
		case s[i] == '\\' && backslash:
			i++
		case s[i] == s[0]:
			if i+1 < len(s) && s[i+1] == s[0] {
				i++
				continue
			}
			return i + 1
		}
	}
	return len(s)
}

func (d Dialect) commentLen(s string) int {
	depth := 1
	for i := 2; i < len(s); i++ {
		switch {
		case strings.HasPrefix(s[i:], "*/"):
			i++
			if depth--; depth == 0 {
				return i + 1
			}
		case d == DialectPostgres && strings.HasPrefix(s[i:], "/*"):
			i++
			depth++
		}
	}
	return len(s)
}

func dollarLen(s string) int {
	n := 1
	for n < len(s) && isWordByte(s[n]) {
		n++
	}
	if n >= len(s) || s[n] != '$' || n > 1 && s[1] >= '0' && s[1] <= '9' {
		return 1
	}
	tag := s[:n+1]
	if end := strings.Index(s[len(tag):], tag); end >= 0 {
		return end + 2*len(tag)
	}
	return len(s)
}
