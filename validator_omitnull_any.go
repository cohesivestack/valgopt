package valgopt

import (
	"reflect"

	"github.com/aarondl/opt/omitnull"
	"github.com/cohesivestack/valgo"
)

// The [ValidatorOmitNullAny] provides functions for setting validation rules for
// optional and nullable value types from the Opt library (omitnull.Val[any]). These validators
// properly handle the optional and nullable nature of omitnull.Val[any] types, only validating
// when a value is set and not null.
type ValidatorOmitNullAny struct {
	context *valgo.ValidatorContext
}

// Receives an optional and nullable value (omitnull.Val[any]) to validate.
//
// The value can be any type wrapped in omitnull.Val[any].
// The validator will only perform validation checks when the value is set and not null.
//
// Optionally, the function can receive a name and title, in that order, to be
// displayed in the error messages. A value_%N pattern is used as a name in the
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name phone_number will be
// humanized as Phone Number.
func OmitNullAny(value omitnull.Val[any], nameAndTitle ...string) *ValidatorOmitNullAny {
	return &ValidatorOmitNullAny{context: valgo.NewContext(value, nameAndTitle...)}
}

// Return the context of the validator. The context is useful to create a custom
// validator by extending this validator.
func (validator *ValidatorOmitNullAny) Context() *valgo.ValidatorContext {
	return validator.context
}

// Invert the logical value associated with the next validator function.
// For example:
//
//	// It will return false because Not() inverts the boolean value associated with the EqualTo() function
//	val := omitnull.Val[any]{}
//	val.Set("a")
//	Is(v.OmitNullAny(val).Not().EqualTo("a")).Valid()
func (validator *ValidatorOmitNullAny) Not() *ValidatorOmitNullAny {
	validator.context.Not()

	return validator
}

// Or introduces a logical OR boundary in the current validator chain.
//
// Or groups adjacent validation fragments into a single OR-group that is
// evaluated left-to-right until one fragment succeeds. The OR-group succeeds
// if any fragment succeeds; it fails only if all fragments fail.
//
// Precedence: the OR-group is evaluated as a unit before the implicit AND
// that continues the chain. For example:
//
//	A.Or().B.C   == (A OR B) AND C
//
// Error reporting: if the OR-group fails, the error message for that group is
// a single message composed by joining the failing fragments' messages using
// the localized OR list format.
//
// Example:
//
//	// Passes because val equals "test" (second EqualTo() check).
//	val := omitnull.Val[any]{}
//	val.Set("test")
//	isValid := v.Is(v.OmitNullAny(val).EqualTo("other").Or().EqualTo("test")).Valid()
func (validator *ValidatorOmitNullAny) Or() *ValidatorOmitNullAny {
	validator.context.Or()

	return validator
}

// OrElse introduces a logical OR boundary with a cut (short-circuit) in the
// validator chain.
//
// OrElse behaves like Or for building an OR-group, but with an additional rule:
// if the left side (a single fragment, or the entire OR-group accumulated to
// the left of OrElse) succeeds, validation stops and no fragments to the right
// of OrElse are evaluated.
//
// This is primarily used to express "accept X, otherwise validate the rest"
// without repeating X across multiple OR fragments.
//
// Precedence: OrElse still participates in OR-grouping precedence. For example:
//
//	A.OrElse().B.C  == A OR (B AND C)   (with a cut if A succeeds)
//
// Error reporting: if the OR-group fails, its message is composed the same way
// as Or (localized OR list join).
//
// Example:
//
//	// If val is null, the chain succeeds and EqualTo() is not evaluated.
//	// Otherwise, val must equal "test".
//	val := omitnull.Val[any]{}
//	isValid := v.Is(v.OmitNullAny(val).Nil().OrElse().EqualTo("test")).Valid()
func (validator *ValidatorOmitNullAny) OrElse() *ValidatorOmitNullAny {
	validator.context.OrElse()

	return validator
}

// Validate if an optional and nullable value is equal to another. This function uses
// reflection to compare values, which works for all types including
// incomparable types. The validation only passes if the value is set and not null
// and equal to the provided value.
// For example:
//
//	status := omitnull.Val[any]{}
//	status.Set("running")
//	Is(v.OmitNullAny(status).EqualTo("running"))
//
// DEPRECATED: 'any' is not safely comparable. Use the OmitNullTyped validator instead.
// This function will be removed in Valgo v1.0.0.
func (validator *ValidatorOmitNullAny) EqualTo(value any, template ...string) *ValidatorOmitNullAny {
	validator.context.AddWithValue(
		func() bool {
			_value, isValue := validator.context.Value().(omitnull.Val[any]).Get()
			if !isValue {
				return false
			}
			// Use reflection to compare values, which works for all types
			// including incomparable types (slices, maps, functions)
			return reflect.DeepEqual(_value, value)
		},
		valgo.ErrorKeyEqualTo, value, template...)

	return validator
}

// Validate if an optional and nullable value passes a custom function. The validation only
// passes if the value is set and not null and the custom function returns true.
// For example:
//
//	status := omitnull.Val[any]{}
//	status.Set("")
//	Is(v.OmitNullAny(status).Passing((v any) bool {
//		return v == getNewStatus()
//	})
func (validator *ValidatorOmitNullAny) Passing(function func(v omitnull.Val[any]) bool, template ...string) *ValidatorOmitNullAny {
	validator.context.AddWithValue(
		func() bool {
			return function(validator.context.Value().(omitnull.Val[any]))
		},
		valgo.ErrorKeyPassing, validator.context.Value(), template...)

	return validator
}

// Validate if an optional and nullable value is nil. The validation passes if:
// - The omitnull.Val itself is null (using Null()), OR
// - The value inside is nil (for nil-able types like pointers, slices, maps, etc.)
//
// For example:
//
//	nullVal := omitnull.Val[any]{}
//	nullVal.Null()
//	Is(v.OmitNullAny(nullVal).Nil())
//
//	var status *string
//	val := omitnull.Val[any]{}
//	val.Set(status)
//	Is(v.OmitNullAny(val).Nil())
func (validator *ValidatorOmitNullAny) Nil(template ...string) *ValidatorOmitNullAny {
	validator.context.AddWithValue(
		func() bool {
			val := validator.context.Value().(omitnull.Val[any])
			// If omitnull.Val itself is null, return true
			if val.IsNull() {
				return true
			}
			// If omitnull.Val is set, check if the value inside is nil
			_value, isValue := val.Get()
			if !isValue {
				return false
			}
			// In Golang nil sometimes is not equal to raw nil, such as it's explained
			// here: https://dev.to/arxeiss/in-go-nil-is-not-equal-to-nil-sometimes-jn8
			// So, seems using reflection is the only option here
			rv := reflect.ValueOf(_value)
			if !rv.IsValid() {
				return true
			}
			switch rv.Kind() {
			case reflect.Ptr, reflect.Interface, reflect.Slice, reflect.Map, reflect.Chan, reflect.Func:
				return rv.IsNil()
			default:
				return false
			}
		},
		valgo.ErrorKeyNil, validator.context.Value(), template...)

	return validator
}

// Validate if an optional and nullable value is null or unset. The validation passes
// if the value is null or unset.
//
// For example:
//
//	nullValue := omitnull.Val[any]{}
//	nullValue.Null()
//	Is(v.OmitNullAny(nullValue).NilOrUnset())
//
//	unsetValue := omitnull.Val[any]{}
//	Is(v.OmitNullAny(unsetValue).NilOrUnset())
func (validator *ValidatorOmitNullAny) NilOrUnset(template ...string) *ValidatorOmitNullAny {
	validator.context.AddWithValue(
		func() bool {
			val := validator.context.Value().(omitnull.Val[any])
			return val.IsNull() || val.IsUnset()
		},
		valgo.ErrorKeyNil, validator.context.Value(), template...)

	return validator
}

// Validate if an optional and nullable value is set (not unset).
// The validation passes if the value is set, regardless of whether it's null or has a value.
//
// For example:
//
//	user := omitnull.Val[any]{}
//	user.Set(User{Name: "John"})
//	Is(v.OmitNullAny(user).Set())
//
//	nullUser := omitnull.Val[any]{}
//	nullUser.Null()
//	Is(v.OmitNullAny(nullUser).Set())
func (validator *ValidatorOmitNullAny) Set(template ...string) *ValidatorOmitNullAny {
	validator.context.AddWithValue(
		func() bool {
			return !validator.context.Value().(omitnull.Val[any]).IsUnset()
		},
		"error_key_set", validator.context.Value(), template...)

	return validator
}
