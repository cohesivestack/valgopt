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
//	// Passes because status equals "running" (second EqualTo() check).
//	status := omit.Val[string]{}
//	status.Set("running")
//	isValid := v.Is(v.OmitComparable(status).EqualTo("paused").Or().EqualTo("running")).Valid()
func (validator *ValidatorOmitComparable[T]) Or() *ValidatorOmitComparable[T] {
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
//	// If status is unset, the chain succeeds and EqualTo() is not evaluated.
//	// Otherwise, status must equal "running".
//	status := omit.Val[string]{}
//	isValid := v.Is(v.OmitComparable(status).Unset().OrElse().EqualTo("running")).Valid()
func (validator *ValidatorOmitComparable[T]) OrElse() *ValidatorOmitComparable[T] {
	validator.context.OrElse()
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
func (validator *ValidatorOmitComparable[T]) Passing(function func(v omit.Val[T]) bool, template ...string) *ValidatorOmitComparable[T] {
	validator.context.AddWithValue(
		func() bool {
			return function(validator.context.Value().(omit.Val[T]))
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
