// Package assets embeds the same unit shipped for standalone installations.
package assets

import _ "embed"

//go:embed sbts-subscription.service
var subscriptionUnit string

// ManagedSubscription distinguishes an installed unit from a standalone copy.
func ManagedSubscription() []byte {
	return []byte("# Managed by sbts install\n" + subscriptionUnit)
}
