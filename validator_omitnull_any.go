package valgopt

import (
	"reflect"

	"github.com/aarondl/opt/omitnull"
	"github.com/cohesivestack/valgo"
)

// The [ValidatorOmitNullAny] provides functions for setting validation rules for
// optional and nullable value types from the Opt library (omitnull.Val[any]). These validators
// properly handle the optional and nullable nature of omitnull.Val[any] types, only validating
// when a value is set and not null.
type ValidatorOmitNullAny struct {
	context *valgo.ValidatorContext
}

// Receives an optional and nullable value (omitnull.Val[any]) to validate.
//
// The value can be any type wrapped in omitnull.Val[any].
// The validator will only perform validation checks when the value is set and not null.
//
// Optionally, the function can receive a name and title, in that order, to be
// displayed in the error messages. A value_%N pattern is used as a name in the
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name phone_number will be
// humanized as Phone Number.
func OmitNullAny(value omitnull.Val[any], nameAndTitle ...string) *ValidatorOmitNullAny {
	return &ValidatorOmitNullAny{context: valgo.NewContext(value, nameAndTitle...)}
}

// Return the context of the validator. The context is useful to create a custom
// validator by extending this validator.
func (validator *ValidatorOmitNullAny) Context() *valgo.ValidatorContext {
	return validator.context
}

// Invert the logical value associated with the next validator function.
// For example:
//
//	// It will return false because Not() inverts the boolean value associated with the EqualTo() function
//	val := omitnull.Val[any]{}
//	val.Set("a")
//	Is(v.OmitNullAny(val).Not().EqualTo("a")).Valid()
func (validator *ValidatorOmitNullAny) Not() *ValidatorOmitNullAny {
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
//	// This validator will pass because the value is equal to "test".
//	input := omitnull.Val[any]{}
//	input.Set("test")
//	isValid := v.Is(v.OmitNullAny(input).Passing(func(v any) bool { return v == nil }).Or().EqualTo("test")).Valid()
func (validator *ValidatorOmitNullAny) Or() *ValidatorOmitNullAny {
	validator.context.Or()

	return validator
}

// Validate if an optional and nullable value is equal to another. This function uses
// reflection to compare values, which works for all types including
// incomparable types. The validation only passes if the value is set and not null
// and equal to the provided value.
// For example:
//
//	status := omitnull.Val[any]{}
//	status.Set("running")
//	Is(v.OmitNullAny(status).EqualTo("running"))
//
// DEPRECATED: 'any' is not safely comparable. Use the OmitNullTyped validator instead.
// This function will be removed in Valgo v1.0.0.
func (validator *ValidatorOmitNullAny) EqualTo(value any, template ...string) *ValidatorOmitNullAny {
	validator.context.AddWithValue(
		func() bool {
			_value, isValue := validator.context.Value().(omitnull.Val[any]).Get()
			if !isValue {
				return false
			}
			// Use reflection to compare values, which works for all types
			// including incomparable types (slices, maps, functions)
			return reflect.DeepEqual(_value, value)
		},
		valgo.ErrorKeyEqualTo, value, template...)

	return validator
}

// Validate if an optional and nullable value passes a custom function. The validation only
// passes if the value is set and not null and the custom function returns true.
// For example:
//
//	status := omitnull.Val[any]{}
//	status.Set("")
//	Is(v.OmitNullAny(status).Passing((v any) bool {
//		return v == getNewStatus()
//	})
func (validator *ValidatorOmitNullAny) Passing(function func(v any) bool, template ...string) *ValidatorOmitNullAny {
	validator.context.AddWithValue(
		func() bool {
			_value, isValue := validator.context.Value().(omitnull.Val[any]).Get()
			if !isValue {
				return false
			}
			return function(_value)
		},
		valgo.ErrorKeyPassing, validator.context.Value(), template...)

	return validator
}

// Validate if an optional and nullable value is nil. The validation passes if:
// - The omitnull.Val itself is null (using Null()), OR
// - The value inside is nil (for nil-able types like pointers, slices, maps, etc.)
//
// For example:
//
//	nullVal := omitnull.Val[any]{}
//	nullVal.Null()
//	Is(v.OmitNullAny(nullVal).Nil())
//
//	var status *string
//	val := omitnull.Val[any]{}
//	val.Set(status)
//	Is(v.OmitNullAny(val).Nil())
func (validator *ValidatorOmitNullAny) Nil(template ...string) *ValidatorOmitNullAny {
	validator.context.AddWithValue(
		func() bool {
			val := validator.context.Value().(omitnull.Val[any])
			// If omitnull.Val itself is null, return true
			if val.IsNull() {
				return true
			}
			// If omitnull.Val is set, check if the value inside is nil
			_value, isValue := val.Get()
			if !isValue {
				return false
			}
			// In Golang nil sometimes is not equal to raw nil, such as it's explained
			// here: https://dev.to/arxeiss/in-go-nil-is-not-equal-to-nil-sometimes-jn8
			// So, seems using reflection is the only option here
			rv := reflect.ValueOf(_value)
			if !rv.IsValid() {
				return true
			}
			switch rv.Kind() {
			case reflect.Ptr, reflect.Interface, reflect.Slice, reflect.Map, reflect.Chan, reflect.Func:
				return rv.IsNil()
			default:
				return false
			}
		},
		valgo.ErrorKeyNil, validator.context.Value(), template...)

	return validator
}

// Validate if an optional and nullable value is set (not unset).
// The validation passes if the value is set, regardless of whether it's null or has a value.
//
// For example:
//
//	user := omitnull.Val[any]{}
//	user.Set(User{Name: "John"})
//	Is(v.OmitNullAny(user).Set())
//
//	nullUser := omitnull.Val[any]{}
//	nullUser.Null()
//	Is(v.OmitNullAny(nullUser).Set())
func (validator *ValidatorOmitNullAny) Set(template ...string) *ValidatorOmitNullAny {
	validator.context.AddWithValue(
		func() bool {
			return !validator.context.Value().(omitnull.Val[any]).IsUnset()
		},
		"error_key_set", validator.context.Value(), template...)

	return validator
}
