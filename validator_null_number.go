package valgopt

import (
	"github.com/aarondl/opt/null"
	"github.com/cohesivestack/valgo"
)

// The [ValidatorNullNumber] provides functions for setting validation rules for
// nullable numeric value types from the Opt library (null.Val[T]), or a custom type
// based on a [TypeNumber]. These validators properly handle the nullable nature of
// null.Val[T] types, only validating when a value is not null.
type ValidatorNullNumber[T TypeNumber] struct {
	context *valgo.ValidatorContext
}

// Receives a nullable numeric value (null.Val[T]) to validate.
//
// The value can be any golang numeric type (int64, int32, float32, uint,
// etc.) or a custom numeric type such as `type Level int32;`, wrapped in null.Val.
// The validator will only perform validation checks when the value is not null.
//
// Optionally, the function can receive a name and title, in that order,
// to be displayed in the error messages. A `value_%N" pattern is used as a name in
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name `phone_number` will be
// humanized as `Phone Number`
func NullNumber[T TypeNumber](value null.Val[T], nameAndTitle ...string) *ValidatorNullNumber[T] {
	return &ValidatorNullNumber[T]{context: valgo.NewContext(value, nameAndTitle...)}
}

// Return the context of the validator. The context is useful to create a custom
// validator by extending this validator.
func (validator *ValidatorNullNumber[T]) Context() *valgo.ValidatorContext {
	return validator.context
}

// Invert the logical value associated with the next validator function.
// For example:
//
//	// It will return false because Not() inverts the boolean value associated with the Zero() function
//	quantity := null.Val[int]{}
//	quantity.Set(0)
//	Is(v.NullNumber(quantity).Not().Zero()).Valid()
func (validator *ValidatorNullNumber[T]) Not() *ValidatorNullNumber[T] {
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
//	input := null.Val[int]{}
//	input.Set(0)
//	isValid := v.Is(v.NullNumber(input).GreaterThan(5).Or().Zero()).Valid()
func (validator *ValidatorNullNumber[T]) Or() *ValidatorNullNumber[T] {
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
//	input := null.Val[int]{}
//	isValid := v.Is(v.NullNumber(input).Nil().OrElse().Zero()).Valid()
func (validator *ValidatorNullNumber[T]) OrElse() *ValidatorNullNumber[T] {
	validator.context.OrElse()

	return validator
}

// Validate if a nullable numeric value is equal to another. This function
// internally uses the golang `==` operator. The validation only passes if the
// value is not null and equal to the provided value.
// For example:
//
//	quantity := null.Val[int]{}
//	quantity.Set(2)
//	Is(v.NullNumber(quantity).EqualTo(2))
func (validator *ValidatorNullNumber[T]) EqualTo(value T, template ...string) *ValidatorNullNumber[T] {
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
//	quantity := null.Val[int]{}
//	quantity.Set(3)
//	Is(v.NullNumber(quantity).GreaterThan(2))
func (validator *ValidatorNullNumber[T]) GreaterThan(value T, template ...string) *ValidatorNullNumber[T] {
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
//	quantity := null.Val[int]{}
//	quantity.Set(3)
//	Is(v.NullNumber(quantity).GreaterOrEqualTo(3))
func (validator *ValidatorNullNumber[T]) GreaterOrEqualTo(value T, template ...string) *ValidatorNullNumber[T] {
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
//	quantity := null.Val[int]{}
//	quantity.Set(2)
//	Is(v.NullNumber(quantity).LessThan(3))
func (validator *ValidatorNullNumber[T]) LessThan(value T, template ...string) *ValidatorNullNumber[T] {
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
//	quantity := null.Val[int]{}
//	quantity.Set(2)
//	Is(v.NullNumber(quantity).LessOrEqualTo(2))
func (validator *ValidatorNullNumber[T]) LessOrEqualTo(value T, template ...string) *ValidatorNullNumber[T] {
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
//	quantity := null.Val[int]{}
//	quantity.Set(3)
//	Is(v.NullNumber(quantity).Between(2,6))
func (validator *ValidatorNullNumber[T]) Between(min T, max T, template ...string) *ValidatorNullNumber[T] {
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
//	quantity := null.Val[int]{}
//	quantity.Set(0)
//	Is(v.NullNumber(quantity).Zero())
func (validator *ValidatorNullNumber[T]) Zero(template ...string) *ValidatorNullNumber[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isNotNull := validator.context.Value().(null.Val[T]).Get()
			return isNotNull && _value == 0
		},
		valgo.ErrorKeyZero, validator.context.Value(), template...)

	return validator
}

// Validate if a nullable numeric value is zero or null. The validation passes
// if the value is null or equal to zero.
//
// For example:
//
//	quantity := null.Val[int]{}
//	quantity.Set(0)
//	Is(v.NullNumber(quantity).ZeroOrNil())
//
//	nullQuantity := null.Val[int]{}
//	Is(v.NullNumber(nullQuantity).ZeroOrNil())
func (validator *ValidatorNullNumber[T]) ZeroOrNil(template ...string) *ValidatorNullNumber[T] {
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
//	nullQuantity := null.Val[int]{}
//	Is(v.NullNumber(nullQuantity).Nil())
func (validator *ValidatorNullNumber[T]) Nil(template ...string) *ValidatorNullNumber[T] {
	validator.context.AddWithValue(
		func() bool {
			_, isNotNull := validator.context.Value().(null.Val[T]).Get()
			return !isNotNull
		},
		valgo.ErrorKeyNil, validator.context.Value(), template...)

	return validator
}

// Validate if a nullable numeric value passes a custom function. The validation
// only passes if the value is not null and the custom function returns true.
// For example:
//
//	quantity := null.Val[int]{}
//	quantity.Set(2)
//	Is(v.NullNumber(quantity).Passing((v int) bool {
//		return v == getAllowedQuantity()
//	})
func (validator *ValidatorNullNumber[T]) Passing(function func(v null.Val[T]) bool, template ...string) *ValidatorNullNumber[T] {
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
//	quantity := null.Val[int]{}
//	quantity.Set(3)
//	validQuantities := []int{1,3,5}
//	Is(v.NullNumber(quantity).InSlice(validQuantities))
func (validator *ValidatorNullNumber[T]) InSlice(slice []T, template ...string) *ValidatorNullNumber[T] {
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
