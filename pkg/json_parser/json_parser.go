package json_parser

import (
	"encoding/json"

	"github.com/october-os/october-installer/pkg/config"
	"github.com/october-os/october-installer/pkg/hostname"
	"github.com/october-os/october-installer/pkg/locale"
	"github.com/october-os/october-installer/pkg/mirrors"
	"github.com/october-os/october-installer/pkg/partition"
	"github.com/october-os/october-installer/pkg/postinstall"
	"github.com/october-os/october-installer/pkg/timezone"
	"github.com/october-os/october-installer/pkg/user"
)

// ParseJson parses an installation JSON and validates it
//
// Can return errror types:
// - JsonParsingError
func ParseJson(jsonString string) (*config.Installation, error) {
	jsonBytes := []byte(jsonString)
	var installation config.Installation
	if err := json.Unmarshal(jsonBytes, &installation); err != nil {
		return nil, JsonParsingError{err: err}
	}

	for _, drive := range installation.Drives {
		if err := partition.ValidateDrive(drive); err != nil {
			return nil, JsonParsingError{err: err}
		}
	}
	for _, u := range installation.Users {
		if err := user.ValidateUser(u); err != nil {
			return nil, JsonParsingError{err: err}
		}
	}
	for _, country := range installation.MirrorCountries {
		if err := mirrors.ValidateCountry(country); err != nil {
			return nil, JsonParsingError{err: err}
		}
	}
	if err := timezone.ValidateTimezone(installation.Timezone); err != nil {
		return nil, JsonParsingError{err: err}
	}
	if err := locale.ValidateLocale(installation.Locale); err != nil {
		return nil, JsonParsingError{err: err}
	}
	if err := hostname.ValidateHostname(installation.Hostname); err != nil {
		return nil, JsonParsingError{err: err}
	}
	if err := postinstall.ValidateExtraPackages(installation.ExtraPackages); err != nil {
		return nil, JsonParsingError{err: err}
	}

	return &installation, nil
}
