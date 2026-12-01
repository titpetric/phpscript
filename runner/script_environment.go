package runner

import (
	"os"
	"strings"
)

// InfrastructurePrefix names the variables that configure phpscript and the
// platform it runs on: connection strings, the listen address, the telemetry
// block. They are the host's configuration: getenv() does not answer those
// variables; no tenant can read the operator's connection strings.
const InfrastructurePrefix = "PLATFORM_"

// ScriptEnvironment returns the environment scripts read with getenv().
//
// A nil environment means the process environment, as in a CLI run. A host
// that configured one passes it instead. Either way ScriptEnvironment drops the
// infrastructure variables.
func ScriptEnvironment(environment []string) map[string]string {
	if environment == nil {
		environment = os.Environ()
	}
	env := make(map[string]string, len(environment))
	for _, entry := range environment {
		name, value, _ := strings.Cut(entry, "=")
		if name == "" || strings.HasPrefix(name, InfrastructurePrefix) {
			continue
		}
		env[name] = value
	}
	return env
}
