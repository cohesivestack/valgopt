package valgopt

import (
	"github.com/aarondl/opt/null"
	"github.com/cohesivestack/valgo"
)

// The [ValidatorNullBoolean] provides functions for setting validation rules for
// nullable boolean value types from the Opt library (null.Val[T]), or a custom type
// based on a bool. These validators properly handle the nullable nature of
// null.Val[T] types, only validating when a value is not null.
type ValidatorNullBoolean[T ~bool] struct {
	context *valgo.ValidatorContext
}

// Receives a nullable boolean value (null.Val[T]) to validate.
//
// The value can also be a custom boolean type such as `type Active bool;`, wrapped in null.Val.
// The validator will only perform validation checks when the value is not null.
//
// Optionally, the function can receive a name and title, in that order,
// to be displayed in the error messages. A `value_%N" pattern is used as a name in
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name `phone_number` will be
// humanized as `Phone Number`
func NullBoolean[T ~bool](value null.Val[T], nameAndTitle ...string) *ValidatorNullBoolean[T] {
	return &ValidatorNullBoolean[T]{context: valgo.NewContext(value, nameAndTitle...)}
}

// Return the context of the validator. The context is useful to create a custom
// validator by extending this validator.
func (validator *ValidatorNullBoolean[T]) Context() *valgo.ValidatorContext {
	return validator.context
}

// Invert the logical value associated with the next validator function.
// For example:
//
//	// It will return false because `Not()` inverts the boolean value associated with the True() function
//	activated := null.Val[bool]{}
//	activated.Set(true)
//	Is(v.NullBoolean(activated).Not().True()).Valid()
func (validator *ValidatorNullBoolean[T]) Not() *ValidatorNullBoolean[T] {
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
//	val := null.Val[bool]{}
//	val.Set(true)
//	isValid := v.Is(v.NullBoolean(val).False().Or().True()).Valid()
func (validator *ValidatorNullBoolean[T]) Or() *ValidatorNullBoolean[T] {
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
//	val := null.Val[bool]{}
//	isValid := v.Is(v.NullBoolean(val).Nil().OrElse().True()).Valid()
func (validator *ValidatorNullBoolean[T]) OrElse() *ValidatorNullBoolean[T] {
	validator.context.OrElse()

	return validator
}

// Validate if a nullable boolean value is equal to another. The validation only
// passes if the value is not null and equal to the provided value.
// For example:
//
//	activated := null.Val[bool]{}
//	activated.Set(true)
//	Is(v.NullBoolean(activated).EqualTo(true))
func (validator *ValidatorNullBoolean[T]) EqualTo(value T, template ...string) *ValidatorNullBoolean[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isNotNull := validator.context.Value().(null.Val[T]).Get()
			return isNotNull && _value == value
		},
		valgo.ErrorKeyEqualTo, value, template...)

	return validator
}

// Validate if a nullable boolean value is true. The validation only passes
// if the value is not null and equal to true.
// For example:
//
//	activated := null.Val[bool]{}
//	activated.Set(true)
//	Is(v.NullBoolean(activated).True())
func (validator *ValidatorNullBoolean[T]) True(template ...string) *ValidatorNullBoolean[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isNotNull := validator.context.Value().(null.Val[T]).Get()
			return isNotNull && isBoolTrue(_value)
		},
		valgo.ErrorKeyTrue, validator.context.Value(), template...)

	return validator
}

// Validate if a nullable boolean value is false. The validation only passes
// if the value is not null and equal to false.
// For example:
//
//	activated := null.Val[bool]{}
//	activated.Set(false)
//	Is(v.NullBoolean(activated).False())
func (validator *ValidatorNullBoolean[T]) False(template ...string) *ValidatorNullBoolean[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isNotNull := validator.context.Value().(null.Val[T]).Get()
			return isNotNull && isBoolFalse(_value)
		},
		valgo.ErrorKeyFalse, validator.context.Value(), template...)

	return validator
}

// Validate if a nullable boolean value is false or null. The validation passes
// if the value is null or (set and not null and equal to false).
//
// For example:
//
//	activated := null.Val[bool]{}
//	activated.Set(false)
//	Is(v.NullBoolean(activated).FalseOrNil())
//
//	nullActivated := null.Val[bool]{}
//	Is(v.NullBoolean(nullActivated).FalseOrNil())
func (validator *ValidatorNullBoolean[T]) FalseOrNil(template ...string) *ValidatorNullBoolean[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isNotNull := validator.context.Value().(null.Val[T]).Get()
			return !isNotNull || isBoolFalse(_value)
		},
		valgo.ErrorKeyFalse, validator.context.Value(), template...)

	return validator
}

// Validate if a nullable boolean value is null. The validation only passes
// if the value is null.
//
// For example:
//
//	nullActivated := null.Val[bool]{}
//	Is(v.NullBoolean(nullActivated).Nil())
func (validator *ValidatorNullBoolean[T]) Nil(template ...string) *ValidatorNullBoolean[T] {
	validator.context.AddWithValue(
		func() bool {
			_, isNotNull := validator.context.Value().(null.Val[T]).Get()
			return !isNotNull
		},
		valgo.ErrorKeyNil, validator.context.Value(), template...)

	return validator
}

// Validate if a nullable boolean value passes a custom function. The validation
// only passes if the value is not null and the custom function returns true.
// For example:
//
//	activated := null.Val[bool]{}
//	activated.Set(false)
//	Is(v.NullBoolean(activated).Passing((v bool) bool {
//		return v == someBoolFunction()
//	})
func (validator *ValidatorNullBoolean[T]) Passing(function func(v null.Val[T]) bool, template ...string) *ValidatorNullBoolean[T] {
	validator.context.AddWithValue(
		func() bool {
			return function(validator.context.Value().(null.Val[T]))
		},
		valgo.ErrorKeyPassing, validator.context.Value(), template...)

	return validator
}

// Validate if a nullable boolean value is present in a boolean slice. The validation
// only passes if the value is not null and found in the provided slice.
// For example:
//
//	activated := null.Val[bool]{}
//	activated.Set(false)
//	elements := []bool{true, false, true}
//	Is(v.NullBoolean(activated).InSlice(elements))
func (validator *ValidatorNullBoolean[T]) InSlice(slice []T, template ...string) *ValidatorNullBoolean[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isNotNull := validator.context.Value().(null.Val[T]).Get()
			if !isNotNull {
				return false
			}
			return isBoolInSlice(_value, slice)
		},
		valgo.ErrorKeyInSlice, validator.context.Value(), template...)

	return validator
}
