package valgopt

import (
	"testing"

	"github.com/aarondl/opt/omit"
	"github.com/cohesivestack/valgo"
	"github.com/stretchr/testify/assert"
)

func TestValidatorOmitUintConstructor(t *testing.T) {
	val1 := omit.Val[uint]{}
	val1.Set(1)
	v := valgo.Is(OmitUint(val1).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omit.Val[uint8]{}
	val2.Set(uint8(1))
	v = valgo.Is(OmitUint8(val2).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val3 := omit.Val[uint16]{}
	val3.Set(uint16(1))
	v = valgo.Is(OmitUint16(val3).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val4 := omit.Val[uint32]{}
	val4.Set(uint32(1))
	v = valgo.Is(OmitUint32(val4).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val5 := omit.Val[uint64]{}
	val5.Set(uint64(1))
	v = valgo.Is(OmitUint64(val5).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val6 := omit.Val[byte]{}
	val6.Set(byte(1))
	v = valgo.Is(OmitByte(val6).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitUintNot(t *testing.T) {
	val := omit.Val[uint]{}
	val.Set(1)
	v := valgo.Is(OmitUint(val).Not().EqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitUintEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[uint]{}
	val.Set(2)
	v = valgo.Is(OmitUint(val).EqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := omit.Val[MyUint]{}
	myVal.Set(MyUint(2))
	v = valgo.Is(OmitUint(myVal).EqualTo(MyUint(2)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitUintEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[uint]{}
	val.Set(1)
	v = valgo.Is(OmitUint(val).EqualTo(2))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
	assert.Equal(t,
		"Value 0 must be equal to \"2\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyUint uint
	myVal := omit.Val[MyUint]{}
	myVal.Set(MyUint(1))
	v = valgo.Is(OmitUint(myVal).EqualTo(MyUint(2)))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
	assert.Equal(t,
		"Value 0 must be equal to \"2\"",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[uint]{}
	v = valgo.Is(OmitUint(unsetVal).EqualTo(2))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitUintGreaterThanValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[uint]{}
	val.Set(3)
	v = valgo.Is(OmitUint(val).GreaterThan(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := omit.Val[MyUint]{}
	myVal.Set(MyUint(3))
	v = valgo.Is(OmitUint(myVal).GreaterThan(MyUint(2)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitUintGreaterThanInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[uint]{}
	val1.Set(2)
	v = valgo.Is(OmitUint(val1).GreaterThan(2))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := omit.Val[uint]{}
	val2.Set(2)
	v = valgo.Is(OmitUint(val2).GreaterThan(3))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"3\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyUint uint
	myVal := omit.Val[MyUint]{}
	myVal.Set(MyUint(2))
	v = valgo.Is(OmitUint(myVal).GreaterThan(MyUint(2)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[uint]{}
	v = valgo.Is(OmitUint(unsetVal).GreaterThan(2))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitUintGreaterOrEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[uint]{}
	val1.Set(2)
	v = valgo.Is(OmitUint(val1).GreaterOrEqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omit.Val[uint]{}
	val2.Set(3)
	v = valgo.Is(OmitUint(val2).GreaterOrEqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := omit.Val[MyUint]{}
	myVal.Set(MyUint(2))
	v = valgo.Is(OmitUint(myVal).GreaterOrEqualTo(MyUint(2)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitUintGreaterOrEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[uint]{}
	val.Set(2)
	v = valgo.Is(OmitUint(val).GreaterOrEqualTo(3))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than or equal to \"3\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyUint uint
	myVal := omit.Val[MyUint]{}
	myVal.Set(MyUint(2))
	v = valgo.Is(OmitUint(myVal).GreaterOrEqualTo(MyUint(3)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than or equal to \"3\"",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[uint]{}
	v = valgo.Is(OmitUint(unsetVal).GreaterOrEqualTo(2))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitUintLessThanValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[uint]{}
	val.Set(2)
	v = valgo.Is(OmitUint(val).LessThan(3))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := omit.Val[MyUint]{}
	myVal.Set(MyUint(2))
	v = valgo.Is(OmitUint(myVal).LessThan(MyUint(3)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitUintLessThanInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[uint]{}
	val1.Set(2)
	v = valgo.Is(OmitUint(val1).LessThan(2))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := omit.Val[uint]{}
	val2.Set(3)
	v = valgo.Is(OmitUint(val2).LessThan(2))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyUint uint
	myVal := omit.Val[MyUint]{}
	myVal.Set(MyUint(2))
	v = valgo.Is(OmitUint(myVal).LessThan(MyUint(2)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[uint]{}
	v = valgo.Is(OmitUint(unsetVal).LessThan(2))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitUintLessOrEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[uint]{}
	val1.Set(2)
	v = valgo.Is(OmitUint(val1).LessOrEqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omit.Val[uint]{}
	val2.Set(1)
	v = valgo.Is(OmitUint(val2).LessOrEqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := omit.Val[MyUint]{}
	myVal.Set(MyUint(2))
	v = valgo.Is(OmitUint(myVal).LessOrEqualTo(MyUint(2)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitUintLessOrEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[uint]{}
	val.Set(3)
	v = valgo.Is(OmitUint(val).LessOrEqualTo(2))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than or equal to \"2\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyUint uint
	myVal := omit.Val[MyUint]{}
	myVal.Set(MyUint(3))
	v = valgo.Is(OmitUint(myVal).LessOrEqualTo(MyUint(2)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than or equal to \"2\"",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[uint]{}
	v = valgo.Is(OmitUint(unsetVal).LessOrEqualTo(2))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitUintBetweenValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[uint]{}
	val1.Set(2)
	v = valgo.Is(OmitUint(val1).Between(2, 6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omit.Val[uint]{}
	val2.Set(4)
	v = valgo.Is(OmitUint(val2).Between(2, 6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val3 := omit.Val[uint]{}
	val3.Set(6)
	v = valgo.Is(OmitUint(val3).Between(2, 6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal1 := omit.Val[MyUint]{}
	myVal1.Set(MyUint(2))
	myVal2 := MyUint(2)
	myVal3 := MyUint(6)
	v = valgo.Is(OmitUint(myVal1).Between(myVal2, myVal3))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitUintBetweenInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[uint]{}
	val1.Set(2)
	v = valgo.Is(OmitUint(val1).Between(3, 6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"3\" and \"6\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := omit.Val[uint]{}
	val2.Set(7)
	v = valgo.Is(OmitUint(val2).Between(3, 6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"3\" and \"6\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyUint uint
	myVal1 := omit.Val[MyUint]{}
	myVal1.Set(MyUint(2))
	myVal2 := MyUint(3)
	myVal3 := MyUint(6)
	v = valgo.Is(OmitUint(myVal1).Between(myVal2, myVal3))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"3\" and \"6\"",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[uint]{}
	v = valgo.Is(OmitUint(unsetVal).Between(3, 6))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitUintZeroValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[uint]{}
	val.Set(0)
	v = valgo.Is(OmitUint(val).Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := omit.Val[MyUint]{}
	myVal.Set(MyUint(0))
	v = valgo.Is(OmitUint(myVal).Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitUintZeroInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[uint]{}
	val.Set(1)
	v = valgo.Is(OmitUint(val).Zero())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyUint uint
	myVal := omit.Val[MyUint]{}
	myVal.Set(MyUint(1))
	v = valgo.Is(OmitUint(myVal).Zero())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[uint]{}
	v = valgo.Is(OmitUint(unsetVal).Zero())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitUintZeroOrUnsetValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[uint]{}
	val1.Set(0)
	v = valgo.Is(OmitUint(val1).ZeroOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	unsetVal := omit.Val[uint]{}
	v = valgo.Is(OmitUint(unsetVal).ZeroOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := omit.Val[MyUint]{}
	myVal.Set(MyUint(0))
	v = valgo.Is(OmitUint(myVal).ZeroOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitUintZeroOrUnsetInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[uint]{}
	val.Set(1)
	v = valgo.Is(OmitUint(val).ZeroOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyUint uint
	myVal := omit.Val[MyUint]{}
	myVal.Set(MyUint(1))
	v = valgo.Is(OmitUint(myVal).ZeroOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitUintPositiveValid(t *testing.T) {
	val := omit.Val[uint]{}
	val.Set(1)
	v := valgo.Is(OmitUint(val).Positive())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitUintPositiveInvalid(t *testing.T) {
	val1 := omit.Val[uint]{}
	val1.Set(0)
	v := valgo.Is(OmitUint(val1).Positive())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be positive",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[uint]{}
	v = valgo.Is(OmitUint(unsetVal).Positive())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitUintPassingValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[uint]{}
	val.Set(1)
	v = valgo.Is(OmitUint(val).Passing(func(v omit.Val[uint]) bool {
		val, ok := v.Get()
		return ok && val == 1
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := omit.Val[MyUint]{}
	myVal.Set(MyUint(1))
	v = valgo.Is(OmitUint(myVal).Passing(func(v omit.Val[MyUint]) bool {
		val, ok := v.Get()
		return ok && val == 1
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitUintPassingInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[uint]{}
	val.Set(1)
	v = valgo.Is(OmitUint(val).Passing(func(v omit.Val[uint]) bool {
		val, ok := v.Get()
		return ok && val == 2
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyUint uint
	myVal := omit.Val[MyUint]{}
	myVal.Set(MyUint(1))
	v = valgo.Is(OmitUint(myVal).Passing(func(v omit.Val[MyUint]) bool {
		val, ok := v.Get()
		return ok && val == 2
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[uint]{}
	v = valgo.Is(OmitUint(unsetVal).Passing(func(v omit.Val[uint]) bool {
		val, ok := v.Get()
		return ok && val == 1
	}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitUintInSliceValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[uint]{}
	val.Set(2)
	v = valgo.Is(OmitUint(val).InSlice([]uint{1, 2, 3}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := omit.Val[MyUint]{}
	myVal.Set(MyUint(2))
	v = valgo.Is(OmitUint(myVal).InSlice([]MyUint{1, 2, 3}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitUintInSliceInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[uint]{}
	val.Set(4)
	v = valgo.Is(OmitUint(val).InSlice([]uint{1, 2, 3}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyUint uint
	myVal := omit.Val[MyUint]{}
	myVal.Set(MyUint(4))
	v = valgo.Is(OmitUint(myVal).InSlice([]MyUint{1, 2, 3}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[uint]{}
	v = valgo.Is(OmitUint(unsetVal).InSlice([]uint{1, 2, 3}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitUintSetValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[uint]{}
	val.Set(1)
	v = valgo.Is(OmitUint(val).Set())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitUintSetInvalid(t *testing.T) {
	var v *valgo.Validation

	unsetVal := omit.Val[uint]{}
	v = valgo.Is(OmitUint(unsetVal).Set())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitUintOrOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	// Testing Or operation with two valid conditions
	val1 := omit.Val[uint]{}
	val1.Set(1)
	v = valgo.Is(OmitUint(val1).EqualTo(uint(1)).Or().EqualTo(uint(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	val2 := omit.Val[uint]{}
	val2.Set(1)
	v = valgo.Is(OmitUint(val2).EqualTo(uint(0)).Or().EqualTo(uint(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	val3 := omit.Val[uint]{}
	val3.Set(1)
	v = valgo.Is(OmitUint(val3).EqualTo(uint(1)).Or().EqualTo(uint(0)))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	val4 := omit.Val[uint]{}
	val4.Set(1)
	v = valgo.Is(OmitUint(val4).EqualTo(uint(0)).Or().EqualTo(uint(0)))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	val5 := omit.Val[uint]{}
	val5.Set(1)
	v = valgo.Is(OmitUint(val5).EqualTo(uint(1)).EqualTo(uint(0)))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	val6 := omit.Val[uint]{}
	val6.Set(1)
	v = valgo.Is(OmitUint(val6).Not().EqualTo(uint(0)).Or().EqualTo(uint(0)))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	val7 := omit.Val[uint]{}
	val7.Set(1)
	v = valgo.Is(OmitUint(val7).Not().EqualTo(uint(1)).Or().EqualTo(uint(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	val8 := omit.Val[uint]{}
	val8.Set(1)
	v = valgo.Is(OmitUint(val8).EqualTo(uint(1)).Or().EqualTo(uint(0)).Or().EqualTo(uint(0)))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	val9 := omit.Val[uint]{}
	val9.Set(1)
	v = valgo.Is(OmitUint(val9).EqualTo(uint(0)).Or().EqualTo(uint(0)).Or().EqualTo(uint(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	val10 := omit.Val[uint]{}
	val10.Set(1)
	v = valgo.Is(OmitUint(val10).EqualTo(uint(0)).Or().EqualTo(uint(1)).EqualTo(uint(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	val11 := omit.Val[uint]{}
	val11.Set(1)
	v = valgo.Is(OmitUint(val11).EqualTo(uint(0)).Or().EqualTo(uint(1)).EqualTo(uint(0)))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	val12 := omit.Val[uint]{}
	val12.Set(1)
	v = valgo.Is(OmitUint(val12).EqualTo(uint(1)).EqualTo(uint(1)).Or().EqualTo(uint(0)))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	val13 := omit.Val[uint]{}
	val13.Set(1)
	v = valgo.Is(OmitUint(val13).EqualTo(uint(1)).EqualTo(uint(0)).Or().EqualTo(uint(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitUintOrOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	// Testing Or operation with two valid conditions
	val1 := omit.Val[uint]{}
	val1.Set(1)
	v = valgo.Check(OmitUint(val1).EqualTo(uint(1)).Or().EqualTo(uint(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	val2 := omit.Val[uint]{}
	val2.Set(1)
	v = valgo.Check(OmitUint(val2).EqualTo(uint(0)).Or().EqualTo(uint(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	val3 := omit.Val[uint]{}
	val3.Set(1)
	v = valgo.Check(OmitUint(val3).EqualTo(uint(1)).Or().EqualTo(uint(0)))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	val4 := omit.Val[uint]{}
	val4.Set(1)
	v = valgo.Check(OmitUint(val4).EqualTo(uint(0)).Or().EqualTo(uint(0)))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	val5 := omit.Val[uint]{}
	val5.Set(1)
	v = valgo.Check(OmitUint(val5).EqualTo(uint(1)).EqualTo(uint(0)))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	val6 := omit.Val[uint]{}
	val6.Set(1)
	v = valgo.Check(OmitUint(val6).Not().EqualTo(uint(0)).Or().EqualTo(uint(0)))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	val7 := omit.Val[uint]{}
	val7.Set(1)
	v = valgo.Check(OmitUint(val7).Not().EqualTo(uint(1)).Or().EqualTo(uint(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	val8 := omit.Val[uint]{}
	val8.Set(1)
	v = valgo.Check(OmitUint(val8).EqualTo(uint(1)).Or().EqualTo(uint(0)).Or().EqualTo(uint(0)))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	val9 := omit.Val[uint]{}
	val9.Set(1)
	v = valgo.Check(OmitUint(val9).EqualTo(uint(0)).Or().EqualTo(uint(0)).Or().EqualTo(uint(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	val10 := omit.Val[uint]{}
	val10.Set(1)
	v = valgo.Check(OmitUint(val10).EqualTo(uint(0)).Or().EqualTo(uint(1)).EqualTo(uint(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	val11 := omit.Val[uint]{}
	val11.Set(1)
	v = valgo.Check(OmitUint(val11).EqualTo(uint(0)).Or().EqualTo(uint(1)).EqualTo(uint(0)))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	val12 := omit.Val[uint]{}
	val12.Set(1)
	v = valgo.Check(OmitUint(val12).EqualTo(uint(1)).EqualTo(uint(1)).Or().EqualTo(uint(0)))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	val13 := omit.Val[uint]{}
	val13.Set(1)
	v = valgo.Check(OmitUint(val13).EqualTo(uint(1)).EqualTo(uint(0)).Or().EqualTo(uint(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}
