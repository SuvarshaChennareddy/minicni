package internal

import (
	"fmt"
	"net"

	"github.com/suvarshachennareddy/minicni/common/netns"
	"github.com/suvarshachennareddy/minicni/plugins/internal/skel"
	"github.com/vishvananda/netlink"
)

// changeMacAddress changes mac address and returns the original value
func changeMacAddress(cniArgs *skel.CmdArgs, newAddress string) (string, error) {
	var containerIf netlink.Link

	err := netns.NetNsExecute(cniArgs.CniNetNs, func(_ string) error {
		var innerErr error

		containerIf, innerErr = netlink.LinkByName(cniArgs.CniIfname)
		if innerErr != nil {
			return innerErr
		}

		hardwareAddress, innerErr := net.ParseMAC(newAddress)
		if innerErr != nil {
			return innerErr
		}

		innerErr = netlink.LinkSetHardwareAddr(containerIf, hardwareAddress)
		if innerErr != nil {
			return innerErr
		}

		return nil
	})

	if err != nil {
		return "", fmt.Errorf("could not change mac address: %v", err)
	}

	return containerIf.Attrs().HardwareAddr.String(), nil
}

func checkMacAddress(cniArgs *skel.CmdArgs, givenAddress string) error {
	var containerIf netlink.Link

	err := netns.NetNsExecute(cniArgs.CniNetNs, func(_ string) error {
		var innerErr error

		containerIf, innerErr = netlink.LinkByName(cniArgs.CniIfname)
		if innerErr != nil {
			return innerErr
		}

		return nil
	})

	if err != nil {
		return fmt.Errorf("could not check mac address: %v", err)
	}

	foundAddress := containerIf.Attrs().HardwareAddr.String()
	if foundAddress != givenAddress {
		return fmt.Errorf("mac address found %v, expected: %v", foundAddress, givenAddress)
	}

	return nil
}
