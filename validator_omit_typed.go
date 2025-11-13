package valgopt

import (
	"reflect"

	"github.com/aarondl/opt/omit"
	"github.com/cohesivestack/valgo"
)

// The [ValidatorOmitTyped] provides functions for setting validation rules for
// optional value types from the Opt library (omit.Val[T]), or a custom type.
// T can be any Go type (pointer, struct, slice, map, etc.). These validators
// properly handle the optional nature of omit.Val[T] types, only validating
// when a value is set.
type ValidatorOmitTyped[T any] struct {
	context *valgo.ValidatorContext
}

// Receives an optional value (omit.Val[T]) to validate.
//
// The value can be any Go type (pointer, struct, slice, map, etc.), wrapped in omit.Val.
// The validator will only perform validation checks when the value is set.
//
// Optionally, the function can receive a name and title, in that order, to be
// displayed in the error messages. A value_%N pattern is used as a name in the
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name phone_number will be
// humanized as Phone Number.
//
// Example:
//
//	user := omit.Val[User]{}
//	user.Set(User{Name: "John"})
//	v.Is(v.OmitTyped(user).Not().Nil())
func OmitTyped[T any](value omit.Val[T], nameAndTitle ...string) *ValidatorOmitTyped[T] {
	return &ValidatorOmitTyped[T]{context: valgo.NewContext(value, nameAndTitle...)}
}

// Return the context of the validator. The context is useful to create a custom
// validator by extending this validator.
func (validator *ValidatorOmitTyped[T]) Context() *valgo.ValidatorContext {
	return validator.context
}

// Invert the logical value associated with the next validator function.
// For example:
//
//	// It will return false because Not() inverts the boolean value associated with EqualTo()
//	val := omit.Val[string]{}
//	val.Set("a")
//	v.Is(v.OmitTyped(val).Not().EqualTo("a")).Valid()
func (validator *ValidatorOmitTyped[T]) Not() *ValidatorOmitTyped[T] {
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
//	input := omit.Val[string]{}
//	input.Set("test")
//	isValid := v.Is(v.OmitTyped(input).Passing(func(s string) bool { return len(s) >= 5 }).Or().EqualTo("test")).Valid()
func (validator *ValidatorOmitTyped[T]) Or() *ValidatorOmitTyped[T] {
	validator.context.Or()
	return validator
}

// Validate if an optional value passes a custom function.
// The function receives a typed T value, enabling compile-time type safety.
// The validation only passes if the value is set and the function returns true.
//
// For example:
//
//	type Status string
//	status := omit.Val[Status]{}
//	status.Set(Status("running"))
//	isValid := v.Is(
//	  v.OmitTyped(status).Passing(func(s Status) bool {
//	    return s == "running" || s == "paused"
//	  }),
//	).Valid()
func (validator *ValidatorOmitTyped[T]) Passing(function func(v T) bool, template ...string) *ValidatorOmitTyped[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
			if !isSet {
				return false
			}
			// Value is stored as interface{} inside the context; assert back to T.
			return function(_value)
		},
		valgo.ErrorKeyPassing, validator.context.Value(), template...)

	return validator
}

// Validate if an optional value is nil.
// Works for nil-able kinds: pointers, slices, maps, chans, funcs, and interfaces.
// For non-nil-able types, this will return false.
// The validation only passes if the value is set and is nil.
//
// For example:
//
//	var s *string
//	val := omit.Val[*string]{}
//	val.Set(s)
//	v.Is(v.OmitTyped(val).Nil())
func (validator *ValidatorOmitTyped[T]) Nil(template ...string) *ValidatorOmitTyped[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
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

// Validate if an optional value is equal to another. This function
// uses reflection to compare values, which works for all types including
// incomparable types. The validation only passes if the value is set and equal
// to the provided value.
// For example:
//
//	status := omit.Val[string]{}
//	status.Set("running")
//	Is(v.OmitTyped(status).EqualTo("running"))
func (validator *ValidatorOmitTyped[T]) EqualTo(value T, template ...string) *ValidatorOmitTyped[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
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

// Validate if an optional value is set (not unset).
// The validation passes if the value is set, regardless of its content.
//
// For example:
//
//	user := omit.Val[User]{}
//	user.Set(User{Name: "John"})
//	Is(v.OmitTyped(user).Set())
func (validator *ValidatorOmitTyped[T]) Set(template ...string) *ValidatorOmitTyped[T] {
	validator.context.AddWithValue(
		func() bool {
			return !validator.context.Value().(omit.Val[T]).IsUnset()
		},
		"error_key_set", validator.context.Value(), template...)

	return validator
}
