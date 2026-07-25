package valgopt

import (
	"math"

	"github.com/aarondl/opt/null"
	"github.com/cohesivestack/valgo"
)

// The [ValidatorNullFloat] provides functions for setting validation rules for
// nullable float value types from the Opt library (null.Val[T]), or a custom type
// based on a float32 or float64. These validators properly handle the nullable
// nature of null.Val[T] types, only validating when a value is not null.
type ValidatorNullFloat[T ~float32 | ~float64] struct {
	context *valgo.ValidatorContext
}

// Receives a nullable float32 value (null.Val[T]) to validate.
//
// The value can also be a custom float32 type such as type Price float32, wrapped in null.Val.
// The validator will only perform validation checks when the value is not null.
//
// Optionally, the function can receive a name and title, in that order,
// to be displayed in the error messages. A `value_%N" pattern is used as a name in
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name `phone_number` will be
// humanized as `Phone Number`
func NullFloat32[T ~float32](value null.Val[T], nameAndTitle ...string) *ValidatorNullFloat[T] {
	return &ValidatorNullFloat[T]{context: valgo.NewContext(value, nameAndTitle...)}
}

// Receives a nullable float64 value (null.Val[T]) to validate.
//
// The value can also be a custom float64 type such as type Price float64, wrapped in null.Val.
// The validator will only perform validation checks when the value is not null.
//
// Optionally, the function can receive a name and title, in that order,
// to be displayed in the error messages. A `value_%N" pattern is used as a name in
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name `phone_number` will be
// humanized as `Phone Number`
func NullFloat64[T ~float64](value null.Val[T], nameAndTitle ...string) *ValidatorNullFloat[T] {
	return &ValidatorNullFloat[T]{context: valgo.NewContext(value, nameAndTitle...)}
}

// Return the context of the validator. The context is useful to create a custom
// validator by extending this validator.
func (validator *ValidatorNullFloat[T]) Context() *valgo.ValidatorContext {
	return validator.context
}

// Invert the logical value associated with the next validator function.
// For example:
//
//	// It will return false because Not() inverts the boolean value associated with the Zero() function
//	quantity := null.Val[float32]{}
//	quantity.Set(0.0)
//	Is(v.NullFloat32(quantity).Not().Zero()).Valid()
func (validator *ValidatorNullFloat[T]) Not() *ValidatorNullFloat[T] {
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
//	input := null.Val[float32]{}
//	input.Set(0.0)
//	isValid := v.Is(v.NullFloat32(input).GreaterThan(5.0).Or().Zero()).Valid()
func (validator *ValidatorNullFloat[T]) Or() *ValidatorNullFloat[T] {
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
//	// If input is null, the chain succeeds and Zero() is not evaluated.
//	// Otherwise, input must be zero.
//	input := null.Val[float32]{}
//	isValid := v.Is(v.NullFloat32(input).Nil().OrElse().Zero()).Valid()
func (validator *ValidatorNullFloat[T]) OrElse() *ValidatorNullFloat[T] {
	validator.context.OrElse()

	return validator
}

// Validate if a nullable numeric value is equal to another. This function
// internally uses the golang `==` operator. The validation only passes if the
// value is not null and equal to the provided value.
// For example:
//
//	quantity := null.Val[float32]{}
//	quantity.Set(2.0)
//	Is(v.NullFloat32(quantity).EqualTo(2.0))
func (validator *ValidatorNullFloat[T]) EqualTo(value T, template ...string) *ValidatorNullFloat[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isNotNull := validator.context.Value().(null.Val[T]).Get()
			return isNotNull && _value == value
		},
		valgo.ErrorKeyEqualTo, value, template...)

	return validator
}

// Validate if a nullable numeric value is greater than another. This function
// internally uses the golang `>` operator. The validation only passes if the
// value is not null and greater than the provided value.
// For example:
//
//	quantity := null.Val[float32]{}
//	quantity.Set(3.0)
//	Is(v.NullFloat32(quantity).GreaterThan(2.0))
func (validator *ValidatorNullFloat[T]) GreaterThan(value T, template ...string) *ValidatorNullFloat[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isNotNull := validator.context.Value().(null.Val[T]).Get()
			return isNotNull && _value > value
		},
		valgo.ErrorKeyGreaterThan, value, template...)

	return validator
}

// Validate if a nullable numeric value is greater than or equal to another.
// This function internally uses the golang `>=` operator. The validation only
// passes if the value is not null and greater than or equal to the provided value.
// For example:
//
//	quantity := null.Val[float32]{}
//	quantity.Set(3.0)
//	Is(v.NullFloat32(quantity).GreaterOrEqualTo(3.0))
func (validator *ValidatorNullFloat[T]) GreaterOrEqualTo(value T, template ...string) *ValidatorNullFloat[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isNotNull := validator.context.Value().(null.Val[T]).Get()
			return isNotNull && _value >= value
		},
		valgo.ErrorKeyGreaterOrEqualTo, value, template...)

	return validator
}

// Validate if a nullable numeric value is less than another. This function
// internally uses the golang `<` operator. The validation only passes if the
// value is not null and less than the provided value.
// For example:
//
//	quantity := null.Val[float32]{}
//	quantity.Set(2.0)
//	Is(v.NullFloat32(quantity).LessThan(3.0))
func (validator *ValidatorNullFloat[T]) LessThan(value T, template ...string) *ValidatorNullFloat[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isNotNull := validator.context.Value().(null.Val[T]).Get()
			return isNotNull && _value < value
		},
		valgo.ErrorKeyLessThan, value, template...)

	return validator
}

// Validate if a nullable numeric value is less than or equal to another.
// This function internally uses the golang `<=` operator. The validation only
// passes if the value is not null and less than or equal to the provided value.
// For example:
//
//	quantity := null.Val[float32]{}
//	quantity.Set(2.0)
//	Is(v.NullFloat32(quantity).LessOrEqualTo(2.0))
func (validator *ValidatorNullFloat[T]) LessOrEqualTo(value T, template ...string) *ValidatorNullFloat[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isNotNull := validator.context.Value().(null.Val[T]).Get()
			return isNotNull && _value <= value
		},
		valgo.ErrorKeyLessOrEqualTo, value, template...)

	return validator
}

// Validate if a nullable number is within a range (inclusive). The validation
// only passes if the value is not null and within the specified range.
// For example:
//
//	quantity := null.Val[float32]{}
//	quantity.Set(3.0)
//	Is(v.NullFloat32(quantity).Between(2.0, 6.0))
func (validator *ValidatorNullFloat[T]) Between(min T, max T, template ...string) *ValidatorNullFloat[T] {
	validator.context.AddWithParams(
		func() bool {
			_value, isNotNull := validator.context.Value().(null.Val[T]).Get()
			if !isNotNull {
				return false
			}
			return _value >= min && _value <= max
		},
		valgo.ErrorKeyBetween,
		map[string]any{"min": min, "max": max, "value": validator.context.Value()},
		template...)

	return validator
}

// Validate if a nullable numeric value is zero. The validation only passes
// if the value is not null and equal to zero.
//
// For example:
//
//	quantity := null.Val[float32]{}
//	quantity.Set(0.0)
//	Is(v.NullFloat32(quantity).Zero())
func (validator *ValidatorNullFloat[T]) Zero(template ...string) *ValidatorNullFloat[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isNotNull := validator.context.Value().(null.Val[T]).Get()
			return isNotNull && _value == 0
		},
		valgo.ErrorKeyZero, validator.context.Value(), template...)

	return validator
}

// Validate if a nullable numeric value is positive (greater than zero).
// The validation only passes if the value is not null and greater than zero.
//
// For example:
//
//	quantity := null.Val[float32]{}
//	quantity.Set(5.5)
//	Is(v.NullFloat32(quantity).Positive())
func (validator *ValidatorNullFloat[T]) Positive(template ...string) *ValidatorNullFloat[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isNotNull := validator.context.Value().(null.Val[T]).Get()
			return isNotNull && _value > 0
		},
		valgo.ErrorKeyPositive, validator.context.Value(), template...)

	return validator
}

// Validate if a nullable numeric value is negative (less than zero).
// The validation only passes if the value is not null and less than zero.
//
// For example:
//
//	quantity := null.Val[float32]{}
//	quantity.Set(-5.5)
//	Is(v.NullFloat32(quantity).Negative())
func (validator *ValidatorNullFloat[T]) Negative(template ...string) *ValidatorNullFloat[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isNotNull := validator.context.Value().(null.Val[T]).Get()
			return isNotNull && _value < 0
		},
		valgo.ErrorKeyNegative, validator.context.Value(), template...)

	return validator
}

// Validate if a nullable numeric value passes a custom function. The validation
// only passes if the value is not null and the custom function returns true.
// For example:
//
//	quantity := null.Val[float32]{}
//	quantity.Set(2.0)
//	Is(v.NullFloat32(quantity).Passing((v float32) bool {
//		return v == getAllowedQuantity()
//	})
func (validator *ValidatorNullFloat[T]) Passing(function func(v null.Val[T]) bool, template ...string) *ValidatorNullFloat[T] {
	validator.context.AddWithValue(
		func() bool {
			return function(validator.context.Value().(null.Val[T]))
		},
		valgo.ErrorKeyPassing, validator.context.Value(), template...)

	return validator
}

// Validate if a nullable number is present in a numeric slice. The validation
// only passes if the value is not null and found in the provided slice.
// For example:
//
//	quantity := null.Val[float32]{}
//	quantity.Set(3.0)
//	validQuantities := []float32{1.0, 3.0, 5.0}
//	Is(v.NullFloat32(quantity).InSlice(validQuantities))
func (validator *ValidatorNullFloat[T]) InSlice(slice []T, template ...string) *ValidatorNullFloat[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isNotNull := validator.context.Value().(null.Val[T]).Get()
			if !isNotNull {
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

// Validate if a nullable numeric value is NaN (Not a Number). The validation
// only passes if the value is not null and is NaN.
//
// For example:
//
//	quantity := null.Val[float32]{}
//	quantity.Set(float32(math.NaN()))
//	Is(v.NullFloat32(quantity).NaN())
func (validator *ValidatorNullFloat[T]) NaN(template ...string) *ValidatorNullFloat[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isNotNull := validator.context.Value().(null.Val[T]).Get()
			return isNotNull && math.IsNaN(float64(_value))
		},
		valgo.ErrorKeyNaN, validator.context.Value(), template...)

	return validator
}

// Validate if a nullable numeric value is infinite (positive or negative infinity).
// The validation only passes if the value is not null and is infinite.
//
// For example:
//
//	quantity := null.Val[float32]{}
//	quantity.Set(float32(math.Inf(1)))
//	Is(v.NullFloat32(quantity).Infinite())
func (validator *ValidatorNullFloat[T]) Infinite(template ...string) *ValidatorNullFloat[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isNotNull := validator.context.Value().(null.Val[T]).Get()
			return isNotNull && math.IsInf(float64(_value), 0)
		},
		valgo.ErrorKeyInfinite, validator.context.Value(), template...)

	return validator
}

// Validate if a nullable numeric value is finite (not NaN and not infinite).
// The validation only passes if the value is not null and is finite.
//
// For example:
//
//	quantity := null.Val[float32]{}
//	quantity.Set(3.14)
//	Is(v.NullFloat32(quantity).Finite())
func (validator *ValidatorNullFloat[T]) Finite(template ...string) *ValidatorNullFloat[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isNotNull := validator.context.Value().(null.Val[T]).Get()
			if !isNotNull {
				return false
			}
			return !math.IsNaN(float64(_value)) && !math.IsInf(float64(_value), 0)
		},
		valgo.ErrorKeyFinite, validator.context.Value(), template...)

	return validator
}

// Validate if a nullable numeric value is zero or null. The validation passes
// if the value is null or equal to zero.
//
// For example:
//
//	quantity := null.Val[float32]{}
//	quantity.Set(0.0)
//	Is(v.NullFloat32(quantity).ZeroOrNil())
//
//	nullQuantity := null.Val[float32]{}
//	Is(v.NullFloat32(nullQuantity).ZeroOrNil())
func (validator *ValidatorNullFloat[T]) ZeroOrNil(template ...string) *ValidatorNullFloat[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isNotNull := validator.context.Value().(null.Val[T]).Get()
			return !isNotNull || _value == 0
		},
		valgo.ErrorKeyZero, validator.context.Value(), template...)

	return validator
}

// Validate if a nullable numeric value is null. The validation only passes
// if the value is null.
//
// For example:
//
//	nullQuantity := null.Val[float32]{}
//	Is(v.NullFloat32(nullQuantity).Nil())
func (validator *ValidatorNullFloat[T]) Nil(template ...string) *ValidatorNullFloat[T] {
	validator.context.AddWithValue(
		func() bool {
			_, isNotNull := validator.context.Value().(null.Val[T]).Get()
			return !isNotNull
		},
		valgo.ErrorKeyNil, validator.context.Value(), template...)

	return validator
}
