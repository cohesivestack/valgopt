package valgopt

import (
	"testing"
	"time"

	"github.com/aarondl/opt/omit"
	"github.com/cohesivestack/valgo"
	"github.com/stretchr/testify/assert"
)

func TestValidatorOmitTimeConstructor(t *testing.T) {
	val := omit.Val[time.Time]{}
	val.Set(time.Now())
	v := valgo.Is(OmitTime(val).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitTimeNot(t *testing.T) {
	now := time.Now()
	val := omit.Val[time.Time]{}
	val.Set(now)
	v := valgo.Is(OmitTime(val).Not().EqualTo(now.Add(1 * time.Hour)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitTimeEqualToValid(t *testing.T) {
	var v *valgo.Validation
	now := time.Now()

	val := omit.Val[time.Time]{}
	val.Set(now)
	v = valgo.Is(OmitTime(val).EqualTo(now))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitTimeEqualToInvalid(t *testing.T) {
	var v *valgo.Validation
	now := time.Now()

	val := omit.Val[time.Time]{}
	val.Set(now)
	v = valgo.Is(OmitTime(val).EqualTo(now.Add(1 * time.Hour)))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
	assert.Equal(t,
		"Value 0 must be equal to \""+now.Add(1*time.Hour).String()+"\"",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[time.Time]{}
	v = valgo.Is(OmitTime(unsetVal).EqualTo(now))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitTimeAfterValid(t *testing.T) {
	var v *valgo.Validation
	now := time.Now()

	val := omit.Val[time.Time]{}
	val.Set(now.Add(1 * time.Hour))
	v = valgo.Is(OmitTime(val).After(now))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitTimeAfterInvalid(t *testing.T) {
	var v *valgo.Validation
	now := time.Now()

	val1 := omit.Val[time.Time]{}
	val1.Set(now)
	v = valgo.Is(OmitTime(val1).After(now))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be after \""+now.String()+"\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := omit.Val[time.Time]{}
	val2.Set(now)
	v = valgo.Is(OmitTime(val2).After(now.Add(1 * time.Hour)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be after \""+now.Add(1*time.Hour).String()+"\"",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[time.Time]{}
	v = valgo.Is(OmitTime(unsetVal).After(now))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitTimeAfterOrEqualToValid(t *testing.T) {
	var v *valgo.Validation
	now := time.Now()

	val1 := omit.Val[time.Time]{}
	val1.Set(now)
	v = valgo.Is(OmitTime(val1).AfterOrEqualTo(now))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omit.Val[time.Time]{}
	val2.Set(now.Add(1 * time.Hour))
	v = valgo.Is(OmitTime(val2).AfterOrEqualTo(now))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitTimeAfterOrEqualToInvalid(t *testing.T) {
	var v *valgo.Validation
	now := time.Now()

	val := omit.Val[time.Time]{}
	val.Set(now)
	v = valgo.Is(OmitTime(val).AfterOrEqualTo(now.Add(1 * time.Hour)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be after or equal to \""+now.Add(1*time.Hour).String()+"\"",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[time.Time]{}
	v = valgo.Is(OmitTime(unsetVal).AfterOrEqualTo(now))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitTimeBeforeValid(t *testing.T) {
	var v *valgo.Validation
	now := time.Now()

	val := omit.Val[time.Time]{}
	val.Set(now)
	v = valgo.Is(OmitTime(val).Before(now.Add(1 * time.Hour)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitTimeBeforeInvalid(t *testing.T) {
	var v *valgo.Validation
	now := time.Now()

	val1 := omit.Val[time.Time]{}
	val1.Set(now)
	v = valgo.Is(OmitTime(val1).Before(now))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be before \""+now.String()+"\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := omit.Val[time.Time]{}
	val2.Set(now.Add(1 * time.Hour))
	v = valgo.Is(OmitTime(val2).Before(now))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be before \""+now.String()+"\"",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[time.Time]{}
	v = valgo.Is(OmitTime(unsetVal).Before(now))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitTimeBeforeOrEqualToValid(t *testing.T) {
	var v *valgo.Validation
	now := time.Now()

	val1 := omit.Val[time.Time]{}
	val1.Set(now)
	v = valgo.Is(OmitTime(val1).BeforeOrEqualTo(now))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omit.Val[time.Time]{}
	val2.Set(now)
	v = valgo.Is(OmitTime(val2).BeforeOrEqualTo(now.Add(1 * time.Hour)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitTimeBeforeOrEqualToInvalid(t *testing.T) {
	var v *valgo.Validation
	now := time.Now()

	val := omit.Val[time.Time]{}
	val.Set(now.Add(1 * time.Hour))
	v = valgo.Is(OmitTime(val).BeforeOrEqualTo(now))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be before or equal to \""+now.String()+"\"",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[time.Time]{}
	v = valgo.Is(OmitTime(unsetVal).BeforeOrEqualTo(now))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitTimeBetweenValid(t *testing.T) {
	var v *valgo.Validation
	now := time.Now()

	val := omit.Val[time.Time]{}
	val.Set(now)
	v = valgo.Is(OmitTime(val).Between(now.Add(-1*time.Hour), now.Add(1*time.Hour)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitTimeBetweenInvalid(t *testing.T) {
	var v *valgo.Validation
	now := time.Now()

	val := omit.Val[time.Time]{}
	val.Set(now)
	v = valgo.Is(OmitTime(val).Between(now.Add(1*time.Hour), now.Add(2*time.Hour)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \""+now.Add(1*time.Hour).String()+"\" and \""+now.Add(2*time.Hour).String()+"\"",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[time.Time]{}
	v = valgo.Is(OmitTime(unsetVal).Between(now.Add(-1*time.Hour), now.Add(1*time.Hour)))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitTimeInSliceValid(t *testing.T) {
	var v *valgo.Validation
	now := time.Now()
	timeSlice := []time.Time{now.Add(-1 * time.Hour), now, now.Add(1 * time.Hour)}

	val := omit.Val[time.Time]{}
	val.Set(now)
	v = valgo.Is(OmitTime(val).InSlice(timeSlice))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitTimeInSliceInvalid(t *testing.T) {
	var v *valgo.Validation
	now := time.Now()
	timeSlice := []time.Time{now.Add(-1 * time.Hour), now.Add(-30 * time.Minute), now.Add(-15 * time.Minute)}

	val := omit.Val[time.Time]{}
	val.Set(now)
	v = valgo.Is(OmitTime(val).InSlice(timeSlice))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[time.Time]{}
	v = valgo.Is(OmitTime(unsetVal).InSlice(timeSlice))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitTimePassingValid(t *testing.T) {
	var v *valgo.Validation

	now := time.Now()
	val := omit.Val[time.Time]{}
	val.Set(now)
	v = valgo.Is(OmitTime(val).Passing(func(val time.Time) bool {
		return val.Equal(now)
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitTimePassingInvalid(t *testing.T) {
	var v *valgo.Validation

	now := time.Now()
	val := omit.Val[time.Time]{}
	val.Set(now)
	v = valgo.Is(OmitTime(val).Passing(func(val time.Time) bool {
		return val.Equal(now.Add(1 * time.Hour))
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[time.Time]{}
	v = valgo.Is(OmitTime(unsetVal).Passing(func(val time.Time) bool {
		return val.Equal(now)
	}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitTimeZeroValid(t *testing.T) {
	var v *valgo.Validation

	zeroTime := time.Time{}
	val := omit.Val[time.Time]{}
	val.Set(zeroTime)

	v = valgo.Is(OmitTime(val).Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitTimeZeroInvalid(t *testing.T) {
	var v *valgo.Validation

	nonZeroTime := time.Now()
	val := omit.Val[time.Time]{}
	val.Set(nonZeroTime)

	v = valgo.Is(OmitTime(val).Zero())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[time.Time]{}
	v = valgo.Is(OmitTime(unsetVal).Zero())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitTimeZeroOrUnsetValid(t *testing.T) {
	var v *valgo.Validation

	zeroTime := time.Time{}
	val1 := omit.Val[time.Time]{}
	val1.Set(zeroTime)
	v = valgo.Is(OmitTime(val1).ZeroOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	unsetVal := omit.Val[time.Time]{}
	v = valgo.Is(OmitTime(unsetVal).ZeroOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitTimeZeroOrUnsetInvalid(t *testing.T) {
	var v *valgo.Validation

	nonZeroTime := time.Now()
	val := omit.Val[time.Time]{}
	val.Set(nonZeroTime)

	v = valgo.Is(OmitTime(val).ZeroOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitTimeSetValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[time.Time]{}
	val1.Set(time.Now())
	v = valgo.Is(OmitTime(val1).Set())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	zeroTime := time.Time{}
	val2 := omit.Val[time.Time]{}
	val2.Set(zeroTime)
	v = valgo.Is(OmitTime(val2).Set())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitTimeSetInvalid(t *testing.T) {
	var v *valgo.Validation

	unsetVal := omit.Val[time.Time]{}
	v = valgo.Is(OmitTime(unsetVal).Set())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitTimeOrOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	timeZero := time.Time{}
	timeOne := time.Time{}.Add(time.Second)

	val := omit.Val[time.Time]{}
	val.Set(timeOne)

	// Testing Or operation with two valid conditions
	v = valgo.Is(OmitTime(val).EqualTo(timeOne).Or().EqualTo(timeOne))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	v = valgo.Is(OmitTime(val).EqualTo(timeZero).Or().EqualTo(timeOne))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	v = valgo.Is(OmitTime(val).EqualTo(timeOne).Or().EqualTo(timeZero))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	v = valgo.Is(OmitTime(val).EqualTo(timeZero).Or().EqualTo(timeZero))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	v = valgo.Is(OmitTime(val).EqualTo(timeOne).EqualTo(timeZero))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	v = valgo.Is(OmitTime(val).Not().EqualTo(timeZero).Or().EqualTo(timeZero))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	v = valgo.Is(OmitTime(val).Not().EqualTo(timeOne).Or().EqualTo(timeOne))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	v = valgo.Is(OmitTime(val).EqualTo(timeOne).Or().EqualTo(timeZero).Or().EqualTo(timeZero))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	v = valgo.Is(OmitTime(val).EqualTo(timeZero).Or().EqualTo(timeZero).Or().EqualTo(timeOne))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	v = valgo.Is(OmitTime(val).EqualTo(timeZero).Or().EqualTo(timeOne).EqualTo(timeOne))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	v = valgo.Is(OmitTime(val).EqualTo(timeZero).Or().EqualTo(timeOne).EqualTo(timeZero))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	v = valgo.Is(OmitTime(val).EqualTo(timeOne).EqualTo(timeOne).Or().EqualTo(timeZero))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	v = valgo.Is(OmitTime(val).EqualTo(timeOne).EqualTo(timeZero).Or().EqualTo(timeOne))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitTimeOrOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	timeZero := time.Time{}
	timeOne := time.Time{}.Add(time.Second)

	val := omit.Val[time.Time]{}
	val.Set(timeOne)

	// Testing Or operation with two valid conditions
	v = valgo.Check(OmitTime(val).EqualTo(timeOne).Or().EqualTo(timeOne))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	v = valgo.Check(OmitTime(val).EqualTo(timeZero).Or().EqualTo(timeOne))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	v = valgo.Check(OmitTime(val).EqualTo(timeOne).Or().EqualTo(timeZero))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	v = valgo.Check(OmitTime(val).EqualTo(timeZero).Or().EqualTo(timeZero))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	v = valgo.Check(OmitTime(val).EqualTo(timeOne).EqualTo(timeZero))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	v = valgo.Check(OmitTime(val).Not().EqualTo(timeZero).Or().EqualTo(timeZero))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	v = valgo.Check(OmitTime(val).Not().EqualTo(timeOne).Or().EqualTo(timeOne))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	v = valgo.Check(OmitTime(val).EqualTo(timeOne).Or().EqualTo(timeZero).Or().EqualTo(timeZero))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	v = valgo.Check(OmitTime(val).EqualTo(timeZero).Or().EqualTo(timeZero).Or().EqualTo(timeOne))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	v = valgo.Check(OmitTime(val).EqualTo(timeZero).Or().EqualTo(timeOne).EqualTo(timeOne))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	v = valgo.Check(OmitTime(val).EqualTo(timeZero).Or().EqualTo(timeOne).EqualTo(timeZero))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	v = valgo.Check(OmitTime(val).EqualTo(timeOne).EqualTo(timeOne).Or().EqualTo(timeZero))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	v = valgo.Check(OmitTime(val).EqualTo(timeOne).EqualTo(timeZero).Or().EqualTo(timeOne))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}
