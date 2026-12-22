package config

import (
	"fmt"
	"path/filepath"
)

// Check reports whatever would stop a server from starting under this configuration, checking nothing that would start one.
func (c Config) Check(filename, root string) error {
	if err := c.Test.Check(filename); err != nil {
		return err
	}
	if err := c.Telemetry.Check(); err != nil {
		return err
	}
	if err := c.Runner.Check(); err != nil {
		return err
	}

	if len(c.VirtualHost) > 0 {
		if !c.HasRoutePrefixes() {
			if root != "" {
				return ErrRootWithVirtualHosts(root)
			}
			return c.CheckVirtualHosts()
		}
		if err := c.CheckVirtualHosts(); err != nil {
			return err
		}
		if root == "" {
			root = "."
		}
		for _, host := range c.VirtualHost {
			if host.Normalize().RoutePrefix == "/" {
				return nil
			}
		}
		documentRoot := c.DocumentRoot
		if documentRoot == "" {
			documentRoot = "public"
		}
		if err := statDir(filepath.Join(root, documentRoot)); err == nil {
			return c.CheckRoot(root)
		}
		return nil
	}

	if root == "" {
		root = "."
	}
	return c.CheckRoot(root)
}

// ErrRootWithVirtualHosts refuses a root beside a list of virtual hosts.
func ErrRootWithVirtualHosts(root string) error {
	return fmt.Errorf("server: the configuration lists virtual hosts, which name their own roots; %q on the command line has no virtual host to belong to", root)
}
