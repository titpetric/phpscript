package ps

import (
	"github.com/titpetric/phpscript/runner"
)

// area pairs an area name with the installer that fills it.
type area struct {
	Name      string
	Profile   runner.Profile
	Installer func(*runner.Runtime)
}

// Areas lists every named area with the installer that mounts it.
var Areas = []area{
	{Name: `Runtime\PS\Core\Arrays`, Profile: runner.ProfileSecure, Installer: registerArrays},
	{Name: `Runtime\PS\Core\Arrays\Sets`, Profile: runner.ProfileSecure, Installer: registerArraySets},
	{Name: `Runtime\PS\Core\Arrays\Sort`, Profile: runner.ProfileSecure, Installer: registerArraySort},
	{Name: `Runtime\PS\Auth`, Profile: runner.ProfileSecure, Installer: RegisterAuth},
	{Name: `Runtime\PS\Core\Closure`, Profile: runner.ProfileSecure, Installer: registerClosure},
	{Name: `Runtime\PS\Compat`, Profile: runner.ProfileSecure, Installer: RegisterCompat},
	{Name: `Runtime\PS\Crypto`, Profile: runner.ProfileSecure, Installer: RegisterCrypto},
	{Name: `Runtime\PS\Crypto\Random`, Profile: runner.ProfileSecure, Installer: RegisterRandom},
	{Name: `Runtime\PS\Crypto\Hash`, Profile: runner.ProfileSecure, Installer: RegisterHash},
	{Name: `Runtime\PS\Crypto\Identifiers`, Profile: runner.ProfileSecure, Installer: RegisterIdentifiers},
	{Name: `Runtime\PS\Database`, Profile: runner.ProfileSecure, Installer: RegisterDatabase},
	{Name: `Runtime\PS\Core\Defer`, Profile: runner.ProfileSecure, Installer: RegisterDefer},
	{Name: `Runtime\PS\Core\Encoding`, Profile: runner.ProfileSecure, Installer: registerEncoding},
	{Name: `Runtime\PS\Core\Env`, Profile: runner.ProfileSecure, Installer: registerEnvironment},
	{Name: `Runtime\PS\Files`, Profile: runner.ProfileSecure, Installer: RegisterFiles},
	{Name: `Runtime\PS\GD`, Profile: runner.ProfileSecure, Installer: RegisterGD},
	{Name: `Runtime\PS\HTTP`, Profile: runner.ProfileSecure, Installer: RegisterHTTP},
	{Name: `Runtime\PS\HTTP\Files`, Profile: runner.ProfileSecure, Installer: registerFiles},
	{Name: `Runtime\PS\Info`, Profile: runner.ProfileSecure, Installer: RegisterInfo},
	{Name: `Runtime\PS\Internals`, Profile: runner.ProfileSecure, Installer: RegisterInternals},
	{Name: `Runtime\PS\Core\JSON`, Profile: runner.ProfileSecure, Installer: registerJSON},
	{Name: `Runtime\PS\Core\Lang`, Profile: runner.ProfileSecure, Installer: registerLang},
	{Name: `Runtime\PS\Core\Limits`, Profile: runner.ProfileSecure, Installer: registerLimits},
	{Name: `Runtime\PS\Core\Log`, Profile: runner.ProfileSecure, Installer: registerLog},
	{Name: `Runtime\PS\Mail`, Profile: runner.ProfileSecure, Installer: RegisterMail},
	{Name: `Runtime\PS\Core\Math`, Profile: runner.ProfileSecure, Installer: registerMath},
	{Name: `Runtime\PS\Core\Mbstring`, Profile: runner.ProfileSecure, Installer: registerMultibyte},
	{Name: `Runtime\PS\Core\Output`, Profile: runner.ProfileSecure, Installer: registerOutput},
	{Name: `Runtime\PS\Exec`, Profile: runner.ProfileExec, Installer: RegisterPExec},
	{Name: `Runtime\PS\Core\Platform`, Profile: runner.ProfileSecure, Installer: registerPlatform},
	{Name: `Runtime\PS\Core\Reflect`, Profile: runner.ProfileSecure, Installer: registerReflection},
	{Name: `Runtime\PS\Regexp`, Profile: runner.ProfileSecure, Installer: RegisterRegexp},
	{Name: `Runtime\PS\Router`, Profile: runner.ProfileSecure, Installer: RegisterRouter},
	{Name: `Runtime\PS\HTTP\SAPI`, Profile: runner.ProfileSecure, Installer: RegisterRequest},
	{Name: `Runtime\PS\Session`, Profile: runner.ProfileSecure, Installer: RegisterSession},
	{Name: `Runtime\PS\Core\SharedMemory`, Profile: runner.ProfileSecure, Installer: RegisterSharedMemory},
	{Name: `Runtime\PS\Core\Shutdown`, Profile: runner.ProfileSecure, Installer: RegisterShutdown},
	{Name: `Runtime\PS\Core\Sleep`, Profile: runner.ProfileSecure, Installer: registerSleep},
	{Name: `Runtime\PS\Span`, Profile: runner.ProfileSecure, Installer: RegisterSpan},
	{Name: `Runtime\PS\Core\Strings`, Profile: runner.ProfileSecure, Installer: registerStrings},
	{Name: `Runtime\PS\Core\Strings\Compare`, Profile: runner.ProfileSecure, Installer: registerStringCompare},
	{Name: `Runtime\PS\Time`, Profile: runner.ProfileSecure, Installer: RegisterTime},
	{Name: `Runtime\PS\Core\Tokenizer`, Profile: runner.ProfileSecure, Installer: registerTokenizer},
	{Name: `Runtime\PS\Core\Yaml`, Profile: runner.ProfileSecure, Installer: registerYAML},
}
