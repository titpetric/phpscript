package ps

import (
	"sync"
	"weak"

	"github.com/titpetric/phpscript/internal/phpval"
	"github.com/titpetric/phpscript/model"
	"github.com/titpetric/phpscript/modelutil"
	"github.com/titpetric/phpscript/runner"
)

var apcuStores = struct {
	mu     sync.Mutex
	stores map[weak.Pointer[runner.Runtime]]*SharedMemory
}{stores: make(map[weak.Pointer[runner.Runtime]]*SharedMemory)}

func sharedStoreFor(rt *runner.Runtime) *SharedMemory {
	if store, _ := rt.Context().Value(sharedMemoryKey{}).(*SharedMemory); store != nil {
		return store
	}
	apcuStores.mu.Lock()
	defer apcuStores.mu.Unlock()
	key := weak.Make(rt)
	if store := apcuStores.stores[key]; store != nil {
		return store
	}
	if len(apcuStores.stores) > 128 {
		for weakKey := range apcuStores.stores {
			if weakKey.Value() == nil {
				delete(apcuStores.stores, weakKey)
			}
		}
	}
	store := NewSharedMemory()
	apcuStores.stores[key] = store
	return store
}

func registerAPCu(rt *runner.Runtime) {
	rt.RegisterFunc("apcu_store", func(key any, args ...any) any {
		store := sharedStoreFor(rt)
		if modelutil.IsCollection(key) {
			ttl := int64(0)
			if len(args) > 1 {
				ttl = phpval.Int(args[1])
			}
			failed := model.NewArray()
			modelutil.RangeValues(key, func(k, v any) bool {
				store.apcuStoreValue(phpval.String(k), v, ttl)
				return true
			})
			return failed
		}
		value := any(nil)
		if len(args) > 0 {
			value = args[0]
		}
		ttl := int64(0)
		if len(args) > 1 {
			ttl = phpval.Int(args[1])
		}
		return store.apcuStoreValue(phpval.String(key), value, ttl)
	})
	rt.RegisterFunc("apcu_add", func(key any, args ...any) any {
		store := sharedStoreFor(rt)
		if modelutil.IsCollection(key) {
			ttl := int64(0)
			if len(args) > 1 {
				ttl = phpval.Int(args[1])
			}
			failed := model.NewArray()
			modelutil.RangeValues(key, func(k, v any) bool {
				name := phpval.String(k)
				if !store.apcuAddValue(name, v, ttl) {
					failed.Append(name)
				}
				return true
			})
			return failed
		}
		value := any(nil)
		if len(args) > 0 {
			value = args[0]
		}
		ttl := int64(0)
		if len(args) > 1 {
			ttl = phpval.Int(args[1])
		}
		return store.apcuAddValue(phpval.String(key), value, ttl)
	})
	rt.RegisterFunc("apcu_fetch", func(key any, rest ...any) any {
		store := sharedStoreFor(rt)
		if modelutil.IsCollection(key) {
			out := model.NewArray()
			modelutil.RangeValues(key, func(_, item any) bool {
				name := phpval.String(item)
				if value, ok := store.apcuFetchValue(name); ok {
					out.Set(name, value)
				}
				return true
			})
			return out
		}
		if value, ok := store.apcuFetchValue(phpval.String(key)); ok {
			return value
		}
		return false
	})
	rt.RegisterFunc("apcu_exists", func(key any) any {
		store := sharedStoreFor(rt)
		if modelutil.IsCollection(key) {
			out := model.NewArray()
			modelutil.RangeValues(key, func(_, item any) bool {
				name := phpval.String(item)
				if store.apcuExistsValue(name) {
					out.Set(name, true)
				}
				return true
			})
			return out
		}
		return store.apcuExistsValue(phpval.String(key))
	})
	rt.RegisterFunc("apcu_delete", func(key any) any {
		store := sharedStoreFor(rt)
		if modelutil.IsCollection(key) {
			failed := model.NewArray()
			modelutil.RangeValues(key, func(_, item any) bool {
				name := phpval.String(item)
				if !store.apcuDeleteValue(name) {
					failed.Append(name)
				}
				return true
			})
			return failed
		}
		return store.apcuDeleteValue(phpval.String(key))
	})
	rt.RegisterFunc("apcu_inc", func(key string, args ...any) any {
		return apcuChangeCounter(sharedStoreFor(rt), key, args, 1)
	})
	rt.RegisterFunc("apcu_dec", func(key string, args ...any) any {
		return apcuChangeCounter(sharedStoreFor(rt), key, args, -1)
	})
	rt.RegisterFunc("apcu_cas", func(key string, old, new any) bool {
		return sharedStoreFor(rt).apcuCAS(phpval.String(key), phpval.Int(old), phpval.Int(new))
	})
	rt.RegisterFunc("apcu_clear_cache", func() bool {
		sharedStoreFor(rt).apcuClearValues()
		return true
	})
	rt.RegisterFunc("apcu_enabled", func() bool { return true })
	rt.RegisterFunc("apcu_entry", func(key string, generator any, ttl ...any) (any, error) {
		store := sharedStoreFor(rt)
		if value, ok := store.apcuFetchValue(key); ok {
			return value, nil
		}
		fn, ok := rt.Callable(generator)
		if !ok {
			return nil, &serializeError{message: "apcu_entry(): argument #2 ($generator) must be callable"}
		}
		value, err := fn(key)
		if err != nil {
			return nil, err
		}
		seconds := int64(0)
		if len(ttl) > 0 {
			seconds = phpval.Int(ttl[0])
		}
		store.apcuStoreValue(key, value, seconds)
		return value, nil
	})
	rt.RegisterFunc("apcu_cache_info", func(limited ...any) *model.Array {
		return sharedStoreFor(rt).apcuCacheInfo()
	})
	rt.RegisterFunc("apcu_sma_info", func(limited ...any) *model.Array {
		return sharedStoreFor(rt).apcuSMAInfo()
	})
	rt.RegisterFunc("apcu_key_info", func(key string) any {
		return sharedStoreFor(rt).apcuKeyInfo(key)
	})
}

func apcuChangeCounter(store *SharedMemory, key string, args []any, direction int64) any {
	step := int64(1)
	if len(args) > 0 && args[0] != nil {
		step = phpval.Int(args[0])
	}
	ttl := int64(0)
	if len(args) > 2 && args[2] != nil {
		ttl = phpval.Int(args[2])
	}
	value, ok := store.apcuIncrement(key, step*direction, ttl)
	if !ok {
		return false
	}
	return value
}
