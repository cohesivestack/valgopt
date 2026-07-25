package valgopt

import (
	"testing"
	"time"

	"github.com/aarondl/opt/null"
	"github.com/cohesivestack/valgo"
	"github.com/stretchr/testify/assert"
)

func TestValidatorNullTimeConstructor(t *testing.T) {
	val := null.Val[time.Time]{}
	val.Set(time.Now())
	v := valgo.Is(NullTime(val).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullTimeNot(t *testing.T) {
	now := time.Now()
	val := null.Val[time.Time]{}
	val.Set(now)
	v := valgo.Is(NullTime(val).Not().EqualTo(now.Add(1 * time.Hour)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullTimeEqualToValid(t *testing.T) {
	var v *valgo.Validation
	now := time.Now()

	val := null.Val[time.Time]{}
	val.Set(now)
	v = valgo.Is(NullTime(val).EqualTo(now))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullTimeEqualToInvalid(t *testing.T) {
	var v *valgo.Validation
	now := time.Now()

	val := null.Val[time.Time]{}
	val.Set(now)
	v = valgo.Is(NullTime(val).EqualTo(now.Add(1 * time.Hour)))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
	assert.Equal(t,
		"Value 0 must be equal to \""+now.Add(1*time.Hour).String()+"\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[time.Time]{}
	v = valgo.Is(NullTime(nullVal).EqualTo(now))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullTimeAfterValid(t *testing.T) {
	var v *valgo.Validation
	now := time.Now()

	val := null.Val[time.Time]{}
	val.Set(now.Add(1 * time.Hour))
	v = valgo.Is(NullTime(val).After(now))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullTimeAfterInvalid(t *testing.T) {
	var v *valgo.Validation
	now := time.Now()

	val1 := null.Val[time.Time]{}
	val1.Set(now)
	v = valgo.Is(NullTime(val1).After(now))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be after \""+now.String()+"\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := null.Val[time.Time]{}
	val2.Set(now)
	v = valgo.Is(NullTime(val2).After(now.Add(1 * time.Hour)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be after \""+now.Add(1*time.Hour).String()+"\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[time.Time]{}
	v = valgo.Is(NullTime(nullVal).After(now))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullTimeAfterOrEqualToValid(t *testing.T) {
	var v *valgo.Validation
	now := time.Now()

	val1 := null.Val[time.Time]{}
	val1.Set(now)
	v = valgo.Is(NullTime(val1).AfterOrEqualTo(now))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := null.Val[time.Time]{}
	val2.Set(now.Add(1 * time.Hour))
	v = valgo.Is(NullTime(val2).AfterOrEqualTo(now))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullTimeAfterOrEqualToInvalid(t *testing.T) {
	var v *valgo.Validation
	now := time.Now()

	val := null.Val[time.Time]{}
	val.Set(now)
	v = valgo.Is(NullTime(val).AfterOrEqualTo(now.Add(1 * time.Hour)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be after or equal to \""+now.Add(1*time.Hour).String()+"\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[time.Time]{}
	v = valgo.Is(NullTime(nullVal).AfterOrEqualTo(now))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullTimeBeforeValid(t *testing.T) {
	var v *valgo.Validation
	now := time.Now()

	val := null.Val[time.Time]{}
	val.Set(now)
	v = valgo.Is(NullTime(val).Before(now.Add(1 * time.Hour)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullTimeBeforeInvalid(t *testing.T) {
	var v *valgo.Validation
	now := time.Now()

	val1 := null.Val[time.Time]{}
	val1.Set(now)
	v = valgo.Is(NullTime(val1).Before(now))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be before \""+now.String()+"\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := null.Val[time.Time]{}
	val2.Set(now.Add(1 * time.Hour))
	v = valgo.Is(NullTime(val2).Before(now))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be before \""+now.String()+"\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[time.Time]{}
	v = valgo.Is(NullTime(nullVal).Before(now))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullTimeBeforeOrEqualToValid(t *testing.T) {
	var v *valgo.Validation
	now := time.Now()

	val1 := null.Val[time.Time]{}
	val1.Set(now)
	v = valgo.Is(NullTime(val1).BeforeOrEqualTo(now))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := null.Val[time.Time]{}
	val2.Set(now)
	v = valgo.Is(NullTime(val2).BeforeOrEqualTo(now.Add(1 * time.Hour)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullTimeBeforeOrEqualToInvalid(t *testing.T) {
	var v *valgo.Validation
	now := time.Now()

	val := null.Val[time.Time]{}
	val.Set(now.Add(1 * time.Hour))
	v = valgo.Is(NullTime(val).BeforeOrEqualTo(now))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be before or equal to \""+now.String()+"\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[time.Time]{}
	v = valgo.Is(NullTime(nullVal).BeforeOrEqualTo(now))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullTimeBetweenValid(t *testing.T) {
	var v *valgo.Validation
	now := time.Now()

	val := null.Val[time.Time]{}
	val.Set(now)
	v = valgo.Is(NullTime(val).Between(now.Add(-1*time.Hour), now.Add(1*time.Hour)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullTimeBetweenInvalid(t *testing.T) {
	var v *valgo.Validation
	now := time.Now()

	val := null.Val[time.Time]{}
	val.Set(now)
	v = valgo.Is(NullTime(val).Between(now.Add(1*time.Hour), now.Add(2*time.Hour)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \""+now.Add(1*time.Hour).String()+"\" and \""+now.Add(2*time.Hour).String()+"\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[time.Time]{}
	v = valgo.Is(NullTime(nullVal).Between(now.Add(-1*time.Hour), now.Add(1*time.Hour)))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullTimeInSliceValid(t *testing.T) {
	var v *valgo.Validation
	now := time.Now()
	timeSlice := []time.Time{now.Add(-1 * time.Hour), now, now.Add(1 * time.Hour)}

	val := null.Val[time.Time]{}
	val.Set(now)
	v = valgo.Is(NullTime(val).InSlice(timeSlice))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullTimeInSliceInvalid(t *testing.T) {
	var v *valgo.Validation
	now := time.Now()
	timeSlice := []time.Time{now.Add(-1 * time.Hour), now.Add(-30 * time.Minute), now.Add(-15 * time.Minute)}

	val := null.Val[time.Time]{}
	val.Set(now)
	v = valgo.Is(NullTime(val).InSlice(timeSlice))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[time.Time]{}
	v = valgo.Is(NullTime(nullVal).InSlice(timeSlice))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullTimePassingValid(t *testing.T) {
	var v *valgo.Validation

	now := time.Now()
	val := null.Val[time.Time]{}
	val.Set(now)
	v = valgo.Is(NullTime(val).Passing(func(v null.Val[time.Time]) bool {
		val, ok := v.Get()
		return ok && val.Equal(now)
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullTimePassingInvalid(t *testing.T) {
	var v *valgo.Validation

	now := time.Now()
	val := null.Val[time.Time]{}
	val.Set(now)
	v = valgo.Is(NullTime(val).Passing(func(v null.Val[time.Time]) bool {
		val, ok := v.Get()
		return ok && val.Equal(now.Add(1*time.Hour))
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[time.Time]{}
	v = valgo.Is(NullTime(nullVal).Passing(func(v null.Val[time.Time]) bool {
		val, ok := v.Get()
		return ok && val.Equal(now)
	}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullTimeZeroValid(t *testing.T) {
	var v *valgo.Validation

	zeroTime := time.Time{}
	val := null.Val[time.Time]{}
	val.Set(zeroTime)

	v = valgo.Is(NullTime(val).Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullTimeZeroInvalid(t *testing.T) {
	var v *valgo.Validation

	nonZeroTime := time.Now()
	val := null.Val[time.Time]{}
	val.Set(nonZeroTime)

	v = valgo.Is(NullTime(val).Zero())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[time.Time]{}
	v = valgo.Is(NullTime(nullVal).Zero())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullTimeZeroOrNilValid(t *testing.T) {
	var v *valgo.Validation

	zeroTime := time.Time{}
	val1 := null.Val[time.Time]{}
	val1.Set(zeroTime)
	v = valgo.Is(NullTime(val1).ZeroOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	nullVal := null.Val[time.Time]{}
	v = valgo.Is(NullTime(nullVal).ZeroOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullTimeZeroOrNilInvalid(t *testing.T) {
	var v *valgo.Validation

	nonZeroTime := time.Now()
	val := null.Val[time.Time]{}
	val.Set(nonZeroTime)

	v = valgo.Is(NullTime(val).ZeroOrNil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullTimeNilIsValid(t *testing.T) {
	var v *valgo.Validation

	nullVal := null.Val[time.Time]{}
	v = valgo.Is(NullTime(nullVal).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullTimeNilIsInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[time.Time]{}
	val.Set(time.Now())
	v = valgo.Is(NullTime(val).Nil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullTimeOrOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	timeZero := time.Time{}
	timeOne := time.Time{}.Add(time.Second)

	val := null.Val[time.Time]{}
	val.Set(timeOne)

	// Testing Or operation with two valid conditions
	v = valgo.Is(NullTime(val).EqualTo(timeOne).Or().EqualTo(timeOne))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	v = valgo.Is(NullTime(val).EqualTo(timeZero).Or().EqualTo(timeOne))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	v = valgo.Is(NullTime(val).EqualTo(timeOne).Or().EqualTo(timeZero))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	v = valgo.Is(NullTime(val).EqualTo(timeZero).Or().EqualTo(timeZero))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	v = valgo.Is(NullTime(val).EqualTo(timeOne).EqualTo(timeZero))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	v = valgo.Is(NullTime(val).Not().EqualTo(timeZero).Or().EqualTo(timeZero))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	v = valgo.Is(NullTime(val).Not().EqualTo(timeOne).Or().EqualTo(timeOne))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	v = valgo.Is(NullTime(val).EqualTo(timeOne).Or().EqualTo(timeZero).Or().EqualTo(timeZero))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	v = valgo.Is(NullTime(val).EqualTo(timeZero).Or().EqualTo(timeZero).Or().EqualTo(timeOne))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	v = valgo.Is(NullTime(val).EqualTo(timeZero).Or().EqualTo(timeOne).EqualTo(timeOne))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	v = valgo.Is(NullTime(val).EqualTo(timeZero).Or().EqualTo(timeOne).EqualTo(timeZero))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	v = valgo.Is(NullTime(val).EqualTo(timeOne).EqualTo(timeOne).Or().EqualTo(timeZero))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	v = valgo.Is(NullTime(val).EqualTo(timeOne).EqualTo(timeZero).Or().EqualTo(timeOne))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullTimeOrOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	timeZero := time.Time{}
	timeOne := time.Time{}.Add(time.Second)

	val := null.Val[time.Time]{}
	val.Set(timeOne)

	// Testing Or operation with two valid conditions
	v = valgo.Check(NullTime(val).EqualTo(timeOne).Or().EqualTo(timeOne))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	v = valgo.Check(NullTime(val).EqualTo(timeZero).Or().EqualTo(timeOne))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	v = valgo.Check(NullTime(val).EqualTo(timeOne).Or().EqualTo(timeZero))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	v = valgo.Check(NullTime(val).EqualTo(timeZero).Or().EqualTo(timeZero))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	v = valgo.Check(NullTime(val).EqualTo(timeOne).EqualTo(timeZero))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	v = valgo.Check(NullTime(val).Not().EqualTo(timeZero).Or().EqualTo(timeZero))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	v = valgo.Check(NullTime(val).Not().EqualTo(timeOne).Or().EqualTo(timeOne))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	v = valgo.Check(NullTime(val).EqualTo(timeOne).Or().EqualTo(timeZero).Or().EqualTo(timeZero))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	v = valgo.Check(NullTime(val).EqualTo(timeZero).Or().EqualTo(timeZero).Or().EqualTo(timeOne))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	v = valgo.Check(NullTime(val).EqualTo(timeZero).Or().EqualTo(timeOne).EqualTo(timeOne))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	v = valgo.Check(NullTime(val).EqualTo(timeZero).Or().EqualTo(timeOne).EqualTo(timeZero))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	v = valgo.Check(NullTime(val).EqualTo(timeOne).EqualTo(timeOne).Or().EqualTo(timeZero))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	v = valgo.Check(NullTime(val).EqualTo(timeOne).EqualTo(timeZero).Or().EqualTo(timeOne))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullTimeOrElseOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	now := time.Now()
	val := null.Val[time.Time]{}
	val.Set(now)

	// Testing OrElse operation with left valid (short-circuits, right not evaluated)
	v = valgo.Is(NullTime(val).EqualTo(now).OrElse().EqualTo(now.Add(1 * time.Hour)))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with left invalid (right is evaluated and passes)
	v = valgo.Is(NullTime(val).EqualTo(now.Add(1 * time.Hour)).OrElse().EqualTo(now))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with both invalid
	v = valgo.Is(NullTime(val).EqualTo(now.Add(1 * time.Hour)).OrElse().EqualTo(now.Add(2 * time.Hour)))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing OrElse with Nil (left succeeds, short-circuits)
	nullVal := null.Val[time.Time]{}
	v = valgo.Is(NullTime(nullVal).Nil().OrElse().EqualTo(now))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse with Nil (left fails, right is evaluated)
	val2 := null.Val[time.Time]{}
	val2.Set(now)
	v = valgo.Is(NullTime(val2).Nil().OrElse().EqualTo(now))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C == A OR (B AND C)
	v = valgo.Is(NullTime(val).EqualTo(now).OrElse().EqualTo(now).EqualTo(now))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C evaluated)
	v = valgo.Is(NullTime(val).EqualTo(now.Add(1 * time.Hour)).OrElse().EqualTo(now).EqualTo(now))
	assert.True(t, v.Valid())
	assert.Equal(t, false || (_true && true), v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C fails)
	v = valgo.Is(NullTime(val).EqualTo(now.Add(1 * time.Hour)).OrElse().EqualTo(now).EqualTo(now.Add(1 * time.Hour)))
	assert.False(t, v.Valid())
	assert.Equal(t, false || (true && false), v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullTimeOrElseOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	now := time.Now()
	val := null.Val[time.Time]{}
	val.Set(now)

	// Testing OrElse operation with left valid (short-circuits, right not evaluated)
	v = valgo.Check(NullTime(val).EqualTo(now).OrElse().EqualTo(now.Add(1 * time.Hour)))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with left invalid (right is evaluated and passes)
	v = valgo.Check(NullTime(val).EqualTo(now.Add(1 * time.Hour)).OrElse().EqualTo(now))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with both invalid
	v = valgo.Check(NullTime(val).EqualTo(now.Add(1 * time.Hour)).OrElse().EqualTo(now.Add(2 * time.Hour)))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing OrElse with Nil (left succeeds, short-circuits)
	nullVal := null.Val[time.Time]{}
	v = valgo.Check(NullTime(nullVal).Nil().OrElse().EqualTo(now))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse with Nil (left fails, right is evaluated)
	val2 := null.Val[time.Time]{}
	val2.Set(now)
	v = valgo.Check(NullTime(val2).Nil().OrElse().EqualTo(now))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C == A OR (B AND C)
	v = valgo.Check(NullTime(val).EqualTo(now).OrElse().EqualTo(now).EqualTo(now))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C evaluated)
	v = valgo.Check(NullTime(val).EqualTo(now.Add(1 * time.Hour)).OrElse().EqualTo(now).EqualTo(now))
	assert.True(t, v.Valid())
	assert.Equal(t, false || (_true && true), v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C fails)
	v = valgo.Check(NullTime(val).EqualTo(now.Add(1 * time.Hour)).OrElse().EqualTo(now).EqualTo(now.Add(1 * time.Hour)))
	assert.False(t, v.Valid())
	assert.Equal(t, false || (true && false), v.Valid())
	assert.NotEmpty(t, v.Errors())
}
