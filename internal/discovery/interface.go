package discovery

import (
	"fmt"
	"net"
	"strings"
)

func DefaultInterface() (*net.Interface, error) {

	ifaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}

	for _, ifi := range ifaces {

		if ifi.Flags&net.FlagUp == 0 {
			continue
		}

		if ifi.Flags&net.FlagMulticast == 0 {
			continue
		}

		if ifi.Flags&net.FlagLoopback != 0 {
			continue
		}

		name := strings.ToLower(ifi.Name)

		// حذف Adapterهای مجازی
		if strings.Contains(name, "virtualbox") ||
			strings.Contains(name, "vmware") ||
			strings.Contains(name, "tunnel") ||
			strings.Contains(name, "hyper-v") {

			continue
		}

		addrs, err := ifi.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {

			ipNet, ok := addr.(*net.IPNet)
			if !ok {
				continue
			}

			ip := ipNet.IP

			// فقط IPv4
			if ip.To4() == nil {
				continue
			}

			// حذف VirtualBox Host Only
			if ip.To4()[0] == 192 &&
				ip.To4()[1] == 168 &&
				ip.To4()[2] == 56 {

				continue
			}

			return &ifi, nil
		}
	}

	return nil, fmt.Errorf("no suitable interface found")
}
