# Shared memory bindings

`SharedMemory` is a thread-safe, process-local key/value store with atomic counters. A host can use it for small amounts of state that scripts or HTTP requests in the same Go process need in common.

The class belongs to the phpscript standard library. A script constructs it without an include:

```php
<?php

$shm = new SharedMemory;
```

## Key/value storage

The store keeps values as strings:

```php
$shm = new SharedMemory;

$shm->set("status", "ready");

if ($shm->has("status")) {
	echo $shm->get("status"); // ready
}

$shm->delete("status");
echo $shm->get("status"); // an empty string
```

`set($key, $value)` stores a value, `get($key)` retrieves that value and `has($key)` tests whether a value or counter exists for the key. `delete($key)` removes both the value and counter for that key and returns whether either one existed. `clear()` removes all values and counters.

## Counters

Counters are separate from string values and start at zero. `incr($key)` atomically increments a counter and returns its new integer value. `count($key)` returns the current value as a string:

```php
$shm = new SharedMemory;

echo $shm->incr("requests"); // 1
echo $shm->incr("requests"); // 2
echo $shm->count("requests"); // "2"
```

The available methods are:

| Method            | Returns                                            |
|-------------------|----------------------------------------------------|
| `set($key, $val)` | no value                                           |
| `get($key)`       | The stored string, or an empty string              |
| `incr($key)`      | The counter's new value, as an int                 |
| `count($key)`     | The counter's current value, as a string           |
| `delete($key)`    | Whether a value or a counter existed under the key |
| `has($key)`       | Whether a value or a counter exists under the key  |
| `clear()`         | no value                                           |

## Sharing state between runtimes

Without a host-provided instance, each `new SharedMemory` creates an empty store. No command in this repository binds one, `phpscript server` included. A script running under any of them gets a store per `new` and reads back its writes alone. To keep state between HTTP requests or other PHP runtimes, create one store in Go and add it to each runtime's context:

```go
shm := core.NewSharedMemory()

// Run this while configuring each new runtime.
rt.SetContext(core.SharedMemoryContext(rt.Context(), shm))
stdlib.Register(rt)
```

Constructing `SharedMemory` in any runtime configured this way resolves to the same Go value:

```php
$shm = new SharedMemory;
$shm->incr("requests");
echo $shm->count("requests");
```

The Go store synchronizes concurrent access and many request runtimes can safely share one instance. Despite its name, this is not operating-system shared memory: its contents are not shared between processes, and the host process drops them when it exits. Use a database or external cache when state must be durable or shared by more than one application process.

## APCu functions

The `apcu_*` functions use the runtime's `SharedMemory` binding: `apcu_store`, `apcu_fetch`, `apcu_add`, `apcu_exists`, `apcu_delete`, `apcu_inc`, `apcu_dec`, `apcu_cas`, `apcu_entry`, `apcu_clear_cache`, `apcu_enabled`, `apcu_cache_info`, `apcu_key_info` and `apcu_sma_info`. A host-bound store receives every write, and each runtime without one keeps a process-local store of its own. Values are copied on store and fetch, and a positive `$ttl` expires an entry after that many seconds.
