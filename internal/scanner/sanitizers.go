package scanner

import "strings"

// Per-language line sanitizers: strip comments and string-literal contents
// so braces/quotes inside them can't corrupt structural tracking.
// All are stateful — block comments and triple-quoted strings span lines.

type javaSanitizer struct {
	inBlock   bool // /* ... */
	inTextBlk bool // """ ... """
}

func (s *javaSanitizer) strip(line string) string {
	var out strings.Builder
	for i := 0; i < len(line); {
		if s.inTextBlk {
			if strings.HasPrefix(line[i:], `"""`) {
				s.inTextBlk = false
				i += 3
			} else {
				i++
			}
			continue
		}
		if s.inBlock {
			if strings.HasPrefix(line[i:], "*/") {
				s.inBlock = false
				i += 2
			} else {
				i++
			}
			continue
		}
		switch {
		case strings.HasPrefix(line[i:], `"""`):
			s.inTextBlk = true
			i += 3
		case strings.HasPrefix(line[i:], "//"):
			return out.String()
		case strings.HasPrefix(line[i:], "/*"):
			s.inBlock = true
			i += 2
		case line[i] == '"' || line[i] == '\'':
			i = skipQuoted(line, i)
			out.WriteByte(' ') // keep tokens separated
		default:
			out.WriteByte(line[i])
			i++
		}
	}
	return out.String()
}

// skipQuoted returns the index past a closing quote at line[i].
func skipQuoted(line string, i int) int {
	q := line[i]
	i++
	for i < len(line) && line[i] != q {
		if line[i] == '\\' {
			i++
		}
		i++
	}
	return i + 1
}

type jsSanitizer struct {
	inBlock    bool // /* ... */
	inTemplate bool // `...`
}

func (s *jsSanitizer) strip(line string) string {
	var out strings.Builder
	for i := 0; i < len(line); {
		if s.inTemplate {
			if line[i] == '`' {
				s.inTemplate = false
			}
			i++
			continue
		}
		if s.inBlock {
			if strings.HasPrefix(line[i:], "*/") {
				s.inBlock = false
				i += 2
			} else {
				i++
			}
			continue
		}
		switch {
		case strings.HasPrefix(line[i:], "//"):
			return out.String()
		case strings.HasPrefix(line[i:], "/*"):
			s.inBlock = true
			i += 2
		case line[i] == '`':
			s.inTemplate = true
			i++
		case line[i] == '"' || line[i] == '\'':
			i = skipQuoted(line, i)
			out.WriteByte(' ')
		default:
			out.WriteByte(line[i])
			i++
		}
	}
	return out.String()
}

type pySanitizer struct {
	inTriple byte // '\'' or '"' inside '''...''' / """..."""
}

func (s *pySanitizer) strip(line string) string {
	var out strings.Builder
	for i := 0; i < len(line); {
		if s.inTriple != 0 {
			if i+2 < len(line) && line[i] == s.inTriple && line[i+1] == s.inTriple && line[i+2] == s.inTriple {
				s.inTriple = 0
				i += 3
			} else {
				i++
			}
			continue
		}
		switch {
		case line[i] == '#':
			return out.String()
		case i+2 < len(line) && (strings.HasPrefix(line[i:], `'''`) || strings.HasPrefix(line[i:], `"""`)):
			s.inTriple = line[i]
			i += 3
		case line[i] == '"' || line[i] == '\'':
			i = skipQuoted(line, i)
			out.WriteByte(' ')
		default:
			out.WriteByte(line[i])
			i++
		}
	}
	return out.String()
}
