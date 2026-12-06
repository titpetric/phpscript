package stdlib

// Blank imports wire the standard binding packages into any binary that uses
// stdlib: stdlib/go/bindings holds every go area, each one installed by an
// import statement, and each ps package contributes its installer through
// runner.RegisterArea in its init(). Mount runs the installers. A host
// needing a different set constructs its Runtime without this package, or
// passes extra bindings to Register.
import (
	_ "github.com/titpetric/phpscript/stdlib/go/bindings"
	_ "github.com/titpetric/phpscript/stdlib/ps/auth"
	_ "github.com/titpetric/phpscript/stdlib/ps/compat"
	_ "github.com/titpetric/phpscript/stdlib/ps/core"
	_ "github.com/titpetric/phpscript/stdlib/ps/crypto"
	_ "github.com/titpetric/phpscript/stdlib/ps/database"
	_ "github.com/titpetric/phpscript/stdlib/ps/files"
	_ "github.com/titpetric/phpscript/stdlib/ps/gd"
	_ "github.com/titpetric/phpscript/stdlib/ps/http"
	_ "github.com/titpetric/phpscript/stdlib/ps/info"
	_ "github.com/titpetric/phpscript/stdlib/ps/internals"
	_ "github.com/titpetric/phpscript/stdlib/ps/mail"
	_ "github.com/titpetric/phpscript/stdlib/ps/pexec"
	_ "github.com/titpetric/phpscript/stdlib/ps/regexp"
	_ "github.com/titpetric/phpscript/stdlib/ps/runtime"
	_ "github.com/titpetric/phpscript/stdlib/ps/session"
	_ "github.com/titpetric/phpscript/stdlib/ps/span"
	_ "github.com/titpetric/phpscript/stdlib/ps/time"
)
