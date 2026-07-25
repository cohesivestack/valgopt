package valgopt

import (
	"github.com/aarondl/opt/omitnull"
	"github.com/cohesivestack/valgo"
)

// The [ValidatorOmitNullComparable] provides functions for setting validation rules for
// optional and nullable comparable value types from the Opt library (omitnull.Val[T]).
// T can be any Go type (pointer, struct, etc.) that is comparable. These validators
// properly handle the optional and nullable nature of omitnull.Val[T] types, only
// validating when a value is set and not null.
type ValidatorOmitNullComparable[T comparable] struct {
	context *valgo.ValidatorContext
}

// Receives an optional and nullable comparable value (omitnull.Val[T]) to validate,
// where T must be comparable.
//
// The value can be any Go type (pointer, struct, etc.) that is comparable, wrapped in omitnull.Val.
// The validator will only perform validation checks when the value is set and not null.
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
//	status := omitnull.Val[string]{}
//	status.Set("running")
//	v.Is(v.OmitNullComparable(status).Not().EqualTo("stopped"))
func OmitNullComparable[T comparable](value omitnull.Val[T], nameAndTitle ...string) *ValidatorOmitNullComparable[T] {
	return &ValidatorOmitNullComparable[T]{context: valgo.NewContext(value, nameAndTitle...)}
}

// Return the context of the validator. The context is useful to create a custom
// validator by extending this validator.
func (validator *ValidatorOmitNullComparable[T]) Context() *valgo.ValidatorContext {
	return validator.context
}

// Invert the logical value associated with the next validator function.
// For example:
//
//	// It will return false because `Not()` inverts the boolean value associated with `EqualTo()`
//	val := omitnull.Val[string]{}
//	val.Set("a")
//	v.Is(v.OmitNullComparable(val).Not().EqualTo("a")).Valid()
func (validator *ValidatorOmitNullComparable[T]) Not() *ValidatorOmitNullComparable[T] {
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
//	status := omitnull.Val[string]{}
//	status.Set("running")
//	isValid := v.Is(v.OmitNullComparable(status).EqualTo("paused").Or().EqualTo("running")).Valid()
func (validator *ValidatorOmitNullComparable[T]) Or() *ValidatorOmitNullComparable[T] {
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
//	status := omitnull.Val[string]{}
//	isValid := v.Is(v.OmitNullComparable(status).Nil().OrElse().EqualTo("running")).Valid()
func (validator *ValidatorOmitNullComparable[T]) OrElse() *ValidatorOmitNullComparable[T] {
	validator.context.OrElse()
	return validator
}

// Validate if an optional and nullable value is equal to another. This function
// internally uses the golang `==` operator. The validation only passes if the
// value is set and not null and equal to the provided value.
// For example:
//
//	status := omitnull.Val[string]{}
//	status.Set("running")
//	Is(v.OmitNullComparable(status).EqualTo("running"))
func (validator *ValidatorOmitNullComparable[T]) EqualTo(value T, template ...string) *ValidatorOmitNullComparable[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isValue := validator.context.Value().(omitnull.Val[T]).Get()
			return isValue && _value == value
		},
		valgo.ErrorKeyEqualTo, value, template...)

	return validator
}

// Validate if an optional and nullable value passes a custom function.
// The function receives a typed T value, enabling compile-time type safety.
// The validation only passes if the value is set and not null and the custom function returns true.
//
// For example:
//
//	type Status string
//	status := omitnull.Val[Status]{}
//	status.Set(Status("running"))
//	isValid := v.Is(
//	  v.OmitNullComparable(status).Passing(func(s Status) bool {
//	    return s == "running" || s == "paused"
//	  }),
//	).Valid()
func (validator *ValidatorOmitNullComparable[T]) Passing(function func(v omitnull.Val[T]) bool, template ...string) *ValidatorOmitNullComparable[T] {
	validator.context.AddWithValue(
		func() bool {
			return function(validator.context.Value().(omitnull.Val[T]))
		},
		valgo.ErrorKeyPassing, validator.context.Value(), template...)

	return validator
}

// Validate if an optional and nullable value is present in a slice.
// The validation only passes if the value is set and not null and found in the provided slice.
// For example:
//
//	status := omitnull.Val[string]{}
//	status.Set("idle")
//	validStatus := []string{"idle", "paused", "stopped"}
//	Is(v.OmitNullComparable(status).InSlice(validStatus))
func (validator *ValidatorOmitNullComparable[T]) InSlice(slice []T, template ...string) *ValidatorOmitNullComparable[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isValue := validator.context.Value().(omitnull.Val[T]).Get()
			if !isValue {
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

// Validate if an optional and nullable value is set (not unset).
// The validation passes if the value is set, regardless of whether it's null or has a value.
//
// For example:
//
//	status := omitnull.Val[string]{}
//	status.Set("running")
//	Is(v.OmitNullComparable(status).Set())
//
//	nullStatus := omitnull.Val[string]{}
//	nullStatus.Null()
//	Is(v.OmitNullComparable(nullStatus).Set())
func (validator *ValidatorOmitNullComparable[T]) Set(template ...string) *ValidatorOmitNullComparable[T] {
	validator.context.AddWithValue(
		func() bool {
			return !validator.context.Value().(omitnull.Val[T]).IsUnset()
		},
		"error_key_set", validator.context.Value(), template...)

	return validator
}

// Validate if an optional and nullable value is null. The validation only passes
// if the value is null.
//
// For example:
//
//	nullStatus := omitnull.Val[string]{}
//	nullStatus.Null()
//	Is(v.OmitNullComparable(nullStatus).Nil())
func (validator *ValidatorOmitNullComparable[T]) Nil(template ...string) *ValidatorOmitNullComparable[T] {
	validator.context.AddWithValue(
		func() bool {
			return validator.context.Value().(omitnull.Val[T]).IsNull()
		},
		valgo.ErrorKeyNil, validator.context.Value(), template...)

	return validator
}

// Validate if an optional and nullable comparable value is null or unset. The validation passes
// if the value is null or unset.
//
// For example:
//
//	nullValue := omitnull.Val[string]{}
//	nullValue.Null()
//	Is(v.OmitNullComparable(nullValue).NilOrUnset())
//
//	unsetValue := omitnull.Val[string]{}
//	Is(v.OmitNullComparable(unsetValue).NilOrUnset())
func (validator *ValidatorOmitNullComparable[T]) NilOrUnset(template ...string) *ValidatorOmitNullComparable[T] {
	validator.context.AddWithValue(
		func() bool {
			val := validator.context.Value().(omitnull.Val[T])
			return val.IsNull() || val.IsUnset()
		},
		valgo.ErrorKeyNil, validator.context.Value(), template...)

	return validator
}
