package main

import (
	"encoding/json"
	"strings"
)

// text decodes an archive.org metadata field that is a plain string on some
// items and an array of strings on others (title, description, licenseurl).
// Array values are joined with a newline.
type text string

func (t *text) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err == nil {
		*t = text(s)
		return nil
	}

	var ss []string
	if err := json.Unmarshal(b, &ss); err != nil {
		// an unexpected shape (null, number, object) is treated as absent
		// rather than failing the whole result page.
		*t = ""
		return nil
	}

	*t = text(strings.Join(ss, "\n"))
	return nil
}

// doc is one item in advancedsearch.php's response.docs.
type doc struct {
	Identifier string `json:"identifier"`
	Title      text   `json:"title"`
	// Description is HTML on archive.org; it is passed through as-is.
	Description text   `json:"description"`
	ItemSize    uint64 `json:"item_size"`
	Downloads   uint64 `json:"downloads"`
	Mediatype   string `json:"mediatype"`
	LicenseURL  text   `json:"licenseurl"`
}

// response is the envelope of advancedsearch.php?output=json.
type response struct {
	Response struct {
		Docs []doc `json:"docs"`
	} `json:"response"`
}
