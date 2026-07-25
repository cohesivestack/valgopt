package valgopt

import (
	"reflect"

	"github.com/aarondl/opt/null"
	"github.com/cohesivestack/valgo"
)

// The [ValidatorNullTyped] provides functions for setting validation rules for
// nullable value types from the Opt library (null.Val[T]), or a custom type.
// T can be any Go type (pointer, struct, slice, map, etc.). These validators
// properly handle the nullable nature of null.Val[T] types, only validating
// when a value is not null.
type ValidatorNullTyped[T any] struct {
	context *valgo.ValidatorContext
}

// Receives a nullable value (null.Val[T]) to validate.
//
// The value can be any Go type (pointer, struct, slice, map, etc.), wrapped in null.Val.
// The validator will only perform validation checks when the value is not null.
//
// Optionally, the function can receive a name and title, in that order, to be
// displayed in the error messages. A value_%N pattern is used as a name in the
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name phone_number will be
// humanized as Phone Number.
//
// Example:
//
//	user := null.Val[User]{}
//	user.Set(User{Name: "John"})
//	v.Is(v.NullTyped(user).Not().Nil())
func NullTyped[T any](value null.Val[T], nameAndTitle ...string) *ValidatorNullTyped[T] {
	return &ValidatorNullTyped[T]{context: valgo.NewContext(value, nameAndTitle...)}
}

// Return the context of the validator. The context is useful to create a custom
// validator by extending this validator.
func (validator *ValidatorNullTyped[T]) Context() *valgo.ValidatorContext {
	return validator.context
}

// Invert the logical value associated with the next validator function.
// For example:
//
//	// It will return false because Not() inverts the boolean value associated with EqualTo()
//	val := null.Val[string]{}
//	val.Set("a")
//	v.Is(v.NullTyped(val).Not().EqualTo("a")).Valid()
func (validator *ValidatorNullTyped[T]) Not() *ValidatorNullTyped[T] {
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
//	// Passes because val equals "test" (second EqualTo() check).
//	val := null.Val[string]{}
//	val.Set("test")
//	isValid := v.Is(v.NullTyped(val).EqualTo("other").Or().EqualTo("test")).Valid()
func (validator *ValidatorNullTyped[T]) Or() *ValidatorNullTyped[T] {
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
//	// If val is null, the chain succeeds and EqualTo() is not evaluated.
//	// Otherwise, val must equal "test".
//	val := null.Val[string]{}
//	isValid := v.Is(v.NullTyped(val).Nil().OrElse().EqualTo("test")).Valid()
func (validator *ValidatorNullTyped[T]) OrElse() *ValidatorNullTyped[T] {
	validator.context.OrElse()
	return validator
}

// Validate if a nullable value passes a custom function.
// The function receives a typed T value, enabling compile-time type safety.
// The validation only passes if the value is not null and the function returns true.
//
// For example:
//
//	type Status string
//	status := null.Val[Status]{}
//	status.Set(Status("running"))
//	isValid := v.Is(
//	  v.NullTyped(status).Passing(func(s Status) bool {
//	    return s == "running" || s == "paused"
//	  }),
//	).Valid()
func (validator *ValidatorNullTyped[T]) Passing(function func(v null.Val[T]) bool, template ...string) *ValidatorNullTyped[T] {
	validator.context.AddWithValue(
		func() bool {
			return function(validator.context.Value().(null.Val[T]))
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
//	nullVal := null.Val[*string]{}
//	v.Is(v.NullTyped(nullVal).Nil())
//
//	var s *string
//	val := null.Val[*string]{}
//	val.Set(s)
//	v.Is(v.NullTyped(val).Nil())
func (validator *ValidatorNullTyped[T]) Nil(template ...string) *ValidatorNullTyped[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isNotNull := validator.context.Value().(null.Val[T]).Get()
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

// Validate if a nullable value is equal to another. This function
// uses reflection to compare values, which works for all types including
// incomparable types. The validation only passes if the value is not null and equal
// to the provided value.
// For example:
//
//	status := null.Val[string]{}
//	status.Set("running")
//	Is(v.NullTyped(status).EqualTo("running"))
func (validator *ValidatorNullTyped[T]) EqualTo(value T, template ...string) *ValidatorNullTyped[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isNotNull := validator.context.Value().(null.Val[T]).Get()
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
