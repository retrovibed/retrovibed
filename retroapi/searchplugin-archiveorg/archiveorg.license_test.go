package main

import (
	"testing"

	"github.com/retrovibed/retrovibed/retroapi/ddiscapi"
	"github.com/stretchr/testify/require"
)

func TestLicenseStatus(t *testing.T) {
	t.Run("CreativeCommonsIsLicensed", func(t *testing.T) {
		require.Equal(t, ddiscapi.Import_Licensed, licenseStatus("https://creativecommons.org/licenses/by/4.0/"))
	})

	t.Run("PublicDomainDedicationIsLicensed", func(t *testing.T) {
		require.Equal(t, ddiscapi.Import_Licensed, licenseStatus("http://creativecommons.org/publicdomain/zero/1.0/"))
	})

	t.Run("PublicDomainMarkIsLicensed", func(t *testing.T) {
		require.Equal(t, ddiscapi.Import_Licensed, licenseStatus("https://example.com/PublicDomain/mark"))
	})

	t.Run("MatchIsCaseInsensitive", func(t *testing.T) {
		require.Equal(t, ddiscapi.Import_Licensed, licenseStatus("HTTPS://CREATIVECOMMONS.ORG/licenses/by-sa/3.0/"))
	})

	t.Run("BlankIsUnknownNotUnlicensed", func(t *testing.T) {
		require.Equal(t, ddiscapi.Import_Unknown, licenseStatus(""))
	})

	t.Run("OtherLicenseIsUnknownNotUnlicensed", func(t *testing.T) {
		require.Equal(t, ddiscapi.Import_Unknown, licenseStatus("https://example.com/all-rights-reserved"))
	})
}
