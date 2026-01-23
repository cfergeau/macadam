/*
Copyright 2021, Red Hat, Inc - All rights reserved.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package macadam

import (
	"errors"
	"fmt"
	"log/slog"

	"go.podman.io/podman/v6/pkg/machine"
	"go.podman.io/podman/v6/pkg/machine/define"
	"go.podman.io/podman/v6/pkg/machine/env"
	"go.podman.io/podman/v6/pkg/machine/shim"
	"go.podman.io/podman/v6/pkg/machine/vmconfigs"
	"github.com/crc-org/machine/libmachine/drivers"
	"github.com/crc-org/machine/libmachine/state"
)

const (
	DefaultMemory  = 8192
	DefaultCPUs    = 4
	DefaultSSHUser = "core"
)

const (
	// from "github.com/crc-org/crc/v2/pkg/crc/constants"
	DaemonVsockPort = 1024
)

type Driver struct {
	*drivers.VMDriver
	VirtioNet bool

	// TODO: add configuration for this in podman machine
	VsockPath       string
	DaemonVsockPort uint
	QemuGAVsockPort uint

	vmConfig   *vmconfigs.MachineConfig
	vmProvider vmconfigs.VMProvider
}

// this func should return the driver by using the provider and machineName
func GetDriverByProviderAndMachineName(provider vmconfigs.VMProvider, machineName string) (*Driver, error) {
	mc, _, err := shim.VMExists(machineName)
	if err != nil {
		return nil, err
	}
	if mc == nil {
		return nil, fmt.Errorf("VM %q does not exist", machineName)
	}

	return &Driver{
		VMDriver: &drivers.VMDriver{
			BaseDriver: &drivers.BaseDriver{
				MachineName: machineName,
			},
			CPU:    DefaultCPUs,
			Memory: DefaultMemory,
		},
		// needed when loading a VM which was created before
		// DaemonVsockPort was introduced
		DaemonVsockPort: DaemonVsockPort,
		vmConfig:        mc,

		vmProvider: provider,
	}, nil
}

func DefaultInitOpts(machineName string) *define.InitOptions {
	initOpts := define.InitOptions{}
	// defaults from cmd/podman/machine/init.go
	initOpts.Name = machineName

	initOpts.CPUS = uint64(DefaultCPUs)
	//initOpts.DiskSize = uint64(???)
	initOpts.Memory = uint64(DefaultMemory)
	initOpts.TimeZone = ""
	initOpts.ReExec = false
	/*
		initOpts.Username = defaultConfig.Machine.User
		initOpts.Image = defaultConfig.Machine.Image
		initOpts.Volumes = defaultConfig.Machine.Volumes.Get()
	*/
	initOpts.Username = DefaultSSHUser
	//initOpts.SSHIdentityPath = d.VMDriver.SSHConfig.IdentityPath
	/* if d.VMDriver.SSHConfig.RemoteUsername != "" {
		initOpts.Username = d.VMDriver.SSHConfig.RemoteUsername
	} */
	initOpts.Image = "" // cli mode will most likely not copy images to a central place
	initOpts.Volumes = []string{}
	initOpts.USBs = []string{}
	initOpts.IgnitionPath = ""
	initOpts.Rootful = false

	return &initOpts
}

<<<<<<< HEAD
||||||| parent of 91fafe0a (deps: Update to podman 6)
func (d *Driver) initOpts() *define.InitOptions {
	initOpts := DefaultInitOpts(d.MachineName)
	initOpts.CPUS = uint64(d.CPU)
	initOpts.DiskSize = uint64(strongunits.ToGiB(strongunits.B(d.DiskCapacity)))
	initOpts.Memory = uint64(d.Memory)
	initOpts.Image = d.getDiskPath()

	return initOpts
}

func (d *Driver) Reload() error {
	vmConfig, _, err := shim.VMExists(d.MachineName, []vmconfigs.VMProvider{d.vmProvider})
	if err != nil {
		return err
	}
	d.vmConfig = vmConfig

	return nil
}

func (d *Driver) Create() error {
	if err := d.PreCreateCheck(); err != nil {
		return err
	}

	// Check if machine already exists
	vmConfig, exists, err := shim.VMExists(d.MachineName, []vmconfigs.VMProvider{d.vmProvider})
	if err != nil {
		return err
	}
	// machine exists, return error
	if exists {
		// overwrite vmConfig if machine already exists?
		d.vmConfig = vmConfig
		return fmt.Errorf("%s: %w", d.MachineName, define.ErrVMAlreadyExists)
	}

	/*
		// check if a system connection already exists
		cons, err := registry.PodmanConfig().ContainersConfDefaultsRO.GetAllConnections()
		if err != nil {
			return err
		}
		for _, con := range cons {
			if con.ReadWrite {
				for _, connection := range []string{initOpts.Name, fmt.Sprintf("%s-root", initOpts.Name)} {
					if con.Name == connection {
						return fmt.Errorf("system connection %q already exists. consider a different machine name or remove the connection with `podman system connection rm`", connection)
					}
				}
			}
		}
	*/

	initOpts := d.initOpts()
	crcPuller := NewCrcImagePuller(d.vmProvider.VMType())
	crcPuller.SetSourceURI(d.ImageSourcePath)
	initOpts.ImagePuller = crcPuller

	for idx, vol := range initOpts.Volumes {
		initOpts.Volumes[idx] = os.ExpandEnv(vol)
	}

	// TODO need to work this back in
	// if finished, err := vm.Init(initOpts); err != nil || !finished {
	// 	// Finished = true,  err  = nil  -  Success! Log a message with further instructions
	// 	// Finished = false, err  = nil  -  The installation is partially complete and podman should
	// 	//                                  exit gracefully with no error and no success message.
	// 	//                                  Examples:
	// 	//                                  - a user has chosen to perform their own reboot
	// 	//                                  - reexec for limited admin operations, returning to parent
	// 	// Finished = *,     err != nil  -  Exit with an error message
	// 	return err
	// }

	err = shim.Init(*initOpts, d.vmProvider)
	if err != nil {
		return err
	}

	/*
		newMachineEvent(events.Init, events.Event{Name: initOpts.Name})
	*/
	fmt.Println("Machine init complete")

	// most likely not needed as libmachine must already be doing this check somehow
	vmConfig, _, err = shim.VMExists(initOpts.Name, []vmconfigs.VMProvider{d.vmProvider})
	if err != nil {
		return err
	}
	d.vmConfig = vmConfig

	return nil
}

=======
func (d *Driver) initOpts() *define.InitOptions {
	initOpts := DefaultInitOpts(d.MachineName)
	initOpts.CPUS = uint64(d.CPU)
	initOpts.DiskSize = uint64(strongunits.ToGiB(strongunits.B(d.DiskCapacity)))
	initOpts.Memory = uint64(d.Memory)
	initOpts.Image = d.getDiskPath()

	return initOpts
}

func (d *Driver) Reload() error {
	vmConfig, _, err := shim.VMExists(d.MachineName)
	if err != nil {
		return err
	}
	d.vmConfig = vmConfig

	return nil
}

func (d *Driver) Create() error {
	if err := d.PreCreateCheck(); err != nil {
		return err
	}

	// Check if machine already exists
	vmConfig, _, err := shim.VMExists(d.MachineName)
	if err != nil {
		return err
	}
	// machine exists, return error
	if vmConfig != nil {
		// overwrite vmConfig if machine already exists?
		d.vmConfig = vmConfig
		return &define.ErrVMAlreadyExists{Name: d.MachineName}
	}

	/*
		// check if a system connection already exists
		cons, err := registry.PodmanConfig().ContainersConfDefaultsRO.GetAllConnections()
		if err != nil {
			return err
		}
		for _, con := range cons {
			if con.ReadWrite {
				for _, connection := range []string{initOpts.Name, fmt.Sprintf("%s-root", initOpts.Name)} {
					if con.Name == connection {
						return fmt.Errorf("system connection %q already exists. consider a different machine name or remove the connection with `podman system connection rm`", connection)
					}
				}
			}
		}
	*/

	initOpts := d.initOpts()
	crcPuller := NewCrcImagePuller(d.vmProvider.VMType())
	crcPuller.SetSourceURI(d.ImageSourcePath)
	initOpts.ImagePuller = crcPuller

	for idx, vol := range initOpts.Volumes {
		initOpts.Volumes[idx] = os.ExpandEnv(vol)
	}

	// TODO need to work this back in
	// if finished, err := vm.Init(initOpts); err != nil || !finished {
	// 	// Finished = true,  err  = nil  -  Success! Log a message with further instructions
	// 	// Finished = false, err  = nil  -  The installation is partially complete and podman should
	// 	//                                  exit gracefully with no error and no success message.
	// 	//                                  Examples:
	// 	//                                  - a user has chosen to perform their own reboot
	// 	//                                  - reexec for limited admin operations, returning to parent
	// 	// Finished = *,     err != nil  -  Exit with an error message
	// 	return err
	// }

	err = shim.Init(*initOpts, d.vmProvider)
	if err != nil {
		return err
	}

	/*
		newMachineEvent(events.Init, events.Event{Name: initOpts.Name})
	*/
	fmt.Println("Machine init complete")

	// most likely not needed as libmachine must already be doing this check somehow
	vmConfig, _, err = shim.VMExists(initOpts.Name)
	if err != nil {
		return err
	}
	d.vmConfig = vmConfig

	return nil
}

>>>>>>> 91fafe0a (deps: Update to podman 6)
func Start(vmConfig *vmconfigs.MachineConfig, vmProvider vmconfigs.VMProvider) error {
	machineName := vmConfig.Name
<<<<<<< HEAD
	dirs, err := env.GetMachineDirs(vmProvider.VMType())
	if err != nil {
		return err
	}
||||||| parent of 91fafe0a (deps: Update to podman 6)
	dirs, err := env.GetMachineDirs(vmProvider.VMType())
	if err != nil {
		return err
	}
	/*
		mc, err := vmconfigs.LoadMachineByName(machineName, dirs)
		if err != nil {
			return err
		}
	*/
=======
	/*
		mc, err := vmconfigs.LoadMachineByName(machineName, dirs)
		if err != nil {
			return err
		}
	*/
>>>>>>> 91fafe0a (deps: Update to podman 6)

	fmt.Printf("Starting machine %q\n", machineName)

	startOpts := machine.StartOptions{
		// Running the e2e tests on ubuntu requires slightly more time for ssh to come up
		MaxBackoffs: 10,
		// The ForwardSockets capabilities roughly indicates if we have a podman machine or a generic VM.
		// For generic VMs, we don’t want to print these `info` messages as they are podman-centric.
		NoInfo: !vmConfig.Capabilities.GetForwardSockets(),
		Quiet:  false,
	}
	slog.Debug("SSH config", "port", vmConfig.SSH.Port, "username", vmConfig.SSH.RemoteUsername, "identity-path", vmConfig.SSH.IdentityPath)

	updateSystemConnection := false
	if err := shim.Start(vmConfig, vmProvider, startOpts, &updateSystemConnection); err != nil {
		return err
	}
	fmt.Printf("Machine %q started successfully\n", machineName)
	//newMachineEvent(events.Start, events.Event{Name: vmName})
	return nil
}

func podmanStatusToCrcState(status define.Status) state.State {
	switch status {
	case define.Running:
		return state.Running
	case define.Stopped:
		return state.Stopped
	case define.Starting:
		return state.Running
	case define.Unknown:
		return state.Error
	}

	// unknown state
	return state.Error
}

// GetState returns the state that the host is in (running, stopped, etc)
func (d *Driver) GetState() (state.State, error) {
	if d.vmConfig == nil {
		return state.Stopped, nil
	}
	status, err := d.vmProvider.State(d.vmConfig, false)
	if err != nil {
		return state.Error, err
	}
	return podmanStatusToCrcState(status), nil
	// piggy back on podman machine state
	//return state.Error, fmt.Errorf("GetState() unimplemented")
}

func (d *Driver) RemoveWithOptions(opts machine.RemoveOptions) error {
	machineName := d.vmConfig.Name
	fmt.Printf("Removing machine %q\n", machineName)
	if err := shim.Stop(d.vmConfig, d.vmProvider, true); err != nil {
		return err
	}

	if err := shim.Remove(d.vmConfig, d.vmProvider, opts); err != nil {
		/* don’t print anything if the user cancelled the removal */
		if errors.Is(err, shim.ErrRemoveUserCancelled) {
			return nil
		}
		return err
	}
	//newMachineEvent(events.Remove, events.Event{Name: vmName})
	fmt.Printf("Machine %q removed successfully\n", machineName)
	return nil
}

// Stop a host gracefully
func (d *Driver) Stop() error {
	fmt.Printf("Stopping machine %q\n", d.vmConfig.Name)
	if err := d.stop(false); err != nil {
		return err
	}
	//newMachineEvent(events.Stop, events.Event{Name: vmName})
	fmt.Printf("Machine %q stopped successfully\n", d.vmConfig.Name)
	return nil
}

func (d *Driver) stop(hardStop bool) error {
	if err := shim.Stop(d.vmConfig, d.vmProvider, hardStop); err != nil {
		return err
	}
	//newMachineEvent(events.Remove, events.Event{Name: vmName})
	return nil
}

func (d *Driver) GetVmConfig() *vmconfigs.MachineConfig {
	return d.vmConfig
}

func (d *Driver) GetVMType() define.VMType {
	return d.vmProvider.VMType()
}

func List(vmstubbers []vmconfigs.VMProvider) ([]*Driver, error) {
	var (
		drivers []*Driver
	)

	for _, s := range vmstubbers {
		dirs, err := env.GetMachineDirs(s.VMType())
		if err != nil {
			return nil, err
		}
		mcs, err := vmconfigs.LoadMachinesInDir(dirs)
		if err != nil {
			return nil, err
		}
		for name := range mcs {
			driver, err := GetDriverByProviderAndMachineName(s, name)
			if err != nil {
				return nil, err
			}

			drivers = append(drivers, driver)
		}
	}

	return drivers, nil
}
