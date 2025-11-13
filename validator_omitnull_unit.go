package valgopt

import (
	"github.com/aarondl/opt/omitnull"
	"github.com/cohesivestack/valgo"
)

// The [ValidatorOmitNullUint] provides functions for setting validation rules for
// optional and nullable uint value types from the Opt library (omitnull.Val[T]), or a custom type
// based on a uint, uint8, uint16, uint32, or uint64. These validators properly handle
// the optional and nullable nature of omitnull.Val[T] types, only validating when a value is set and not null.
type ValidatorOmitNullUint[T ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64] struct {
	context *valgo.ValidatorContext
}

// Receives an optional and nullable uint value (omitnull.Val[T]) to validate.
//
// The value can also be a custom uint type such as type Age uint, wrapped in omitnull.Val.
// The validator will only perform validation checks when the value is set and not null.
//
// Optionally, the function can receive a name and title, in that order,
// to be displayed in the error messages. A `value_%N" pattern is used as a name in
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name `phone_number` will be
// humanized as `Phone Number`
func OmitNullUint[T ~uint](value omitnull.Val[T], nameAndTitle ...string) *ValidatorOmitNullUint[T] {
	return &ValidatorOmitNullUint[T]{context: valgo.NewContext(value, nameAndTitle...)}
}

// Receives an optional and nullable uint8 value (omitnull.Val[T]) to validate.
//
// The value can also be a custom uint8 type such as type Age uint8, wrapped in omitnull.Val.
// The validator will only perform validation checks when the value is set and not null.
//
// Optionally, the function can receive a name and title, in that order,
// to be displayed in the error messages. A `value_%N" pattern is used as a name in
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name `phone_number` will be
// humanized as `Phone Number`
func OmitNullUint8[T ~uint8](value omitnull.Val[T], nameAndTitle ...string) *ValidatorOmitNullUint[T] {
	return &ValidatorOmitNullUint[T]{context: valgo.NewContext(value, nameAndTitle...)}
}

// Receives an optional and nullable uint16 value (omitnull.Val[T]) to validate.
//
// The value can also be a custom uint16 type such as type Age uint16, wrapped in omitnull.Val.
// The validator will only perform validation checks when the value is set and not null.
//
// Optionally, the function can receive a name and title, in that order,
// to be displayed in the error messages. A `value_%N" pattern is used as a name in
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name `phone_number` will be
// humanized as `Phone Number`
func OmitNullUint16[T ~uint16](value omitnull.Val[T], nameAndTitle ...string) *ValidatorOmitNullUint[T] {
	return &ValidatorOmitNullUint[T]{context: valgo.NewContext(value, nameAndTitle...)}
}

// Receives an optional and nullable uint32 value (omitnull.Val[T]) to validate.
//
// The value can also be a custom uint32 type such as type Age uint32, wrapped in omitnull.Val.
// The validator will only perform validation checks when the value is set and not null.
//
// Optionally, the function can receive a name and title, in that order,
// to be displayed in the error messages. A `value_%N" pattern is used as a name in
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name `phone_number` will be
// humanized as `Phone Number`
func OmitNullUint32[T ~uint32](value omitnull.Val[T], nameAndTitle ...string) *ValidatorOmitNullUint[T] {
	return &ValidatorOmitNullUint[T]{context: valgo.NewContext(value, nameAndTitle...)}
}

// Receives an optional and nullable uint64 value (omitnull.Val[T]) to validate.
//
// The value can also be a custom uint64 type such as type Age uint64, wrapped in omitnull.Val.
// The validator will only perform validation checks when the value is set and not null.
//
// Optionally, the function can receive a name and title, in that order,
// to be displayed in the error messages. A `value_%N" pattern is used as a name in
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name `phone_number` will be
// humanized as `Phone Number`
func OmitNullUint64[T ~uint64](value omitnull.Val[T], nameAndTitle ...string) *ValidatorOmitNullUint[T] {
	return &ValidatorOmitNullUint[T]{context: valgo.NewContext(value, nameAndTitle...)}
}

// Receives an optional and nullable byte value (omitnull.Val[T]) to validate.
//
// The value can also be a custom byte type such as type Age byte, wrapped in omitnull.Val.
// The validator will only perform validation checks when the value is set and not null.
//
// Optionally, the function can receive a name and title, in that order,
// to be displayed in the error messages. A `value_%N" pattern is used as a name in
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name `phone_number` will be
// humanized as `Phone Number`
func OmitNullByte[T ~byte](value omitnull.Val[T], nameAndTitle ...string) *ValidatorOmitNullUint[T] {
	return &ValidatorOmitNullUint[T]{context: valgo.NewContext(value, nameAndTitle...)}
}

// Return the context of the validator. The context is useful to create a custom
// validator by extending this validator.
func (validator *ValidatorOmitNullUint[T]) Context() *valgo.ValidatorContext {
	return validator.context
}

// Invert the logical value associated with the next validator function.
// For example:
//
//	// It will return false because Not() inverts the boolean value associated with the Zero() function
//	quantity := omitnull.Val[uint]{}
//	quantity.Set(0)
//	Is(v.OmitNullUint(quantity).Not().Zero()).Valid()
func (validator *ValidatorOmitNullUint[T]) Not() *ValidatorOmitNullUint[T] {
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
//	input := omitnull.Val[uint]{}
//	input.Set(0)
//	isValid := v.Is(v.OmitNullUint(input).GreaterThan(5).Or().Zero()).Valid()
func (validator *ValidatorOmitNullUint[T]) Or() *ValidatorOmitNullUint[T] {
	validator.context.Or()

	return validator
}

// Validate if an optional and nullable numeric value is equal to another. This function
// internally uses the golang `==` operator. The validation only passes if the
// value is set and not null and equal to the provided value.
// For example:
//
//	quantity := omitnull.Val[uint]{}
//	quantity.Set(2)
//	Is(v.OmitNullUint(quantity).EqualTo(2))
func (validator *ValidatorOmitNullUint[T]) EqualTo(value T, template ...string) *ValidatorOmitNullUint[T] {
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
//	quantity := omitnull.Val[uint]{}
//	quantity.Set(3)
//	Is(v.OmitNullUint(quantity).GreaterThan(2))
func (validator *ValidatorOmitNullUint[T]) GreaterThan(value T, template ...string) *ValidatorOmitNullUint[T] {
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
//	quantity := omitnull.Val[uint]{}
//	quantity.Set(3)
//	Is(v.OmitNullUint(quantity).GreaterOrEqualTo(3))
func (validator *ValidatorOmitNullUint[T]) GreaterOrEqualTo(value T, template ...string) *ValidatorOmitNullUint[T] {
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
//	quantity := omitnull.Val[uint]{}
//	quantity.Set(2)
//	Is(v.OmitNullUint(quantity).LessThan(3))
func (validator *ValidatorOmitNullUint[T]) LessThan(value T, template ...string) *ValidatorOmitNullUint[T] {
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
//	quantity := omitnull.Val[uint]{}
//	quantity.Set(2)
//	Is(v.OmitNullUint(quantity).LessOrEqualTo(2))
func (validator *ValidatorOmitNullUint[T]) LessOrEqualTo(value T, template ...string) *ValidatorOmitNullUint[T] {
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
//	quantity := omitnull.Val[uint]{}
//	quantity.Set(3)
//	Is(v.OmitNullUint(quantity).Between(2,6))
func (validator *ValidatorOmitNullUint[T]) Between(min T, max T, template ...string) *ValidatorOmitNullUint[T] {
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
//	quantity := omitnull.Val[uint]{}
//	quantity.Set(0)
//	Is(v.OmitNullUint(quantity).Zero())
func (validator *ValidatorOmitNullUint[T]) Zero(template ...string) *ValidatorOmitNullUint[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isValue := validator.context.Value().(omitnull.Val[T]).Get()
			return isValue && _value == 0
		},
		valgo.ErrorKeyZero, validator.context.Value(), template...)

	return validator
}

// Validate if an optional and nullable numeric value is zero or unset. The validation only passes
// if the value is unset or equal to zero.
//
// For example:
//
//	quantity := omitnull.Val[uint]{}
//	Is(v.OmitNullUint(quantity).ZeroOrUnset())
//
//	quantity := omitnull.Val[uint]{}
//	quantity.Unset()
//	Is(v.OmitNullUint(quantity).ZeroOrUnset())
func (validator *ValidatorOmitNullUint[T]) ZeroOrUnset(template ...string) *ValidatorOmitNullUint[T] {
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
// if the value is null or (set and not null and equal to zero).
//
// For example:
//
//	quantity := omitnull.Val[uint]{}
//	quantity.Set(0)
//	Is(v.OmitNullUint(quantity).ZeroOrNilOrUnset())
//
//	nullQuantity := omitnull.Val[uint]{}
//	nullQuantity.Null()
//	Is(v.OmitNullUint(nullQuantity).ZeroOrNilOrUnset())
//
//	unsetQuantity := omitnull.Val[uint]{}
//	unsetQuantity.Unset()
//	Is(v.OmitNullUint(unsetQuantity).ZeroOrNilOrUnset())
func (validator *ValidatorOmitNullUint[T]) ZeroOrNilOrUnset(template ...string) *ValidatorOmitNullUint[T] {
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
//	quantity := omitnull.Val[uint]{}
//	quantity.Set(5)
//	Is(v.OmitNullUint(quantity).Set())
//
//	nullQuantity := omitnull.Val[uint]{}
//	nullQuantity.Null()
//	Is(v.OmitNullUint(nullQuantity).Set())
func (validator *ValidatorOmitNullUint[T]) Set(template ...string) *ValidatorOmitNullUint[T] {
	validator.context.AddWithValue(
		func() bool {
			return !validator.context.Value().(omitnull.Val[T]).IsUnset()
		},
		"error_key_set", validator.context.Value(), template...)

	return validator
}

// Validate if an optional and nullable numeric value is positive (greater than zero).
// The validation only passes if the value is set and not null and greater than zero.
//
// For example:
//
//	quantity := omitnull.Val[uint]{}
//	quantity.Set(5)
//	Is(v.OmitNullUint(quantity).Positive())
func (validator *ValidatorOmitNullUint[T]) Positive(template ...string) *ValidatorOmitNullUint[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isValue := validator.context.Value().(omitnull.Val[T]).Get()
			return isValue && _value > 0
		},
		valgo.ErrorKeyPositive, validator.context.Value(), template...)

	return validator
}

// Validate if an optional and nullable numeric value passes a custom function. The validation
// only passes if the value is set and not null and the custom function returns true.
// For example:
//
//	quantity := omitnull.Val[uint]{}
//	quantity.Set(2)
//	Is(v.OmitNullUint(quantity).Passing((v uint) bool {
//		return v == getAllowedQuantity()
//	})
func (validator *ValidatorOmitNullUint[T]) Passing(function func(v T) bool, template ...string) *ValidatorOmitNullUint[T] {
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
//	quantity := omitnull.Val[uint]{}
//	quantity.Set(3)
//	validQuantities := []uint{1,3,5}
//	Is(v.OmitNullUint(quantity).InSlice(validQuantities))
func (validator *ValidatorOmitNullUint[T]) InSlice(slice []T, template ...string) *ValidatorOmitNullUint[T] {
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
//	quantity := omitnull.Val[uint]{}
//	quantity.Set(0)
//	Is(v.OmitNullUint(quantity).ZeroOrNil())
//
//	nullQuantity := omitnull.Val[uint]{}
//	nullQuantity.Null()
//	Is(v.OmitNullUint(nullQuantity).ZeroOrNil())
func (validator *ValidatorOmitNullUint[T]) ZeroOrNil(template ...string) *ValidatorOmitNullUint[T] {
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
//	nullQuantity := omitnull.Val[uint]{}
//	nullQuantity.Null()
//	Is(v.OmitNullUint(nullQuantity).Nil())
func (validator *ValidatorOmitNullUint[T]) Nil(template ...string) *ValidatorOmitNullUint[T] {
	validator.context.AddWithValue(
		func() bool {
			return validator.context.Value().(omitnull.Val[T]).IsNull()
		},
		valgo.ErrorKeyNil, validator.context.Value(), template...)

	return validator
}
