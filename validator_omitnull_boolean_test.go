package valgopt

import (
	"testing"

	"github.com/aarondl/opt/omitnull"
	"github.com/cohesivestack/valgo"
	"github.com/stretchr/testify/assert"
)

func TestValidatorOmitNullBooleanConstructor(t *testing.T) {
	val := omitnull.Val[bool]{}
	val.Set(true)
	v := valgo.Is(OmitNullBoolean(val).Not().False())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullBooleanNot(t *testing.T) {
	val := omitnull.Val[bool]{}
	val.Set(true)
	v := valgo.Is(OmitNullBoolean(val).Not().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullBooleanEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[bool]{}
	val1.Set(true)
	v = valgo.Is(OmitNullBoolean(val1).EqualTo(true))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omitnull.Val[bool]{}
	val2.Set(false)
	v = valgo.Is(OmitNullBoolean(val2).EqualTo(false))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyBool bool
	myVal := omitnull.Val[MyBool]{}
	myVal.Set(MyBool(true))
	v = valgo.Is(OmitNullBoolean(myVal).EqualTo(MyBool(true)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullBooleanEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[bool]{}
	val.Set(true)
	v = valgo.Is(OmitNullBoolean(val).EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be equal to \"false\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[bool]{}
	nullVal.Null()
	v = valgo.Is(OmitNullBoolean(nullVal).EqualTo(true))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[bool]{}
	v = valgo.Is(OmitNullBoolean(unsetVal).EqualTo(true))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyBool bool
	myVal := omitnull.Val[MyBool]{}
	myVal.Set(MyBool(true))
	v = valgo.Is(OmitNullBoolean(myVal).EqualTo(MyBool(false)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be equal to \"false\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullBooleanTrueValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[bool]{}
	val.Set(true)
	v = valgo.Is(OmitNullBoolean(val).True())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyBool bool
	myVal := omitnull.Val[MyBool]{}
	myVal.Set(MyBool(true))
	v = valgo.Is(OmitNullBoolean(myVal).True())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullBooleanTrueInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[bool]{}
	val.Set(false)
	v = valgo.Is(OmitNullBoolean(val).True())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be true",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[bool]{}
	nullVal.Null()
	v = valgo.Is(OmitNullBoolean(nullVal).True())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[bool]{}
	v = valgo.Is(OmitNullBoolean(unsetVal).True())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyBool bool
	myVal := omitnull.Val[MyBool]{}
	myVal.Set(MyBool(false))
	v = valgo.Is(OmitNullBoolean(myVal).True())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be true",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullBooleanFalseValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[bool]{}
	val.Set(false)
	v = valgo.Is(OmitNullBoolean(val).False())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyBool bool
	myVal := omitnull.Val[MyBool]{}
	myVal.Set(MyBool(false))
	v = valgo.Is(OmitNullBoolean(myVal).False())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullBooleanFalseInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[bool]{}
	val.Set(true)
	v = valgo.Is(OmitNullBoolean(val).False())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be false",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[bool]{}
	nullVal.Null()
	v = valgo.Is(OmitNullBoolean(nullVal).False())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[bool]{}
	v = valgo.Is(OmitNullBoolean(unsetVal).False())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyBool bool
	myVal := omitnull.Val[MyBool]{}
	myVal.Set(MyBool(true))
	v = valgo.Is(OmitNullBoolean(myVal).False())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be false",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullBooleanPassingValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[bool]{}
	val.Set(true)
	v = valgo.Is(OmitNullBoolean(val).Passing(func(val bool) bool {
		return val == true
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyBool bool
	myVal := omitnull.Val[MyBool]{}
	myVal.Set(MyBool(true))
	v = valgo.Is(OmitNullBoolean(myVal).Passing(func(val MyBool) bool {
		return val == true
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullBooleanPassingInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[bool]{}
	val.Set(false)
	v = valgo.Is(OmitNullBoolean(val).Passing(func(val bool) bool {
		return val == true
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[bool]{}
	nullVal.Null()
	v = valgo.Is(OmitNullBoolean(nullVal).Passing(func(val bool) bool {
		return val == true
	}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[bool]{}
	v = valgo.Is(OmitNullBoolean(unsetVal).Passing(func(val bool) bool {
		return val == true
	}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyBool bool
	myVal := omitnull.Val[MyBool]{}
	myVal.Set(MyBool(false))
	v = valgo.Is(OmitNullBoolean(myVal).Passing(func(val MyBool) bool {
		return val == true
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullBooleanInSliceValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[bool]{}
	val.Set(false)
	v = valgo.Is(OmitNullBoolean(val).InSlice([]bool{true, false, true}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyBool bool
	myVal := omitnull.Val[MyBool]{}
	myVal.Set(MyBool(false))
	v = valgo.Is(OmitNullBoolean(myVal).InSlice([]MyBool{true, false, true}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullBooleanInSliceInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[bool]{}
	val.Set(true)
	v = valgo.Is(OmitNullBoolean(val).InSlice([]bool{false, false, false}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[bool]{}
	nullVal.Null()
	v = valgo.Is(OmitNullBoolean(nullVal).InSlice([]bool{false, false, false}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[bool]{}
	v = valgo.Is(OmitNullBoolean(unsetVal).InSlice([]bool{false, false, false}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyBool bool
	myVal := omitnull.Val[MyBool]{}
	myVal.Set(MyBool(true))
	v = valgo.Is(OmitNullBoolean(myVal).InSlice([]MyBool{false, false, false}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullBooleanSetValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[bool]{}
	val1.Set(true)
	v = valgo.Is(OmitNullBoolean(val1).Set())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omitnull.Val[bool]{}
	val2.Set(false)
	v = valgo.Is(OmitNullBoolean(val2).Set())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	nullVal := omitnull.Val[bool]{}
	nullVal.Null()
	v = valgo.Is(OmitNullBoolean(nullVal).Set())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullBooleanSetInvalid(t *testing.T) {
	var v *valgo.Validation

	unsetVal := omitnull.Val[bool]{}
	v = valgo.Is(OmitNullBoolean(unsetVal).Set())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNullBooleanFalseOrUnsetValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[bool]{}
	val1.Set(false)
	v = valgo.Is(OmitNullBoolean(val1).FalseOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	unsetVal := omitnull.Val[bool]{}
	v = valgo.Is(OmitNullBoolean(unsetVal).FalseOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyBool bool
	myVal := omitnull.Val[MyBool]{}
	myVal.Set(MyBool(false))
	v = valgo.Is(OmitNullBoolean(myVal).FalseOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullBooleanFalseOrUnsetInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[bool]{}
	val.Set(true)
	v = valgo.Is(OmitNullBoolean(val).FalseOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be false",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[bool]{}
	nullVal.Null()
	v = valgo.Is(OmitNullBoolean(nullVal).FalseOrUnset())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyBool bool
	myVal := omitnull.Val[MyBool]{}
	myVal.Set(MyBool(true))
	v = valgo.Is(OmitNullBoolean(myVal).FalseOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be false",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullBooleanFalseOrNilOrUnsetValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[bool]{}
	val1.Set(false)
	v = valgo.Is(OmitNullBoolean(val1).FalseOrNilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	nullVal := omitnull.Val[bool]{}
	nullVal.Null()
	v = valgo.Is(OmitNullBoolean(nullVal).FalseOrNilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	unsetVal := omitnull.Val[bool]{}
	v = valgo.Is(OmitNullBoolean(unsetVal).FalseOrNilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyBool bool
	myVal := omitnull.Val[MyBool]{}
	myVal.Set(MyBool(false))
	v = valgo.Is(OmitNullBoolean(myVal).FalseOrNilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullBooleanFalseOrNilOrUnsetInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[bool]{}
	val.Set(true)
	v = valgo.Is(OmitNullBoolean(val).FalseOrNilOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be false",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyBool bool
	myVal := omitnull.Val[MyBool]{}
	myVal.Set(MyBool(true))
	v = valgo.Is(OmitNullBoolean(myVal).FalseOrNilOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be false",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullBooleanFalseOrNilValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[bool]{}
	val1.Set(false)
	v = valgo.Is(OmitNullBoolean(val1).FalseOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	nullVal := omitnull.Val[bool]{}
	nullVal.Null()
	v = valgo.Is(OmitNullBoolean(nullVal).FalseOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyBool bool
	myVal := omitnull.Val[MyBool]{}
	myVal.Set(MyBool(false))
	v = valgo.Is(OmitNullBoolean(myVal).FalseOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullBooleanFalseOrNilInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[bool]{}
	val.Set(true)
	v = valgo.Is(OmitNullBoolean(val).FalseOrNil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be false",
		v.Errors()["value_0"].Messages()[0])

	unsetVal := omitnull.Val[bool]{}
	v = valgo.Is(OmitNullBoolean(unsetVal).FalseOrNil())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyBool bool
	myVal := omitnull.Val[MyBool]{}
	myVal.Set(MyBool(true))
	v = valgo.Is(OmitNullBoolean(myVal).FalseOrNil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be false",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullBooleanNilIsValid(t *testing.T) {
	var v *valgo.Validation

	nullVal := omitnull.Val[bool]{}
	nullVal.Null()
	v = valgo.Is(OmitNullBoolean(nullVal).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyBool bool
	nullMyVal := omitnull.Val[MyBool]{}
	nullMyVal.Null()
	v = valgo.Is(OmitNullBoolean(nullMyVal).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullBooleanNilIsInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[bool]{}
	val.Set(true)
	v = valgo.Is(OmitNullBoolean(val).Nil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])

	unsetVal := omitnull.Val[bool]{}
	v = valgo.Is(OmitNullBoolean(unsetVal).Nil())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyBool bool
	myVal := omitnull.Val[MyBool]{}
	myVal.Set(MyBool(true))
	v = valgo.Is(OmitNullBoolean(myVal).Nil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullBooleanOrOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	val := omitnull.Val[bool]{}
	val.Set(true)

	// Testing Or operation with two valid conditions
	v = valgo.Is(OmitNullBoolean(val).EqualTo(true).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	v = valgo.Is(OmitNullBoolean(val).EqualTo(false).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	v = valgo.Is(OmitNullBoolean(val).EqualTo(true).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	v = valgo.Is(OmitNullBoolean(val).EqualTo(false).Or().EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	v = valgo.Is(OmitNullBoolean(val).EqualTo(true).EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	v = valgo.Is(OmitNullBoolean(val).Not().EqualTo(false).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	v = valgo.Is(OmitNullBoolean(val).Not().EqualTo(true).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	v = valgo.Is(OmitNullBoolean(val).EqualTo(true).Or().EqualTo(false).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	v = valgo.Is(OmitNullBoolean(val).EqualTo(false).Or().EqualTo(false).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	v = valgo.Is(OmitNullBoolean(val).EqualTo(false).Or().EqualTo(true).EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	v = valgo.Is(OmitNullBoolean(val).EqualTo(false).Or().EqualTo(true).EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	v = valgo.Is(OmitNullBoolean(val).EqualTo(true).EqualTo(true).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	v = valgo.Is(OmitNullBoolean(val).EqualTo(true).EqualTo(false).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullBooleanOrOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	val := omitnull.Val[bool]{}
	val.Set(true)

	// Testing Or operation with two valid conditions
	v = valgo.Check(OmitNullBoolean(val).EqualTo(true).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	v = valgo.Check(OmitNullBoolean(val).EqualTo(false).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	v = valgo.Check(OmitNullBoolean(val).EqualTo(true).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	v = valgo.Check(OmitNullBoolean(val).EqualTo(false).Or().EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	v = valgo.Check(OmitNullBoolean(val).EqualTo(true).EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	v = valgo.Check(OmitNullBoolean(val).Not().EqualTo(false).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	v = valgo.Check(OmitNullBoolean(val).Not().EqualTo(true).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	v = valgo.Check(OmitNullBoolean(val).EqualTo(true).Or().EqualTo(false).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	v = valgo.Check(OmitNullBoolean(val).EqualTo(false).Or().EqualTo(false).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	v = valgo.Check(OmitNullBoolean(val).EqualTo(false).Or().EqualTo(true).EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	v = valgo.Check(OmitNullBoolean(val).EqualTo(false).Or().EqualTo(true).EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	v = valgo.Check(OmitNullBoolean(val).EqualTo(true).EqualTo(true).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	v = valgo.Check(OmitNullBoolean(val).EqualTo(true).EqualTo(false).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}
