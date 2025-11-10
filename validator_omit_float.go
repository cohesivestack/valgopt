package valgopt

import (
	"math"

	"github.com/aarondl/opt/omit"
	"github.com/cohesivestack/valgo"
)

// The [ValidatorOmitFloat] provides functions for setting validation rules for
// optional float value types from the Opt library (omit.Val[T]), or a custom type
// based on a float32 or float64. These validators properly handle the optional
// nature of omit.Val[T] types, only validating when a value is set.
type ValidatorOmitFloat[T ~float32 | ~float64] struct {
	context *valgo.ValidatorContext
}

// Receives an optional float32 value (omit.Val[T]) to validate.
//
// The value can also be a custom float32 type such as type Price float32, wrapped in omit.Val.
// The validator will only perform validation checks when the value is set.
//
// Optionally, the function can receive a name and title, in that order,
// to be displayed in the error messages. A `value_%N" pattern is used as a name in
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name `phone_number` will be
// humanized as `Phone Number`
func OmitFloat32[T ~float32](value omit.Val[T], nameAndTitle ...string) *ValidatorOmitFloat[T] {
	return &ValidatorOmitFloat[T]{context: valgo.NewContext(value, nameAndTitle...)}
}

// Receives an optional float64 value (omit.Val[T]) to validate.
//
// The value can also be a custom float64 type such as type Price float64, wrapped in omit.Val.
// The validator will only perform validation checks when the value is set.
//
// Optionally, the function can receive a name and title, in that order,
// to be displayed in the error messages. A `value_%N" pattern is used as a name in
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name `phone_number` will be
// humanized as `Phone Number`
func OmitFloat64[T ~float64](value omit.Val[T], nameAndTitle ...string) *ValidatorOmitFloat[T] {
	return &ValidatorOmitFloat[T]{context: valgo.NewContext(value, nameAndTitle...)}
}

// Return the context of the validator. The context is useful to create a custom
// validator by extending this validator.
func (validator *ValidatorOmitFloat[T]) Context() *valgo.ValidatorContext {
	return validator.context
}

// Invert the logical value associated with the next validator function.
// For example:
//
//	// It will return false because Not() inverts the boolean value associated with the Zero() function
//	quantity := omit.Val[float32]{}
//	quantity.Set(0)
//	Is(v.OmitFloat32(quantity).Not().Zero()).Valid()
func (validator *ValidatorOmitFloat[T]) Not() *ValidatorOmitFloat[T] {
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
//	input := omit.Val[float32]{}
//	input.Set(0)
//	isValid := v.Is(v.OmitFloat32(input).GreaterThan(5).Or().Zero()).Valid()
func (validator *ValidatorOmitFloat[T]) Or() *ValidatorOmitFloat[T] {
	validator.context.Or()

	return validator
}

// Validate if an optional numeric value is equal to another. This function
// internally uses the golang `==` operator. The validation only passes if the
// value is set and equal to the provided value.
// For example:
//
//	quantity := omit.Val[float32]{}
//	quantity.Set(2.0)
//	Is(v.OmitFloat32(quantity).EqualTo(2.0))
func (validator *ValidatorOmitFloat[T]) EqualTo(value T, template ...string) *ValidatorOmitFloat[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
			return isSet && _value == value
		},
		valgo.ErrorKeyEqualTo, value, template...)

	return validator
}

// Validate if an optional numeric value is greater than another. This function
// internally uses the golang `>` operator. The validation only passes if the
// value is set and greater than the provided value.
// For example:
//
//	quantity := omit.Val[float32]{}
//	quantity.Set(3.0)
//	Is(v.OmitFloat32(quantity).GreaterThan(2.0))
func (validator *ValidatorOmitFloat[T]) GreaterThan(value T, template ...string) *ValidatorOmitFloat[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
			return isSet && _value > value
		},
		valgo.ErrorKeyGreaterThan, value, template...)

	return validator
}

// Validate if an optional numeric value is greater than or equal to another.
// This function internally uses the golang `>=` operator. The validation only
// passes if the value is set and greater than or equal to the provided value.
// For example:
//
//	quantity := omit.Val[float32]{}
//	quantity.Set(3.0)
//	Is(v.OmitFloat32(quantity).GreaterOrEqualTo(3.0))
func (validator *ValidatorOmitFloat[T]) GreaterOrEqualTo(value T, template ...string) *ValidatorOmitFloat[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
			return isSet && _value >= value
		},
		valgo.ErrorKeyGreaterOrEqualTo, value, template...)

	return validator
}

// Validate if an optional numeric value is less than another. This function
// internally uses the golang `<` operator. The validation only passes if the
// value is set and less than the provided value.
// For example:
//
//	quantity := omit.Val[float32]{}
//	quantity.Set(2.0)
//	Is(v.OmitFloat32(quantity).LessThan(3.0))
func (validator *ValidatorOmitFloat[T]) LessThan(value T, template ...string) *ValidatorOmitFloat[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
			return isSet && _value < value
		},
		valgo.ErrorKeyLessThan, value, template...)

	return validator
}

// Validate if an optional numeric value is less than or equal to another.
// This function internally uses the golang `<=` operator. The validation only
// passes if the value is set and less than or equal to the provided value.
// For example:
//
//	quantity := omit.Val[float32]{}
//	quantity.Set(2.0)
//	Is(v.OmitFloat32(quantity).LessOrEqualTo(2.0))
func (validator *ValidatorOmitFloat[T]) LessOrEqualTo(value T, template ...string) *ValidatorOmitFloat[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
			return isSet && _value <= value
		},
		valgo.ErrorKeyLessOrEqualTo, value, template...)

	return validator
}

// Validate if an optional number is within a range (inclusive). The validation
// only passes if the value is set and within the specified range.
// For example:
//
//	quantity := omit.Val[float32]{}
//	quantity.Set(3.0)
//	Is(v.OmitFloat32(quantity).Between(2.0, 6.0))
func (validator *ValidatorOmitFloat[T]) Between(min T, max T, template ...string) *ValidatorOmitFloat[T] {
	validator.context.AddWithParams(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
			if !isSet {
				return false
			}
			return _value >= min && _value <= max
		},
		valgo.ErrorKeyBetween,
		map[string]any{"min": min, "max": max, "value": validator.context.Value()},
		template...)

	return validator
}

// Validate if an optional numeric value is zero. The validation only passes
// if the value is set and equal to zero.
//
// For example:
//
//	quantity := omit.Val[float32]{}
//	quantity.Set(0.0)
//	Is(v.OmitFloat32(quantity).Zero())
func (validator *ValidatorOmitFloat[T]) Zero(template ...string) *ValidatorOmitFloat[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
			return isSet && _value == 0
		},
		valgo.ErrorKeyZero, validator.context.Value(), template...)

	return validator
}

// Validate if an optional numeric value is zero or unset. The validation only passes
// if the value is unset or equal to zero.
//
// For example:
//
//	quantity := omit.Val[float32]{}
//	Is(v.OmitFloat32(quantity).ZeroOrUnset())
//
//	quantity := omit.Val[float32]{}
//	quantity.Unset()
//	Is(v.OmitFloat32(quantity).ZeroOrUnset())
func (validator *ValidatorOmitFloat[T]) ZeroOrUnset(template ...string) *ValidatorOmitFloat[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
			return !isSet || _value == 0
		},
		"error_key_zero_or_unset", validator.context.Value(), template...)

	return validator
}

// Validate if an optional numeric value is set. The validation only passes
// if the value is set.
// For example:
//
//	quantity := omit.Val[float32]{}
//	quantity.Set(5.0)
//	Is(v.OmitFloat32(quantity).Set())
func (validator *ValidatorOmitFloat[T]) Set(template ...string) *ValidatorOmitFloat[T] {
	validator.context.AddWithValue(
		func() bool {
			return !validator.context.Value().(omit.Val[T]).IsUnset()
		},
		"error_key_set", validator.context.Value(), template...)

	return validator
}

// Validate if an optional numeric value is positive (greater than zero).
// The validation only passes if the value is set and greater than zero.
//
// For example:
//
//	quantity := omit.Val[float32]{}
//	quantity.Set(5.5)
//	Is(v.OmitFloat32(quantity).Positive())
func (validator *ValidatorOmitFloat[T]) Positive(template ...string) *ValidatorOmitFloat[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
			return isSet && _value > 0
		},
		valgo.ErrorKeyPositive, validator.context.Value(), template...)

	return validator
}

// Validate if an optional numeric value is negative (less than zero).
// The validation only passes if the value is set and less than zero.
//
// For example:
//
//	quantity := omit.Val[float32]{}
//	quantity.Set(-5.5)
//	Is(v.OmitFloat32(quantity).Negative())
func (validator *ValidatorOmitFloat[T]) Negative(template ...string) *ValidatorOmitFloat[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
			return isSet && _value < 0
		},
		valgo.ErrorKeyNegative, validator.context.Value(), template...)

	return validator
}

// Validate if an optional numeric value passes a custom function. The validation
// only passes if the value is set and the custom function returns true.
// For example:
//
//	quantity := omit.Val[float32]{}
//	quantity.Set(2.0)
//	Is(v.OmitFloat32(quantity).Passing((v float32) bool {
//		return v == getAllowedQuantity()
//	})
func (validator *ValidatorOmitFloat[T]) Passing(function func(v T) bool, template ...string) *ValidatorOmitFloat[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
			return isSet && function(_value)
		},
		valgo.ErrorKeyPassing, validator.context.Value(), template...)

	return validator
}

// Validate if an optional number is present in a numeric slice. The validation
// only passes if the value is set and found in the provided slice.
// For example:
//
//	quantity := omit.Val[float32]{}
//	quantity.Set(3.0)
//	validQuantities := []float32{1.0, 3.0, 5.0}
//	Is(v.OmitFloat32(quantity).InSlice(validQuantities))
func (validator *ValidatorOmitFloat[T]) InSlice(slice []T, template ...string) *ValidatorOmitFloat[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
			if !isSet {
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

// Validate if an optional numeric value is NaN (Not a Number). The validation
// only passes if the value is set and is NaN.
//
// For example:
//
//	quantity := omit.Val[float32]{}
//	quantity.Set(float32(math.NaN()))
//	Is(v.OmitFloat32(quantity).NaN())
func (validator *ValidatorOmitFloat[T]) NaN(template ...string) *ValidatorOmitFloat[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
			return isSet && math.IsNaN(float64(_value))
		},
		valgo.ErrorKeyNaN, validator.context.Value(), template...)

	return validator
}

// Validate if an optional numeric value is infinite (positive or negative infinity).
// The validation only passes if the value is set and is infinite.
//
// For example:
//
//	quantity := omit.Val[float32]{}
//	quantity.Set(float32(math.Inf(1)))
//	Is(v.OmitFloat32(quantity).Infinite())
func (validator *ValidatorOmitFloat[T]) Infinite(template ...string) *ValidatorOmitFloat[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
			return isSet && math.IsInf(float64(_value), 0)
		},
		valgo.ErrorKeyInfinite, validator.context.Value(), template...)

	return validator
}

// Validate if an optional numeric value is finite (not NaN and not infinite).
// The validation only passes if the value is set and is finite.
//
// For example:
//
//	quantity := omit.Val[float32]{}
//	quantity.Set(3.14)
//	Is(v.OmitFloat32(quantity).Finite())
func (validator *ValidatorOmitFloat[T]) Finite(template ...string) *ValidatorOmitFloat[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
			if !isSet {
				return false
			}
			return !math.IsNaN(float64(_value)) && !math.IsInf(float64(_value), 0)
		},
		valgo.ErrorKeyFinite, validator.context.Value(), template...)

	return validator
}
