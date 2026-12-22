# Types

| PHP language-reference feature           | Status                | Notes                                                                                                                                                      |
|------------------------------------------|-----------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `null`, `bool`, `int`, `float`, `string` | Compatibility         | Scalar values are dynamically typed.                                                                                                                       |
| Arrays                                   | Partial compatibility | One runtime array type implements ordered list and associative-array behavior.                                                                             |
| Objects                                  | Partial compatibility | The runtime supports phpscript and Go-backed objects.                                                                                                      |
| Callable values                          | Partial compatibility | Supported APIs invoke closures, function names, and bound methods.                                                                                         |
| Type declarations                        | Parsed, not enforced  | Parameter, return, property, union and `mixed` declarations parse; the linter reads them and the runtime ignores them. Intersection types are unavailable. |
| Resources                                | Partial compatibility | Some filesystem APIs return host-backed file values; PHP resource semantics are not general-purpose.                                                       |

Values are dynamically typed. The runtime performs PHP-like truthiness and numeric/string coercion for its supported operators, but does not cover PHP's conversion rules in full.

A file that imported `Runtime\Go` holds one type php has no name for: a [typed value](../extensions/go-runtime.md#typed-values), a number with one of go's sized widths. `int8(300)` answers an int8 holding 44, arithmetic wraps at the width, and `var_dump` names the width.

## Scalar types

```php
$nothing = null;
$enabled = true;
$count = 10;
$ratio = 1.5;
$name = "Ada";
```

A script writes an integer literal in any of PHP's bases, and the underscore separator groups digits in each base. A float takes a fractional part, an exponent, or both. An integer literal too large for an int becomes a float, as in PHP.

```php
$decimal = 1_000_000;
$hex = 0x1F;        // 31
$binary = 0b1010;   // 10
$octal = 0o17;      // 15, also written 017
$mode = 0644;       // 420, the form a chmod() argument takes
$float = 1.5e3;     // 1500.0
```

## Strings

A single-quoted literal holds the characters between the quotes, and only `\'` and `\\` are escapes. A double-quoted literal decodes the C-style escapes and the numeric forms (`\x41`, `\101`, `\u{1F600}`), and evaluates the variables written into it.

An expression embeds directly in simple syntax: a bare `$name`, a `$name[key]` subscript, or one level of `$name->prop`:

```php
$name = "Ada";
$row = array("id" => 7);
$user = new User("Ada");

echo "hello $name\n";           // hello Ada
echo "row $row[id]\n";          // row 7, the bare word is a string key
echo "user $user->name\n";      // user Ada
```

A subscript in simple syntax takes a single token: a bare word, a number, or a variable. Everything else goes in braces, which re-enter PHP and take an ordinary expression:

```php
echo "first {$row['id']}\n";
echo "deep {$rows['a']['b']}\n";
echo "call {$user->label()}\n";
```

The braces close on the matching brace, and a key holding one is safe: `"{$rows['}']}"` reads the key `}`. A dollar sign that starts no name is literal text, `\$` is a dollar, and a single-quoted literal never interpolates. The runtime converts each embedded expression to a string the way `.` converts the expression. An interpolated literal and the matching concatenation produce the same string.

The forms `${name}` and `${name[$k]}` read as a variable reference. The `${expression}` form does not: in PHP it names the variable the expression returns, which needs `$$name`. That form is refused by decision. PHP deprecated `${name}` and `${name[$k]}` in 8.2 and removes them in 9. `{$name}` keeps working.

## Arrays

The parser takes both PHP array forms, and phpscript additionally accepts `{...}` as an array literal.

```php
$list = ["a", "b"];
$map = array("name" => "Ada");
$extended = {"name" => "Ada"}; // phpscript only
```

### Keys

An array key is an int or a string, and a value a script writes between the brackets becomes one of the two, as in PHP. `null` is the empty string, `true` and `false` are `1` and `0`, and a float truncates toward zero: `$a[1.7]` and `$a[1]` are a single entry.

A string becomes an int key only when it writes that integer canonically, which means it reads back identically from the integer it would become:

| Key                     | Stored as | Why                       |
|-------------------------|-----------|---------------------------|
| `"12"`, `"0"`, `"-2"`   | `int`     | canonical                 |
| `"08"`, `"007"`         | `string`  | leading zeros             |
| `"+1"`                  | `string`  | an explicit plus          |
| `"-0"`                  | `string`  | the integer prints as `0` |
| `" 1"`, `"1 "`          | `string`  | surrounding space         |
| `"1.0"`, `"1e3"`        | `string`  | float syntax              |
| `"9223372036854775808"` | `string`  | past `PHP_INT_MAX`        |

So `$a["08"]` and `$a[8]` are two entries. The comparison is exact: a form field or a database column named `"007"` must survive a round trip through an array without becoming `7`.

## Type casting

phpscript implements the casts `(bool)`, `(boolean)`, `(int)`, `(integer)`, `(float)`, `(double)`, `(real)`, `(string)`, `(array)` and `(object)`. PHP's `(unset)` cast is not implemented.

`(object)` builds a [`stdClass`](../predefined-interfaces-and-classes/README.md) whose properties are the array's entries, with an integer key becoming a property named for its digits: a scalar lands under `scalar`, null produces an empty object, and an object comes back unchanged. `(array)` reads the properties out in the object's own read order. A digit-named property is an integer key again, and a cast round trip of a list is a list.

Two divergences, both following from decisions made elsewhere. Neither direction copies: PHP copies the array, because arrays are values there, whereas here they are handles, and source and result share a nested array. `(array)` uses the plain property name where PHP prefixes a private or protected one with the declaring class, because phpscript enforces no visibility. A key holding a NUL byte is a key no script could index.
