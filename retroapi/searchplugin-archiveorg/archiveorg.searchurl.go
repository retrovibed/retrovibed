package main

import (
	"net/url"
	"strconv"
	"strings"
)

// searchURL builds the advancedsearch.php request for query, restricted to the
// given mediatypes and (when non-blank) collection.
func searchURL(query string, mediatypes []string, collection string, rows uint) string {
	q := "(" + escape(query) + ")"

	if len(mediatypes) > 0 {
		q += " AND mediatype:(" + strings.Join(mediatypes, " OR ") + ")"
	}

	if collection != "" {
		q += " AND collection:" + escape(collection)
	}

	v := url.Values{}
	v.Set("q", q)
	v["fl[]"] = []string{"identifier", "title", "description", "item_size", "downloads", "mediatype", "licenseurl"}
	v.Set("rows", strconv.FormatUint(uint64(rows), 10))
	v.Set("output", "json")

	return "https://archive.org/advancedsearch.php?" + v.Encode()
}
