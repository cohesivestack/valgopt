package valgopt

import (
	"reflect"

	"github.com/aarondl/opt/omit"
	"github.com/cohesivestack/valgo"
)

// The [ValidatorOmitAny] provides functions for setting validation rules for
// optional value types from the Opt library (omit.Val[any]). These validators
// properly handle the optional nature of omit.Val[any] types, only validating
// when a value is set.
type ValidatorOmitAny struct {
	context *valgo.ValidatorContext
}

// Receives an optional value (omit.Val[any]) to validate.
//
// The value can be any type wrapped in omit.Val[any].
// The validator will only perform validation checks when the value is set.
//
// Optionally, the function can receive a name and title, in that order, to be
// displayed in the error messages. A value_%N pattern is used as a name in the
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name phone_number will be
// humanized as Phone Number.
func OmitAny(value omit.Val[any], nameAndTitle ...string) *ValidatorOmitAny {
	return &ValidatorOmitAny{context: valgo.NewContext(value, nameAndTitle...)}
}

// Return the context of the validator. The context is useful to create a custom
// validator by extending this validator.
func (validator *ValidatorOmitAny) Context() *valgo.ValidatorContext {
	return validator.context
}

// Invert the logical value associated with the next validator function.
// For example:
//
//	// It will return false because Not() inverts the boolean value associated with the EqualTo() function
//	val := omit.Val[any]{}
//	val.Set("a")
//	Is(v.OmitAny(val).Not().EqualTo("a")).Valid()
func (validator *ValidatorOmitAny) Not() *ValidatorOmitAny {
	validator.context.Not()

	return validator
}

// Introduces a logical OR in the chain of validation conditions, affecting the
// evaluation order and priority of subsequent validators. A value passes the
// validation if it meets any one condition following the Or() call, adhering to
// a left-to-right evaluation. This mechanism allows for validating against
// multiple criteria where satisfying any single criterion is sufficient.
// Example:
//
//	// This validator will pass because the value is equal to "test".
//	input := omit.Val[any]{}
//	input.Set("test")
//	isValid := v.Is(v.OmitAny(input).Passing(func(v any) bool { return v == nil }).Or().EqualTo("test")).Valid()
func (validator *ValidatorOmitAny) Or() *ValidatorOmitAny {
	validator.context.Or()

	return validator
}

// Validate if an optional value is equal to another. This function uses
// reflection to compare values, which works for all types including
// incomparable types. The validation only passes if the value is set and equal
// to the provided value.
// For example:
//
//	status := omit.Val[any]{}
//	status.Set("running")
//	Is(v.OmitAny(status).EqualTo("running"))
//
// DEPRECATED: 'any' is not safely comparable. Use the OmitTyped validator instead.
// This function will be removed in Valgo v1.0.0.
func (validator *ValidatorOmitAny) EqualTo(value any, template ...string) *ValidatorOmitAny {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[any]).Get()
			if !isSet {
				return false
			}
			// Use reflection to compare values, which works for all types
			// including incomparable types (slices, maps, functions)
			return reflect.DeepEqual(_value, value)
		},
		valgo.ErrorKeyEqualTo, value, template...)

	return validator
}

// Validate if an optional value passes a custom function. The validation only
// passes if the value is set and the custom function returns true.
// For example:
//
//	status := omit.Val[any]{}
//	status.Set("")
//	Is(v.OmitAny(status).Passing((v any) bool {
//		return v == getNewStatus()
//	})
func (validator *ValidatorOmitAny) Passing(function func(v any) bool, template ...string) *ValidatorOmitAny {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[any]).Get()
			if !isSet {
				return false
			}
			return function(_value)
		},
		valgo.ErrorKeyPassing, validator.context.Value(), template...)

	return validator
}

// Validate if an optional value is nil. Works for nil-able kinds: pointers,
// slices, maps, chans, funcs, and interfaces. For non-nil-able types, this will
// return false. The validation only passes if the value is set and is nil.
// For example:
//
//	var status *string
//	val := omit.Val[any]{}
//	val.Set(status)
//	Is(v.OmitAny(val).Nil())
func (validator *ValidatorOmitAny) Nil(template ...string) *ValidatorOmitAny {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[any]).Get()
			if !isSet {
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

// Validate if an optional value is set (not unset). The validation passes if
// the value is set, regardless of its content.
//
// For example:
//
//	user := omit.Val[any]{}
//	user.Set(User{Name: "John"})
//	Is(v.OmitAny(user).Set())
func (validator *ValidatorOmitAny) Set(template ...string) *ValidatorOmitAny {
	validator.context.AddWithValue(
		func() bool {
			return !validator.context.Value().(omit.Val[any]).IsUnset()
		},
		"error_key_set", validator.context.Value(), template...)

	return validator
}
