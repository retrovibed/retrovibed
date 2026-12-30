package rss_test

import (
	"testing"

	"github.com/retrovibed/retrovibed/shallows/rss"
	"github.com/stretchr/testify/require"
)

func TestPlainText(t *testing.T) {
	t.Run("removes markup and keeps paragraphs on their own lines", func(t *testing.T) {
		require.Equal(t, "Author : Lavie Tidhar […]\nSource", rss.PlainText("Author : Lavie Tidhar […]\n<p><a href=\"https://example.com\" rel=\"nofollow\">Source</a></p>"))
	})

	t.Run("decodes entities", func(t *testing.T) {
		require.Equal(t, "“Yiwu” & friends", rss.PlainText("&#8220;Yiwu&#8221; &amp; friends"))
	})

	t.Run("drops content which isn't shown", func(t *testing.T) {
		require.Equal(t, "shown", rss.PlainText("<!-- hidden --><style>p {}</style><script>alert(1)</script>shown"))
	})

	t.Run("leaves plain text alone", func(t *testing.T) {
		require.Equal(t, "1 < 2 > 0", rss.PlainText("1 < 2 > 0"))
	})
}
