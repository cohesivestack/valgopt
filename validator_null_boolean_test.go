package valgopt

import (
	"testing"

	"github.com/aarondl/opt/null"
	"github.com/cohesivestack/valgo"
	"github.com/stretchr/testify/assert"
)

func TestValidatorNullBooleanConstructor(t *testing.T) {
	val := null.Val[bool]{}
	val.Set(true)
	v := valgo.Is(NullBoolean(val).Not().False())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullBooleanNot(t *testing.T) {
	val := null.Val[bool]{}
	val.Set(true)
	v := valgo.Is(NullBoolean(val).Not().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullBooleanEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[bool]{}
	val1.Set(true)
	v = valgo.Is(NullBoolean(val1).EqualTo(true))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := null.Val[bool]{}
	val2.Set(false)
	v = valgo.Is(NullBoolean(val2).EqualTo(false))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyBool bool
	myVal := null.Val[MyBool]{}
	myVal.Set(MyBool(true))
	v = valgo.Is(NullBoolean(myVal).EqualTo(MyBool(true)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullBooleanEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[bool]{}
	val.Set(true)
	v = valgo.Is(NullBoolean(val).EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be equal to \"false\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[bool]{}
	v = valgo.Is(NullBoolean(nullVal).EqualTo(true))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyBool bool
	myVal := null.Val[MyBool]{}
	myVal.Set(MyBool(true))
	v = valgo.Is(NullBoolean(myVal).EqualTo(MyBool(false)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be equal to \"false\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullBooleanTrueValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[bool]{}
	val.Set(true)
	v = valgo.Is(NullBoolean(val).True())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyBool bool
	myVal := null.Val[MyBool]{}
	myVal.Set(MyBool(true))
	v = valgo.Is(NullBoolean(myVal).True())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullBooleanTrueInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[bool]{}
	val.Set(false)
	v = valgo.Is(NullBoolean(val).True())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be true",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[bool]{}
	v = valgo.Is(NullBoolean(nullVal).True())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyBool bool
	myVal := null.Val[MyBool]{}
	myVal.Set(MyBool(false))
	v = valgo.Is(NullBoolean(myVal).True())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be true",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullBooleanFalseValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[bool]{}
	val.Set(false)
	v = valgo.Is(NullBoolean(val).False())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyBool bool
	myVal := null.Val[MyBool]{}
	myVal.Set(MyBool(false))
	v = valgo.Is(NullBoolean(myVal).False())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullBooleanFalseInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[bool]{}
	val.Set(true)
	v = valgo.Is(NullBoolean(val).False())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be false",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[bool]{}
	v = valgo.Is(NullBoolean(nullVal).False())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyBool bool
	myVal := null.Val[MyBool]{}
	myVal.Set(MyBool(true))
	v = valgo.Is(NullBoolean(myVal).False())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be false",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullBooleanPassingValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[bool]{}
	val.Set(true)
	v = valgo.Is(NullBoolean(val).Passing(func(v null.Val[bool]) bool {
		val, ok := v.Get()
		return ok && val == true
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyBool bool
	myVal := null.Val[MyBool]{}
	myVal.Set(MyBool(true))
	v = valgo.Is(NullBoolean(myVal).Passing(func(v null.Val[MyBool]) bool {
		val, ok := v.Get()
		return ok && val == true
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullBooleanPassingInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[bool]{}
	val.Set(false)
	v = valgo.Is(NullBoolean(val).Passing(func(v null.Val[bool]) bool {
		val, ok := v.Get()
		return ok && val == true
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyBool bool
	myVal := null.Val[MyBool]{}
	myVal.Set(MyBool(false))
	v = valgo.Is(NullBoolean(myVal).Passing(func(v null.Val[MyBool]) bool {
		val, ok := v.Get()
		return ok && val == true
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Test null value
	nullVal := null.Val[bool]{}
	v = valgo.Is(NullBoolean(nullVal).Passing(func(v null.Val[bool]) bool {
		val, ok := v.Get()
		return ok && val == true
	}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullBooleanInSliceValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[bool]{}
	val.Set(false)
	v = valgo.Is(NullBoolean(val).InSlice([]bool{true, false, true}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyBool bool
	myVal := null.Val[MyBool]{}
	myVal.Set(MyBool(false))
	v = valgo.Is(NullBoolean(myVal).InSlice([]MyBool{true, false, true}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullBooleanInSliceInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[bool]{}
	val.Set(true)
	v = valgo.Is(NullBoolean(val).InSlice([]bool{false, false, false}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[bool]{}
	v = valgo.Is(NullBoolean(nullVal).InSlice([]bool{false, false, false}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyBool bool
	myVal := null.Val[MyBool]{}
	myVal.Set(MyBool(true))
	v = valgo.Is(NullBoolean(myVal).InSlice([]MyBool{false, false, false}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullBooleanFalseOrNilValid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[bool]{}
	val1.Set(false)
	v = valgo.Is(NullBoolean(val1).FalseOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	nullVal := null.Val[bool]{}
	v = valgo.Is(NullBoolean(nullVal).FalseOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyBool bool
	myVal := null.Val[MyBool]{}
	myVal.Set(MyBool(false))
	v = valgo.Is(NullBoolean(myVal).FalseOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullBooleanFalseOrNilInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[bool]{}
	val.Set(true)
	v = valgo.Is(NullBoolean(val).FalseOrNil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be false",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyBool bool
	myVal := null.Val[MyBool]{}
	myVal.Set(MyBool(true))
	v = valgo.Is(NullBoolean(myVal).FalseOrNil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be false",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullBooleanNilIsValid(t *testing.T) {
	var v *valgo.Validation

	nullVal := null.Val[bool]{}
	v = valgo.Is(NullBoolean(nullVal).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyBool bool
	nullMyVal := null.Val[MyBool]{}
	v = valgo.Is(NullBoolean(nullMyVal).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullBooleanNilIsInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[bool]{}
	val.Set(true)
	v = valgo.Is(NullBoolean(val).Nil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyBool bool
	myVal := null.Val[MyBool]{}
	myVal.Set(MyBool(true))
	v = valgo.Is(NullBoolean(myVal).Nil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullBooleanOrOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	val := null.Val[bool]{}
	val.Set(true)

	// Testing Or operation with two valid conditions
	v = valgo.Is(NullBoolean(val).EqualTo(true).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	v = valgo.Is(NullBoolean(val).EqualTo(false).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	v = valgo.Is(NullBoolean(val).EqualTo(true).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	v = valgo.Is(NullBoolean(val).EqualTo(false).Or().EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	v = valgo.Is(NullBoolean(val).EqualTo(true).EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	v = valgo.Is(NullBoolean(val).Not().EqualTo(false).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	v = valgo.Is(NullBoolean(val).Not().EqualTo(true).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	v = valgo.Is(NullBoolean(val).EqualTo(true).Or().EqualTo(false).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	v = valgo.Is(NullBoolean(val).EqualTo(false).Or().EqualTo(false).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	v = valgo.Is(NullBoolean(val).EqualTo(false).Or().EqualTo(true).EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	v = valgo.Is(NullBoolean(val).EqualTo(false).Or().EqualTo(true).EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	v = valgo.Is(NullBoolean(val).EqualTo(true).EqualTo(true).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	v = valgo.Is(NullBoolean(val).EqualTo(true).EqualTo(false).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullBooleanOrOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	val := null.Val[bool]{}
	val.Set(true)

	// Testing Or operation with two valid conditions
	v = valgo.Check(NullBoolean(val).EqualTo(true).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	v = valgo.Check(NullBoolean(val).EqualTo(false).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	v = valgo.Check(NullBoolean(val).EqualTo(true).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	v = valgo.Check(NullBoolean(val).EqualTo(false).Or().EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	v = valgo.Check(NullBoolean(val).EqualTo(true).EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	v = valgo.Check(NullBoolean(val).Not().EqualTo(false).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	v = valgo.Check(NullBoolean(val).Not().EqualTo(true).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	v = valgo.Check(NullBoolean(val).EqualTo(true).Or().EqualTo(false).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	v = valgo.Check(NullBoolean(val).EqualTo(false).Or().EqualTo(false).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	v = valgo.Check(NullBoolean(val).EqualTo(false).Or().EqualTo(true).EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	v = valgo.Check(NullBoolean(val).EqualTo(false).Or().EqualTo(true).EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	v = valgo.Check(NullBoolean(val).EqualTo(true).EqualTo(true).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	v = valgo.Check(NullBoolean(val).EqualTo(true).EqualTo(false).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullBooleanOrElseOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	val := null.Val[bool]{}
	val.Set(true)

	// Testing OrElse operation with left valid (short-circuits, right not evaluated)
	v = valgo.Is(NullBoolean(val).EqualTo(true).OrElse().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with left invalid (right is evaluated and passes)
	v = valgo.Is(NullBoolean(val).EqualTo(false).OrElse().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with both invalid
	v = valgo.Is(NullBoolean(val).EqualTo(false).OrElse().EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing OrElse with Nil (left succeeds, short-circuits)
	nullVal := null.Val[bool]{}
	v = valgo.Is(NullBoolean(nullVal).Nil().OrElse().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse with Nil (left fails, right is evaluated)
	val2 := null.Val[bool]{}
	val2.Set(true)
	v = valgo.Is(NullBoolean(val2).Nil().OrElse().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C == A OR (B AND C)
	v = valgo.Is(NullBoolean(val).EqualTo(true).OrElse().EqualTo(true).EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C evaluated)
	v = valgo.Is(NullBoolean(val).EqualTo(false).OrElse().EqualTo(true).EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, false || (_true && true), v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C fails)
	v = valgo.Is(NullBoolean(val).EqualTo(false).OrElse().EqualTo(true).EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, false || (true && false), v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullBooleanOrElseOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	val := null.Val[bool]{}
	val.Set(true)

	// Testing OrElse operation with left valid (short-circuits, right not evaluated)
	v = valgo.Check(NullBoolean(val).EqualTo(true).OrElse().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with left invalid (right is evaluated and passes)
	v = valgo.Check(NullBoolean(val).EqualTo(false).OrElse().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with both invalid
	v = valgo.Check(NullBoolean(val).EqualTo(false).OrElse().EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing OrElse with Nil (left succeeds, short-circuits)
	nullVal := null.Val[bool]{}
	v = valgo.Check(NullBoolean(nullVal).Nil().OrElse().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse with Nil (left fails, right is evaluated)
	val2 := null.Val[bool]{}
	val2.Set(true)
	v = valgo.Check(NullBoolean(val2).Nil().OrElse().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C == A OR (B AND C)
	v = valgo.Check(NullBoolean(val).EqualTo(true).OrElse().EqualTo(true).EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C evaluated)
	v = valgo.Check(NullBoolean(val).EqualTo(false).OrElse().EqualTo(true).EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, false || (_true && true), v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C fails)
	v = valgo.Check(NullBoolean(val).EqualTo(false).OrElse().EqualTo(true).EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, false || (true && false), v.Valid())
	assert.NotEmpty(t, v.Errors())
}
