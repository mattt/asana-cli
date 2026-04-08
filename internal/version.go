package internal

// version is set at link time via -ldflags "-X github.com/mattt/asana-cli/internal.version=...".
var version string

// Version returns the CLI release version, or "dev" when not set at build time.
func Version() string {
	if version == "" {
		return "dev"
	}
	return version
}
