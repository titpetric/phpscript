# The __PHP_Incomplete_Class class

(PHP 4 >= 4.0.1, PHP 5, PHP 7, PHP 8)

## Introduction

Object produced by `unserialize()` for a class that is not defined, or that is not listed in the `allowed_classes` option.

The object holds a `__PHP_Incomplete_Class_Name` property naming the class PHP could not build. Since PHP 7.2.0, `is_object()` answers true for one.

## Class synopsis

```php
#[\AllowDynamicProperties]
final class __PHP_Incomplete_Class {

}
```

## Status

- phpscript declares no `__PHP_Incomplete_Class` class.
- `unserialize()` returns an object named `__PHP_Incomplete_Class` when a serialized class is undefined or excluded by `allowed_classes`. It holds `__PHP_Incomplete_Class_Name` and the serialized properties.
- phpscript reads those stored properties directly. PHP refuses property reads on an incomplete object. `get_object_vars()` and `serialize()` return the same property set in both.
