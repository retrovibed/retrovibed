package rss

import (
	"encoding/xml"
	"log"
	"strings"
	"time"

	"github.com/retrovibed/retrovibed/retroapi/errorsx"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/shallows/internal/stringsx"
	"github.com/retrovibed/retrovibed/shallows/internal/timex"
)

// Root represents the schema of an RSS feed
type Root struct {
	XMLName xml.Name `xml:"rss"`
	Version string   `xml:"version,attr"`
	Channel channel  `xml:"channel"`
}

// in the oficial schema channel contains more than just `item`
// but there is no need to use those fields
type channel struct {
	XMLName       xml.Name   `xml:"channel"`
	Title         string     `xml:"title"`
	Items         []item     `xml:"item"`
	TTL           int        `xml:"ttl"`
	LastBuildDate xmlTime    `xml:"lastBuildDate"`
	Language      string     `xml:"language"`
	Retrovibed    Retrovibed `xml:"metadata"`
	Category      []category `xml:"category"`
	Images        []image    `xml:"image"`
}

// image is either a plain image, where the url is nested, or the one podcasts use (itunes:image), where it is an attribute.
type image struct {
	Href string `xml:"href,attr"`
	URL  string `xml:"url"`
}

// Poster is the url of the image of the channel, podcasts have the better one.
func (t channel) Poster() string {
	return poster(t.Images...)
}

func poster(images ...image) string {
	var podcast, plain string
	for _, i := range images {
		podcast, plain = stringsx.First(podcast, i.Href), stringsx.First(plain, i.URL)
	}

	return strings.TrimSpace(stringsx.First(podcast, plain))
}

// category is either a plain category, where the name is the content, or the one podcasts use (itunes:category),
// where the name is an attribute and the subcategories are nested.
type category struct {
	Text   string     `xml:"text,attr"`
	Value  string     `xml:",chardata"`
	Nested []category `xml:"category"`
}

// Categories lists the names of every category, including the nested ones.
func (t channel) Categories() (names []string) {
	var walk func(categories ...category)
	walk = func(categories ...category) {
		for _, c := range categories {
			if name := strings.TrimSpace(stringsx.First(c.Text, c.Value)); name != "" {
				names = append(names, name)
			}

			walk(c.Nested...)
		}
	}
	walk(t.Category...)

	return names
}

// item represent the actual feed for each news
type item struct {
	XMLName     xml.Name    `xml:"item"`
	GUID        string      `xml:"guid"`
	Title       string      `xml:"title"`
	Link        string      `xml:"link"`
	Description string      `xml:"description"`
	PubDate     xmlTime     `xml:"pubDate"`
	Expires     xmlTime     `xml:"https://retrovibed.com/rss/feed expires"`
	Source      *source     `xml:"source"`
	Enclosures  []Enclosure `xml:"enclosure"`
	Images      []image     `xml:"image"`
}

func parseTimestamp(encoded string) (_ time.Time, err error) {
	const (
		fosstorrentsformat = "Mon, 2 Jan 2006 15:04:05 -0700" // fosstorrents uses a non-standard timestamp format
	)
	formats := []string{
		time.RFC822,
		time.RFC850,
		time.ANSIC,
		time.UnixDate,
		time.RubyDate,
		time.RFC1123,
		time.RFC1123Z,
		time.RFC3339,
		time.RFC3339Nano,
		time.Kitchen,
		time.Stamp,
		time.StampMilli,
		time.StampMicro,
		time.StampNano,
		fosstorrentsformat,
	}

	for _, format := range formats {
		if ts, failed := time.Parse(format, encoded); failed == nil {
			return ts, nil
		} else {
			err = errorsx.Compact(err, failed)
		}
	}

	return time.Time{}, err
}

// this is for custom unmarshaling of date
type xmlTime struct {
	value    time.Time
	hasValue bool
}

func (t xmlTime) Timestamp(fallback time.Time) time.Time {
	if t.hasValue {
		return t.value
	}

	return fallback
}

func (t *xmlTime) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	var encoded string
	if err := d.DecodeElement(&encoded, &start); err != nil {
		return err
	}
	ts, err := parseTimestamp(encoded)
	if err != nil {
		// a timestamp we can't read is unknown, it must not discard the rest of the feed.
		log.Println("ignoring unreadable timestamp", encoded)
		*t = xmlTime{hasValue: false}
		return nil
	}
	*t = xmlTime{value: ts, hasValue: true}
	return nil
}

// this represents a cource tag
type source struct {
	XMLName xml.Name `xml:"source"`
	URL     string   `xml:"url,attr"`
	Value   string   `xml:",chardata"`
}

type Channel struct {
	Retrovibed    *Retrovibed
	Title         string
	Link          string
	TTL           int
	LastBuildDate time.Time
	Language      string
	Description   string
	Copyright     string
	Categories    []string
}

// Item is the representation of an item
// retrieved from an RSS feed
type Item struct {
	Guid        string      // global id
	Title       string      // Defines the title of the item
	Source      *Source     // Specifies a third-party source for the item
	Link        string      // Defines the hyperlink to the item
	PublishDate time.Time   // Defines the last-publication date for the item
	Expires     time.Time   // defines when this item expires
	Description string      // Describes the item
	Image       string      // url of the image of the item, blank when it has none of its own.
	Enclosures  []Enclosure // attached media objects
}

// PublishedSince reports if the item was published after ts. unknown publish dates never are.
func (t Item) PublishedSince(ts time.Time) bool {
	return !timex.Inf().Equal(t.PublishDate) && t.PublishDate.After(ts)
}

type Source struct {
	XMLName     xml.Name `xml:"source"`
	Description string
	URL         string
}

type Retrovibed struct {
	Entropy  string `xml:"entropy,attr,omitempty"`
	Mimetype string `xml:"mimetype,attr,omitempty"`
}

// MimetypeFor resolves the mimetype of an enclosure in the channel. the channel decides, unless all it
// provides is a category (e.g. audio) while the enclosure knows what the content is.
func (t Retrovibed) MimetypeFor(e Enclosure) string {
	if stringsx.Blank(t.Mimetype) {
		return e.Mimetype
	}

	if mimex.Category(t.Mimetype) == t.Mimetype && stringsx.Present(e.Mimetype) && e.Mimetype != mimex.Bittorrent {
		return e.Mimetype
	}

	return t.Mimetype
}

type Enclosure struct {
	URL      string `xml:"url,attr"`
	Mimetype string `xml:"type,attr"`
	Length   uint64 `xml:"length,attr"`
}
