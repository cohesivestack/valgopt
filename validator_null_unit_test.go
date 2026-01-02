package valgopt

import (
	"testing"

	"github.com/aarondl/opt/null"
	"github.com/cohesivestack/valgo"
	"github.com/stretchr/testify/assert"
)

func TestValidatorNullUintConstructor(t *testing.T) {
	val1 := null.Val[uint]{}
	val1.Set(1)
	v := valgo.Is(NullUint(val1).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := null.Val[uint8]{}
	val2.Set(uint8(1))
	v = valgo.Is(NullUint8(val2).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val3 := null.Val[uint16]{}
	val3.Set(uint16(1))
	v = valgo.Is(NullUint16(val3).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val4 := null.Val[uint32]{}
	val4.Set(uint32(1))
	v = valgo.Is(NullUint32(val4).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val5 := null.Val[uint64]{}
	val5.Set(uint64(1))
	v = valgo.Is(NullUint64(val5).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val6 := null.Val[byte]{}
	val6.Set(byte(1))
	v = valgo.Is(NullByte(val6).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullUintNot(t *testing.T) {
	val := null.Val[uint]{}
	val.Set(2)
	v := valgo.Is(NullUint(val).Not().EqualTo(3))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullUintEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[uint]{}
	val.Set(2)
	v = valgo.Is(NullUint(val).EqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := null.Val[MyUint]{}
	myVal.Set(MyUint(2))
	v = valgo.Is(NullUint(myVal).EqualTo(MyUint(2)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullUintEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[uint]{}
	val.Set(2)
	v = valgo.Is(NullUint(val).EqualTo(3))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
	assert.Equal(t,
		"Value 0 must be equal to \"3\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[uint]{}
	v = valgo.Is(NullUint(nullVal).EqualTo(3))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := null.Val[MyUint]{}
	myVal.Set(MyUint(2))
	v = valgo.Is(NullUint(myVal).EqualTo(MyUint(3)))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
	assert.Equal(t,
		"Value 0 must be equal to \"3\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullUintGreaterThanValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[uint]{}
	val.Set(3)
	v = valgo.Is(NullUint(val).GreaterThan(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := null.Val[MyUint]{}
	myVal.Set(MyUint(3))
	v = valgo.Is(NullUint(myVal).GreaterThan(MyUint(2)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullUintGreaterThanInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[uint]{}
	val1.Set(2)
	v = valgo.Is(NullUint(val1).GreaterThan(2))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := null.Val[uint]{}
	val2.Set(2)
	v = valgo.Is(NullUint(val2).GreaterThan(3))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"3\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[uint]{}
	v = valgo.Is(NullUint(nullVal).GreaterThan(3))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := null.Val[MyUint]{}
	myVal.Set(MyUint(2))
	v = valgo.Is(NullUint(myVal).GreaterThan(MyUint(2)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"2\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullUintGreaterOrEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[uint]{}
	val1.Set(2)
	v = valgo.Is(NullUint(val1).GreaterOrEqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := null.Val[uint]{}
	val2.Set(3)
	v = valgo.Is(NullUint(val2).GreaterOrEqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := null.Val[MyUint]{}
	myVal.Set(MyUint(2))
	v = valgo.Is(NullUint(myVal).GreaterOrEqualTo(MyUint(2)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullUintGreaterOrEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[uint]{}
	val.Set(2)
	v = valgo.Is(NullUint(val).GreaterOrEqualTo(3))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than or equal to \"3\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[uint]{}
	v = valgo.Is(NullUint(nullVal).GreaterOrEqualTo(3))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := null.Val[MyUint]{}
	myVal.Set(MyUint(2))
	v = valgo.Is(NullUint(myVal).GreaterOrEqualTo(MyUint(3)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than or equal to \"3\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullUintLessThanValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[uint]{}
	val.Set(2)
	v = valgo.Is(NullUint(val).LessThan(3))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := null.Val[MyUint]{}
	myVal.Set(MyUint(2))
	v = valgo.Is(NullUint(myVal).LessThan(MyUint(3)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullUintLessThanInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[uint]{}
	val1.Set(2)
	v = valgo.Is(NullUint(val1).LessThan(2))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := null.Val[uint]{}
	val2.Set(3)
	v = valgo.Is(NullUint(val2).LessThan(2))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[uint]{}
	v = valgo.Is(NullUint(nullVal).LessThan(2))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := null.Val[MyUint]{}
	myVal.Set(MyUint(2))
	v = valgo.Is(NullUint(myVal).LessThan(MyUint(2)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"2\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullUintLessOrEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[uint]{}
	val1.Set(2)
	v = valgo.Is(NullUint(val1).LessOrEqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := null.Val[uint]{}
	val2.Set(1)
	v = valgo.Is(NullUint(val2).LessOrEqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := null.Val[MyUint]{}
	myVal.Set(MyUint(2))
	v = valgo.Is(NullUint(myVal).LessOrEqualTo(MyUint(2)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullUintLessOrEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[uint]{}
	val.Set(3)
	v = valgo.Is(NullUint(val).LessOrEqualTo(2))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than or equal to \"2\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[uint]{}
	v = valgo.Is(NullUint(nullVal).LessOrEqualTo(2))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := null.Val[MyUint]{}
	myVal.Set(MyUint(3))
	v = valgo.Is(NullUint(myVal).LessOrEqualTo(MyUint(2)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than or equal to \"2\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullUintBetweenValid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[uint]{}
	val1.Set(2)
	v = valgo.Is(NullUint(val1).Between(2, 6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := null.Val[uint]{}
	val2.Set(4)
	v = valgo.Is(NullUint(val2).Between(2, 6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val3 := null.Val[uint]{}
	val3.Set(6)
	v = valgo.Is(NullUint(val3).Between(2, 6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal1 := null.Val[MyUint]{}
	myVal1.Set(MyUint(2))
	myVal2 := MyUint(2)
	myVal3 := MyUint(6)
	v = valgo.Is(NullUint(myVal1).Between(myVal2, myVal3))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullUintBetweenInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[uint]{}
	val1.Set(2)
	v = valgo.Is(NullUint(val1).Between(3, 6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"3\" and \"6\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := null.Val[uint]{}
	val2.Set(7)
	v = valgo.Is(NullUint(val2).Between(3, 6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"3\" and \"6\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[uint]{}
	v = valgo.Is(NullUint(nullVal).Between(3, 6))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal1 := null.Val[MyUint]{}
	myVal1.Set(MyUint(2))
	myVal2 := MyUint(3)
	myVal3 := MyUint(6)
	v = valgo.Is(NullUint(myVal1).Between(myVal2, myVal3))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"3\" and \"6\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullUintZeroValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[uint]{}
	val.Set(0)
	v = valgo.Is(NullUint(val).Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := null.Val[MyUint]{}
	myVal.Set(MyUint(0))
	v = valgo.Is(NullUint(myVal).Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullUintZeroInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[uint]{}
	val.Set(1)
	v = valgo.Is(NullUint(val).Zero())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[uint]{}
	v = valgo.Is(NullUint(nullVal).Zero())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := null.Val[MyUint]{}
	myVal.Set(MyUint(1))
	v = valgo.Is(NullUint(myVal).Zero())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullUintZeroOrNilValid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[uint]{}
	val1.Set(0)
	v = valgo.Is(NullUint(val1).ZeroOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	nullVal := null.Val[uint]{}
	v = valgo.Is(NullUint(nullVal).ZeroOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := null.Val[MyUint]{}
	myVal.Set(MyUint(0))
	v = valgo.Is(NullUint(myVal).ZeroOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullUintZeroOrNilInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[uint]{}
	val.Set(1)
	v = valgo.Is(NullUint(val).ZeroOrNil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyUint uint
	myVal := null.Val[MyUint]{}
	myVal.Set(MyUint(1))
	v = valgo.Is(NullUint(myVal).ZeroOrNil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullUintPositiveValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[uint]{}
	val.Set(1)
	v = valgo.Is(NullUint(val).Positive())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullUintPositiveInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[uint]{}
	val1.Set(0)
	v = valgo.Is(NullUint(val1).Positive())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be positive",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[uint]{}
	v = valgo.Is(NullUint(nullVal).Positive())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullUintPassingValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[uint]{}
	val.Set(2)
	v = valgo.Is(NullUint(val).Passing(func(v null.Val[uint]) bool {
		val, ok := v.Get()
		return ok && val == 2
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := null.Val[MyUint]{}
	myVal.Set(MyUint(2))
	v = valgo.Is(NullUint(myVal).Passing(func(v null.Val[MyUint]) bool {
		val, ok := v.Get()
		return ok && val == 2
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullUintPassingInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[uint]{}
	val.Set(1)
	v = valgo.Is(NullUint(val).Passing(func(v null.Val[uint]) bool {
		val, ok := v.Get()
		return ok && val == 2
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[uint]{}
	v = valgo.Is(NullUint(nullVal).Passing(func(v null.Val[uint]) bool {
		val, ok := v.Get()
		return ok && val == 1
	}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := null.Val[MyUint]{}
	myVal.Set(MyUint(1))
	v = valgo.Is(NullUint(myVal).Passing(func(v null.Val[MyUint]) bool {
		val, ok := v.Get()
		return ok && val == 2
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullUintInSliceValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[uint]{}
	val.Set(2)
	v = valgo.Is(NullUint(val).InSlice([]uint{1, 2, 3}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := null.Val[MyUint]{}
	myVal.Set(MyUint(2))
	v = valgo.Is(NullUint(myVal).InSlice([]MyUint{1, 2, 3}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullUintInSliceInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[uint]{}
	val.Set(1)
	v = valgo.Is(NullUint(val).InSlice([]uint{2, 3, 4}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[uint]{}
	v = valgo.Is(NullUint(nullVal).InSlice([]uint{2, 3, 4}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := null.Val[MyUint]{}
	myVal.Set(MyUint(1))
	v = valgo.Is(NullUint(myVal).InSlice([]MyUint{2, 3, 4}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullUintNilIsValid(t *testing.T) {
	var v *valgo.Validation

	nullVal := null.Val[uint]{}
	v = valgo.Is(NullUint(nullVal).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myNullVal := null.Val[MyUint]{}
	v = valgo.Is(NullUint(myNullVal).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullUintNilIsInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[uint]{}
	val.Set(1)
	v = valgo.Is(NullUint(val).Nil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyUint uint
	myVal := null.Val[MyUint]{}
	myVal.Set(MyUint(1))
	v = valgo.Is(NullUint(myVal).Nil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullUintOrOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	val1 := null.Val[uint]{}
	val1.Set(1)

	// Testing Or operation with two valid conditions
	v = valgo.Is(NullUint(val1).EqualTo(uint(1)).Or().EqualTo(uint(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	v = valgo.Is(NullUint(val1).EqualTo(uint(0)).Or().EqualTo(uint(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	v = valgo.Is(NullUint(val1).EqualTo(uint(1)).Or().EqualTo(uint(0)))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	v = valgo.Is(NullUint(val1).EqualTo(uint(0)).Or().EqualTo(uint(0)))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	v = valgo.Is(NullUint(val1).EqualTo(uint(1)).EqualTo(uint(0)))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	v = valgo.Is(NullUint(val1).Not().EqualTo(uint(0)).Or().EqualTo(uint(0)))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	v = valgo.Is(NullUint(val1).Not().EqualTo(uint(1)).Or().EqualTo(uint(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	v = valgo.Is(NullUint(val1).EqualTo(uint(1)).Or().EqualTo(uint(0)).Or().EqualTo(uint(0)))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	v = valgo.Is(NullUint(val1).EqualTo(uint(0)).Or().EqualTo(uint(0)).Or().EqualTo(uint(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	v = valgo.Is(NullUint(val1).EqualTo(uint(0)).Or().EqualTo(uint(1)).EqualTo(uint(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	v = valgo.Is(NullUint(val1).EqualTo(uint(0)).Or().EqualTo(uint(1)).EqualTo(uint(0)))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	v = valgo.Is(NullUint(val1).EqualTo(uint(1)).EqualTo(uint(1)).Or().EqualTo(uint(0)))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	v = valgo.Is(NullUint(val1).EqualTo(uint(1)).EqualTo(uint(0)).Or().EqualTo(uint(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullUintOrOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	val1 := null.Val[uint]{}
	val1.Set(1)

	// Testing Or operation with two valid conditions
	v = valgo.Check(NullUint(val1).EqualTo(uint(1)).Or().EqualTo(uint(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	v = valgo.Check(NullUint(val1).EqualTo(uint(0)).Or().EqualTo(uint(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	v = valgo.Check(NullUint(val1).EqualTo(uint(1)).Or().EqualTo(uint(0)))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	v = valgo.Check(NullUint(val1).EqualTo(uint(0)).Or().EqualTo(uint(0)))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	v = valgo.Check(NullUint(val1).EqualTo(uint(1)).EqualTo(uint(0)))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	v = valgo.Check(NullUint(val1).Not().EqualTo(uint(0)).Or().EqualTo(uint(0)))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	v = valgo.Check(NullUint(val1).Not().EqualTo(uint(1)).Or().EqualTo(uint(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	v = valgo.Check(NullUint(val1).EqualTo(uint(1)).Or().EqualTo(uint(0)).Or().EqualTo(uint(0)))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	v = valgo.Check(NullUint(val1).EqualTo(uint(0)).Or().EqualTo(uint(0)).Or().EqualTo(uint(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	v = valgo.Check(NullUint(val1).EqualTo(uint(0)).Or().EqualTo(uint(1)).EqualTo(uint(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	v = valgo.Check(NullUint(val1).EqualTo(uint(0)).Or().EqualTo(uint(1)).EqualTo(uint(0)))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	v = valgo.Check(NullUint(val1).EqualTo(uint(1)).EqualTo(uint(1)).Or().EqualTo(uint(0)))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	v = valgo.Check(NullUint(val1).EqualTo(uint(1)).EqualTo(uint(0)).Or().EqualTo(uint(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullUintOrElseOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	val := null.Val[uint]{}
	val.Set(1)

	// Testing OrElse operation with left valid (short-circuits, right not evaluated)
	v = valgo.Is(NullUint(val).EqualTo(1).OrElse().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with left invalid (right is evaluated and passes)
	v = valgo.Is(NullUint(val).EqualTo(0).OrElse().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with both invalid
	v = valgo.Is(NullUint(val).EqualTo(0).OrElse().EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing OrElse with Nil (left succeeds, short-circuits)
	nullVal := null.Val[uint]{}
	v = valgo.Is(NullUint(nullVal).Nil().OrElse().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse with Nil (left fails, right is evaluated)
	val2 := null.Val[uint]{}
	val2.Set(1)
	v = valgo.Is(NullUint(val2).Nil().OrElse().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C == A OR (B AND C)
	v = valgo.Is(NullUint(val).EqualTo(1).OrElse().EqualTo(1).EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C evaluated)
	v = valgo.Is(NullUint(val).EqualTo(0).OrElse().EqualTo(1).EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || (_true && true), v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C fails)
	v = valgo.Is(NullUint(val).EqualTo(0).OrElse().EqualTo(1).EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, false || (true && false), v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullUintOrElseOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	val := null.Val[uint]{}
	val.Set(1)

	// Testing OrElse operation with left valid (short-circuits, right not evaluated)
	v = valgo.Check(NullUint(val).EqualTo(1).OrElse().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with left invalid (right is evaluated and passes)
	v = valgo.Check(NullUint(val).EqualTo(0).OrElse().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with both invalid
	v = valgo.Check(NullUint(val).EqualTo(0).OrElse().EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing OrElse with Nil (left succeeds, short-circuits)
	nullVal := null.Val[uint]{}
	v = valgo.Check(NullUint(nullVal).Nil().OrElse().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse with Nil (left fails, right is evaluated)
	val2 := null.Val[uint]{}
	val2.Set(1)
	v = valgo.Check(NullUint(val2).Nil().OrElse().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C == A OR (B AND C)
	v = valgo.Check(NullUint(val).EqualTo(1).OrElse().EqualTo(1).EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C evaluated)
	v = valgo.Check(NullUint(val).EqualTo(0).OrElse().EqualTo(1).EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || (_true && true), v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C fails)
	v = valgo.Check(NullUint(val).EqualTo(0).OrElse().EqualTo(1).EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, false || (true && false), v.Valid())
	assert.NotEmpty(t, v.Errors())
}
