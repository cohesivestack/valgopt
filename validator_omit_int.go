package valgopt

import (
	"github.com/aarondl/opt/omit"
	"github.com/cohesivestack/valgo"
)

// The [ValidatorOmitInt] provides functions for setting validation rules for
// optional int value types from the Opt library (omit.Val[T]), or a custom type
// based on a int, int8, int16, int32, or int64. These validators properly handle
// the optional nature of omit.Val[T] types, only validating when a value is set.
type ValidatorOmitInt[T ~int | ~int8 | ~int16 | ~int32 | ~int64] struct {
	context *valgo.ValidatorContext
}

// Receives an optional int value (omit.Val[T]) to validate.
//
// The value can also be a custom int type such as type Age int, wrapped in omit.Val.
// The validator will only perform validation checks when the value is set.
//
// Optionally, the function can receive a name and title, in that order,
// to be displayed in the error messages. A `value_%N" pattern is used as a name in
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name `phone_number` will be
// humanized as `Phone Number`
func OmitInt[T ~int | ~int8 | ~int16 | ~int32 | ~int64](value omit.Val[T], nameAndTitle ...string) *ValidatorOmitInt[T] {
	return &ValidatorOmitInt[T]{context: valgo.NewContext(value, nameAndTitle...)}
}

// Receives an optional int8 value (omit.Val[T]) to validate.
//
// The value can also be a custom int8 type such as type Age int8, wrapped in omit.Val.
// The validator will only perform validation checks when the value is set.
//
// Optionally, the function can receive a name and title, in that order,
// to be displayed in the error messages. A `value_%N" pattern is used as a name in
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name `phone_number` will be
// humanized as `Phone Number`
func OmitInt8[T ~int8](value omit.Val[T], nameAndTitle ...string) *ValidatorOmitInt[T] {
	return &ValidatorOmitInt[T]{context: valgo.NewContext(value, nameAndTitle...)}
}

// Receives an optional int16 value (omit.Val[T]) to validate.
//
// The value can also be a custom int16 type such as type Age int16, wrapped in omit.Val.
// The validator will only perform validation checks when the value is set.
//
// Optionally, the function can receive a name and title, in that order,
// to be displayed in the error messages. A `value_%N" pattern is used as a name in
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name `phone_number` will be
// humanized as `Phone Number`
func OmitInt16[T ~int16](value omit.Val[T], nameAndTitle ...string) *ValidatorOmitInt[T] {
	return &ValidatorOmitInt[T]{context: valgo.NewContext(value, nameAndTitle...)}
}

// Receives an optional int32 value (omit.Val[T]) to validate.
//
// The value can also be a custom int32 type such as type Age int32, wrapped in omit.Val.
// The validator will only perform validation checks when the value is set.
//
// Optionally, the function can receive a name and title, in that order,
// to be displayed in the error messages. A `value_%N" pattern is used as a name in
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name `phone_number` will be
// humanized as `Phone Number`
func OmitInt32[T ~int32](value omit.Val[T], nameAndTitle ...string) *ValidatorOmitInt[T] {
	return &ValidatorOmitInt[T]{context: valgo.NewContext(value, nameAndTitle...)}
}

// Receives an optional int64 value (omit.Val[T]) to validate.
//
// The value can also be a custom int64 type such as type Age int64, wrapped in omit.Val.
// The validator will only perform validation checks when the value is set.
//
// Optionally, the function can receive a name and title, in that order,
// to be displayed in the error messages. A `value_%N" pattern is used as a name in
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name `phone_number` will be
// humanized as `Phone Number`
func OmitInt64[T ~int64](value omit.Val[T], nameAndTitle ...string) *ValidatorOmitInt[T] {
	return &ValidatorOmitInt[T]{context: valgo.NewContext(value, nameAndTitle...)}
}

// Return the context of the validator. The context is useful to create a custom
// validator by extending this validator.
func (validator *ValidatorOmitInt[T]) Context() *valgo.ValidatorContext {
	return validator.context
}

// Invert the logical value associated with the next validator function.
// For example:
//
//	// It will return false because Not() inverts the boolean value associated with the Zero() function
//	quantity := omit.Val[int]{}
//	quantity.Set(0)
//	Is(v.OmitInt(quantity).Not().Zero()).Valid()
func (validator *ValidatorOmitInt[T]) Not() *ValidatorOmitInt[T] {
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
//	input := omit.Val[int]{}
//	input.Set(0)
//	isValid := v.Is(v.OmitInt(input).GreaterThan(5).Or().Zero()).Valid()
func (validator *ValidatorOmitInt[T]) Or() *ValidatorOmitInt[T] {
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
//	input := omit.Val[int]{}
//	isValid := v.Is(v.OmitInt(input).Unset().OrElse().Zero()).Valid()
func (validator *ValidatorOmitInt[T]) OrElse() *ValidatorOmitInt[T] {
	validator.context.OrElse()

	return validator
}

// Validate if an optional numeric value is equal to another. This function
// internally uses the golang `==` operator. The validation only passes if the
// value is set and equal to the provided value.
// For example:
//
//	quantity := omit.Val[int]{}
//	quantity.Set(2)
//	Is(v.OmitInt(quantity).EqualTo(2))
func (validator *ValidatorOmitInt[T]) EqualTo(value T, template ...string) *ValidatorOmitInt[T] {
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
//	quantity := omit.Val[int]{}
//	quantity.Set(3)
//	Is(v.OmitInt(quantity).GreaterThan(2))
func (validator *ValidatorOmitInt[T]) GreaterThan(value T, template ...string) *ValidatorOmitInt[T] {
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
//	quantity := omit.Val[int]{}
//	quantity.Set(3)
//	Is(v.OmitInt(quantity).GreaterOrEqualTo(3))
func (validator *ValidatorOmitInt[T]) GreaterOrEqualTo(value T, template ...string) *ValidatorOmitInt[T] {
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
//	quantity := omit.Val[int]{}
//	quantity.Set(2)
//	Is(v.OmitInt(quantity).LessThan(3))
func (validator *ValidatorOmitInt[T]) LessThan(value T, template ...string) *ValidatorOmitInt[T] {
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
//	quantity := omit.Val[int]{}
//	quantity.Set(2)
//	Is(v.OmitInt(quantity).LessOrEqualTo(2))
func (validator *ValidatorOmitInt[T]) LessOrEqualTo(value T, template ...string) *ValidatorOmitInt[T] {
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
//	quantity := omit.Val[int]{}
//	quantity.Set(3)
//	Is(v.OmitInt(quantity).Between(2,6))
func (validator *ValidatorOmitInt[T]) Between(min T, max T, template ...string) *ValidatorOmitInt[T] {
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
//	quantity := omit.Val[int]{}
//	quantity.Set(0)
//	Is(v.OmitInt(quantity).Zero())
func (validator *ValidatorOmitInt[T]) Zero(template ...string) *ValidatorOmitInt[T] {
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
//	quantity := omit.Val[int]{}
//	quantity.Set(0)
//	Is(v.OmitInt(quantity).ZeroOrUnset())
//
//	unsetQuantity := omit.Val[int]{}
//	Is(v.OmitInt(unsetQuantity).ZeroOrUnset())
func (validator *ValidatorOmitInt[T]) ZeroOrUnset(template ...string) *ValidatorOmitInt[T] {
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
//	quantity := omit.Val[int]{}
//	quantity.Set(5)
//	Is(v.OmitInt(quantity).Set())
func (validator *ValidatorOmitInt[T]) Set(template ...string) *ValidatorOmitInt[T] {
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
//	quantity := omit.Val[int]{}
//	quantity.Set(5)
//	Is(v.OmitInt(quantity).Positive())
func (validator *ValidatorOmitInt[T]) Positive(template ...string) *ValidatorOmitInt[T] {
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
//	quantity := omit.Val[int]{}
//	quantity.Set(-5)
//	Is(v.OmitInt(quantity).Negative())
func (validator *ValidatorOmitInt[T]) Negative(template ...string) *ValidatorOmitInt[T] {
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
//	quantity := omit.Val[int]{}
//	quantity.Set(2)
//	Is(v.OmitInt(quantity).Passing((v int) bool {
//		return v == getAllowedQuantity()
//	})
func (validator *ValidatorOmitInt[T]) Passing(function func(v omit.Val[T]) bool, template ...string) *ValidatorOmitInt[T] {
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
//	quantity := omit.Val[int]{}
//	quantity.Set(3)
//	validQuantities := []int{1,3,5}
//	Is(v.OmitInt(quantity).InSlice(validQuantities))
func (validator *ValidatorOmitInt[T]) InSlice(slice []T, template ...string) *ValidatorOmitInt[T] {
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
