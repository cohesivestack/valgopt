package valgopt

import (
	"testing"

	"github.com/aarondl/opt/omit"
	"github.com/cohesivestack/valgo"
	"github.com/stretchr/testify/assert"
)

func TestValidatorOmitBooleanConstructor(t *testing.T) {
	val := omit.Val[bool]{}
	val.Set(true)
	v := valgo.Is(OmitBoolean(val).Not().False())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitBooleanNot(t *testing.T) {
	val := omit.Val[bool]{}
	val.Set(true)
	v := valgo.Is(OmitBoolean(val).Not().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitBooleanEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[bool]{}
	val1.Set(true)
	v = valgo.Is(OmitBoolean(val1).EqualTo(true))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omit.Val[bool]{}
	val2.Set(false)
	v = valgo.Is(OmitBoolean(val2).EqualTo(false))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyBool bool
	myVal := omit.Val[MyBool]{}
	myVal.Set(MyBool(true))
	v = valgo.Is(OmitBoolean(myVal).EqualTo(MyBool(true)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitBooleanEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[bool]{}
	val.Set(true)
	v = valgo.Is(OmitBoolean(val).EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be equal to \"false\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyBool bool
	myVal := omit.Val[MyBool]{}
	myVal.Set(MyBool(true))
	v = valgo.Is(OmitBoolean(myVal).EqualTo(MyBool(false)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be equal to \"false\"",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[bool]{}
	v = valgo.Is(OmitBoolean(unsetVal).EqualTo(true))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitBooleanTrueValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[bool]{}
	val.Set(true)
	v = valgo.Is(OmitBoolean(val).True())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyBool bool
	myVal := omit.Val[MyBool]{}
	myVal.Set(MyBool(true))
	v = valgo.Is(OmitBoolean(myVal).True())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitBooleanTrueInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[bool]{}
	val.Set(false)
	v = valgo.Is(OmitBoolean(val).True())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be true",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyBool bool
	myVal := omit.Val[MyBool]{}
	myVal.Set(MyBool(false))
	v = valgo.Is(OmitBoolean(myVal).True())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be true",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[bool]{}
	v = valgo.Is(OmitBoolean(unsetVal).True())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitBooleanFalseValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[bool]{}
	val.Set(false)
	v = valgo.Is(OmitBoolean(val).False())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyBool bool
	myVal := omit.Val[MyBool]{}
	myVal.Set(MyBool(false))
	v = valgo.Is(OmitBoolean(myVal).False())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitBooleanFalseInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[bool]{}
	val.Set(true)
	v = valgo.Is(OmitBoolean(val).False())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be false",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyBool bool
	myVal := omit.Val[MyBool]{}
	myVal.Set(MyBool(true))
	v = valgo.Is(OmitBoolean(myVal).False())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be false",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[bool]{}
	v = valgo.Is(OmitBoolean(unsetVal).False())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitBooleanPassingValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[bool]{}
	val.Set(true)
	v = valgo.Is(OmitBoolean(val).Passing(func(v omit.Val[bool]) bool {
		val, ok := v.Get()
		return ok && val == true
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyBool bool
	myVal := omit.Val[MyBool]{}
	myVal.Set(MyBool(true))
	v = valgo.Is(OmitBoolean(myVal).Passing(func(v omit.Val[MyBool]) bool {
		val, ok := v.Get()
		return ok && val == true
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitBooleanPassingInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[bool]{}
	val.Set(false)
	v = valgo.Is(OmitBoolean(val).Passing(func(v omit.Val[bool]) bool {
		val, ok := v.Get()
		return ok && val == true
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyBool bool
	myVal := omit.Val[MyBool]{}
	myVal.Set(MyBool(false))
	v = valgo.Is(OmitBoolean(myVal).Passing(func(v omit.Val[MyBool]) bool {
		val, ok := v.Get()
		return ok && val == true
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[bool]{}
	v = valgo.Is(OmitBoolean(unsetVal).Passing(func(v omit.Val[bool]) bool {
		val, ok := v.Get()
		return ok && val == true
	}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitBooleanInSliceValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[bool]{}
	val.Set(false)
	v = valgo.Is(OmitBoolean(val).InSlice([]bool{true, false, true}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyBool bool
	myVal := omit.Val[MyBool]{}
	myVal.Set(MyBool(false))
	v = valgo.Is(OmitBoolean(myVal).InSlice([]MyBool{true, false, true}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitBooleanInSliceInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[bool]{}
	val.Set(true)
	v = valgo.Is(OmitBoolean(val).InSlice([]bool{false, false, false}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyBool bool
	myVal := omit.Val[MyBool]{}
	myVal.Set(MyBool(true))
	v = valgo.Is(OmitBoolean(myVal).InSlice([]MyBool{false, false, false}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[bool]{}
	v = valgo.Is(OmitBoolean(unsetVal).InSlice([]bool{true, false, true}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitBooleanSetValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[bool]{}
	val1.Set(true)
	v = valgo.Is(OmitBoolean(val1).Set())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omit.Val[bool]{}
	val2.Set(false)
	v = valgo.Is(OmitBoolean(val2).Set())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitBooleanSetInvalid(t *testing.T) {
	var v *valgo.Validation

	unsetVal := omit.Val[bool]{}
	v = valgo.Is(OmitBoolean(unsetVal).Set())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitBooleanOrOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	val := omit.Val[bool]{}
	val.Set(true)

	// Testing Or operation with two valid conditions
	v = valgo.Is(OmitBoolean(val).EqualTo(true).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	v = valgo.Is(OmitBoolean(val).EqualTo(false).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	v = valgo.Is(OmitBoolean(val).EqualTo(true).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	v = valgo.Is(OmitBoolean(val).EqualTo(false).Or().EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	v = valgo.Is(OmitBoolean(val).EqualTo(true).EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	v = valgo.Is(OmitBoolean(val).Not().EqualTo(false).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	v = valgo.Is(OmitBoolean(val).Not().EqualTo(true).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	v = valgo.Is(OmitBoolean(val).EqualTo(true).Or().EqualTo(false).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	v = valgo.Is(OmitBoolean(val).EqualTo(false).Or().EqualTo(false).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	v = valgo.Is(OmitBoolean(val).EqualTo(false).Or().EqualTo(true).EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	v = valgo.Is(OmitBoolean(val).EqualTo(false).Or().EqualTo(true).EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	v = valgo.Is(OmitBoolean(val).EqualTo(true).EqualTo(true).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	v = valgo.Is(OmitBoolean(val).EqualTo(true).EqualTo(false).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitBooleanOrOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	val := omit.Val[bool]{}
	val.Set(true)

	// Testing Or operation with two valid conditions
	v = valgo.Check(OmitBoolean(val).EqualTo(true).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	v = valgo.Check(OmitBoolean(val).EqualTo(false).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	v = valgo.Check(OmitBoolean(val).EqualTo(true).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	v = valgo.Check(OmitBoolean(val).EqualTo(false).Or().EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	v = valgo.Check(OmitBoolean(val).EqualTo(true).EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	v = valgo.Check(OmitBoolean(val).Not().EqualTo(false).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	v = valgo.Check(OmitBoolean(val).Not().EqualTo(true).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	v = valgo.Check(OmitBoolean(val).EqualTo(true).Or().EqualTo(false).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	v = valgo.Check(OmitBoolean(val).EqualTo(false).Or().EqualTo(false).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	v = valgo.Check(OmitBoolean(val).EqualTo(false).Or().EqualTo(true).EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	v = valgo.Check(OmitBoolean(val).EqualTo(false).Or().EqualTo(true).EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	v = valgo.Check(OmitBoolean(val).EqualTo(true).EqualTo(true).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	v = valgo.Check(OmitBoolean(val).EqualTo(true).EqualTo(false).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitBooleanOrElseOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	val := omit.Val[bool]{}
	val.Set(true)

	// Testing OrElse operation with left valid (short-circuits, right not evaluated)
	v = valgo.Is(OmitBoolean(val).EqualTo(true).OrElse().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with left invalid (right is evaluated and passes)
	v = valgo.Is(OmitBoolean(val).EqualTo(false).OrElse().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with both invalid
	v = valgo.Is(OmitBoolean(val).EqualTo(false).OrElse().EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing OrElse with Unset (left succeeds, short-circuits)
	unsetVal := omit.Val[bool]{}
	v = valgo.Is(OmitBoolean(unsetVal).Not().Set().OrElse().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse with Unset (left fails, right is evaluated)
	val2 := omit.Val[bool]{}
	val2.Set(true)
	v = valgo.Is(OmitBoolean(val2).Not().Set().OrElse().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C == A OR (B AND C)
	v = valgo.Is(OmitBoolean(val).EqualTo(true).OrElse().EqualTo(true).EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C evaluated)
	v = valgo.Is(OmitBoolean(val).EqualTo(false).OrElse().EqualTo(true).EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, false || (_true && true), v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C fails)
	v = valgo.Is(OmitBoolean(val).EqualTo(false).OrElse().EqualTo(true).EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, false || (true && false), v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitBooleanOrElseOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	val := omit.Val[bool]{}
	val.Set(true)

	// Testing OrElse operation with left valid (short-circuits, right not evaluated)
	v = valgo.Check(OmitBoolean(val).EqualTo(true).OrElse().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with left invalid (right is evaluated and passes)
	v = valgo.Check(OmitBoolean(val).EqualTo(false).OrElse().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with both invalid
	v = valgo.Check(OmitBoolean(val).EqualTo(false).OrElse().EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing OrElse with Unset (left succeeds, short-circuits)
	unsetVal := omit.Val[bool]{}
	v = valgo.Check(OmitBoolean(unsetVal).Not().Set().OrElse().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse with Unset (left fails, right is evaluated)
	val2 := omit.Val[bool]{}
	val2.Set(true)
	v = valgo.Check(OmitBoolean(val2).Not().Set().OrElse().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C == A OR (B AND C)
	v = valgo.Check(OmitBoolean(val).EqualTo(true).OrElse().EqualTo(true).EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C evaluated)
	v = valgo.Check(OmitBoolean(val).EqualTo(false).OrElse().EqualTo(true).EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, false || (_true && true), v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C fails)
	v = valgo.Check(OmitBoolean(val).EqualTo(false).OrElse().EqualTo(true).EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, false || (true && false), v.Valid())
	assert.NotEmpty(t, v.Errors())
}
