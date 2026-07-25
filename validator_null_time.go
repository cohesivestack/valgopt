package valgopt

import (
	"time"

	"github.com/aarondl/opt/null"
	"github.com/cohesivestack/valgo"
)

// The [ValidatorNullTime] provides functions for setting validation rules for
// nullable time.Time value types from the Opt library (null.Val[time.Time]).
// These validators properly handle the nullable nature of null.Val[T] types,
// only validating when a value is not null.
type ValidatorNullTime struct {
	context *valgo.ValidatorContext
}

// Receives a nullable time.Time value (null.Val[time.Time]) to validate.
//
// The validator will only perform validation checks when the value is not null.
//
// Optionally, the function can receive a name and title, in that order,
// to be displayed in the error messages. A `value_%N" pattern is used as a name in
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name `start_time` will be
// humanized as `Start Time`
func NullTime(value null.Val[time.Time], nameAndTitle ...string) *ValidatorNullTime {
	return &ValidatorNullTime{context: valgo.NewContext(value, nameAndTitle...)}
}

// Return the context of the validator. The context is useful to create a custom
// validator by extending this validator.
func (validator *ValidatorNullTime) Context() *valgo.ValidatorContext {
	return validator.context
}

// Invert the logical value associated with the next validator function.
// For example:
//
//	// It will return false because `Not()` inverts the boolean value associated with the Zero() function
//	startTime := null.Val[time.Time]{}
//	startTime.Set(time.Now())
//	Is(v.NullTime(startTime).Not().Zero()).Valid()
func (validator *ValidatorNullTime) Not() *ValidatorNullTime {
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
//	// Passes because t is before or equal to now (second BeforeOrEqualTo() check).
//	now := time.Now()
//	t := null.Val[time.Time]{}
//	t.Set(now)
//	isValid := v.Is(v.NullTime(t).Zero().Or().BeforeOrEqualTo(now)).Valid()
func (validator *ValidatorNullTime) Or() *ValidatorNullTime {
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
//	// If t is null, the chain succeeds and BeforeOrEqualTo() is not evaluated.
//	// Otherwise, t must be before or equal to now.
//	now := time.Now()
//	t := null.Val[time.Time]{}
//	isValid := v.Is(v.NullTime(t).Nil().OrElse().BeforeOrEqualTo(now)).Valid()
func (validator *ValidatorNullTime) OrElse() *ValidatorNullTime {
	validator.context.OrElse()
	return validator
}

// Validate if a nullable time value is equal to another. The validation only
// passes if the value is not null and equal to the provided value.
//
// For example:
//
//	timeA := null.Val[time.Time]{}
//	timeA.Set(time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC))
//	timeB := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
//	Is(v.NullTime(timeA).EqualTo(timeB)).Valid()
func (validator *ValidatorNullTime) EqualTo(value time.Time, template ...string) *ValidatorNullTime {
	validator.context.AddWithValue(
		func() bool {
			_value, isNotNull := validator.context.Value().(null.Val[time.Time]).Get()
			return isNotNull && isTimeEqualTo(_value, value)
		},
		valgo.ErrorKeyEqualTo, value, template...)

	return validator
}

// Validate if a nullable time value is after a specified time. The validation only
// passes if the value is not null and after the provided value.
//
// For example:
//
//	startTime := null.Val[time.Time]{}
//	startTime.Set(time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC))
//	endTime := time.Date(2023, 1, 1, 1, 0, 0, 0, time.UTC)
//	Is(v.NullTime(endTime).After(startTime)).Valid()
func (validator *ValidatorNullTime) After(value time.Time, template ...string) *ValidatorNullTime {
	validator.context.AddWithValue(
		func() bool {
			_value, isNotNull := validator.context.Value().(null.Val[time.Time]).Get()
			return isNotNull && isTimeAfter(_value, value)
		},
		valgo.ErrorKeyAfter, value, template...)

	return validator
}

// Validate if a nullable time value is either after or equal to a specified time.
// The validation only passes if the value is not null and after or equal to the provided value.
//
// For example:
//
//	timeA := null.Val[time.Time]{}
//	timeA.Set(time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC))
//	timeB := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
//	Is(v.NullTime(timeA).AfterOrEqualTo(timeB)).Valid()
func (validator *ValidatorNullTime) AfterOrEqualTo(value time.Time, template ...string) *ValidatorNullTime {
	validator.context.AddWithValue(
		func() bool {
			_value, isNotNull := validator.context.Value().(null.Val[time.Time]).Get()
			return isNotNull && isTimeAfterOrEqualTo(_value, value)
		},
		valgo.ErrorKeyAfterOrEqualTo, value, template...)

	return validator
}

// Validate if a nullable time value is before a specified time. The validation only
// passes if the value is not null and before the provided value.
//
// For example:
//
//	startTime := null.Val[time.Time]{}
//	startTime.Set(time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC))
//	endTime := time.Date(2023, 1, 1, 1, 0, 0, 0, time.UTC)
//	Is(v.NullTime(startTime).Before(endTime)).Valid()
func (validator *ValidatorNullTime) Before(value time.Time, template ...string) *ValidatorNullTime {
	validator.context.AddWithValue(
		func() bool {
			_value, isNotNull := validator.context.Value().(null.Val[time.Time]).Get()
			return isNotNull && isTimeBefore(_value, value)
		},
		valgo.ErrorKeyBefore, value, template...)

	return validator
}

// Validate if a nullable time value is either before or equal to a specified time.
// The validation only passes if the value is not null and before or equal to the provided value.
//
// For example:
//
//	timeA := null.Val[time.Time]{}
//	timeA.Set(time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC))
//	timeB := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
//	Is(v.NullTime(timeA).BeforeOrEqualTo(timeB)).Valid()
func (validator *ValidatorNullTime) BeforeOrEqualTo(value time.Time, template ...string) *ValidatorNullTime {
	validator.context.AddWithValue(
		func() bool {
			_value, isNotNull := validator.context.Value().(null.Val[time.Time]).Get()
			return isNotNull && isTimeBeforeOrEqualTo(_value, value)
		},
		valgo.ErrorKeyBeforeOrEqualTo, value, template...)

	return validator
}

// Validate if a nullable time value falls within a given time range, inclusive.
// The validation only passes if the value is not null and within the specified range.
//
// For example:
//
//	minTime := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
//	maxTime := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)
//	checkTime := null.Val[time.Time]{}
//	checkTime.Set(time.Date(2023, 1, 1, 6, 0, 0, 0, time.UTC))
//	Is(v.NullTime(checkTime).Between(minTime, maxTime)).Valid()
func (validator *ValidatorNullTime) Between(min time.Time, max time.Time, template ...string) *ValidatorNullTime {
	validator.context.AddWithParams(
		func() bool {
			_value, isNotNull := validator.context.Value().(null.Val[time.Time]).Get()
			if !isNotNull {
				return false
			}
			return isTimeBetween(_value, min, max)
		},
		valgo.ErrorKeyBetween,
		map[string]any{"min": min, "max": max, "value": validator.context.Value()},
		template...)

	return validator
}

// Validate if a nullable time value is a zero time. The validation only passes
// if the value is not null and is a zero time.
//
// For example:
//
//	zeroTime := null.Val[time.Time]{}
//	zeroTime.Set(time.Time{})
//	Is(v.NullTime(zeroTime).Zero()).Valid()
func (validator *ValidatorNullTime) Zero(template ...string) *ValidatorNullTime {
	validator.context.AddWithValue(
		func() bool {
			_value, isNotNull := validator.context.Value().(null.Val[time.Time]).Get()
			return isNotNull && isTimeZero(_value)
		},
		valgo.ErrorKeyZero, validator.context.Value(), template...)

	return validator
}

// Validate if a nullable time value is zero or null. The validation only passes
// if the value is null or (set and not null and equal to zero).
//
// For example:
//
//	zeroTime := null.Val[time.Time]{}
//	zeroTime.Set(time.Time{})
//	Is(v.NullTime(zeroTime).ZeroOrNil())
//
//	nullTime := null.Val[time.Time]{}
//	Is(v.NullTime(nullTime).ZeroOrNil())
func (validator *ValidatorNullTime) ZeroOrNil(template ...string) *ValidatorNullTime {
	validator.context.AddWithValue(
		func() bool {
			val := validator.context.Value().(null.Val[time.Time])
			if val.IsNull() {
				return true
			}
			_value, isNotNull := val.Get()
			return isNotNull && isTimeZero(_value)
		},
		valgo.ErrorKeyZero, validator.context.Value(), template...)

	return validator
}

// Validate if a nullable time value passes a custom function. The validation
// only passes if the value is not null and the custom function returns true.
//
// For example:
//
//	checkTime := null.Val[time.Time]{}
//	checkTime.Set(time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC))
//	Is(v.NullTime(checkTime).Passing(func(t time.Time) bool {
//	    return t.Year() == 2023
//	})).Valid()
func (validator *ValidatorNullTime) Passing(function func(v0 null.Val[time.Time]) bool, template ...string) *ValidatorNullTime {
	validator.context.AddWithValue(
		func() bool {
			return function(validator.context.Value().(null.Val[time.Time]))
		},
		valgo.ErrorKeyPassing, validator.context.Value(), template...)

	return validator
}

// Validate if a nullable time value is found within a provided slice of time values.
// The validation only passes if the value is not null and found in the provided slice.
//
// For example:
//
//	timeA := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
//	timeB := time.Date(2023, 1, 1, 1, 0, 0, 0, time.UTC)
//	timeSlice := []time.Time{timeA, timeB}
//	checkTime := null.Val[time.Time]{}
//	checkTime.Set(time.Date(2023, 1, 1, 1, 0, 0, 0, time.UTC))
//	Is(v.NullTime(checkTime).InSlice(timeSlice)).Valid()
func (validator *ValidatorNullTime) InSlice(slice []time.Time, template ...string) *ValidatorNullTime {
	validator.context.AddWithValue(
		func() bool {
			_value, isNotNull := validator.context.Value().(null.Val[time.Time]).Get()
			if !isNotNull {
				return false
			}
			return isTimeInSlice(_value, slice)
		},
		valgo.ErrorKeyInSlice, validator.context.Value(), template...)

	return validator
}

// Validate if a nullable time value is null. The validation only passes
// if the value is null.
//
// For example:
//
//	nullTime := null.Val[time.Time]{}
//	Is(v.NullTime(nullTime).Nil())
func (validator *ValidatorNullTime) Nil(template ...string) *ValidatorNullTime {
	validator.context.AddWithValue(
		func() bool {
			_, isNotNull := validator.context.Value().(null.Val[time.Time]).Get()
			return !isNotNull
		},
		valgo.ErrorKeyNil, validator.context.Value(), template...)

	return validator
}
