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
//	// Passes because input is zero (second Zero() check).
//	input := omit.Val[float32]{}
//	input.Set(0)
//	isValid := v.Is(v.OmitFloat32(input).GreaterThan(5).Or().Zero()).Valid()
func (validator *ValidatorOmitFloat[T]) Or() *ValidatorOmitFloat[T] {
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
//	// If input is unset, the chain succeeds and Zero() is not evaluated.
//	// Otherwise, input must be zero.
//	input := omit.Val[float32]{}
//	isValid := v.Is(v.OmitFloat32(input).Unset().OrElse().Zero()).Valid()
func (validator *ValidatorOmitFloat[T]) OrElse() *ValidatorOmitFloat[T] {
	validator.context.OrElse()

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

// Validate if an optional numeric value is zero or unset. The validation passes
// if the value is unset or (set and equal to zero).
//
// For example:
//
//	quantity := omit.Val[float32]{}
//	quantity.Set(0.0)
//	Is(v.OmitFloat32(quantity).ZeroOrUnset())
//
//	unsetQuantity := omit.Val[float32]{}
//	Is(v.OmitFloat32(unsetQuantity).ZeroOrUnset())
func (validator *ValidatorOmitFloat[T]) ZeroOrUnset(template ...string) *ValidatorOmitFloat[T] {
	validator.context.AddWithValue(
		func() bool {
			val := validator.context.Value().(omit.Val[T])
			if val.IsUnset() {
				return true
			}
			_value, isSet := val.Get()
			return isSet && _value == 0
		},
		valgo.ErrorKeyZero, validator.context.Value(), template...)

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
func (validator *ValidatorOmitFloat[T]) Passing(function func(v omit.Val[T]) bool, template ...string) *ValidatorOmitFloat[T] {
	validator.context.AddWithValue(
		func() bool {
			return function(validator.context.Value().(omit.Val[T]))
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
