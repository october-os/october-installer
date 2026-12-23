// Package user provides the functions to create the users in the newly
// installed system.
package user

import (
	"errors"
	"fmt"
	"strings"

	"github.com/october-os/october-installer/pkg/arch_chroot"
	"github.com/october-os/october-installer/pkg/config"
	"github.com/october-os/october-installer/pkg/pipeline"
)

// ValidateUser validates if the user is valid.
func ValidateUser(u config.User) error {
	if strings.TrimSpace(u.Username) == "" || strings.TrimSpace(u.Password) == "" {
		return NewUserError{
			err: errors.New("Can't create user with empty username or password"),
		}
	}

	if u.Homepath != "" && !strings.HasPrefix(u.Homepath, "/") {
		return NewUserError{
			err: errors.New("Provide a valid directory for user home path"),
		}
	}

	return nil
}

// Sets the root password from the installation config.
// Errors that can be returned:
//   - NewUserError
func SetRootPassword(ctx *pipeline.Context) error {
	password := strings.ReplaceAll(ctx.Config.RootPassword, "$", "\\$")

	command := fmt.Sprintf("echo %s | passwd -s", password)
	if err := arch_chroot.Run(command); err != nil {
		return NewUserError{err: err}
	}

	return nil
}

// Takes in a user then creates it in the newly installed system.
//
// Errors that can be returned:
//   - NewUserError
func CreateUser(user *config.User) error {
	if err := userAdd(user); err != nil {
		return NewUserError{err: err}
	}

	if err := setPassword(user.Username, user.Password); err != nil {
		return NewUserError{err: err}
	}

	if user.Sudoer {
		if err := addToSudoer(user.Username); err != nil {
			return NewUserError{err: err}
		}
	}

	return nil
}

// CreateUsers creates all the users from the installation config.
//
// Errors that can be returned:
//   - NewUserError
func CreateUsers(ctx *pipeline.Context) error {
	for _, u := range ctx.Config.Users {
		if err := CreateUser(&u); err != nil {
			return err
		}
	}

	return nil
}

// Adds the user with the given username to the wheel group to make
// it a sudoer inside the newly installed system.
func addToSudoer(username string) error {
	addToWheel := fmt.Sprintf("usermod -aG wheel %s", username)
	return arch_chroot.Run(addToWheel)
}

// Runs useradd with the given username and homepath inside the newly
// installed system.
func userAdd(user *config.User) error {
	if user.Homepath == "" {
		user.Homepath = fmt.Sprintf("/home/%s", user.Username)
	}

	createCommand := fmt.Sprintf("useradd -m %s -d %s", user.Username, user.Homepath)
	return arch_chroot.Run(createCommand)
}

// setPassword sets the given user password for the given password inside
// the newly installed system.
func setPassword(username, password string) error {
	password = strings.ReplaceAll(password, "$", "\\$")

	command := fmt.Sprintf("echo %s | passwd %s -s", password, username)
	return arch_chroot.Run(command)
}
