package valgopt

import (
	"testing"
	"time"

	"github.com/aarondl/opt/omitnull"
	"github.com/cohesivestack/valgo"
	"github.com/stretchr/testify/assert"
)

func TestValidatorOmitNullTimeConstructor(t *testing.T) {
	val := omitnull.Val[time.Time]{}
	val.Set(time.Now())
	v := valgo.Is(OmitNullTime(val).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullTimeNot(t *testing.T) {
	now := time.Now()
	val := omitnull.Val[time.Time]{}
	val.Set(now)
	v := valgo.Is(OmitNullTime(val).Not().EqualTo(now.Add(1 * time.Hour)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullTimeEqualToValid(t *testing.T) {
	var v *valgo.Validation
	now := time.Now()

	val := omitnull.Val[time.Time]{}
	val.Set(now)
	v = valgo.Is(OmitNullTime(val).EqualTo(now))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullTimeEqualToInvalid(t *testing.T) {
	var v *valgo.Validation
	now := time.Now()

	val := omitnull.Val[time.Time]{}
	val.Set(now)
	v = valgo.Is(OmitNullTime(val).EqualTo(now.Add(1 * time.Hour)))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
	assert.Equal(t,
		"Value 0 must be equal to \""+now.Add(1*time.Hour).String()+"\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[time.Time]{}
	nullVal.Null()
	v = valgo.Is(OmitNullTime(nullVal).EqualTo(now))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[time.Time]{}
	v = valgo.Is(OmitNullTime(unsetVal).EqualTo(now))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNullTimeAfterValid(t *testing.T) {
	var v *valgo.Validation
	now := time.Now()

	val := omitnull.Val[time.Time]{}
	val.Set(now.Add(1 * time.Hour))
	v = valgo.Is(OmitNullTime(val).After(now))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullTimeAfterInvalid(t *testing.T) {
	var v *valgo.Validation
	now := time.Now()

	val1 := omitnull.Val[time.Time]{}
	val1.Set(now)
	v = valgo.Is(OmitNullTime(val1).After(now))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be after \""+now.String()+"\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := omitnull.Val[time.Time]{}
	val2.Set(now)
	v = valgo.Is(OmitNullTime(val2).After(now.Add(1 * time.Hour)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be after \""+now.Add(1*time.Hour).String()+"\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[time.Time]{}
	nullVal.Null()
	v = valgo.Is(OmitNullTime(nullVal).After(now))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[time.Time]{}
	v = valgo.Is(OmitNullTime(unsetVal).After(now))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNullTimeAfterOrEqualToValid(t *testing.T) {
	var v *valgo.Validation
	now := time.Now()

	val1 := omitnull.Val[time.Time]{}
	val1.Set(now)
	v = valgo.Is(OmitNullTime(val1).AfterOrEqualTo(now))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omitnull.Val[time.Time]{}
	val2.Set(now.Add(1 * time.Hour))
	v = valgo.Is(OmitNullTime(val2).AfterOrEqualTo(now))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullTimeAfterOrEqualToInvalid(t *testing.T) {
	var v *valgo.Validation
	now := time.Now()

	val := omitnull.Val[time.Time]{}
	val.Set(now)
	v = valgo.Is(OmitNullTime(val).AfterOrEqualTo(now.Add(1 * time.Hour)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be after or equal to \""+now.Add(1*time.Hour).String()+"\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[time.Time]{}
	nullVal.Null()
	v = valgo.Is(OmitNullTime(nullVal).AfterOrEqualTo(now))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[time.Time]{}
	v = valgo.Is(OmitNullTime(unsetVal).AfterOrEqualTo(now))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNullTimeBeforeValid(t *testing.T) {
	var v *valgo.Validation
	now := time.Now()

	val := omitnull.Val[time.Time]{}
	val.Set(now)
	v = valgo.Is(OmitNullTime(val).Before(now.Add(1 * time.Hour)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullTimeBeforeInvalid(t *testing.T) {
	var v *valgo.Validation
	now := time.Now()

	val1 := omitnull.Val[time.Time]{}
	val1.Set(now)
	v = valgo.Is(OmitNullTime(val1).Before(now))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be before \""+now.String()+"\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := omitnull.Val[time.Time]{}
	val2.Set(now.Add(1 * time.Hour))
	v = valgo.Is(OmitNullTime(val2).Before(now))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be before \""+now.String()+"\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[time.Time]{}
	nullVal.Null()
	v = valgo.Is(OmitNullTime(nullVal).Before(now))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[time.Time]{}
	v = valgo.Is(OmitNullTime(unsetVal).Before(now))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNullTimeBeforeOrEqualToValid(t *testing.T) {
	var v *valgo.Validation
	now := time.Now()

	val1 := omitnull.Val[time.Time]{}
	val1.Set(now)
	v = valgo.Is(OmitNullTime(val1).BeforeOrEqualTo(now))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omitnull.Val[time.Time]{}
	val2.Set(now)
	v = valgo.Is(OmitNullTime(val2).BeforeOrEqualTo(now.Add(1 * time.Hour)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullTimeBeforeOrEqualToInvalid(t *testing.T) {
	var v *valgo.Validation
	now := time.Now()

	val := omitnull.Val[time.Time]{}
	val.Set(now.Add(1 * time.Hour))
	v = valgo.Is(OmitNullTime(val).BeforeOrEqualTo(now))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be before or equal to \""+now.String()+"\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[time.Time]{}
	nullVal.Null()
	v = valgo.Is(OmitNullTime(nullVal).BeforeOrEqualTo(now))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[time.Time]{}
	v = valgo.Is(OmitNullTime(unsetVal).BeforeOrEqualTo(now))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNullTimeBetweenValid(t *testing.T) {
	var v *valgo.Validation
	now := time.Now()

	val := omitnull.Val[time.Time]{}
	val.Set(now)
	v = valgo.Is(OmitNullTime(val).Between(now.Add(-1*time.Hour), now.Add(1*time.Hour)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullTimeBetweenInvalid(t *testing.T) {
	var v *valgo.Validation
	now := time.Now()

	val := omitnull.Val[time.Time]{}
	val.Set(now)
	v = valgo.Is(OmitNullTime(val).Between(now.Add(1*time.Hour), now.Add(2*time.Hour)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \""+now.Add(1*time.Hour).String()+"\" and \""+now.Add(2*time.Hour).String()+"\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[time.Time]{}
	nullVal.Null()
	v = valgo.Is(OmitNullTime(nullVal).Between(now.Add(-1*time.Hour), now.Add(1*time.Hour)))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[time.Time]{}
	v = valgo.Is(OmitNullTime(unsetVal).Between(now.Add(-1*time.Hour), now.Add(1*time.Hour)))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNullTimeInSliceValid(t *testing.T) {
	var v *valgo.Validation
	now := time.Now()
	timeSlice := []time.Time{now.Add(-1 * time.Hour), now, now.Add(1 * time.Hour)}

	val := omitnull.Val[time.Time]{}
	val.Set(now)
	v = valgo.Is(OmitNullTime(val).InSlice(timeSlice))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullTimeInSliceInvalid(t *testing.T) {
	var v *valgo.Validation
	now := time.Now()
	timeSlice := []time.Time{now.Add(-1 * time.Hour), now.Add(-30 * time.Minute), now.Add(-15 * time.Minute)}

	val := omitnull.Val[time.Time]{}
	val.Set(now)
	v = valgo.Is(OmitNullTime(val).InSlice(timeSlice))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[time.Time]{}
	nullVal.Null()
	v = valgo.Is(OmitNullTime(nullVal).InSlice(timeSlice))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[time.Time]{}
	v = valgo.Is(OmitNullTime(unsetVal).InSlice(timeSlice))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNullTimePassingValid(t *testing.T) {
	var v *valgo.Validation

	now := time.Now()
	val := omitnull.Val[time.Time]{}
	val.Set(now)
	v = valgo.Is(OmitNullTime(val).Passing(func(val time.Time) bool {
		return val.Equal(now)
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullTimePassingInvalid(t *testing.T) {
	var v *valgo.Validation

	now := time.Now()
	val := omitnull.Val[time.Time]{}
	val.Set(now)
	v = valgo.Is(OmitNullTime(val).Passing(func(val time.Time) bool {
		return val.Equal(now.Add(1 * time.Hour))
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[time.Time]{}
	nullVal.Null()
	v = valgo.Is(OmitNullTime(nullVal).Passing(func(val time.Time) bool {
		return val.Equal(now)
	}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[time.Time]{}
	v = valgo.Is(OmitNullTime(unsetVal).Passing(func(val time.Time) bool {
		return val.Equal(now)
	}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNullTimeZeroValid(t *testing.T) {
	var v *valgo.Validation

	zeroTime := time.Time{}
	val := omitnull.Val[time.Time]{}
	val.Set(zeroTime)

	v = valgo.Is(OmitNullTime(val).Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullTimeZeroInvalid(t *testing.T) {
	var v *valgo.Validation

	nonZeroTime := time.Now()
	val := omitnull.Val[time.Time]{}
	val.Set(nonZeroTime)

	v = valgo.Is(OmitNullTime(val).Zero())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[time.Time]{}
	nullVal.Null()
	v = valgo.Is(OmitNullTime(nullVal).Zero())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[time.Time]{}
	v = valgo.Is(OmitNullTime(unsetVal).Zero())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNullTimeZeroOrUnsetValid(t *testing.T) {
	var v *valgo.Validation

	zeroTime := time.Time{}
	val1 := omitnull.Val[time.Time]{}
	val1.Set(zeroTime)
	v = valgo.Is(OmitNullTime(val1).ZeroOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	unsetVal := omitnull.Val[time.Time]{}
	v = valgo.Is(OmitNullTime(unsetVal).ZeroOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullTimeZeroOrUnsetInvalid(t *testing.T) {
	var v *valgo.Validation

	nonZeroTime := time.Now()
	val := omitnull.Val[time.Time]{}
	val.Set(nonZeroTime)

	v = valgo.Is(OmitNullTime(val).ZeroOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[time.Time]{}
	nullVal.Null()
	v = valgo.Is(OmitNullTime(nullVal).ZeroOrUnset())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNullTimeZeroOrNilOrUnsetValid(t *testing.T) {
	var v *valgo.Validation

	zeroTime := time.Time{}
	val1 := omitnull.Val[time.Time]{}
	val1.Set(zeroTime)
	v = valgo.Is(OmitNullTime(val1).ZeroOrNilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	nullVal := omitnull.Val[time.Time]{}
	nullVal.Null()
	v = valgo.Is(OmitNullTime(nullVal).ZeroOrNilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	unsetVal := omitnull.Val[time.Time]{}
	v = valgo.Is(OmitNullTime(unsetVal).ZeroOrNilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullTimeZeroOrNilOrUnsetInvalid(t *testing.T) {
	var v *valgo.Validation

	nonZeroTime := time.Now()
	val := omitnull.Val[time.Time]{}
	val.Set(nonZeroTime)

	v = valgo.Is(OmitNullTime(val).ZeroOrNilOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullTimeZeroOrNilValid(t *testing.T) {
	var v *valgo.Validation

	zeroTime := time.Time{}
	val1 := omitnull.Val[time.Time]{}
	val1.Set(zeroTime)
	v = valgo.Is(OmitNullTime(val1).ZeroOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	nullVal := omitnull.Val[time.Time]{}
	nullVal.Null()
	v = valgo.Is(OmitNullTime(nullVal).ZeroOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullTimeZeroOrNilInvalid(t *testing.T) {
	var v *valgo.Validation

	nonZeroTime := time.Now()
	val := omitnull.Val[time.Time]{}
	val.Set(nonZeroTime)

	v = valgo.Is(OmitNullTime(val).ZeroOrNil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])

	unsetVal := omitnull.Val[time.Time]{}
	v = valgo.Is(OmitNullTime(unsetVal).ZeroOrNil())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNullTimeSetValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[time.Time]{}
	val1.Set(time.Now())
	v = valgo.Is(OmitNullTime(val1).Set())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	zeroTime := time.Time{}
	val2 := omitnull.Val[time.Time]{}
	val2.Set(zeroTime)
	v = valgo.Is(OmitNullTime(val2).Set())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	nullVal := omitnull.Val[time.Time]{}
	nullVal.Null()
	v = valgo.Is(OmitNullTime(nullVal).Set())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullTimeSetInvalid(t *testing.T) {
	var v *valgo.Validation

	unsetVal := omitnull.Val[time.Time]{}
	v = valgo.Is(OmitNullTime(unsetVal).Set())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNullTimeNilIsValid(t *testing.T) {
	var v *valgo.Validation

	nullVal := omitnull.Val[time.Time]{}
	nullVal.Null()
	v = valgo.Is(OmitNullTime(nullVal).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullTimeNilIsInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[time.Time]{}
	val.Set(time.Now())
	v = valgo.Is(OmitNullTime(val).Nil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])

	unsetVal := omitnull.Val[time.Time]{}
	v = valgo.Is(OmitNullTime(unsetVal).Nil())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNullTimeOrOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	timeZero := time.Time{}
	timeOne := time.Time{}.Add(time.Second)

	val := omitnull.Val[time.Time]{}
	val.Set(timeOne)

	// Testing Or operation with two valid conditions
	v = valgo.Is(OmitNullTime(val).EqualTo(timeOne).Or().EqualTo(timeOne))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	v = valgo.Is(OmitNullTime(val).EqualTo(timeZero).Or().EqualTo(timeOne))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	v = valgo.Is(OmitNullTime(val).EqualTo(timeOne).Or().EqualTo(timeZero))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	v = valgo.Is(OmitNullTime(val).EqualTo(timeZero).Or().EqualTo(timeZero))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	v = valgo.Is(OmitNullTime(val).EqualTo(timeOne).EqualTo(timeZero))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	v = valgo.Is(OmitNullTime(val).Not().EqualTo(timeZero).Or().EqualTo(timeZero))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	v = valgo.Is(OmitNullTime(val).Not().EqualTo(timeOne).Or().EqualTo(timeOne))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	v = valgo.Is(OmitNullTime(val).EqualTo(timeOne).Or().EqualTo(timeZero).Or().EqualTo(timeZero))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	v = valgo.Is(OmitNullTime(val).EqualTo(timeZero).Or().EqualTo(timeZero).Or().EqualTo(timeOne))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	v = valgo.Is(OmitNullTime(val).EqualTo(timeZero).Or().EqualTo(timeOne).EqualTo(timeOne))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	v = valgo.Is(OmitNullTime(val).EqualTo(timeZero).Or().EqualTo(timeOne).EqualTo(timeZero))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	v = valgo.Is(OmitNullTime(val).EqualTo(timeOne).EqualTo(timeOne).Or().EqualTo(timeZero))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	v = valgo.Is(OmitNullTime(val).EqualTo(timeOne).EqualTo(timeZero).Or().EqualTo(timeOne))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullTimeOrOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	timeZero := time.Time{}
	timeOne := time.Time{}.Add(time.Second)

	val := omitnull.Val[time.Time]{}
	val.Set(timeOne)

	// Testing Or operation with two valid conditions
	v = valgo.Check(OmitNullTime(val).EqualTo(timeOne).Or().EqualTo(timeOne))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	v = valgo.Check(OmitNullTime(val).EqualTo(timeZero).Or().EqualTo(timeOne))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	v = valgo.Check(OmitNullTime(val).EqualTo(timeOne).Or().EqualTo(timeZero))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	v = valgo.Check(OmitNullTime(val).EqualTo(timeZero).Or().EqualTo(timeZero))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	v = valgo.Check(OmitNullTime(val).EqualTo(timeOne).EqualTo(timeZero))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	v = valgo.Check(OmitNullTime(val).Not().EqualTo(timeZero).Or().EqualTo(timeZero))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	v = valgo.Check(OmitNullTime(val).Not().EqualTo(timeOne).Or().EqualTo(timeOne))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	v = valgo.Check(OmitNullTime(val).EqualTo(timeOne).Or().EqualTo(timeZero).Or().EqualTo(timeZero))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	v = valgo.Check(OmitNullTime(val).EqualTo(timeZero).Or().EqualTo(timeZero).Or().EqualTo(timeOne))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	v = valgo.Check(OmitNullTime(val).EqualTo(timeZero).Or().EqualTo(timeOne).EqualTo(timeOne))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	v = valgo.Check(OmitNullTime(val).EqualTo(timeZero).Or().EqualTo(timeOne).EqualTo(timeZero))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	v = valgo.Check(OmitNullTime(val).EqualTo(timeOne).EqualTo(timeOne).Or().EqualTo(timeZero))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	v = valgo.Check(OmitNullTime(val).EqualTo(timeOne).EqualTo(timeZero).Or().EqualTo(timeOne))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}
