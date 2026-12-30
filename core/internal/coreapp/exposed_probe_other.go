//go:build !darwin && !windows

package coreapp

// probeExposedPort is a no-op where the wildcard bind itself fails when any
// process holds the port.
func probeExposedPort(string) error {
	return nil
}
