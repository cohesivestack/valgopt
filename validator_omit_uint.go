package valgopt

import (
	"github.com/aarondl/opt/omit"
	"github.com/cohesivestack/valgo"
)

// The [ValidatorOmitUint] provides functions for setting validation rules for
// optional uint value types from the Opt library (omit.Val[T]), or a custom type
// based on a uint, uint8, uint16, uint32, or uint64. These validators properly handle
// the optional nature of omit.Val[T] types, only validating when a value is set.
type ValidatorOmitUint[T ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64] struct {
	context *valgo.ValidatorContext
}

// Receives an optional uint value (omit.Val[T]) to validate.
//
// The value can also be a custom uint type such as type Age uint, wrapped in omit.Val.
// The validator will only perform validation checks when the value is set.
//
// Optionally, the function can receive a name and title, in that order,
// to be displayed in the error messages. A `value_%N" pattern is used as a name in
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name `phone_number` will be
// humanized as `Phone Number`
func OmitUint[T ~uint](value omit.Val[T], nameAndTitle ...string) *ValidatorOmitUint[T] {
	return &ValidatorOmitUint[T]{context: valgo.NewContext(value, nameAndTitle...)}
}

// Receives an optional uint8 value (omit.Val[T]) to validate.
//
// The value can also be a custom uint8 type such as type Age uint8, wrapped in omit.Val.
// The validator will only perform validation checks when the value is set.
//
// Optionally, the function can receive a name and title, in that order,
// to be displayed in the error messages. A `value_%N" pattern is used as a name in
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name `phone_number` will be
// humanized as `Phone Number`
func OmitUint8[T ~uint8](value omit.Val[T], nameAndTitle ...string) *ValidatorOmitUint[T] {
	return &ValidatorOmitUint[T]{context: valgo.NewContext(value, nameAndTitle...)}
}

// Receives an optional uint16 value (omit.Val[T]) to validate.
//
// The value can also be a custom uint16 type such as type Age uint16, wrapped in omit.Val.
// The validator will only perform validation checks when the value is set.
//
// Optionally, the function can receive a name and title, in that order,
// to be displayed in the error messages. A `value_%N" pattern is used as a name in
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name `phone_number` will be
// humanized as `Phone Number`
func OmitUint16[T ~uint16](value omit.Val[T], nameAndTitle ...string) *ValidatorOmitUint[T] {
	return &ValidatorOmitUint[T]{context: valgo.NewContext(value, nameAndTitle...)}
}

// Receives an optional uint32 value (omit.Val[T]) to validate.
//
// The value can also be a custom uint32 type such as type Age uint32, wrapped in omit.Val.
// The validator will only perform validation checks when the value is set.
//
// Optionally, the function can receive a name and title, in that order,
// to be displayed in the error messages. A `value_%N" pattern is used as a name in
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name `phone_number` will be
// humanized as `Phone Number`
func OmitUint32[T ~uint32](value omit.Val[T], nameAndTitle ...string) *ValidatorOmitUint[T] {
	return &ValidatorOmitUint[T]{context: valgo.NewContext(value, nameAndTitle...)}
}

// Receives an optional uint64 value (omit.Val[T]) to validate.
//
// The value can also be a custom uint64 type such as type Age uint64, wrapped in omit.Val.
// The validator will only perform validation checks when the value is set.
//
// Optionally, the function can receive a name and title, in that order,
// to be displayed in the error messages. A `value_%N" pattern is used as a name in
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name `phone_number` will be
// humanized as `Phone Number`
func OmitUint64[T ~uint64](value omit.Val[T], nameAndTitle ...string) *ValidatorOmitUint[T] {
	return &ValidatorOmitUint[T]{context: valgo.NewContext(value, nameAndTitle...)}
}

// Receives an optional byte value (omit.Val[T]) to validate.
//
// The value can also be a custom byte type such as type Age byte, wrapped in omit.Val.
// The validator will only perform validation checks when the value is set.
//
// Optionally, the function can receive a name and title, in that order,
// to be displayed in the error messages. A `value_%N" pattern is used as a name in
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name `phone_number` will be
// humanized as `Phone Number`
func OmitByte[T ~byte](value omit.Val[T], nameAndTitle ...string) *ValidatorOmitUint[T] {
	return &ValidatorOmitUint[T]{context: valgo.NewContext(value, nameAndTitle...)}
}

// Return the context of the validator. The context is useful to create a custom
// validator by extending this validator.
func (validator *ValidatorOmitUint[T]) Context() *valgo.ValidatorContext {
	return validator.context
}

// Invert the logical value associated with the next validator function.
// For example:
//
//	// It will return false because Not() inverts the boolean value associated with the Zero() function
//	quantity := omit.Val[uint]{}
//	quantity.Set(0)
//	Is(v.OmitUint(quantity).Not().Zero()).Valid()
func (validator *ValidatorOmitUint[T]) Not() *ValidatorOmitUint[T] {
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
//	input := omit.Val[uint]{}
//	input.Set(0)
//	isValid := v.Is(v.OmitUint(input).GreaterThan(5).Or().Zero()).Valid()
func (validator *ValidatorOmitUint[T]) Or() *ValidatorOmitUint[T] {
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
//	input := omit.Val[uint]{}
//	isValid := v.Is(v.OmitUint(input).Unset().OrElse().Zero()).Valid()
func (validator *ValidatorOmitUint[T]) OrElse() *ValidatorOmitUint[T] {
	validator.context.OrElse()

	return validator
}

// Validate if an optional numeric value is equal to another. This function
// internally uses the golang `==` operator. The validation only passes if the
// value is set and equal to the provided value.
// For example:
//
//	quantity := omit.Val[uint]{}
//	quantity.Set(2)
//	Is(v.OmitUint(quantity).EqualTo(2))
func (validator *ValidatorOmitUint[T]) EqualTo(value T, template ...string) *ValidatorOmitUint[T] {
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
//	quantity := omit.Val[uint]{}
//	quantity.Set(3)
//	Is(v.OmitUint(quantity).GreaterThan(2))
func (validator *ValidatorOmitUint[T]) GreaterThan(value T, template ...string) *ValidatorOmitUint[T] {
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
//	quantity := omit.Val[uint]{}
//	quantity.Set(3)
//	Is(v.OmitUint(quantity).GreaterOrEqualTo(3))
func (validator *ValidatorOmitUint[T]) GreaterOrEqualTo(value T, template ...string) *ValidatorOmitUint[T] {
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
//	quantity := omit.Val[uint]{}
//	quantity.Set(2)
//	Is(v.OmitUint(quantity).LessThan(3))
func (validator *ValidatorOmitUint[T]) LessThan(value T, template ...string) *ValidatorOmitUint[T] {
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
//	quantity := omit.Val[uint]{}
//	quantity.Set(2)
//	Is(v.OmitUint(quantity).LessOrEqualTo(2))
func (validator *ValidatorOmitUint[T]) LessOrEqualTo(value T, template ...string) *ValidatorOmitUint[T] {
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
//	quantity := omit.Val[uint]{}
//	quantity.Set(3)
//	Is(v.OmitUint(quantity).Between(2,6))
func (validator *ValidatorOmitUint[T]) Between(min T, max T, template ...string) *ValidatorOmitUint[T] {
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
//	quantity := omit.Val[uint]{}
//	quantity.Set(0)
//	Is(v.OmitUint(quantity).Zero())
func (validator *ValidatorOmitUint[T]) Zero(template ...string) *ValidatorOmitUint[T] {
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
//	quantity := omit.Val[uint]{}
//	quantity.Set(0)
//	Is(v.OmitUint(quantity).ZeroOrUnset())
//
//	unsetQuantity := omit.Val[uint]{}
//	Is(v.OmitUint(unsetQuantity).ZeroOrUnset())
func (validator *ValidatorOmitUint[T]) ZeroOrUnset(template ...string) *ValidatorOmitUint[T] {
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
//	quantity := omit.Val[uint]{}
//	quantity.Set(5)
//	Is(v.OmitUint(quantity).Set())
func (validator *ValidatorOmitUint[T]) Set(template ...string) *ValidatorOmitUint[T] {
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
//	quantity := omit.Val[uint]{}
//	quantity.Set(5)
//	Is(v.OmitUint(quantity).Positive())
func (validator *ValidatorOmitUint[T]) Positive(template ...string) *ValidatorOmitUint[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
			return isSet && _value > 0
		},
		valgo.ErrorKeyPositive, validator.context.Value(), template...)

	return validator
}

// Validate if an optional numeric value passes a custom function. The validation
// only passes if the value is set and the custom function returns true.
// For example:
//
//	quantity := omit.Val[uint]{}
//	quantity.Set(2)
//	Is(v.OmitUint(quantity).Passing((v uint) bool {
//		return v == getAllowedQuantity()
//	})
func (validator *ValidatorOmitUint[T]) Passing(function func(v omit.Val[T]) bool, template ...string) *ValidatorOmitUint[T] {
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
//	quantity := omit.Val[uint]{}
//	quantity.Set(3)
//	validQuantities := []uint{1,3,5}
//	Is(v.OmitUint(quantity).InSlice(validQuantities))
func (validator *ValidatorOmitUint[T]) InSlice(slice []T, template ...string) *ValidatorOmitUint[T] {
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
