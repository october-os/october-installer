package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/october-os/october-installer/pkg/config"
	"github.com/october-os/october-installer/pkg/core"
	"github.com/october-os/october-installer/pkg/error_handler"
	"github.com/october-os/october-installer/pkg/fstab"
	"github.com/october-os/october-installer/pkg/grub"
	"github.com/october-os/october-installer/pkg/hostname"
	"github.com/october-os/october-installer/pkg/json_parser"
	"github.com/october-os/october-installer/pkg/keyring"
	"github.com/october-os/october-installer/pkg/locale"
	"github.com/october-os/october-installer/pkg/mirrors"
	"github.com/october-os/october-installer/pkg/partition"
	"github.com/october-os/october-installer/pkg/pipeline"
	"github.com/october-os/october-installer/pkg/postinstall"
	"github.com/october-os/october-installer/pkg/timezone"
	"github.com/october-os/october-installer/pkg/user"
)

func main() {
	json := flag.String("json-raw", "", "Installation configuration as JSON")
	jsonFile := flag.String("json", "", "Path to installation configuration JSON file")

	flag.Parse()

	fmt.Println("Parsing JSON configuration...")
	installationConfig, err := getInstallConfiguration(json, jsonFile)
	if err != nil {
		exitWithErrorCode(err, err.Error())
	}
	fmt.Println("JSON configuration parsed.")

	ctx := &pipeline.Context{Config: *installationConfig}

	if err := pipeline.Run(setUpInstallationSteps(ctx), ctx); err != nil {
		exitWithErrorCode(err, err.Error())
	}

	fmt.Println("October Linux installation done!")
}

// setUpInstallationSteps returns the installation steps in their execution
// order. Steps that only apply to some configurations (GPU drivers, extra
// packages) are appended conditionally based on the installation config.
func setUpInstallationSteps(ctx *pipeline.Context) []pipeline.Step {
	steps := []pipeline.Step{
		{Name: "Updating keyring", Run: keyring.UpdateKeyRing},
		{Name: "Creating partitions", Run: partition.CreatePartitions},
		{Name: "Formatting partitions", Run: partition.FormatPartitions},
		{Name: "Mounting system partitions", Run: partition.MountSystemPartitions},
		{Name: "Setting up mirror list", Run: mirrors.SetMirrorList},
		{Name: "Installing core Arch Linux", Run: core.InstallBasicInstallation},
		{Name: "Mounting additional partitions", Run: partition.MountAdditionalPartitions},
		{Name: "Generating fstab", Run: fstab.GenerateFstab},
		{Name: "Setting up timezone", Run: timezone.SetTime},
		{Name: "Syncing hardware clock", Run: timezone.SetHwClock},
		{Name: "Setting up locales", Run: locale.GenerateLocales},
		{Name: "Setting up hostname", Run: hostname.SetHostname},
		{Name: "Creating users", Run: user.CreateUsers},
		{Name: "Setting up root password", Run: user.SetRootPassword},
		{Name: "Enabling multilib repository", Run: postinstall.EnableMultilibRepo},
	}

	if ctx.Config.BestEffortGpu {
		steps = append(steps, pipeline.Step{Name: "Installing GPU drivers", Run: postinstall.BestEffortGPUDrivers})
	}

	if len(ctx.Config.ExtraPackages.OfficialRepositories) > 0 || len(ctx.Config.ExtraPackages.AUR) > 0 {
		steps = append(steps, pipeline.Step{Name: "Adding user-defined extra packages", Run: postinstall.AddExtraPackages})
	}

	return append(steps,
		pipeline.Step{Name: "Installing packages from official repositories", Run: postinstall.InstallOfficialPackages},
		pipeline.Step{Name: "Installing AUR helper and AUR packages", Run: postinstall.InstallAurHelperAndPackages},
		pipeline.Step{Name: "Activating systemd services", Run: postinstall.EnableSystemdServices},
		pipeline.Step{Name: "Setting up branding", Run: postinstall.SetupBranding},
		pipeline.Step{Name: "Setting up sudo", Run: postinstall.SetupSudo},
		pipeline.Step{Name: "Installing grub as bootloader", Run: grub.InstallGrub},
		pipeline.Step{Name: "Installing October Linux configuration for all users", Run: postinstall.AddConfigForUsers},
	)
}

// getInstallConfiguration takes the inputs from the -json and -json-file flags and returns the
// installation configuration after being parsed or an error.
func getInstallConfiguration(json, jsonFile *string) (*config.Installation, error) {
	if *json == "" && *jsonFile == "" {
		return nil, errors.New("missing 'json' or 'json-raw' arg")
	}

	var installationConfig *config.Installation
	var err error

	if *json != "" {
		installationConfig, err = json_parser.ParseJson(*json)
		if err != nil {
			return nil, err
		}
	} else if *jsonFile != "" {
		content, err := os.ReadFile(*jsonFile)
		if err != nil {
			return nil, err
		}

		installationConfig, err = json_parser.ParseJson(string(content))
		if err != nil {
			return nil, err
		}
	}

	return installationConfig, nil
}

// exitWithErrorCode exits the installer with the given exit code
// and prints the given message in STDERR.
func exitWithErrorCode(e error, m string) {
	exitCode := error_handler.GetExitCode(e)
	fmt.Fprintln(os.Stderr, m)
	fmt.Println("it is recommended to reboot the machine before trying again")
	os.Exit(exitCode)
}
