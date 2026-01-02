package valgopt

import (
	"github.com/aarondl/opt/null"
	"github.com/cohesivestack/valgo"
)

// The [ValidatorNullComparable] provides functions for setting validation rules for
// nullable comparable value types from the Opt library (null.Val[T]). T can be any
// Go type (pointer, struct, etc.) that is comparable. These validators properly handle
// the nullable nature of null.Val[T] types, only validating when a value is not null.
type ValidatorNullComparable[T comparable] struct {
	context *valgo.ValidatorContext
}

// Receives a nullable comparable value (null.Val[T]) to validate, where T must be comparable.
//
// The value can be any Go type (pointer, struct, etc.) that is comparable, wrapped in null.Val.
// The validator will only perform validation checks when the value is not null.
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
//	status := null.Val[string]{}
//	status.Set("running")
//	v.Is(v.NullComparable(status).Not().EqualTo("stopped"))
func NullComparable[T comparable](value null.Val[T], nameAndTitle ...string) *ValidatorNullComparable[T] {
	return &ValidatorNullComparable[T]{context: valgo.NewContext(value, nameAndTitle...)}
}

// Return the context of the validator. The context is useful to create a custom
// validator by extending this validator.
func (validator *ValidatorNullComparable[T]) Context() *valgo.ValidatorContext {
	return validator.context
}

// Invert the logical value associated with the next validator function.
// For example:
//
//	// It will return false because `Not()` inverts the boolean value associated with `EqualTo()`
//	val := null.Val[string]{}
//	val.Set("a")
//	v.Is(v.NullComparable(val).Not().EqualTo("a")).Valid()
func (validator *ValidatorNullComparable[T]) Not() *ValidatorNullComparable[T] {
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
//	status := null.Val[string]{}
//	status.Set("running")
//	isValid := v.Is(v.NullComparable(status).EqualTo("paused").Or().EqualTo("running")).Valid()
func (validator *ValidatorNullComparable[T]) Or() *ValidatorNullComparable[T] {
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
//	// If status is null, the chain succeeds and EqualTo() is not evaluated.
//	// Otherwise, status must equal "running".
//	status := null.Val[string]{}
//	isValid := v.Is(v.NullComparable(status).Nil().OrElse().EqualTo("running")).Valid()
func (validator *ValidatorNullComparable[T]) OrElse() *ValidatorNullComparable[T] {
	validator.context.OrElse()
	return validator
}

// Validate if a nullable value is equal to another. This function internally uses
// the golang `==` operator. The validation only passes if the value is not null
// and equal to the provided value.
// For example:
//
//	status := null.Val[string]{}
//	status.Set("running")
//	Is(v.NullComparable(status).EqualTo("running"))
func (validator *ValidatorNullComparable[T]) EqualTo(value T, template ...string) *ValidatorNullComparable[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isNotNull := validator.context.Value().(null.Val[T]).Get()
			return isNotNull && _value == value
		},
		valgo.ErrorKeyEqualTo, value, template...)

	return validator
}

// Validate if a nullable value passes a custom function.
// The function receives a typed T value, enabling compile-time type safety.
// The validation only passes if the value is not null and the custom function returns true.
//
// For example:
//
//	type Status string
//	status := null.Val[Status]{}
//	status.Set(Status("running"))
//	isValid := v.Is(
//	  v.NullComparable(status).Passing(func(s Status) bool {
//	    return s == "running" || s == "paused"
//	  }),
//	).Valid()
func (validator *ValidatorNullComparable[T]) Passing(function func(v null.Val[T]) bool, template ...string) *ValidatorNullComparable[T] {
	validator.context.AddWithValue(
		func() bool {
			return function(validator.context.Value().(null.Val[T]))
		},
		valgo.ErrorKeyPassing, validator.context.Value(), template...)

	return validator
}

// Validate if a nullable value is present in a slice.
// The validation only passes if the value is not null and found in the provided slice.
// For example:
//
//	status := null.Val[string]{}
//	status.Set("idle")
//	validStatus := []string{"idle", "paused", "stopped"}
//	Is(v.NullComparable(status).InSlice(validStatus))
func (validator *ValidatorNullComparable[T]) InSlice(slice []T, template ...string) *ValidatorNullComparable[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isNotNull := validator.context.Value().(null.Val[T]).Get()
			if !isNotNull {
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

// Validate if a nullable value is null. The validation only passes
// if the value is null.
//
// For example:
//
//	nullStatus := null.Val[string]{}
//	Is(v.NullComparable(nullStatus).Nil())
func (validator *ValidatorNullComparable[T]) Nil(template ...string) *ValidatorNullComparable[T] {
	validator.context.AddWithValue(
		func() bool {
			_, isNotNull := validator.context.Value().(null.Val[T]).Get()
			return !isNotNull
		},
		valgo.ErrorKeyNil, validator.context.Value(), template...)

	return validator
}
