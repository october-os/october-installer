// Package config holds the types describing an October Linux installation
// as given in the installation JSON configuration.
package config

// Installation represents all the parameters needed for the installation of October Linux
type Installation struct {
	Drives          []Drive       `json:"drives"`
	Users           []User        `json:"users"`
	MirrorCountries []string      `json:"mirrorCountries"`
	Timezone        string        `json:"timezone"`
	Locale          string        `json:"locale"`
	Hostname        string        `json:"hostname"`
	RootPassword    string        `json:"rootPassword"`
	BestEffortGpu   bool          `json:"bestEffortGpu"`
	ExtraPackages   ExtraPackages `json:"extraPackages"`
}

// Drive represents a drive that needs to have partitions added to it
// Possible attributes values:
// - Path: the full path of to drive (starting with '/dev/')
type Drive struct {
	Path       string      `json:"path"`
	Append     bool        `json:"append"`
	Partitions []Partition `json:"partitions"`
}

// Partition represents a drive/disk partition that needs to be created
// Possible attributes values:
// - FileSystem: a supported file system, or default string value
// - PartitionType: a supported GPT partition type
// - MountPoint: an absolute Linux filesystem path, or string default value
type Partition struct {
	Size          PartitionSize `json:"size"`
	FileSystem    string        `json:"fileSystem"`
	PartitionType string        `json:"partitionType"`
	MountPoint    string        `json:"mountPoint"`
}

// PartitionSize represents the size of a Partition
// Possible attributes values:
// Amount: any positive integer greater or equal 1, or int default value
// Unit: a supported partition size unit, or string default value
// TakeRemaining: true/false, if false: Amount and Unit must not be default int/string values
type PartitionSize struct {
	Amount        int    `json:"amount"`
	Unit          string `json:"unit"`
	TakeRemaining bool   `json:"takeRemaining"`
}

// User represents a user that needs to be created.
type User struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Homepath string `json:"homepath"`
	Sudoer   bool   `json:"sudoer"`
}

// ExtraPackages represents the extra packages to be installed on the system.
// They can come from either:
// - the official Arch Linux repositories
// - the Arch User Repository (AUR)
type ExtraPackages struct {
	OfficialRepositories []string `json:"officialRepositories"`
	AUR                  []string `json:"aur"`
}
