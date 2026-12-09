package main

import "strings"

// luceneSpecials are the characters archive.org's advancedsearch (Lucene
// syntax) treats as operators. '&' and '|' are escaped singly, which also
// neutralises the "&&" and "||" operators.
const luceneSpecials = `+-&|!(){}[]^"~*?:\/`

// escape backslash-escapes every Lucene operator character in a user supplied
// search string so it is matched literally.
func escape(query string) string {
	var b strings.Builder
	for _, r := range query {
		if strings.ContainsRune(luceneSpecials, r) {
			b.WriteRune('\\')
		}
		b.WriteRune(r)
	}

	return b.String()
}
