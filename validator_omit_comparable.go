package valgopt

import (
	"github.com/aarondl/opt/omit"
	"github.com/cohesivestack/valgo"
)

// The [ValidatorOmitComparable] provides functions for setting validation rules for
// optional comparable value types from the Opt library (omit.Val[T]). T can be any
// Go type (pointer, struct, etc.) that is comparable. These validators properly handle
// the optional nature of omit.Val[T] types, only validating when a value is set.
type ValidatorOmitComparable[T comparable] struct {
	context *valgo.ValidatorContext
}

// Receives an optional comparable value (omit.Val[T]) to validate, where T must be comparable.
//
// The value can be any Go type (pointer, struct, etc.) that is comparable, wrapped in omit.Val.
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
//	status := omit.Val[string]{}
//	status.Set("running")
//	v.Is(v.OmitComparable(status).Not().EqualTo("stopped"))
func OmitComparable[T comparable](value omit.Val[T], nameAndTitle ...string) *ValidatorOmitComparable[T] {
	return &ValidatorOmitComparable[T]{context: valgo.NewContext(value, nameAndTitle...)}
}

// Return the context of the validator. The context is useful to create a custom
// validator by extending this validator.
func (validator *ValidatorOmitComparable[T]) Context() *valgo.ValidatorContext {
	return validator.context
}

// Invert the logical value associated with the next validator function.
// For example:
//
//	// It will return false because `Not()` inverts the boolean value associated with `EqualTo()`
//	val := omit.Val[string]{}
//	val.Set("a")
//	v.Is(v.OmitComparable(val).Not().EqualTo("a")).Valid()
func (validator *ValidatorOmitComparable[T]) Not() *ValidatorOmitComparable[T] {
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
//	// This validator will pass because the string is equals "running".
//	status := omit.Val[string]{}
//	status.Set("running")
//	isValid := v.Is(v.OmitComparable(status).EqualTo("paused").Or().EqualTo("running")).Valid()
func (validator *ValidatorOmitComparable[T]) Or() *ValidatorOmitComparable[T] {
	validator.context.Or()
	return validator
}

// Validate if an optional value is equal to another. This function internally uses
// the golang `==` operator. The validation only passes if the value is set and equal
// to the provided value.
// For example:
//
//	status := omit.Val[string]{}
//	status.Set("running")
//	Is(v.OmitComparable(status).EqualTo("running"))
func (validator *ValidatorOmitComparable[T]) EqualTo(value T, template ...string) *ValidatorOmitComparable[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
			return isSet && _value == value
		},
		valgo.ErrorKeyEqualTo, value, template...)

	return validator
}

// Validate if an optional value passes a custom function.
// The function receives a typed T value, enabling compile-time type safety.
// The validation only passes if the value is set and the custom function returns true.
//
// For example:
//
//	type Status string
//	status := omit.Val[Status]{}
//	status.Set(Status("running"))
//	isValid := v.Is(
//	  v.OmitComparable(status).Passing(func(s Status) bool {
//	    return s == "running" || s == "paused"
//	  }),
//	).Valid()
func (validator *ValidatorOmitComparable[T]) Passing(function func(v T) bool, template ...string) *ValidatorOmitComparable[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
			return isSet && function(_value)
		},
		valgo.ErrorKeyPassing, validator.context.Value(), template...)

	return validator
}

// Validate if an optional value is present in a slice.
// The validation only passes if the value is set and found in the provided slice.
// For example:
//
//	status := omit.Val[string]{}
//	status.Set("idle")
//	validStatus := []string{"idle", "paused", "stopped"}
//	Is(v.OmitComparable(status).InSlice(validStatus))
func (validator *ValidatorOmitComparable[T]) InSlice(slice []T, template ...string) *ValidatorOmitComparable[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
			if !isSet {
				return false
			}
			for _, s := range slice {
				if _value == s {
					return true
				}
			}
			return false
		},
		valgo.ErrorKeyInSlice, validator.context.Value(), template...)

	return validator
}

// Validate if an optional value is set (not unset). The validation passes if
// the value is set, regardless of its content.
//
// For example:
//
//	status := omit.Val[string]{}
//	status.Set("running")
//	Is(v.OmitComparable(status).Set())
func (validator *ValidatorOmitComparable[T]) Set(template ...string) *ValidatorOmitComparable[T] {
	validator.context.AddWithValue(
		func() bool {
			return !validator.context.Value().(omit.Val[T]).IsUnset()
		},
		"error_key_set", validator.context.Value(), template...)

	return validator
}
