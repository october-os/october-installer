package timezone

import (
	"fmt"
	"testing"

	"github.com/october-os/october-installer/pkg/arch_chroot"
	"github.com/october-os/october-installer/pkg/config"
	"github.com/october-os/october-installer/pkg/mocks"
	"github.com/october-os/october-installer/pkg/pipeline"
	"github.com/stretchr/testify/assert"
)

func TestSetTime(t *testing.T) {
	originalExecutor := arch_chroot.CommandExecutor
	arch_chroot.CommandExecutor = mocks.NewCommandExecutorMock
	defer func() {
		arch_chroot.CommandExecutor = originalExecutor
		mocks.CommandExecutorGot = []string{}
	}()

	ctx := &pipeline.Context{Config: config.Installation{Timezone: "America/Montreal"}}
	err := SetTime(ctx)

	assert.Nil(t, err)
	assert.Len(t, mocks.CommandExecutorGot, 1)
	assert.Equal(
		t,
		archChrootCommandBuilder("ln -sf /usr/share/zoneinfo/America/Montreal /etc/localtime"),
		mocks.CommandExecutorGot[0])
}

func TestSetTimeError(t *testing.T) {
	originalExecutor := arch_chroot.CommandExecutor
	arch_chroot.CommandExecutor = mocks.NewCommandExecutorMock
	mocks.ReturnError = true
	defer func() {
		arch_chroot.CommandExecutor = originalExecutor
		mocks.CommandExecutorGot = []string{}
		mocks.ReturnError = false
	}()

	ctx := &pipeline.Context{Config: config.Installation{Timezone: "America/Laval"}}
	err := SetTime(ctx)

	assert.NotNil(t, err)
}

func TestSetHwClock(t *testing.T) {
	originalExecutor := arch_chroot.CommandExecutor
	arch_chroot.CommandExecutor = mocks.NewCommandExecutorMock
	defer func() {
		arch_chroot.CommandExecutor = originalExecutor
		mocks.CommandExecutorGot = []string{}
	}()

	err := SetHwClock(&pipeline.Context{})
	assert.Nil(t, err)
	assert.Len(t, mocks.CommandExecutorGot, 1)
	assert.Equal(
		t,
		archChrootCommandBuilder("hwclock --systohc"),
		mocks.CommandExecutorGot[0])
}

func TestSetHwClockError(t *testing.T) {
	originalExecutor := arch_chroot.CommandExecutor
	arch_chroot.CommandExecutor = mocks.NewCommandExecutorMock
	mocks.ReturnError = true
	defer func() {
		arch_chroot.CommandExecutor = originalExecutor
		mocks.CommandExecutorGot = []string{}
		mocks.ReturnError = false
	}()

	err := SetHwClock(&pipeline.Context{})
	assert.NotNil(t, err)
}

func TestValidateTimezone(t *testing.T) {
	timezone := "America/Montreal"
	err := ValidateTimezone(timezone)
	assert.Nil(t, err)
}

func TestValidateInvalidTimezone(t *testing.T) {
	timezone := "America/Mascouche"
	err := ValidateTimezone(timezone)
	assert.NotNil(t, err)
}

func archChrootCommandBuilder(command string) string {
	return fmt.Sprintf("/usr/bin/arch-chroot /mnt /bin/bash -c %s", command)
}
