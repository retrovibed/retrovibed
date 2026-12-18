package main

import (
	"testing"

	"github.com/retrovibed/retrovibed/retroapi/ddiscapi"
	"github.com/stretchr/testify/require"
)

func TestLicenseStatus(t *testing.T) {
	t.Run("CreativeCommonsIsLicensed", func(t *testing.T) {
		require.Equal(t, ddiscapi.Import_Licensed, licenseStatus("https://creativecommons.org/licenses/by-sa/3.0/"))
	})

	t.Run("MatchIsCaseInsensitive", func(t *testing.T) {
		require.Equal(t, ddiscapi.Import_Licensed, licenseStatus("HTTPS://CreativeCommons.org/licenses/by/4.0/"))
	})

	t.Run("BlankIsUnknown", func(t *testing.T) {
		require.Equal(t, ddiscapi.Import_Unknown, licenseStatus(""))
	})

	t.Run("OtherLicenseIsUnknown", func(t *testing.T) {
		require.Equal(t, ddiscapi.Import_Unknown, licenseStatus("https://example.com/all-rights-reserved"))
	})
}
