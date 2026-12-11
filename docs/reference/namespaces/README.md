# Namespaces

| PHP language-reference feature     | Status                | Notes                                                                             |
|------------------------------------|-----------------------|-----------------------------------------------------------------------------------|
| Defining namespaces                | Partial compatibility | The parser accepts only one semicolon-delimited namespace at the start of a file. |
| Sub-namespaces                     | Compatibility         | Qualified names with `\` resolve.                                                 |
| More than one namespace per file   | Not implemented       | Braced namespaces and repeated declarations are unavailable.                      |
| Relative and fully-qualified names | Partial compatibility | Current-namespace and leading-`\` names resolve; `namespace\Name` is unavailable. |
| Aliasing and importing             | Compatibility         | `use A\B\C;` and `use A\B\C as D;` alias a name for the rest of the file.         |
| `__NAMESPACE__`                    | Compatibility         | Resolves to the current namespace name.                                           |
| Function fallback                  | Compatibility         | Unqualified calls fall back from the current namespace to global functions.       |

## Defining a namespace

The declaration must be the first PHP statement. A namespaced file may contain only class and function declarations.

```php
<?php
namespace App\Model;

class User
{
}
```

## Name resolution

Class names are relative to the current namespace unless they begin with `\`. Unqualified function calls try the current namespace first and global scope second.

## Importing

`use` aliases a fully-qualified name to its last segment, or to an explicit alias. The alias applies to each name resolved in the rest of the file, including the head of a longer name.

```php
<?php
namespace App;

use Composer\Autoload\ClassLoader;
use Acme\Greeting\Formal as Greeter;

class Bootstrap
{
    function loader() {
        return new ClassLoader();          // Composer\Autoload\ClassLoader
    }

    function greeter() {
        return new Greeter();              // Acme\Greeting\Formal
    }
}
```

The parser accepts `use function` and `use const` alike. Aliasing works the same way.

## Autoloading

A tree answers its classes from the map `phpscript install` and `phpscript update` write to `ext/autoload.json`. The map names the file for each class. The runtime discovers a miss below the map's roots. [`phpscript use code <path>`](../cli/use.md) records a local root beside `ext/`. The runtime reads the map with no `runner.include` and no separate loader.

Register a further loader with `spl_autoload_register()`, which accepts every PHP callable spelling: a closure, a function name, `"Class::method"`, or `array($object, "method")`. `spl_autoload_unregister()` removes it again, matching the callable's name. Identity does not matter. Calling `spl_autoload_register()` without a callback installs phpscript's default loader, which lowercases the class name and resolves it as a `.php` file on the include path.

phpscript interprets composer's generated autoloader as-is: `require "vendor/autoload.php"` runs `vendor/composer/ClassLoader.php` through the same interpreter as any other PHP, registers its `loadClass` method, and resolves PSR-4 and classmap entries from `composer.json`. No part of composer is special-cased in the runtime. See [phpscript-demos/dbadmin](https://github.com/titpetric/phpscript-demos/tree/main/dbadmin) for a working application.
