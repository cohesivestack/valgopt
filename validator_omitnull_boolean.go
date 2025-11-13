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

// Introduces a logical OR in the chain of validation conditions, affecting the
// evaluation order and priority of subsequent validators. A value passes the
// validation if it meets any one condition following the Or() call, adhering to
// a left-to-right evaluation. This mechanism allows for validating against
// multiple criteria where satisfying any single criterion is sufficient.
// Example:
//
//	// This validator will pass because the input is equals false.
//	input := omitnull.Val[bool]{}
//	input.Set(true)
//	isValid := v.Is(v.OmitNullBoolean(input).False().Or().True()).Valid()
func (validator *ValidatorOmitNullBoolean[T]) Or() *ValidatorOmitNullBoolean[T] {
	validator.context.Or()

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

// Validate if an optional and nullable boolean value is false or unset. The validation only passes
// if the value is unset or (set and not null and equal to false).
//
// For example:
//
//	activated := omitnull.Val[bool]{}
//	Is(v.OmitNullBoolean(activated).FalseOrUnset())
//
//	activated := omitnull.Val[bool]{}
//	activated.Set(false)
//	Is(v.OmitNullBoolean(activated).FalseOrUnset())
func (validator *ValidatorOmitNullBoolean[T]) FalseOrUnset(template ...string) *ValidatorOmitNullBoolean[T] {
	validator.context.AddWithValue(
		func() bool {
			val := validator.context.Value().(omitnull.Val[T])
			if val.IsNull() {
				return false
			}
			_value, isValue := val.Get()
			return !isValue || isBoolFalse(_value)
		},
		valgo.ErrorKeyFalse, validator.context.Value(), template...)

	return validator
}

// Validate if an optional and nullable boolean value is false or null or unset. The validation only passes
// if the value is null or unset or (set and not null and equal to false).
//
// For example:
//
//	activated := omitnull.Val[bool]{}
//	activated.Set(false)
//	Is(v.OmitNullBoolean(activated).FalseOrNilOrUnset())
//
//	nullActivated := omitnull.Val[bool]{}
//	nullActivated.SetNull()
//	Is(v.OmitNullBoolean(nullActivated).FalseOrNilOrUnset())
//
//	unsetActivated := omitnull.Val[bool]{}
//	Is(v.OmitNullBoolean(unsetActivated).FalseOrNilOrUnset())
func (validator *ValidatorOmitNullBoolean[T]) FalseOrNilOrUnset(template ...string) *ValidatorOmitNullBoolean[T] {
	validator.context.AddWithValue(
		func() bool {
			val := validator.context.Value().(omitnull.Val[T])
			if val.IsNull() {
				return true
			}
			_value, isValue := val.Get()
			return !isValue || isBoolFalse(_value)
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

// Validate if an optional and nullable boolean value passes a custom function. The validation
// only passes if the value is set and not null and the custom function returns true.
// For example:
//
//	activated := omitnull.Val[bool]{}
//	activated.Set(false)
//	Is(v.OmitNullBoolean(activated).Passing((v bool) bool {
//		return v == someBoolFunction()
//	})
func (validator *ValidatorOmitNullBoolean[T]) Passing(function func(v T) bool, template ...string) *ValidatorOmitNullBoolean[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isValue := validator.context.Value().(omitnull.Val[T]).Get()
			return isValue && function(_value)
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
