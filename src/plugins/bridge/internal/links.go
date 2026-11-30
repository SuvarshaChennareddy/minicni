package internal

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net"
	"syscall"

	"github.com/suvarshachennareddy/minicni/common/netns"
	"github.com/vishvananda/netlink"
)

func makeBridge(name string) (netlink.Link, error) {
	bridge := &netlink.Bridge{LinkAttrs: netlink.LinkAttrs{Name: name}}
	err := netlink.LinkAdd(bridge)
	if err != nil {
		return nil, err
	}

	return bridge, nil
}

// TODO: should we assign mac addresses?
func makeVethPair(vethName, vethPeerName string) (veth, vethPeer netlink.Link, err error) {
	vethTmp := netlink.NewVeth(netlink.LinkAttrs{Name: vethName})
	vethTmp.PeerName = vethPeerName

	if err := netlink.LinkAdd(vethTmp); err != nil {
		return nil, nil, err
	}

	veth, err = netlink.LinkByName(vethTmp.Attrs().Name)
	if err != nil {
		return nil, nil, err
	}

	vethPeer, err = netlink.LinkByName(vethTmp.PeerName)
	if err != nil {
		return nil, nil, err
	}

	return veth, vethPeer, nil
}

func addLinkToNetns(veth netlink.Link, netnsPath string) error {
	fd, err := netns.GetNetnsFd(netnsPath)
	if err != nil {
		return err
	}

	defer syscall.Close(fd)

	return netlink.LinkSetNsFd(veth, fd)
}

func generateVethPairNames(containerID, ifname string) (string, string) {
	sum := sha256.Sum256([]byte(containerID + "-" + ifname))
	veth := "veth" + hex.EncodeToString(sum[:])[:8]

	return veth, veth + "p"
}

func checkBridge(bridge netlink.Link) error {
	if bridge.Type() != "bridge" {
		return fmt.Errorf("%s is not a bridge", bridge.Attrs().Name)
	}

	// we do not check mac address because it could change

	return nil
}

func checkHostVeth(bridge netlink.Link, vethContainer netlink.Link, interfaceName, macAddress string) error {
	vethHost, err := netlink.LinkByName(interfaceName)
	if err != nil {
		return err
	}

	if vethHost.Type() != "veth" {
		return fmt.Errorf("%s is not a veth", interfaceName)
	}

	if vethHost.Attrs().HardwareAddr.String() != macAddress {
		return fmt.Errorf("recorded mac address %s for %s is incorrect", macAddress, interfaceName)
	}

	if vethHost.Attrs().MasterIndex != bridge.Attrs().Index {
		return fmt.Errorf("host end of veth is not attached to bridge")
	}

	peerIndex, err := netlink.VethPeerIndex(vethHost.(*netlink.Veth))
	if err != nil {
		return fmt.Errorf("could not get peer index of %s: %v", interfaceName, err)
	}

	if peerIndex != vethContainer.Attrs().Index {
		return fmt.Errorf("peer of %s has index %d, expected container interface %s with index %d",
			interfaceName, peerIndex, vethContainer.Attrs().Name, vethContainer.Attrs().Index)
	}

	return nil
}

func checkContainerVeth(vethContainer netlink.Link, ipAddresses []netlink.Addr, givenIpAddress net.IP, macAddress string) error {
	if vethContainer.Type() != "veth" {
		return fmt.Errorf("%s is not a veth", vethContainer.Attrs().Name)
	}

	if vethContainer.Attrs().HardwareAddr.String() != macAddress {
		return fmt.Errorf("recorded mac address %s for %s is incorrect", macAddress, vethContainer.Attrs().Name)
	}

	found := false
	for i := range ipAddresses {
		if ipAddresses[i].IP.Equal(givenIpAddress) {
			found = true
			break
		}
	}

	if !found {
		return fmt.Errorf("ip address %s is not associated with interface %s", givenIpAddress.String(), vethContainer.Attrs().Name)
	}

	return nil
}
