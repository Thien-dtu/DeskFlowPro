//go:build linux
// +build linux

package service

// Run runs the application (on Linux, just runs directly)
func Run(runFunc func() error) error {
	return runFunc()
}

// Install is not implemented on Linux (use systemd service file)
func Install() error {
	return nil
}

// Uninstall is not implemented on Linux (use systemd)
func Uninstall() error {
	return nil
}

// Start is not implemented on Linux (use systemd)
func Start() error {
	return nil
}

// Stop is not implemented on Linux (use systemd)
func Stop() error {
	return nil
}
