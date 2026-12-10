package firewall

import "os"

// detectHostNetwork reports whether we share the host's
// network namespace (docker network_mode: host).
func detectHostNetwork() bool {
	for _, f := range []string{
		"/proc/sys/net/core/netdev_max_backlog",
		"/proc/sys/net/core/message_cost",
	} {
		if _, err := os.Stat(f); err != nil {
			return false
		}
	}
	return true
}
