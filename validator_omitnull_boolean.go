package valgopt

import (
	"github.com/aarondl/opt/omitnull"
	"github.com/cohesivestack/valgo"
)

// The [ValidatorOmitNullBoolean] provides functions for setting validation rules for
// optional and nullable boolean value types from the Opt library (omitnull.Val[T]), or a custom type
// based on a bool. These validators properly handle the optional and nullable nature of
// omitnull.Val[T] types, only validating when a value is set and not null.
type ValidatorOmitNullBoolean[T ~bool] struct {
	context *valgo.ValidatorContext
}

// Receives an optional and nullable boolean value (omitnull.Val[T]) to validate.
//
// The value can also be a custom boolean type such as `type Active bool;`, wrapped in omitnull.Val.
// The validator will only perform validation checks when the value is set and not null.
//
// Optionally, the function can receive a name and title, in that order,
// to be displayed in the error messages. A `value_%N" pattern is used as a name in
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name `phone_number` will be
// humanized as `Phone Number`
func OmitNullBoolean[T ~bool](value omitnull.Val[T], nameAndTitle ...string) *ValidatorOmitNullBoolean[T] {
	return &ValidatorOmitNullBoolean[T]{context: valgo.NewContext(value, nameAndTitle...)}
}

// Return the context of the validator. The context is useful to create a custom
// validator by extending this validator.
func (validator *ValidatorOmitNullBoolean[T]) Context() *valgo.ValidatorContext {
	return validator.context
}

// Invert the logical value associated with the next validator function.
// For example:
//
//	// It will return false because `Not()` inverts the boolean value associated with the True() function
//	activated := omitnull.Val[bool]{}
//	activated.Set(true)
//	Is(v.OmitNullBoolean(activated).Not().True()).Valid()
func (validator *ValidatorOmitNullBoolean[T]) Not() *ValidatorOmitNullBoolean[T] {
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
//	val := omitnull.Val[bool]{}
//	val.Set(true)
//	isValid := v.Is(v.OmitNullBoolean(val).False().Or().True()).Valid()
func (validator *ValidatorOmitNullBoolean[T]) Or() *ValidatorOmitNullBoolean[T] {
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
//	// If val is null, the chain succeeds and True() is not evaluated.
//	// Otherwise, val must be true.
//	val := omitnull.Val[bool]{}
//	isValid := v.Is(v.OmitNullBoolean(val).Nil().OrElse().True()).Valid()
func (validator *ValidatorOmitNullBoolean[T]) OrElse() *ValidatorOmitNullBoolean[T] {
	validator.context.OrElse()

	return validator
}

// Validate if an optional and nullable boolean value is equal to another. The validation only
// passes if the value is set and not null and equal to the provided value.
// For example:
//
//	activated := omitnull.Val[bool]{}
//	activated.Set(true)
//	Is(v.OmitNullBoolean(activated).EqualTo(true))
func (validator *ValidatorOmitNullBoolean[T]) EqualTo(value T, template ...string) *ValidatorOmitNullBoolean[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isValue := validator.context.Value().(omitnull.Val[T]).Get()
			return isValue && _value == value
		},
		valgo.ErrorKeyEqualTo, value, template...)

	return validator
}

// Validate if an optional and nullable boolean value is true. The validation only passes
// if the value is set and not null and equal to true.
// For example:
//
//	activated := omitnull.Val[bool]{}
//	activated.Set(true)
//	Is(v.OmitNullBoolean(activated).True())
func (validator *ValidatorOmitNullBoolean[T]) True(template ...string) *ValidatorOmitNullBoolean[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isValue := validator.context.Value().(omitnull.Val[T]).Get()
			return isValue && isBoolTrue(_value)
		},
		valgo.ErrorKeyTrue, validator.context.Value(), template...)

	return validator
}

// Validate if an optional and nullable boolean value is false. The validation only passes
// if the value is set and not null and equal to false.
// For example:
//
//	activated := omitnull.Val[bool]{}
//	activated.Set(false)
//	Is(v.OmitNullBoolean(activated).False())
func (validator *ValidatorOmitNullBoolean[T]) False(template ...string) *ValidatorOmitNullBoolean[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isValue := validator.context.Value().(omitnull.Val[T]).Get()
			return isValue && isBoolFalse(_value)
		},
		valgo.ErrorKeyFalse, validator.context.Value(), template...)

	return validator
}

// Validate if an optional and nullable boolean value is false or null. The validation only passes
// if the value is null or (set and not null and equal to false).
//
// For example:
//
//	activated := omitnull.Val[bool]{}
//	activated.Set(false)
//	Is(v.OmitNullBoolean(activated).FalseOrNil())
//
//	nullActivated := omitnull.Val[bool]{}
//	nullActivated.SetNull()
//	Is(v.OmitNullBoolean(nullActivated).FalseOrNil())
func (validator *ValidatorOmitNullBoolean[T]) FalseOrNil(template ...string) *ValidatorOmitNullBoolean[T] {
	validator.context.AddWithValue(
		func() bool {
			val := validator.context.Value().(omitnull.Val[T])
			if val.IsNull() {
				return true
			}
			_value, isValue := val.Get()
			return isValue && isBoolFalse(_value)
		},
		valgo.ErrorKeyFalse, validator.context.Value(), template...)

	return validator
}

// Validate if an optional and nullable boolean value is null. The validation only passes
// if the value is null.
//
// For example:
//
//	nullActivated := omitnull.Val[bool]{}
//	nullActivated.SetNull()
//	Is(v.OmitNullBoolean(nullActivated).Nil())
func (validator *ValidatorOmitNullBoolean[T]) Nil(template ...string) *ValidatorOmitNullBoolean[T] {
	validator.context.AddWithValue(
		func() bool {
			return validator.context.Value().(omitnull.Val[T]).IsNull()
		},
		valgo.ErrorKeyNil, validator.context.Value(), template...)

	return validator
}

// Validate if an optional and nullable boolean value is null or unset. The validation passes
// if the value is null or unset.
//
// For example:
//
//	nullStatus := omitnull.Val[bool]{}
//	nullStatus.Null()
//	Is(v.OmitNullBoolean(nullStatus).NilOrUnset())
//
//	unsetStatus := omitnull.Val[bool]{}
//	Is(v.OmitNullBoolean(unsetStatus).NilOrUnset())
func (validator *ValidatorOmitNullBoolean[T]) NilOrUnset(template ...string) *ValidatorOmitNullBoolean[T] {
	validator.context.AddWithValue(
		func() bool {
			val := validator.context.Value().(omitnull.Val[T])
			return val.IsNull() || val.IsUnset()
		},
		valgo.ErrorKeyNil, validator.context.Value(), template...)

	return validator
}

// Validate if an optional and nullable boolean value passes a custom function. The validation
// only passes if the value is set and not null and the custom function returns true.
// For example:
//
//	activated := omitnull.Val[bool]{}
//	activated.Set(false)
//	Is(v.OmitNullBoolean(activated).Passing((v bool) bool {
//		return v == someBoolFunction()
//	})
func (validator *ValidatorOmitNullBoolean[T]) Passing(function func(v omitnull.Val[T]) bool, template ...string) *ValidatorOmitNullBoolean[T] {
	validator.context.AddWithValue(
		func() bool {
			return function(validator.context.Value().(omitnull.Val[T]))
		},
		valgo.ErrorKeyPassing, validator.context.Value(), template...)

	return validator
}

// Validate if an optional and nullable boolean value is present in a boolean slice. The validation
// only passes if the value is set and not null and found in the provided slice.
// For example:
//
//	activated := omitnull.Val[bool]{}
//	activated.Set(false)
//	elements := []bool{true, false, true}
//	Is(v.OmitNullBoolean(activated).InSlice(elements))
func (validator *ValidatorOmitNullBoolean[T]) InSlice(slice []T, template ...string) *ValidatorOmitNullBoolean[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isValue := validator.context.Value().(omitnull.Val[T]).Get()
			if !isValue {
				return false
			}
			return isBoolInSlice(_value, slice)
		},
		valgo.ErrorKeyInSlice, validator.context.Value(), template...)

	return validator
}

// Validate if an optional and nullable boolean value is set. The validation only passes
// if the value is set (regardless of whether it's null or not).
//
// For example:
//
//	activated := omitnull.Val[bool]{}
//	activated.Set(true)
//	Is(v.OmitNullBoolean(activated).Set())
//
//	nullActivated := omitnull.Val[bool]{}
//	nullActivated.SetNull()
//	Is(v.OmitNullBoolean(nullActivated).Set())
func (validator *ValidatorOmitNullBoolean[T]) Set(template ...string) *ValidatorOmitNullBoolean[T] {
	validator.context.AddWithValue(
		func() bool {
			val := validator.context.Value().(omitnull.Val[T])
			return !val.IsUnset()
		},
		"error_key_set", validator.context.Value(), template...)

	return validator
}
