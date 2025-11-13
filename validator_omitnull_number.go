package valgopt

import (
	"github.com/aarondl/opt/omitnull"
	"github.com/cohesivestack/valgo"
)

// The [ValidatorOmitNullNumber] provides functions for setting validation rules for
// optional and nullable numeric value types from the Opt library (omitnull.Val[T]), or a custom type
// based on a [TypeNumber]. These validators properly handle the optional and nullable nature of
// omitnull.Val[T] types, only validating when a value is set and not null.
type ValidatorOmitNullNumber[T TypeNumber] struct {
	context *valgo.ValidatorContext
}

// Receives an optional and nullable numeric value (omitnull.Val[T]) to validate.
//
// The value can be any golang numeric type (int64, int32, float32, uint,
// etc.) or a custom numeric type such as `type Level int32;`, wrapped in omitnull.Val.
// The validator will only perform validation checks when the value is set and not null.
//
// Optionally, the function can receive a name and title, in that order,
// to be displayed in the error messages. A `value_%N" pattern is used as a name in
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name `phone_number` will be
// humanized as `Phone Number`
func OmitNullNumber[T TypeNumber](value omitnull.Val[T], nameAndTitle ...string) *ValidatorOmitNullNumber[T] {
	return &ValidatorOmitNullNumber[T]{context: valgo.NewContext(value, nameAndTitle...)}
}

// Return the context of the validator. The context is useful to create a custom
// validator by extending this validator.
func (validator *ValidatorOmitNullNumber[T]) Context() *valgo.ValidatorContext {
	return validator.context
}

// Invert the logical value associated with the next validator function.
// For example:
//
//	// It will return false because Not() inverts the boolean value associated with the Zero() function
//	quantity := omitnull.Val[int]{}
//	quantity.Set(0)
//	Is(v.OmitNullNumber(quantity).Not().Zero()).Valid()
func (validator *ValidatorOmitNullNumber[T]) Not() *ValidatorOmitNullNumber[T] {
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
//	// This validator will pass because the input is Zero.
//	input := omitnull.Val[int]{}
//	input.Set(0)
//	isValid := v.Is(v.OmitNullNumber(input).GreaterThan(5).Or().Zero()).Valid()
func (validator *ValidatorOmitNullNumber[T]) Or() *ValidatorOmitNullNumber[T] {
	validator.context.Or()

	return validator
}

// Validate if an optional and nullable numeric value is equal to another. This function
// internally uses the golang `==` operator. The validation only passes if the
// value is set and not null and equal to the provided value.
// For example:
//
//	quantity := omitnull.Val[int]{}
//	quantity.Set(2)
//	Is(v.OmitNullNumber(quantity).EqualTo(2))
func (validator *ValidatorOmitNullNumber[T]) EqualTo(value T, template ...string) *ValidatorOmitNullNumber[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isValue := validator.context.Value().(omitnull.Val[T]).Get()
			return isValue && _value == value
		},
		valgo.ErrorKeyEqualTo, value, template...)

	return validator
}

// Validate if an optional and nullable numeric value is greater than another. This function
// internally uses the golang `>` operator. The validation only passes if the
// value is set and not null and greater than the provided value.
// For example:
//
//	quantity := omitnull.Val[int]{}
//	quantity.Set(3)
//	Is(v.OmitNullNumber(quantity).GreaterThan(2))
func (validator *ValidatorOmitNullNumber[T]) GreaterThan(value T, template ...string) *ValidatorOmitNullNumber[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isValue := validator.context.Value().(omitnull.Val[T]).Get()
			return isValue && _value > value
		},
		valgo.ErrorKeyGreaterThan, value, template...)

	return validator
}

// Validate if an optional and nullable numeric value is greater than or equal to another.
// This function internally uses the golang `>=` operator. The validation only
// passes if the value is set and not null and greater than or equal to the provided value.
// For example:
//
//	quantity := omitnull.Val[int]{}
//	quantity.Set(3)
//	Is(v.OmitNullNumber(quantity).GreaterOrEqualTo(3))
func (validator *ValidatorOmitNullNumber[T]) GreaterOrEqualTo(value T, template ...string) *ValidatorOmitNullNumber[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isValue := validator.context.Value().(omitnull.Val[T]).Get()
			return isValue && _value >= value
		},
		valgo.ErrorKeyGreaterOrEqualTo, value, template...)

	return validator
}

// Validate if an optional and nullable numeric value is less than another. This function
// internally uses the golang `<` operator. The validation only passes if the
// value is set and not null and less than the provided value.
// For example:
//
//	quantity := omitnull.Val[int]{}
//	quantity.Set(2)
//	Is(v.OmitNullNumber(quantity).LessThan(3))
func (validator *ValidatorOmitNullNumber[T]) LessThan(value T, template ...string) *ValidatorOmitNullNumber[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isValue := validator.context.Value().(omitnull.Val[T]).Get()
			return isValue && _value < value
		},
		valgo.ErrorKeyLessThan, value, template...)

	return validator
}

// Validate if an optional and nullable numeric value is less than or equal to another.
// This function internally uses the golang `<=` operator. The validation only
// passes if the value is set and not null and less than or equal to the provided value.
// For example:
//
//	quantity := omitnull.Val[int]{}
//	quantity.Set(2)
//	Is(v.OmitNullNumber(quantity).LessOrEqualTo(2))
func (validator *ValidatorOmitNullNumber[T]) LessOrEqualTo(value T, template ...string) *ValidatorOmitNullNumber[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isValue := validator.context.Value().(omitnull.Val[T]).Get()
			return isValue && _value <= value
		},
		valgo.ErrorKeyLessOrEqualTo, value, template...)

	return validator
}

// Validate if an optional and nullable number is within a range (inclusive). The validation
// only passes if the value is set and not null and within the specified range.
// For example:
//
//	quantity := omitnull.Val[int]{}
//	quantity.Set(3)
//	Is(v.OmitNullNumber(quantity).Between(2,6))
func (validator *ValidatorOmitNullNumber[T]) Between(min T, max T, template ...string) *ValidatorOmitNullNumber[T] {
	validator.context.AddWithParams(
		func() bool {
			_value, isValue := validator.context.Value().(omitnull.Val[T]).Get()
			if !isValue {
				return false
			}
			return _value >= min && _value <= max
		},
		valgo.ErrorKeyBetween,
		map[string]any{"min": min, "max": max, "value": validator.context.Value()},
		template...)

	return validator
}

// Validate if an optional and nullable numeric value is zero. The validation only passes
// if the value is set and not null and equal to zero.
//
// For example:
//
//	quantity := omitnull.Val[int]{}
//	quantity.Set(0)
//	Is(v.OmitNullNumber(quantity).Zero())
func (validator *ValidatorOmitNullNumber[T]) Zero(template ...string) *ValidatorOmitNullNumber[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isValue := validator.context.Value().(omitnull.Val[T]).Get()
			return isValue && _value == 0
		},
		valgo.ErrorKeyZero, validator.context.Value(), template...)

	return validator
}

// Validate if an optional and nullable numeric value is zero or unset. The validation only passes
// if the value is unset or equal to zero (but not null).
//
// For example:
//
//	quantity := omitnull.Val[int]{}
//	Is(v.OmitNullNumber(quantity).ZeroOrUnset())
//
//	quantity := omitnull.Val[int]{}
//	quantity.Unset()
//	Is(v.OmitNullNumber(quantity).ZeroOrUnset())
func (validator *ValidatorOmitNullNumber[T]) ZeroOrUnset(template ...string) *ValidatorOmitNullNumber[T] {
	validator.context.AddWithValue(
		func() bool {
			val := validator.context.Value().(omitnull.Val[T])
			if val.IsNull() {
				return false
			}
			_value, isValue := val.Get()
			return !isValue || _value == 0
		},
		"error_key_zero_or_unset", validator.context.Value(), template...)

	return validator
}

// Validate if an optional and nullable numeric value is zero or null or unset. The validation only passes
// if the value is null, unset, or (set and not null and equal to zero).
//
// For example:
//
//	quantity := omitnull.Val[int]{}
//	quantity.Set(0)
//	Is(v.OmitNullNumber(quantity).ZeroOrNilOrUnset())
//
//	nullQuantity := omitnull.Val[int]{}
//	nullQuantity.Null()
//	Is(v.OmitNullNumber(nullQuantity).ZeroOrNilOrUnset())
//
//	unsetQuantity := omitnull.Val[int]{}
//	unsetQuantity.Unset()
//	Is(v.OmitNullNumber(unsetQuantity).ZeroOrNilOrUnset())
func (validator *ValidatorOmitNullNumber[T]) ZeroOrNilOrUnset(template ...string) *ValidatorOmitNullNumber[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isValue := validator.context.Value().(omitnull.Val[T]).Get()
			return !isValue || _value == 0
		},
		"error_key_zero_or_unset", validator.context.Value(), template...)

	return validator
}

// Validate if an optional and nullable numeric value is set (not unset). The validation only passes
// if the value is set (either has a value or is null, but not unset).
// For example:
//
//	quantity := omitnull.Val[int]{}
//	quantity.Set(5)
//	Is(v.OmitNullNumber(quantity).Set())
//
//	nullQuantity := omitnull.Val[int]{}
//	nullQuantity.Null()
//	Is(v.OmitNullNumber(nullQuantity).Set())
func (validator *ValidatorOmitNullNumber[T]) Set(template ...string) *ValidatorOmitNullNumber[T] {
	validator.context.AddWithValue(
		func() bool {
			return !validator.context.Value().(omitnull.Val[T]).IsUnset()
		},
		"error_key_set", validator.context.Value(), template...)

	return validator
}

// Validate if an optional and nullable numeric value passes a custom function. The validation
// only passes if the value is set and not null and the custom function returns true.
// For example:
//
//	quantity := omitnull.Val[int]{}
//	quantity.Set(2)
//	Is(v.OmitNullNumber(quantity).Passing((v int) bool {
//		return v == getAllowedQuantity()
//	})
func (validator *ValidatorOmitNullNumber[T]) Passing(function func(v T) bool, template ...string) *ValidatorOmitNullNumber[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isValue := validator.context.Value().(omitnull.Val[T]).Get()
			return isValue && function(_value)
		},
		valgo.ErrorKeyPassing, validator.context.Value(), template...)

	return validator
}

// Validate if an optional and nullable number is present in a numeric slice. The validation
// only passes if the value is set and not null and found in the provided slice.
// For example:
//
//	quantity := omitnull.Val[int]{}
//	quantity.Set(3)
//	validQuantities := []int{1,3,5}
//	Is(v.OmitNullNumber(quantity).InSlice(validQuantities))
func (validator *ValidatorOmitNullNumber[T]) InSlice(slice []T, template ...string) *ValidatorOmitNullNumber[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isValue := validator.context.Value().(omitnull.Val[T]).Get()
			if !isValue {
				return false
			}
			for _, v := range slice {
				if _value == v {
					return true
				}
			}
			return false
		},
		valgo.ErrorKeyInSlice, validator.context.Value(), template...)

	return validator
}

// Validate if an optional and nullable numeric value is zero or null. The validation passes
// if the value is null or (set and not null and equal to zero).
//
// For example:
//
//	quantity := omitnull.Val[int]{}
//	quantity.Set(0)
//	Is(v.OmitNullNumber(quantity).ZeroOrNil())
//
//	nullQuantity := omitnull.Val[int]{}
//	nullQuantity.Null()
//	Is(v.OmitNullNumber(nullQuantity).ZeroOrNil())
func (validator *ValidatorOmitNullNumber[T]) ZeroOrNil(template ...string) *ValidatorOmitNullNumber[T] {
	validator.context.AddWithValue(
		func() bool {
			val := validator.context.Value().(omitnull.Val[T])
			if val.IsNull() {
				return true
			}
			_value, isValue := val.Get()
			return isValue && _value == 0
		},
		valgo.ErrorKeyZero, validator.context.Value(), template...)

	return validator
}

// Validate if an optional and nullable numeric value is null. The validation only passes
// if the value is null.
//
// For example:
//
//	nullQuantity := omitnull.Val[int]{}
//	nullQuantity.Null()
//	Is(v.OmitNullNumber(nullQuantity).Nil())
func (validator *ValidatorOmitNullNumber[T]) Nil(template ...string) *ValidatorOmitNullNumber[T] {
	validator.context.AddWithValue(
		func() bool {
			return validator.context.Value().(omitnull.Val[T]).IsNull()
		},
		valgo.ErrorKeyNil, validator.context.Value(), template...)

	return validator
}
