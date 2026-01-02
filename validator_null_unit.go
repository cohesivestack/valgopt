package valgopt

import (
	"github.com/aarondl/opt/null"
	"github.com/cohesivestack/valgo"
)

// The [ValidatorNullUint] provides functions for setting validation rules for
// nullable uint value types from the Opt library (null.Val[T]), or a custom type
// based on a uint, uint8, uint16, uint32, or uint64. These validators properly handle
// the nullable nature of null.Val[T] types, only validating when a value is not null.
type ValidatorNullUint[T ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64] struct {
	context *valgo.ValidatorContext
}

// Receives a nullable uint value (null.Val[T]) to validate.
//
// The value can also be a custom uint type such as type Age uint, wrapped in null.Val.
// The validator will only perform validation checks when the value is not null.
//
// Optionally, the function can receive a name and title, in that order,
// to be displayed in the error messages. A `value_%N" pattern is used as a name in
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name `phone_number` will be
// humanized as `Phone Number`
func NullUint[T ~uint](value null.Val[T], nameAndTitle ...string) *ValidatorNullUint[T] {
	return &ValidatorNullUint[T]{context: valgo.NewContext(value, nameAndTitle...)}
}

// Receives a nullable uint8 value (null.Val[T]) to validate.
//
// The value can also be a custom uint8 type such as type Age uint8, wrapped in null.Val.
// The validator will only perform validation checks when the value is not null.
//
// Optionally, the function can receive a name and title, in that order,
// to be displayed in the error messages. A `value_%N" pattern is used as a name in
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name `phone_number` will be
// humanized as `Phone Number`
func NullUint8[T ~uint8](value null.Val[T], nameAndTitle ...string) *ValidatorNullUint[T] {
	return &ValidatorNullUint[T]{context: valgo.NewContext(value, nameAndTitle...)}
}

// Receives a nullable uint16 value (null.Val[T]) to validate.
//
// The value can also be a custom uint16 type such as type Age uint16, wrapped in null.Val.
// The validator will only perform validation checks when the value is not null.
//
// Optionally, the function can receive a name and title, in that order,
// to be displayed in the error messages. A `value_%N" pattern is used as a name in
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name `phone_number` will be
// humanized as `Phone Number`
func NullUint16[T ~uint16](value null.Val[T], nameAndTitle ...string) *ValidatorNullUint[T] {
	return &ValidatorNullUint[T]{context: valgo.NewContext(value, nameAndTitle...)}
}

// Receives a nullable uint32 value (null.Val[T]) to validate.
//
// The value can also be a custom uint32 type such as type Age uint32, wrapped in null.Val.
// The validator will only perform validation checks when the value is not null.
//
// Optionally, the function can receive a name and title, in that order,
// to be displayed in the error messages. A `value_%N" pattern is used as a name in
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name `phone_number` will be
// humanized as `Phone Number`
func NullUint32[T ~uint32](value null.Val[T], nameAndTitle ...string) *ValidatorNullUint[T] {
	return &ValidatorNullUint[T]{context: valgo.NewContext(value, nameAndTitle...)}
}

// Receives a nullable uint64 value (null.Val[T]) to validate.
//
// The value can also be a custom uint64 type such as type Age uint64, wrapped in null.Val.
// The validator will only perform validation checks when the value is not null.
//
// Optionally, the function can receive a name and title, in that order,
// to be displayed in the error messages. A `value_%N" pattern is used as a name in
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name `phone_number` will be
// humanized as `Phone Number`
func NullUint64[T ~uint64](value null.Val[T], nameAndTitle ...string) *ValidatorNullUint[T] {
	return &ValidatorNullUint[T]{context: valgo.NewContext(value, nameAndTitle...)}
}

// Receives a nullable byte value (null.Val[T]) to validate.
//
// The value can also be a custom byte type such as type Age byte, wrapped in null.Val.
// The validator will only perform validation checks when the value is not null.
//
// Optionally, the function can receive a name and title, in that order,
// to be displayed in the error messages. A `value_%N" pattern is used as a name in
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name `phone_number` will be
// humanized as `Phone Number`
func NullByte[T ~byte](value null.Val[T], nameAndTitle ...string) *ValidatorNullUint[T] {
	return &ValidatorNullUint[T]{context: valgo.NewContext(value, nameAndTitle...)}
}

// Return the context of the validator. The context is useful to create a custom
// validator by extending this validator.
func (validator *ValidatorNullUint[T]) Context() *valgo.ValidatorContext {
	return validator.context
}

// Invert the logical value associated with the next validator function.
// For example:
//
//	// It will return false because Not() inverts the boolean value associated with the Zero() function
//	quantity := null.Val[uint]{}
//	quantity.Set(0)
//	Is(v.NullUint(quantity).Not().Zero()).Valid()
func (validator *ValidatorNullUint[T]) Not() *ValidatorNullUint[T] {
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
//	input := null.Val[uint]{}
//	input.Set(0)
//	isValid := v.Is(v.NullUint(input).GreaterThan(5).Or().Zero()).Valid()
func (validator *ValidatorNullUint[T]) Or() *ValidatorNullUint[T] {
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
//	input := null.Val[uint]{}
//	isValid := v.Is(v.NullUint(input).Nil().OrElse().Zero()).Valid()
func (validator *ValidatorNullUint[T]) OrElse() *ValidatorNullUint[T] {
	validator.context.OrElse()

	return validator
}

// Validate if a nullable numeric value is equal to another. This function
// internally uses the golang `==` operator. The validation only passes if the
// value is not null and equal to the provided value.
// For example:
//
//	quantity := null.Val[uint]{}
//	quantity.Set(2)
//	Is(v.NullUint(quantity).EqualTo(2))
func (validator *ValidatorNullUint[T]) EqualTo(value T, template ...string) *ValidatorNullUint[T] {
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
//	quantity := null.Val[uint]{}
//	quantity.Set(3)
//	Is(v.NullUint(quantity).GreaterThan(2))
func (validator *ValidatorNullUint[T]) GreaterThan(value T, template ...string) *ValidatorNullUint[T] {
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
//	quantity := null.Val[uint]{}
//	quantity.Set(3)
//	Is(v.NullUint(quantity).GreaterOrEqualTo(3))
func (validator *ValidatorNullUint[T]) GreaterOrEqualTo(value T, template ...string) *ValidatorNullUint[T] {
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
//	quantity := null.Val[uint]{}
//	quantity.Set(2)
//	Is(v.NullUint(quantity).LessThan(3))
func (validator *ValidatorNullUint[T]) LessThan(value T, template ...string) *ValidatorNullUint[T] {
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
//	quantity := null.Val[uint]{}
//	quantity.Set(2)
//	Is(v.NullUint(quantity).LessOrEqualTo(2))
func (validator *ValidatorNullUint[T]) LessOrEqualTo(value T, template ...string) *ValidatorNullUint[T] {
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
//	quantity := null.Val[uint]{}
//	quantity.Set(3)
//	Is(v.NullUint(quantity).Between(2,6))
func (validator *ValidatorNullUint[T]) Between(min T, max T, template ...string) *ValidatorNullUint[T] {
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
//	quantity := null.Val[uint]{}
//	quantity.Set(0)
//	Is(v.NullUint(quantity).Zero())
func (validator *ValidatorNullUint[T]) Zero(template ...string) *ValidatorNullUint[T] {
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
//	quantity := null.Val[uint]{}
//	quantity.Set(5)
//	Is(v.NullUint(quantity).Positive())
func (validator *ValidatorNullUint[T]) Positive(template ...string) *ValidatorNullUint[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isNotNull := validator.context.Value().(null.Val[T]).Get()
			return isNotNull && _value > 0
		},
		valgo.ErrorKeyPositive, validator.context.Value(), template...)

	return validator
}

// Validate if a nullable numeric value passes a custom function. The validation
// only passes if the value is not null and the custom function returns true.
// For example:
//
//	quantity := null.Val[uint]{}
//	quantity.Set(2)
//	Is(v.NullUint(quantity).Passing((v uint) bool {
//		return v == getAllowedQuantity()
//	})
func (validator *ValidatorNullUint[T]) Passing(function func(v null.Val[T]) bool, template ...string) *ValidatorNullUint[T] {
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
//	quantity := null.Val[uint]{}
//	quantity.Set(3)
//	validQuantities := []uint{1,3,5}
//	Is(v.NullUint(quantity).InSlice(validQuantities))
func (validator *ValidatorNullUint[T]) InSlice(slice []T, template ...string) *ValidatorNullUint[T] {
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

// Validate if a nullable numeric value is zero or null. The validation passes
// if the value is null or equal to zero.
//
// For example:
//
//	quantity := null.Val[uint]{}
//	quantity.Set(0)
//	Is(v.NullUint(quantity).ZeroOrNil())
//
//	nullQuantity := null.Val[uint]{}
//	Is(v.NullUint(nullQuantity).ZeroOrNil())
func (validator *ValidatorNullUint[T]) ZeroOrNil(template ...string) *ValidatorNullUint[T] {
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
//	nullQuantity := null.Val[uint]{}
//	Is(v.NullUint(nullQuantity).Nil())
func (validator *ValidatorNullUint[T]) Nil(template ...string) *ValidatorNullUint[T] {
	validator.context.AddWithValue(
		func() bool {
			_, isNotNull := validator.context.Value().(null.Val[T]).Get()
			return !isNotNull
		},
		valgo.ErrorKeyNil, validator.context.Value(), template...)

	return validator
}
