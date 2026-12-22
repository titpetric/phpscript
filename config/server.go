package config

// Server is the YAML spelling of platform.Options: everything a configuration
// file gets to say about the platform `phpscript server` runs on. The options
// the platform takes from the process and not from a file, such as the
// configuration filesystem a composed service embeds, are not part of it. Nor
// is the recorder: that one is the top level telemetry block, which
// Config.PlatformOptions applies.
type Server struct {
	// Addr is the address the HTTP server listens on.
	Addr string `yaml:"addr"`

	// RoutePrefix mounts an application tree under the main server's URL space
	// instead of listening on its own address. The root phpscript.yml keeps
	// the only listener; child trees name the prefix they answer on.
	RoutePrefix string `yaml:"route_prefix"`

	// Quiet turns down platform lifecycle logging.
	Quiet bool `yaml:"quiet"`

	// Modules limits which platform modules load, by name. An empty list
	// loads every one.
	Modules []string `yaml:"modules"`

	// PidFile is the file the server records its process id in, and the one
	// -s reload reads it back from. Empty writes none. Its path resolves
	// against the working directory and-s needs the same -w.
	PidFile string `yaml:"pid_file"`
}

// Options returns the platform options this block describes, without a recorder configured. Callers want Config.PlatformOptions, which adds one.
func (s Server) Options() *PlatformOptions {
	return &PlatformOptions{
		ServerAddr: s.Addr,
		Quiet:      s.Quiet,
		Modules:    s.Modules,
		PidFile:    s.PidFile,
	}
}
