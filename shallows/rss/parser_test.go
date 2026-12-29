package rss_test

import (
	"bytes"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/retrovibed/retrovibed/retroapi/iterx"
	"github.com/retrovibed/retrovibed/retroapi/mimex"
	"github.com/retrovibed/retrovibed/retroapi/testx"
	"github.com/retrovibed/retrovibed/shallows/internal/md5x"
	"github.com/retrovibed/retrovibed/shallows/internal/timex"
	"github.com/retrovibed/retrovibed/shallows/rss"
	"github.com/stretchr/testify/require"
)

func TestParse(t *testing.T) {
	t.Run("example 1 - basic rss feed", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()
		_, _, parsed, err := rss.Parse(ctx, testx.Read(testx.Fixture("parsing", "example.1.xml")))
		require.NoError(t, err)
		require.Equal(t, len(parsed), 50)
	})

	t.Run("example 2 - enclosures", func(t *testing.T) {
		ctx, done := testx.Context(t)
		defer done()

		_, _, parsed, err := rss.Parse(ctx, testx.Read(testx.Fixture("parsing", "example.2.xml")))
		require.NoError(t, err)
		require.Equal(t, len(parsed), 3)
		require.Equal(
			t,
			[]rss.Enclosure{
				{URL: "https://archlinux.org//releng/releases/2025.04.01/torrent/", Mimetype: "application/x-bittorrent", Length: 0x49b08000},
				{URL: "https://archlinux.org//releng/releases/2025.03.01/torrent/", Mimetype: "application/x-bittorrent", Length: 0x4a608000},
				{URL: "https://archlinux.org//releng/releases/2025.02.01/torrent/", Mimetype: "application/x-bittorrent", Length: 0x49b08000},
			},
			rss.FindBittorrentEnclosures(parsed...),
		)
	})

	t.Run("example 3 - retrovibed extensions", func(t *testing.T) {
		_, channel, parsed, err := rss.Parse(t.Context(), testx.Read(testx.Fixture("parsing", "example.3.xml")))
		require.NoError(t, err)
		require.Equal(t, len(parsed), 1)
		require.EqualValues(t, 1440, channel.TTL)
		require.Equal(t, "en-us", channel.Language)
		require.Equal(t, time.Date(2025, time.July, 22, 13, 2, 40, 0, time.FixedZone("+0000", 0)), channel.LastBuildDate.Timestamp(time.Now()))
		require.Equal(t, "Retrovibed Media Database", channel.Title)
		require.Equal(t, "57869e82c2684ac4881bd32581f969db", channel.Retrovibed.Entropy)
		require.Equal(t, "application/vnd.retrovibed.media.archive", channel.Retrovibed.Mimetype)
		require.Equal(t, rss.FindBittorrentEnclosures(parsed...), []rss.Enclosure{
			{URL: "magnet:?xt=urn:btih:8665727372B28B0263690B82928399516641A1B4&dn=retrovibed.media.metadata.00.gz", Mimetype: "application/x-bittorrent", Length: 0x4a208000},
		})
	})

	t.Run("example 4 - timestamps", func(t *testing.T) {
		digest, channel, parsed, err := rss.Parse(t.Context(), testx.Read(testx.Fixture("parsing", "example.4.xml")))
		require.NoError(t, err)
		require.Equal(t, len(parsed), 1)
		require.EqualValues(t, 30, channel.TTL)
		require.Equal(t, "en-CA", channel.Language)
		require.Equal(t, time.Date(2025, time.September, 7, 20, 43, 27, 0, time.FixedZone("", -10800)), channel.LastBuildDate.Timestamp(time.Now()))
		require.Equal(t, "FOSS Torrents - RSS Feed for Torrent Files", channel.Title)
		require.Equal(t, "", channel.Retrovibed.Entropy)
		require.Equal(t, "", channel.Retrovibed.Mimetype)
		require.Equal(t, "https://fosstorrents.com/direct-files/0ad-0.27.1-win32.exe.torrent", channel.Items[0].Link)
		require.Equal(t, "45a1655e-8204-b2a4-1150-8e859d0caa7e", md5x.FormatUUID(digest))
	})

	t.Run("example 5 - item Expires", func(t *testing.T) {
		_, channel, parsed, err := rss.Parse(t.Context(), testx.Read(testx.Fixture("parsing", "example.5.xml")))
		require.NoError(t, err)
		require.Equal(t, 2, len(parsed))
		require.EqualValues(t, 1440, channel.TTL)
		require.Equal(t, "Item Expires Test", channel.Title)
		require.Equal(t, time.Date(2025, time.July, 23, 13, 2, 40, 0, time.FixedZone("+0000", 0)), parsed[0].Expires)
		require.Equal(t, timex.Inf(), parsed[1].Expires)
	})

	t.Run("the guid survives generating and parsing", func(t *testing.T) {
		buf := new(bytes.Buffer)
		require.NoError(t, rss.Generator().Generate(buf, rss.Channel{Title: "example"}, slices.Values([]rss.Item{{Guid: "a", Title: "a"}})))
		_, _, items, err := rss.Parse(t.Context(), buf)
		require.NoError(t, err)
		require.Len(t, items, 1)
		require.Equal(t, "a", items[0].Guid)
	})

	t.Run("an unreadable date is unknown and does not fail the feed", func(t *testing.T) {
		_, _, items, err := rss.Parse(t.Context(), strings.NewReader(
			`<rss><channel><title>example</title><item><title>a</title><pubDate>yesterday</pubDate></item></channel></rss>`,
		))
		require.NoError(t, err)
		require.Len(t, items, 1)
		require.True(t, timex.Inf().Equal(items[0].PublishDate))
		require.False(t, items[0].PublishedSince(time.Now()))
	})

	t.Run("items published since", func(t *testing.T) {
		ts := time.Now()
		require.True(t, rss.Item{PublishDate: ts}.PublishedSince(ts.Add(-time.Hour)))
		require.False(t, rss.Item{PublishDate: ts}.PublishedSince(ts.Add(time.Hour)))
	})

	t.Run("media enclosures are audio and video over http", func(t *testing.T) {
		audio := rss.Enclosure{URL: "https://example.com/a.mp3", Mimetype: "audio/mpeg"}
		video := rss.Enclosure{URL: "http://example.com/a.mp4", Mimetype: "video/mp4"}

		require.Equal(t, []rss.Enclosure{audio, video}, rss.FindMediaEnclosures(rss.Item{Enclosures: []rss.Enclosure{
			audio,
			{URL: "https://example.com/a.jpg", Mimetype: "image/jpeg"},
			{URL: "https://example.com/a.torrent", Mimetype: mimex.Bittorrent},
			{URL: "magnet:?xt=urn:btih:8665727372B28B0263690B82928399516641A1B4", Mimetype: "audio/mpeg"},
			{URL: "file:///etc/passwd", Mimetype: "audio/mpeg"},
			{URL: "", Mimetype: "audio/mpeg"},
			video,
		}}))
	})

	t.Run("the enclosure mimetype is used over a category", func(t *testing.T) {
		for _, tc := range []struct{ channel, enclosure, expected string }{
			{"", "audio/mpeg", "audio/mpeg"},
			{"", mimex.Bittorrent, mimex.Bittorrent},
			{mimex.Audio, "audio/mpeg", "audio/mpeg"},
			{mimex.Audio, mimex.Bittorrent, mimex.Audio},
			{mimex.Audio, "", mimex.Audio},
			{mimex.RetrovibedMediaArchive, "audio/mpeg", mimex.RetrovibedMediaArchive},
		} {
			require.Equal(t, tc.expected, rss.Retrovibed{Mimetype: tc.channel}.MimetypeFor(rss.Enclosure{Mimetype: tc.enclosure}), "%v", tc)
		}
	})

	t.Run("categories are plain, itunes, and nested categories", func(t *testing.T) {
		_, channel, _, err := rss.Parse(t.Context(), strings.NewReader(`<rss xmlns:itunes="http://www.itunes.com/dtds/podcast-1.0.dtd"><channel>
			<title>example</title>
			<category>Economics</category>
			<itunes:category text="Business"/>
			<itunes:category text="News"><itunes:category text="Daily News"/></itunes:category>
			<item><title>a</title><category>Comedy</category></item>
		</channel></rss>`))
		require.NoError(t, err)
		require.Equal(t, []string{"Economics", "Business", "News", "Daily News"}, channel.Categories())
	})

	for name, tc := range map[string]struct{ images, expected string }{
		"none":                   {},
		"plain":                  {images: `<image><url> https://example.com/1.jpg </url><title>a</title></image>`, expected: "https://example.com/1.jpg"},
		"itunes":                 {images: `<itunes:image href="https://example.com/2.jpg"/>`, expected: "https://example.com/2.jpg"},
		"itunes over plain":      {images: `<image><url>https://example.com/1.jpg</url></image><itunes:image href="https://example.com/2.jpg"/>`, expected: "https://example.com/2.jpg"},
		"ignores those of items": {images: `<item><title>a</title><itunes:image href="https://example.com/3.jpg"/></item>`},
	} {
		t.Run("poster "+name, func(t *testing.T) {
			_, channel, _, err := rss.Parse(t.Context(), strings.NewReader(`<rss version="2.0" xmlns:itunes="http://www.itunes.com/dtds/podcast-1.0.dtd"><channel><title>a</title>`+tc.images+`</channel></rss>`))
			require.NoError(t, err)
			require.Equal(t, tc.expected, channel.Poster())
		})
	}

	t.Run("categories survive generating and parsing", func(t *testing.T) {
		buf := new(bytes.Buffer)
		require.NoError(t, rss.Generator().Generate(buf, rss.Channel{Title: "example", Categories: []string{"News", "Health & Fitness"}}, iterx.From[rss.Item]()))
		_, channel, _, err := rss.Parse(t.Context(), buf)
		require.NoError(t, err)
		require.Equal(t, []string{"News", "Health & Fitness"}, channel.Categories())
	})
}

func TestFindBittorrentEnclosures(t *testing.T) {
	t.Run("no enclosures present", func(t *testing.T) {
		item := rss.Item{Title: "no enclosures", Link: "magnet:?xt=urn:btih:8665727372B28B0263690B82928399516641A1B4"}
		require.Empty(t, rss.FindBittorrentEnclosures(item))
	})

	t.Run("magnet enclosure tagged with the real content mimetype", func(t *testing.T) {
		enc := rss.Enclosure{
			URL:      "magnet:?xt=urn:btih:8665727372B28B0263690B82928399516641A1B4&dn=retrovibed.media.metadata.archive.05.tar.gz",
			Mimetype: "application/vnd.retrovibed.media.archive",
			Length:   14266525,
		}
		item := rss.Item{Title: "retrovibed.media.metadata.archive.05.tar.gz", Enclosures: []rss.Enclosure{enc}}
		require.Equal(t, []rss.Enclosure{enc}, rss.FindBittorrentEnclosures(item))
	})

	t.Run("http enclosure tagged with the bittorrent mimetype", func(t *testing.T) {
		enc := rss.Enclosure{
			URL:      "https://archlinux.org/releng/releases/2025.07.01/torrent/",
			Mimetype: "application/x-bittorrent",
			Length:   1357545472,
		}
		item := rss.Item{Title: "archlinux-2025.07.01-x86_64.iso", Enclosures: []rss.Enclosure{enc}}
		require.Equal(t, []rss.Enclosure{enc}, rss.FindBittorrentEnclosures(item))
	})

	t.Run("http enclosure tagged with an unrelated mimetype is not bittorrent transportable", func(t *testing.T) {
		item := rss.Item{Title: "poster", Enclosures: []rss.Enclosure{
			{URL: "https://example.com/poster.png", Mimetype: "image/png", Length: 1024},
		}}
		require.Empty(t, rss.FindBittorrentEnclosures(item))
	})
}
