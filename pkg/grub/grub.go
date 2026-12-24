package grub

import (
	"fmt"

	"github.com/october-os/october-installer/pkg/arch_chroot"
	"github.com/october-os/october-installer/pkg/pipeline"
)

const espMountPoint string = "/boot"
const bootloaderId string = "GRUB"

// InstallGrub installs and sets up Grub on the newly installed system.
//
// Does:
//   - grub-Install
//   - uncommend os-prober line in /etc/default/grub
//   - os-prober
//   - grub-mkconfig
//
// Can return error types:
//   - GrubError
func InstallGrub(_ *pipeline.Context) error {
	if err := grubInstall(); err != nil {
		return GrubError{err: err}
	}

	if err := setUpOsProber(); err != nil {
		return GrubError{err: err}
	}

	if err := setUpBranding(); err != nil {
		return GrubError{err: err}
	}

	if err := updateGrubConfig(); err != nil {
		return GrubError{err: err}
	}

	return nil
}

// Updates the current Grub config.
//
// Executes:
//
//	grub-mkconfig -o /boot/grub/grub.cfg
func updateGrubConfig() error {
	command := "grub-mkconfig -o /boot/grub/grub.cfg"
	return arch_chroot.Run(command)
}

// Uncomments the os-prober line inside /etc/default/grub
// and runs os-prober.
func setUpOsProber() error {
	sedCommand := "sed -i 's/#GRUB_DISABLE_OS_PROBER=false/GRUB_DISABLE_OS_PROBER=false/' /etc/default/grub"
	osProberCommand := "os-prober"
	return arch_chroot.Run(sedCommand, osProberCommand)
}

func setUpBranding() error {
	sedCommand := "sed -i 's/GRUB_DISTRIBUTOR=\"Arch\"/GRUB_DISTRIBUTOR=\"October\"/' /etc/default/grub"
	return arch_chroot.Run(sedCommand)
}

// Runs the Grub installation on the new system.
//
// Executes:
//
//	grub-install...
func grubInstall() error {
	command := fmt.Sprintf(
		"grub-install --target=x86_64-efi --efi-directory=%s --bootloader-id=%s",
		espMountPoint,
		bootloaderId)
	return arch_chroot.Run(command)
}
