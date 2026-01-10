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
//	input := omitnull.Val[uint]{}
//	input.Set(0)
//	isValid := v.Is(v.OmitNullUint(input).GreaterThan(5).Or().Zero()).Valid()
func (validator *ValidatorOmitNullUint[T]) Or() *ValidatorOmitNullUint[T] {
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
//	input := omitnull.Val[uint]{}
//	isValid := v.Is(v.OmitNullUint(input).Nil().OrElse().Zero()).Valid()
func (validator *ValidatorOmitNullUint[T]) OrElse() *ValidatorOmitNullUint[T] {
	validator.context.OrElse()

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
func (validator *ValidatorOmitNullUint[T]) Passing(function func(v omitnull.Val[T]) bool, template ...string) *ValidatorOmitNullUint[T] {
	validator.context.AddWithValue(
		func() bool {
			return function(validator.context.Value().(omitnull.Val[T]))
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

// Validate if an optional and nullable numeric value is zero or null or unset. The validation passes
// if the value is unset or null or (set and not null and equal to zero).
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
//	Is(v.OmitNullUint(unsetQuantity).ZeroOrNilOrUnset())
func (validator *ValidatorOmitNullUint[T]) ZeroOrNilOrUnset(template ...string) *ValidatorOmitNullUint[T] {
	validator.context.AddWithValue(
		func() bool {
			val := validator.context.Value().(omitnull.Val[T])
			if val.IsUnset() || val.IsNull() {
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

// Validate if an optional and nullable uint value is null or unset. The validation passes
// if the value is null or unset.
//
// For example:
//
//	nullValue := omitnull.Val[uint]{}
//	nullValue.Null()
//	Is(v.OmitNullUint(nullValue).NilOrUnset())
//
//	unsetValue := omitnull.Val[uint]{}
//	Is(v.OmitNullUint(unsetValue).NilOrUnset())
func (validator *ValidatorOmitNullUint[T]) NilOrUnset(template ...string) *ValidatorOmitNullUint[T] {
	validator.context.AddWithValue(
		func() bool {
			val := validator.context.Value().(omitnull.Val[T])
			return val.IsNull() || val.IsUnset()
		},
		valgo.ErrorKeyNil, validator.context.Value(), template...)

	return validator
}
