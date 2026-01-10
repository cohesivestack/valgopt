package valgopt

import (
	"testing"

	"github.com/aarondl/opt/omitnull"
	"github.com/cohesivestack/valgo"
	"github.com/stretchr/testify/assert"
)

func TestValidatorOmitNullUintConstructor(t *testing.T) {
	val1 := omitnull.Val[uint]{}
	val1.Set(1)
	v := valgo.Is(OmitNullUint(val1).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omitnull.Val[uint8]{}
	val2.Set(uint8(1))
	v = valgo.Is(OmitNullUint8(val2).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val3 := omitnull.Val[uint16]{}
	val3.Set(uint16(1))
	v = valgo.Is(OmitNullUint16(val3).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val4 := omitnull.Val[uint32]{}
	val4.Set(uint32(1))
	v = valgo.Is(OmitNullUint32(val4).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val5 := omitnull.Val[uint64]{}
	val5.Set(uint64(1))
	v = valgo.Is(OmitNullUint64(val5).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val6 := omitnull.Val[byte]{}
	val6.Set(byte(1))
	v = valgo.Is(OmitNullByte(val6).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullUintNot(t *testing.T) {
	val := omitnull.Val[uint]{}
	val.Set(2)
	v := valgo.Is(OmitNullUint(val).Not().EqualTo(3))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullUintEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[uint]{}
	val.Set(2)
	v = valgo.Is(OmitNullUint(val).EqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := omitnull.Val[MyUint]{}
	myVal.Set(MyUint(2))
	v = valgo.Is(OmitNullUint(myVal).EqualTo(MyUint(2)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullUintEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[uint]{}
	val.Set(2)
	v = valgo.Is(OmitNullUint(val).EqualTo(3))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
	assert.Equal(t,
		"Value 0 must be equal to \"3\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[uint]{}
	nullVal.Null()
	v = valgo.Is(OmitNullUint(nullVal).EqualTo(3))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[uint]{}
	v = valgo.Is(OmitNullUint(unsetVal).EqualTo(3))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := omitnull.Val[MyUint]{}
	myVal.Set(MyUint(2))
	v = valgo.Is(OmitNullUint(myVal).EqualTo(MyUint(3)))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
	assert.Equal(t,
		"Value 0 must be equal to \"3\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullUintGreaterThanValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[uint]{}
	val.Set(3)
	v = valgo.Is(OmitNullUint(val).GreaterThan(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := omitnull.Val[MyUint]{}
	myVal.Set(MyUint(3))
	v = valgo.Is(OmitNullUint(myVal).GreaterThan(MyUint(2)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullUintGreaterThanInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[uint]{}
	val1.Set(2)
	v = valgo.Is(OmitNullUint(val1).GreaterThan(2))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := omitnull.Val[uint]{}
	val2.Set(2)
	v = valgo.Is(OmitNullUint(val2).GreaterThan(3))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"3\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[uint]{}
	nullVal.Null()
	v = valgo.Is(OmitNullUint(nullVal).GreaterThan(3))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[uint]{}
	v = valgo.Is(OmitNullUint(unsetVal).GreaterThan(3))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := omitnull.Val[MyUint]{}
	myVal.Set(MyUint(2))
	v = valgo.Is(OmitNullUint(myVal).GreaterThan(MyUint(2)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"2\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullUintGreaterOrEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[uint]{}
	val1.Set(2)
	v = valgo.Is(OmitNullUint(val1).GreaterOrEqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omitnull.Val[uint]{}
	val2.Set(3)
	v = valgo.Is(OmitNullUint(val2).GreaterOrEqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := omitnull.Val[MyUint]{}
	myVal.Set(MyUint(2))
	v = valgo.Is(OmitNullUint(myVal).GreaterOrEqualTo(MyUint(2)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullUintGreaterOrEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[uint]{}
	val.Set(2)
	v = valgo.Is(OmitNullUint(val).GreaterOrEqualTo(3))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than or equal to \"3\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[uint]{}
	nullVal.Null()
	v = valgo.Is(OmitNullUint(nullVal).GreaterOrEqualTo(3))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[uint]{}
	v = valgo.Is(OmitNullUint(unsetVal).GreaterOrEqualTo(3))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := omitnull.Val[MyUint]{}
	myVal.Set(MyUint(2))
	v = valgo.Is(OmitNullUint(myVal).GreaterOrEqualTo(MyUint(3)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than or equal to \"3\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullUintLessThanValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[uint]{}
	val.Set(2)
	v = valgo.Is(OmitNullUint(val).LessThan(3))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := omitnull.Val[MyUint]{}
	myVal.Set(MyUint(2))
	v = valgo.Is(OmitNullUint(myVal).LessThan(MyUint(3)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullUintLessThanInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[uint]{}
	val1.Set(2)
	v = valgo.Is(OmitNullUint(val1).LessThan(2))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := omitnull.Val[uint]{}
	val2.Set(3)
	v = valgo.Is(OmitNullUint(val2).LessThan(2))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[uint]{}
	nullVal.Null()
	v = valgo.Is(OmitNullUint(nullVal).LessThan(2))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[uint]{}
	v = valgo.Is(OmitNullUint(unsetVal).LessThan(2))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := omitnull.Val[MyUint]{}
	myVal.Set(MyUint(2))
	v = valgo.Is(OmitNullUint(myVal).LessThan(MyUint(2)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"2\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullUintLessOrEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[uint]{}
	val1.Set(2)
	v = valgo.Is(OmitNullUint(val1).LessOrEqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omitnull.Val[uint]{}
	val2.Set(1)
	v = valgo.Is(OmitNullUint(val2).LessOrEqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := omitnull.Val[MyUint]{}
	myVal.Set(MyUint(2))
	v = valgo.Is(OmitNullUint(myVal).LessOrEqualTo(MyUint(2)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullUintLessOrEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[uint]{}
	val.Set(3)
	v = valgo.Is(OmitNullUint(val).LessOrEqualTo(2))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than or equal to \"2\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[uint]{}
	nullVal.Null()
	v = valgo.Is(OmitNullUint(nullVal).LessOrEqualTo(2))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[uint]{}
	v = valgo.Is(OmitNullUint(unsetVal).LessOrEqualTo(2))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := omitnull.Val[MyUint]{}
	myVal.Set(MyUint(3))
	v = valgo.Is(OmitNullUint(myVal).LessOrEqualTo(MyUint(2)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than or equal to \"2\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullUintBetweenValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[uint]{}
	val1.Set(2)
	v = valgo.Is(OmitNullUint(val1).Between(2, 6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omitnull.Val[uint]{}
	val2.Set(4)
	v = valgo.Is(OmitNullUint(val2).Between(2, 6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val3 := omitnull.Val[uint]{}
	val3.Set(6)
	v = valgo.Is(OmitNullUint(val3).Between(2, 6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal1 := omitnull.Val[MyUint]{}
	myVal1.Set(MyUint(2))
	myVal2 := MyUint(2)
	myVal3 := MyUint(6)
	v = valgo.Is(OmitNullUint(myVal1).Between(myVal2, myVal3))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullUintBetweenInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[uint]{}
	val1.Set(2)
	v = valgo.Is(OmitNullUint(val1).Between(3, 6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"3\" and \"6\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := omitnull.Val[uint]{}
	val2.Set(7)
	v = valgo.Is(OmitNullUint(val2).Between(3, 6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"3\" and \"6\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[uint]{}
	nullVal.Null()
	v = valgo.Is(OmitNullUint(nullVal).Between(3, 6))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[uint]{}
	v = valgo.Is(OmitNullUint(unsetVal).Between(3, 6))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal1 := omitnull.Val[MyUint]{}
	myVal1.Set(MyUint(2))
	myVal2 := MyUint(3)
	myVal3 := MyUint(6)
	v = valgo.Is(OmitNullUint(myVal1).Between(myVal2, myVal3))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"3\" and \"6\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullUintZeroValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[uint]{}
	val.Set(0)
	v = valgo.Is(OmitNullUint(val).Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := omitnull.Val[MyUint]{}
	myVal.Set(MyUint(0))
	v = valgo.Is(OmitNullUint(myVal).Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullUintZeroInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[uint]{}
	val.Set(1)
	v = valgo.Is(OmitNullUint(val).Zero())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[uint]{}
	nullVal.Null()
	v = valgo.Is(OmitNullUint(nullVal).Zero())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[uint]{}
	v = valgo.Is(OmitNullUint(unsetVal).Zero())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := omitnull.Val[MyUint]{}
	myVal.Set(MyUint(1))
	v = valgo.Is(OmitNullUint(myVal).Zero())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullUintSetValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[uint]{}
	val1.Set(1)
	v = valgo.Is(OmitNullUint(val1).Set())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	nullVal := omitnull.Val[uint]{}
	nullVal.Null()
	v = valgo.Is(OmitNullUint(nullVal).Set())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullUintSetInvalid(t *testing.T) {
	var v *valgo.Validation

	unsetVal := omitnull.Val[uint]{}
	v = valgo.Is(OmitNullUint(unsetVal).Set())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNullUintPositiveValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[uint]{}
	val.Set(1)
	v = valgo.Is(OmitNullUint(val).Positive())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullUintPositiveInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[uint]{}
	val1.Set(0)
	v = valgo.Is(OmitNullUint(val1).Positive())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be positive",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[uint]{}
	nullVal.Null()
	v = valgo.Is(OmitNullUint(nullVal).Positive())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[uint]{}
	v = valgo.Is(OmitNullUint(unsetVal).Positive())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNullUintPassingValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[uint]{}
	val.Set(2)
	v = valgo.Is(OmitNullUint(val).Passing(func(v omitnull.Val[uint]) bool {
		val, ok := v.Get()
		return ok && val == 2
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := omitnull.Val[MyUint]{}
	myVal.Set(MyUint(2))
	v = valgo.Is(OmitNullUint(myVal).Passing(func(v omitnull.Val[MyUint]) bool {
		val, ok := v.Get()
		return ok && val == 2
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullUintPassingInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[uint]{}
	val.Set(1)
	v = valgo.Is(OmitNullUint(val).Passing(func(v omitnull.Val[uint]) bool {
		val, ok := v.Get()
		return ok && val == 2
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyUint uint
	myVal := omitnull.Val[MyUint]{}
	myVal.Set(MyUint(1))
	v = valgo.Is(OmitNullUint(myVal).Passing(func(v omitnull.Val[MyUint]) bool {
		val, ok := v.Get()
		return ok && val == 2
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Test null value
	nullVal := omitnull.Val[uint]{}
	nullVal.Null()
	v = valgo.Is(OmitNullUint(nullVal).Passing(func(v omitnull.Val[uint]) bool {
		val, ok := v.Get()
		return ok && val == 1
	}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Test unset value
	unsetVal := omitnull.Val[uint]{}
	v = valgo.Is(OmitNullUint(unsetVal).Passing(func(v omitnull.Val[uint]) bool {
		val, ok := v.Get()
		return ok && val == 1
	}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNullUintInSliceValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[uint]{}
	val.Set(2)
	v = valgo.Is(OmitNullUint(val).InSlice([]uint{1, 2, 3}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := omitnull.Val[MyUint]{}
	myVal.Set(MyUint(2))
	v = valgo.Is(OmitNullUint(myVal).InSlice([]MyUint{1, 2, 3}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullUintInSliceInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[uint]{}
	val.Set(1)
	v = valgo.Is(OmitNullUint(val).InSlice([]uint{2, 3, 4}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[uint]{}
	nullVal.Null()
	v = valgo.Is(OmitNullUint(nullVal).InSlice([]uint{2, 3, 4}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[uint]{}
	v = valgo.Is(OmitNullUint(unsetVal).InSlice([]uint{2, 3, 4}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := omitnull.Val[MyUint]{}
	myVal.Set(MyUint(1))
	v = valgo.Is(OmitNullUint(myVal).InSlice([]MyUint{2, 3, 4}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullUintZeroOrNilValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[uint]{}
	val1.Set(0)
	v = valgo.Is(OmitNullUint(val1).ZeroOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	nullVal := omitnull.Val[uint]{}
	nullVal.Null()
	v = valgo.Is(OmitNullUint(nullVal).ZeroOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := omitnull.Val[MyUint]{}
	myVal.Set(MyUint(0))
	v = valgo.Is(OmitNullUint(myVal).ZeroOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullUintZeroOrNilInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[uint]{}
	val.Set(1)
	v = valgo.Is(OmitNullUint(val).ZeroOrNil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])

	unsetVal := omitnull.Val[uint]{}
	v = valgo.Is(OmitNullUint(unsetVal).ZeroOrNil())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := omitnull.Val[MyUint]{}
	myVal.Set(MyUint(1))
	v = valgo.Is(OmitNullUint(myVal).ZeroOrNil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullUintZeroOrNilOrUnsetValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[uint]{}
	val1.Set(0)
	v = valgo.Is(OmitNullUint(val1).ZeroOrNilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	nullVal := omitnull.Val[uint]{}
	nullVal.Null()
	v = valgo.Is(OmitNullUint(nullVal).ZeroOrNilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	unsetVal := omitnull.Val[uint]{}
	v = valgo.Is(OmitNullUint(unsetVal).ZeroOrNilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := omitnull.Val[MyUint]{}
	myVal.Set(MyUint(0))
	v = valgo.Is(OmitNullUint(myVal).ZeroOrNilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullUintZeroOrNilOrUnsetInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[uint]{}
	val.Set(1)
	v = valgo.Is(OmitNullUint(val).ZeroOrNilOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyUint uint
	myVal := omitnull.Val[MyUint]{}
	myVal.Set(MyUint(1))
	v = valgo.Is(OmitNullUint(myVal).ZeroOrNilOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullUintNilIsValid(t *testing.T) {
	var v *valgo.Validation

	nullVal := omitnull.Val[uint]{}
	nullVal.Null()
	v = valgo.Is(OmitNullUint(nullVal).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyUint uint
	nullMyVal := omitnull.Val[MyUint]{}
	nullMyVal.Null()
	v = valgo.Is(OmitNullUint(nullMyVal).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullUintNilIsInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[uint]{}
	val.Set(1)
	v = valgo.Is(OmitNullUint(val).Nil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])

	unsetVal := omitnull.Val[uint]{}
	v = valgo.Is(OmitNullUint(unsetVal).Nil())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyUint uint
	myVal := omitnull.Val[MyUint]{}
	myVal.Set(MyUint(1))
	v = valgo.Is(OmitNullUint(myVal).Nil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullUintNilOrUnsetValid(t *testing.T) {
	var v *valgo.Validation

	nullVal := omitnull.Val[uint]{}
	nullVal.Null()
	v = valgo.Is(OmitNullUint(nullVal).NilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	unsetVal := omitnull.Val[uint]{}
	v = valgo.Is(OmitNullUint(unsetVal).NilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyUint uint
	nullMyVal := omitnull.Val[MyUint]{}
	nullMyVal.Null()
	v = valgo.Is(OmitNullUint(nullMyVal).NilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullUintNilOrUnsetInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[uint]{}
	val.Set(1)
	v = valgo.Is(OmitNullUint(val).NilOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyUint uint
	myVal := omitnull.Val[MyUint]{}
	myVal.Set(MyUint(1))
	v = valgo.Is(OmitNullUint(myVal).NilOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullUintOrOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	val := omitnull.Val[uint]{}
	val.Set(1)

	// Testing Or operation with two valid conditions
	v = valgo.Is(OmitNullUint(val).EqualTo(uint(1)).Or().EqualTo(uint(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	v = valgo.Is(OmitNullUint(val).EqualTo(uint(0)).Or().EqualTo(uint(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	v = valgo.Is(OmitNullUint(val).EqualTo(uint(1)).Or().EqualTo(uint(0)))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	v = valgo.Is(OmitNullUint(val).EqualTo(uint(0)).Or().EqualTo(uint(0)))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	v = valgo.Is(OmitNullUint(val).EqualTo(uint(1)).EqualTo(uint(0)))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	v = valgo.Is(OmitNullUint(val).Not().EqualTo(uint(0)).Or().EqualTo(uint(0)))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	v = valgo.Is(OmitNullUint(val).Not().EqualTo(uint(1)).Or().EqualTo(uint(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	v = valgo.Is(OmitNullUint(val).EqualTo(uint(1)).Or().EqualTo(uint(0)).Or().EqualTo(uint(0)))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	v = valgo.Is(OmitNullUint(val).EqualTo(uint(0)).Or().EqualTo(uint(0)).Or().EqualTo(uint(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	v = valgo.Is(OmitNullUint(val).EqualTo(uint(0)).Or().EqualTo(uint(1)).EqualTo(uint(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	v = valgo.Is(OmitNullUint(val).EqualTo(uint(0)).Or().EqualTo(uint(1)).EqualTo(uint(0)))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	v = valgo.Is(OmitNullUint(val).EqualTo(uint(1)).EqualTo(uint(1)).Or().EqualTo(uint(0)))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	v = valgo.Is(OmitNullUint(val).EqualTo(uint(1)).EqualTo(uint(0)).Or().EqualTo(uint(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullUintOrOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	val := omitnull.Val[uint]{}
	val.Set(1)

	// Testing Or operation with two valid conditions
	v = valgo.Check(OmitNullUint(val).EqualTo(uint(1)).Or().EqualTo(uint(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	v = valgo.Check(OmitNullUint(val).EqualTo(uint(0)).Or().EqualTo(uint(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	v = valgo.Check(OmitNullUint(val).EqualTo(uint(1)).Or().EqualTo(uint(0)))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	v = valgo.Check(OmitNullUint(val).EqualTo(uint(0)).Or().EqualTo(uint(0)))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	v = valgo.Check(OmitNullUint(val).EqualTo(uint(1)).EqualTo(uint(0)))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	v = valgo.Check(OmitNullUint(val).Not().EqualTo(uint(0)).Or().EqualTo(uint(0)))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	v = valgo.Check(OmitNullUint(val).Not().EqualTo(uint(1)).Or().EqualTo(uint(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	v = valgo.Check(OmitNullUint(val).EqualTo(uint(1)).Or().EqualTo(uint(0)).Or().EqualTo(uint(0)))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	v = valgo.Check(OmitNullUint(val).EqualTo(uint(0)).Or().EqualTo(uint(0)).Or().EqualTo(uint(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	v = valgo.Check(OmitNullUint(val).EqualTo(uint(0)).Or().EqualTo(uint(1)).EqualTo(uint(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	v = valgo.Check(OmitNullUint(val).EqualTo(uint(0)).Or().EqualTo(uint(1)).EqualTo(uint(0)))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	v = valgo.Check(OmitNullUint(val).EqualTo(uint(1)).EqualTo(uint(1)).Or().EqualTo(uint(0)))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	v = valgo.Check(OmitNullUint(val).EqualTo(uint(1)).EqualTo(uint(0)).Or().EqualTo(uint(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}
