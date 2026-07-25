package valgopt

import (
	"github.com/aarondl/opt/omit"
	"github.com/cohesivestack/valgo"
)

func isBoolTrue[T ~bool](v T) bool {
	return bool(v)
}

func isBoolFalse[T ~bool](v T) bool {
	return !bool(v)
}

func isBoolEqual[T ~bool](v0 T, v1 T) bool {
	return v0 == v1
}

func isBoolInSlice[T ~bool](v T, slice []T) bool {
	for _, _v := range slice {
		if v == _v {
			return true
		}
	}
	return false
}

// The [ValidatorOmitBoolean] provides functions for setting validation rules for
// optional boolean value types from the Opt library (omit.Val[T]), or a custom type
// based on a bool. These validators properly handle the optional nature of
// omit.Val[T] types, only validating when a value is set.
type ValidatorOmitBoolean[T ~bool] struct {
	context *valgo.ValidatorContext
}

// Receives an optional boolean value (omit.Val[T]) to validate.
//
// The value can also be a custom boolean type such as `type Active bool;`, wrapped in omit.Val.
// The validator will only perform validation checks when the value is set.
//
// Optionally, the function can receive a name and title, in that order,
// to be displayed in the error messages. A `value_%N" pattern is used as a name in
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name `phone_number` will be
// humanized as `Phone Number`
func OmitBoolean[T ~bool](value omit.Val[T], nameAndTitle ...string) *ValidatorOmitBoolean[T] {
	return &ValidatorOmitBoolean[T]{context: valgo.NewContext(value, nameAndTitle...)}
}

// Return the context of the validator. The context is useful to create a custom
// validator by extending this validator.
func (validator *ValidatorOmitBoolean[T]) Context() *valgo.ValidatorContext {
	return validator.context
}

// Invert the logical value associated with the next validator function.
// For example:
//
//	// It will return false because `Not()` inverts the boolean value associated with the True() function
//	activated := omit.Val[bool]{}
//	activated.Set(true)
//	Is(v.OmitBoolean(activated).Not().True()).Valid()
func (validator *ValidatorOmitBoolean[T]) Not() *ValidatorOmitBoolean[T] {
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
//	// Passes because val is true (second True() check).
//	val := omit.Val[bool]{}
//	val.Set(true)
//	isValid := v.Is(v.OmitBoolean(val).False().Or().True()).Valid()
func (validator *ValidatorOmitBoolean[T]) Or() *ValidatorOmitBoolean[T] {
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
//	// If val is unset, the chain succeeds and True() is not evaluated.
//	// Otherwise, val must be true.
//	val := omit.Val[bool]{}
//	isValid := v.Is(v.OmitBoolean(val).Unset().OrElse().True()).Valid()
func (validator *ValidatorOmitBoolean[T]) OrElse() *ValidatorOmitBoolean[T] {
	validator.context.OrElse()

	return validator
}

// Validate if an optional boolean value is equal to another. The validation only
// passes if the value is set and equal to the provided value.
// For example:
//
//	activated := omit.Val[bool]{}
//	activated.Set(true)
//	Is(v.OmitBoolean(activated).EqualTo(true))
func (validator *ValidatorOmitBoolean[T]) EqualTo(value T, template ...string) *ValidatorOmitBoolean[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
			return isSet && _value == value
		},
		valgo.ErrorKeyEqualTo, value, template...)

	return validator
}

// Validate if an optional boolean value is true. The validation only passes
// if the value is set and equal to true.
// For example:
//
//	activated := omit.Val[bool]{}
//	activated.Set(true)
//	Is(v.OmitBoolean(activated).True())
func (validator *ValidatorOmitBoolean[T]) True(template ...string) *ValidatorOmitBoolean[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
			return isSet && isBoolTrue(_value)
		},
		valgo.ErrorKeyTrue, validator.context.Value(), template...)

	return validator
}

// Validate if an optional boolean value is false. The validation only passes
// if the value is set and equal to false.
// For example:
//
//	activated := omit.Val[bool]{}
//	activated.Set(false)
//	Is(v.OmitBoolean(activated).False())
func (validator *ValidatorOmitBoolean[T]) False(template ...string) *ValidatorOmitBoolean[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
			return isSet && isBoolFalse(_value)
		},
		valgo.ErrorKeyFalse, validator.context.Value(), template...)

	return validator
}

// Validate if an optional boolean value passes a custom function. The validation
// only passes if the value is set and the custom function returns true.
// For example:
//
//	activated := omit.Val[bool]{}
//	activated.Set(false)
//	Is(v.OmitBoolean(activated).Passing((v bool) bool {
//		return v == someBoolFunction()
//	})
func (validator *ValidatorOmitBoolean[T]) Passing(function func(v omit.Val[T]) bool, template ...string) *ValidatorOmitBoolean[T] {
	validator.context.AddWithValue(
		func() bool {
			return function(validator.context.Value().(omit.Val[T]))
		},
		valgo.ErrorKeyPassing, validator.context.Value(), template...)

	return validator
}

// Validate if an optional boolean value is present in a boolean slice. The validation
// only passes if the value is set and found in the provided slice.
// For example:
//
//	activated := omit.Val[bool]{}
//	activated.Set(false)
//	elements := []bool{true, false, true}
//	Is(v.OmitBoolean(activated).InSlice(elements))
func (validator *ValidatorOmitBoolean[T]) InSlice(slice []T, template ...string) *ValidatorOmitBoolean[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
			if !isSet {
				return false
			}
			return isBoolInSlice(_value, slice)
		},
		valgo.ErrorKeyInSlice, validator.context.Value(), template...)

	return validator
}

// Validate if an optional boolean value is set. The validation only passes
// if the value is set.
// For example:
//
//	activated := omit.Val[bool]{}
//	activated.Set(true)
//	Is(v.OmitBoolean(activated).Set())
func (validator *ValidatorOmitBoolean[T]) Set(template ...string) *ValidatorOmitBoolean[T] {
	validator.context.AddWithValue(
		func() bool {
			return !validator.context.Value().(omit.Val[T]).IsUnset()
		},
		"error_key_set", validator.context.Value(), template...)

	return validator
}
