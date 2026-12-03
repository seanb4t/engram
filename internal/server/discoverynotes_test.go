// SPDX-License-Identifier: Apache-2.0
// Copyright 2026 Sean Brandt

package server

// validateStoreDiscovery runs the store_discovery argument checks with the
// registry defaults, for the tests that predate the per-deps limits.
func validateStoreDiscovery(a storeDiscoveryArgs) error {
	_, err := (&deps{}).validateStoreDiscovery(a)
	return err
}
