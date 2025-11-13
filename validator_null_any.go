package valgopt

import (
	"reflect"

	"github.com/aarondl/opt/null"
	"github.com/cohesivestack/valgo"
)

// The [ValidatorNullAny] provides functions for setting validation rules for
// nullable value types from the Opt library (null.Val[any]). These validators
// properly handle the nullable nature of null.Val[any] types, only validating
// when a value is not null.
type ValidatorNullAny struct {
	context *valgo.ValidatorContext
}

// Receives a nullable value (null.Val[any]) to validate.
//
// The value can be any type wrapped in null.Val[any].
// The validator will only perform validation checks when the value is not null.
//
// Optionally, the function can receive a name and title, in that order, to be
// displayed in the error messages. A value_%N pattern is used as a name in the
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name phone_number will be
// humanized as Phone Number.
func NullAny(value null.Val[any], nameAndTitle ...string) *ValidatorNullAny {
	return &ValidatorNullAny{context: valgo.NewContext(value, nameAndTitle...)}
}

// Return the context of the validator. The context is useful to create a custom
// validator by extending this validator.
func (validator *ValidatorNullAny) Context() *valgo.ValidatorContext {
	return validator.context
}

// Invert the logical value associated with the next validator function.
// For example:
//
//	// It will return false because Not() inverts the boolean value associated with the EqualTo() function
//	val := null.Val[any]{}
//	val.Set("a")
//	Is(v.NullAny(val).Not().EqualTo("a")).Valid()
func (validator *ValidatorNullAny) Not() *ValidatorNullAny {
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
//	input := null.Val[any]{}
//	input.Set("test")
//	isValid := v.Is(v.NullAny(input).Passing(func(v any) bool { return v == nil }).Or().EqualTo("test")).Valid()
func (validator *ValidatorNullAny) Or() *ValidatorNullAny {
	validator.context.Or()

	return validator
}

// Validate if a nullable value is equal to another. This function uses
// reflection to compare values, which works for all types including
// incomparable types. The validation only passes if the value is not null and equal
// to the provided value.
// For example:
//
//	status := null.Val[any]{}
//	status.Set("running")
//	Is(v.NullAny(status).EqualTo("running"))
//
// DEPRECATED: 'any' is not safely comparable. Use the NullTyped validator instead.
// This function will be removed in Valgo v1.0.0.
func (validator *ValidatorNullAny) EqualTo(value any, template ...string) *ValidatorNullAny {
	validator.context.AddWithValue(
		func() bool {
			_value, isNotNull := validator.context.Value().(null.Val[any]).Get()
			if !isNotNull {
				return false
			}
			// Use reflection to compare values, which works for all types
			// including incomparable types (slices, maps, functions)
			return reflect.DeepEqual(_value, value)
		},
		valgo.ErrorKeyEqualTo, value, template...)

	return validator
}

// Validate if a nullable value passes a custom function. The validation only
// passes if the value is not null and the custom function returns true.
// For example:
//
//	status := null.Val[any]{}
//	status.Set("")
//	Is(v.NullAny(status).Passing((v any) bool {
//		return v == getNewStatus()
//	})
func (validator *ValidatorNullAny) Passing(function func(v any) bool, template ...string) *ValidatorNullAny {
	validator.context.AddWithValue(
		func() bool {
			_value, isNotNull := validator.context.Value().(null.Val[any]).Get()
			if !isNotNull {
				return false
			}
			return function(_value)
		},
		valgo.ErrorKeyPassing, validator.context.Value(), template...)

	return validator
}

// Validate if a nullable value is nil. The validation passes if:
// - The null.Val itself is null (not set), OR
// - The value inside is nil (for nil-able types like pointers, slices, maps, etc.)
//
// For example:
//
//	nullVal := null.Val[any]{}
//	Is(v.NullAny(nullVal).Nil())
//
//	var status *string
//	val := null.Val[any]{}
//	val.Set(status)
//	Is(v.NullAny(val).Nil())
func (validator *ValidatorNullAny) Nil(template ...string) *ValidatorNullAny {
	validator.context.AddWithValue(
		func() bool {
			_value, isNotNull := validator.context.Value().(null.Val[any]).Get()
			// If null.Val itself is null (not set), return true
			if !isNotNull {
				return true
			}
			// If null.Val is set, check if the value inside is nil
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
