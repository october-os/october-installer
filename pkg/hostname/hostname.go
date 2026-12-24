package hostname

import (
	"errors"
	"os"
	"unicode"

	"github.com/october-os/october-installer/pkg/pipeline"
)

// hostnameFilePath is the absolute path to the
// hostname file.
var hostnameFilePath string = "/mnt/etc/hostname"

// SetHostname sets the network hostname for the newly
// installed system. It sets it inside /etc/hostname.
//
// Can return errors of types:
//   - HostnameError
func SetHostname(ctx *pipeline.Context) error {
	err := os.WriteFile(hostnameFilePath, []byte(ctx.Config.Hostname), 0644)
	if err != nil {
		return HostnameError{err: err}
	}

	return nil
}

// ValidateHostname checks if the given hostname is RFC1178 compliant.
//
// For more information: https://wiki.archlinux.org/title/Installation_guide#Network_configuration
//
// Can return errors of types:
//   - HostnameError
func ValidateHostname(hostname string) error {
	var valid bool = true

	if len(hostname) < 1 || len(hostname) > 63 {
		valid = false
	} else if hostname[0] == '-' {
		valid = false
	} else if !charCheck(hostname) {
		valid = false
	}

	if !valid {
		return HostnameError{
			err: errors.New("Invalid hostname. Must be RFC1178 complient"),
		}
	}

	return nil
}

// charCheck checks if the given string is all lowercase and doesn't
// contain any whitespaces.
func charCheck(s string) bool {
	for _, r := range s {
		if !unicode.IsLower(r) && unicode.IsLetter(r) || r == ' ' {
			return false
		}
	}

	return true
}
