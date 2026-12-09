package main

import (
	"strings"

	"github.com/retrovibed/retrovibed/retroapi/ddiscapi"
)

// licenseStatus reports Licensed for items whose licenseurl is a Creative
// Commons or public domain declaration. Everything else is Unknown: a missing
// licenseurl on archive.org does not mean the item is unlicensed.
func licenseStatus(licenseurl string) ddiscapi.Import_LicenseStatus {
	l := strings.ToLower(licenseurl)
	if strings.Contains(l, "creativecommons.org") || strings.Contains(l, "publicdomain") {
		return ddiscapi.Import_Licensed
	}

	return ddiscapi.Import_Unknown
}
