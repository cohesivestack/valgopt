package valgopt

import (
	"time"

	"github.com/aarondl/opt/omit"
	"github.com/cohesivestack/valgo"
)

func isTimeEqualTo(v0 time.Time, v1 time.Time) bool {
	return v0.Equal(v1)
}

func isTimeAfter(v0 time.Time, v1 time.Time) bool {
	return v0.After(v1)
}

func isTimeAfterOrEqualTo(v0 time.Time, v1 time.Time) bool {
	return v0.After(v1) || v0.Equal(v1)
}

func isTimeBefore(v0 time.Time, v1 time.Time) bool {
	return v0.Before(v1)
}

func isTimeBeforeOrEqualTo(v0 time.Time, v1 time.Time) bool {
	return v0.Before(v1) || v0.Equal(v1)
}

func isTimeZero(v time.Time) bool {
	return v.IsZero()
}

func isTimeBetween(v time.Time, min time.Time, max time.Time) bool {
	return (v.After(min) || v.Equal(min)) && (v.Before(max) || v.Equal(max))
}

func isTimeInSlice(v time.Time, slice []time.Time) bool {
	for _, _v := range slice {
		if v.Equal(_v) {
			return true
		}
	}
	return false
}

// The [ValidatorOmitTime] provides functions for setting validation rules for
// optional time.Time value types from the Opt library (omit.Val[time.Time]).
// These validators properly handle the optional nature of omit.Val[T] types,
// only validating when a value is set.
type ValidatorOmitTime struct {
	context *valgo.ValidatorContext
}

// Receives an optional time.Time value (omit.Val[time.Time]) to validate.
//
// The validator will only perform validation checks when the value is set.
//
// Optionally, the function can receive a name and title, in that order,
// to be displayed in the error messages. A `value_%N" pattern is used as a name in
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name `start_time` will be
// humanized as `Start Time`
func OmitTime(value omit.Val[time.Time], nameAndTitle ...string) *ValidatorOmitTime {
	return &ValidatorOmitTime{context: valgo.NewContext(value, nameAndTitle...)}
}

// Return the context of the validator. The context is useful to create a custom
// validator by extending this validator.
func (validator *ValidatorOmitTime) Context() *valgo.ValidatorContext {
	return validator.context
}

// Invert the logical value associated with the next validator function.
// For example:
//
//	// It will return false because `Not()` inverts the boolean value associated with the Zero() function
//	startTime := omit.Val[time.Time]{}
//	startTime.Set(time.Now())
//	Is(v.OmitTime(startTime).Not().Zero()).Valid()
func (validator *ValidatorOmitTime) Not() *ValidatorOmitTime {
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
//	t := omit.Val[time.Time]{}
//	t.Set(now)
//	isValid := v.Is(v.OmitTime(t).Zero().Or().BeforeOrEqualTo(now)).Valid()
func (validator *ValidatorOmitTime) Or() *ValidatorOmitTime {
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
//	// If t is unset, the chain succeeds and BeforeOrEqualTo() is not evaluated.
//	// Otherwise, t must be before or equal to now.
//	now := time.Now()
//	t := omit.Val[time.Time]{}
//	isValid := v.Is(v.OmitTime(t).Unset().OrElse().BeforeOrEqualTo(now)).Valid()
func (validator *ValidatorOmitTime) OrElse() *ValidatorOmitTime {
	validator.context.OrElse()
	return validator
}

// Validate if an optional time value is equal to another. The validation only
// passes if the value is set and equal to the provided value.
//
// For example:
//
//	timeA := omit.Val[time.Time]{}
//	timeA.Set(time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC))
//	timeB := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
//	Is(v.OmitTime(timeA).EqualTo(timeB)).Valid()
func (validator *ValidatorOmitTime) EqualTo(value time.Time, template ...string) *ValidatorOmitTime {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[time.Time]).Get()
			return isSet && isTimeEqualTo(_value, value)
		},
		valgo.ErrorKeyEqualTo, value, template...)

	return validator
}

// Validate if an optional time value is after a specified time. The validation only
// passes if the value is set and after the provided value.
//
// For example:
//
//	startTime := omit.Val[time.Time]{}
//	startTime.Set(time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC))
//	endTime := time.Date(2023, 1, 1, 1, 0, 0, 0, time.UTC)
//	Is(v.OmitTime(endTime).After(startTime)).Valid()
func (validator *ValidatorOmitTime) After(value time.Time, template ...string) *ValidatorOmitTime {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[time.Time]).Get()
			return isSet && isTimeAfter(_value, value)
		},
		valgo.ErrorKeyAfter, value, template...)

	return validator
}

// Validate if an optional time value is either after or equal to a specified time.
// The validation only passes if the value is set and after or equal to the provided value.
//
// For example:
//
//	timeA := omit.Val[time.Time]{}
//	timeA.Set(time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC))
//	timeB := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
//	Is(v.OmitTime(timeA).AfterOrEqualTo(timeB)).Valid()
func (validator *ValidatorOmitTime) AfterOrEqualTo(value time.Time, template ...string) *ValidatorOmitTime {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[time.Time]).Get()
			return isSet && isTimeAfterOrEqualTo(_value, value)
		},
		valgo.ErrorKeyAfterOrEqualTo, value, template...)

	return validator
}

// Validate if an optional time value is before a specified time. The validation only
// passes if the value is set and before the provided value.
//
// For example:
//
//	startTime := omit.Val[time.Time]{}
//	startTime.Set(time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC))
//	endTime := time.Date(2023, 1, 1, 1, 0, 0, 0, time.UTC)
//	Is(v.OmitTime(startTime).Before(endTime)).Valid()
func (validator *ValidatorOmitTime) Before(value time.Time, template ...string) *ValidatorOmitTime {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[time.Time]).Get()
			return isSet && isTimeBefore(_value, value)
		},
		valgo.ErrorKeyBefore, value, template...)

	return validator
}

// Validate if an optional time value is either before or equal to a specified time.
// The validation only passes if the value is set and before or equal to the provided value.
//
// For example:
//
//	timeA := omit.Val[time.Time]{}
//	timeA.Set(time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC))
//	timeB := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
//	Is(v.OmitTime(timeA).BeforeOrEqualTo(timeB)).Valid()
func (validator *ValidatorOmitTime) BeforeOrEqualTo(value time.Time, template ...string) *ValidatorOmitTime {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[time.Time]).Get()
			return isSet && isTimeBeforeOrEqualTo(_value, value)
		},
		valgo.ErrorKeyBeforeOrEqualTo, value, template...)

	return validator
}

// Validate if an optional time value falls within a given time range, inclusive.
// The validation only passes if the value is set and within the specified range.
//
// For example:
//
//	minTime := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
//	maxTime := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)
//	checkTime := omit.Val[time.Time]{}
//	checkTime.Set(time.Date(2023, 1, 1, 6, 0, 0, 0, time.UTC))
//	Is(v.OmitTime(checkTime).Between(minTime, maxTime)).Valid()
func (validator *ValidatorOmitTime) Between(min time.Time, max time.Time, template ...string) *ValidatorOmitTime {
	validator.context.AddWithParams(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[time.Time]).Get()
			if !isSet {
				return false
			}
			return isTimeBetween(_value, min, max)
		},
		valgo.ErrorKeyBetween,
		map[string]any{"min": min, "max": max, "value": validator.context.Value()},
		template...)

	return validator
}

// Validate if an optional time value is a zero time. The validation only passes
// if the value is set and is a zero time.
//
// For example:
//
//	zeroTime := omit.Val[time.Time]{}
//	zeroTime.Set(time.Time{})
//	Is(v.OmitTime(zeroTime).Zero()).Valid()
func (validator *ValidatorOmitTime) Zero(template ...string) *ValidatorOmitTime {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[time.Time]).Get()
			return isSet && isTimeZero(_value)
		},
		valgo.ErrorKeyZero, validator.context.Value(), template...)

	return validator
}

// Validate if an optional time value passes a custom function. The validation
// only passes if the value is set and the custom function returns true.
//
// For example:
//
//	checkTime := omit.Val[time.Time]{}
//	checkTime.Set(time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC))
//	Is(v.OmitTime(checkTime).Passing(func(t time.Time) bool {
//	    return t.Year() == 2023
//	})).Valid()
func (validator *ValidatorOmitTime) Passing(function func(v omit.Val[time.Time]) bool, template ...string) *ValidatorOmitTime {
	validator.context.AddWithValue(
		func() bool {
			return function(validator.context.Value().(omit.Val[time.Time]))
		},
		valgo.ErrorKeyPassing, validator.context.Value(), template...)

	return validator
}

// Validate if an optional time value is found within a provided slice of time values.
// The validation only passes if the value is set and found in the provided slice.
//
// For example:
//
//	timeA := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
//	timeB := time.Date(2023, 1, 1, 1, 0, 0, 0, time.UTC)
//	timeSlice := []time.Time{timeA, timeB}
//	checkTime := omit.Val[time.Time]{}
//	checkTime.Set(time.Date(2023, 1, 1, 1, 0, 0, 0, time.UTC))
//	Is(v.OmitTime(checkTime).InSlice(timeSlice)).Valid()
func (validator *ValidatorOmitTime) InSlice(slice []time.Time, template ...string) *ValidatorOmitTime {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[time.Time]).Get()
			if !isSet {
				return false
			}
			return isTimeInSlice(_value, slice)
		},
		valgo.ErrorKeyInSlice, validator.context.Value(), template...)

	return validator
}

// Validate if an optional time value is set. The validation only passes
// if the value is set.
//
// For example:
//
//	startTime := omit.Val[time.Time]{}
//	startTime.Set(time.Now())
//	Is(v.OmitTime(startTime).Set())
func (validator *ValidatorOmitTime) Set(template ...string) *ValidatorOmitTime {
	validator.context.AddWithValue(
		func() bool {
			return !validator.context.Value().(omit.Val[time.Time]).IsUnset()
		},
		"error_key_set", validator.context.Value(), template...)

	return validator
}
