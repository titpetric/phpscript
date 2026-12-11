package runner

import (
	"github.com/titpetric/phpscript/model"
)

// objectError holds a thrown declared-class instance and records its one class.
type objectError struct {
	object *model.Object
}

func newObjectError(obj *model.Object) *objectError {
	return &objectError{object: obj}
}

func (e *objectError) Error() string {
	if e.object == nil {
		return "uncaught exception"
	}
	name := "object"
	if e.object.Class != nil {
		name = e.object.Class.Name
	}
	if message, ok := e.object.Props["message"].(string); ok && message != "" {
		return name + ": " + message
	}
	return "uncaught exception: " + name
}

func (e *objectError) ThrowableClass() string {
	if e.object == nil || e.object.Class == nil {
		return ""
	}
	return e.object.Class.Name
}

func (e *objectError) Value() any { return e.object }

func catchValue(err error) any {
	if oe, ok := err.(*objectError); ok {
		return oe.Value()
	}
	return err
}
