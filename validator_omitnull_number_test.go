package valgopt

import (
	"testing"

	"github.com/aarondl/opt/omitnull"
	"github.com/cohesivestack/valgo"
	"github.com/stretchr/testify/assert"
)

func TestValidatorOmitNullNumberConstructor(t *testing.T) {
	val1 := omitnull.Val[int]{}
	val1.Set(1)
	v := valgo.Is(OmitNullNumber(val1).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omitnull.Val[float32]{}
	val2.Set(1.0)
	v = valgo.Is(OmitNullNumber(val2).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val3 := omitnull.Val[uint]{}
	val3.Set(1)
	v = valgo.Is(OmitNullNumber(val3).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullNumberNot(t *testing.T) {
	val := omitnull.Val[int]{}
	val.Set(1)
	v := valgo.Is(OmitNullNumber(val).Not().EqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullNumberEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[int]{}
	val.Set(2)
	v = valgo.Is(OmitNullNumber(val).EqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with float
	val2 := omitnull.Val[float32]{}
	val2.Set(2.0)
	v = valgo.Is(OmitNullNumber(val2).EqualTo(2.0))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with uint
	val3 := omitnull.Val[uint]{}
	val3.Set(2)
	v = valgo.Is(OmitNullNumber(val3).EqualTo(uint(2)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(OmitNullNumber(myVal).EqualTo(MyNumber(2)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullNumberEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[int]{}
	val.Set(2)
	v = valgo.Is(OmitNullNumber(val).EqualTo(3))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
	assert.Equal(t,
		"Value 0 must be equal to \"3\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[int]{}
	nullVal.Null()
	v = valgo.Is(OmitNullNumber(nullVal).EqualTo(3))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[int]{}
	v = valgo.Is(OmitNullNumber(unsetVal).EqualTo(3))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(OmitNullNumber(myVal).EqualTo(MyNumber(3)))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
	assert.Equal(t,
		"Value 0 must be equal to \"3\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullNumberGreaterThanValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[int]{}
	val.Set(3)
	v = valgo.Is(OmitNullNumber(val).GreaterThan(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with float
	val2 := omitnull.Val[float32]{}
	val2.Set(3.0)
	v = valgo.Is(OmitNullNumber(val2).GreaterThan(2.0))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(3))
	v = valgo.Is(OmitNullNumber(myVal).GreaterThan(MyNumber(2)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullNumberGreaterThanInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[int]{}
	val1.Set(2)
	v = valgo.Is(OmitNullNumber(val1).GreaterThan(2))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := omitnull.Val[int]{}
	val2.Set(2)
	v = valgo.Is(OmitNullNumber(val2).GreaterThan(3))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"3\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[int]{}
	nullVal.Null()
	v = valgo.Is(OmitNullNumber(nullVal).GreaterThan(3))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[int]{}
	v = valgo.Is(OmitNullNumber(unsetVal).GreaterThan(3))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(OmitNullNumber(myVal).GreaterThan(MyNumber(2)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"2\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullNumberGreaterOrEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[int]{}
	val1.Set(2)
	v = valgo.Is(OmitNullNumber(val1).GreaterOrEqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omitnull.Val[int]{}
	val2.Set(3)
	v = valgo.Is(OmitNullNumber(val2).GreaterOrEqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(OmitNullNumber(myVal).GreaterOrEqualTo(MyNumber(2)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullNumberGreaterOrEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[int]{}
	val.Set(2)
	v = valgo.Is(OmitNullNumber(val).GreaterOrEqualTo(3))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than or equal to \"3\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[int]{}
	nullVal.Null()
	v = valgo.Is(OmitNullNumber(nullVal).GreaterOrEqualTo(3))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[int]{}
	v = valgo.Is(OmitNullNumber(unsetVal).GreaterOrEqualTo(3))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(OmitNullNumber(myVal).GreaterOrEqualTo(MyNumber(3)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than or equal to \"3\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullNumberLessThanValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[int]{}
	val.Set(2)
	v = valgo.Is(OmitNullNumber(val).LessThan(3))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(OmitNullNumber(myVal).LessThan(MyNumber(3)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullNumberLessThanInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[int]{}
	val1.Set(2)
	v = valgo.Is(OmitNullNumber(val1).LessThan(2))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := omitnull.Val[int]{}
	val2.Set(3)
	v = valgo.Is(OmitNullNumber(val2).LessThan(2))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[int]{}
	nullVal.Null()
	v = valgo.Is(OmitNullNumber(nullVal).LessThan(2))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[int]{}
	v = valgo.Is(OmitNullNumber(unsetVal).LessThan(2))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(OmitNullNumber(myVal).LessThan(MyNumber(2)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"2\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullNumberLessOrEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[int]{}
	val1.Set(2)
	v = valgo.Is(OmitNullNumber(val1).LessOrEqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omitnull.Val[int]{}
	val2.Set(1)
	v = valgo.Is(OmitNullNumber(val2).LessOrEqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(OmitNullNumber(myVal).LessOrEqualTo(MyNumber(2)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullNumberLessOrEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[int]{}
	val.Set(3)
	v = valgo.Is(OmitNullNumber(val).LessOrEqualTo(2))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than or equal to \"2\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[int]{}
	nullVal.Null()
	v = valgo.Is(OmitNullNumber(nullVal).LessOrEqualTo(2))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[int]{}
	v = valgo.Is(OmitNullNumber(unsetVal).LessOrEqualTo(2))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(3))
	v = valgo.Is(OmitNullNumber(myVal).LessOrEqualTo(MyNumber(2)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than or equal to \"2\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullNumberBetweenValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[int]{}
	val1.Set(2)
	v = valgo.Is(OmitNullNumber(val1).Between(2, 6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omitnull.Val[int]{}
	val2.Set(4)
	v = valgo.Is(OmitNullNumber(val2).Between(2, 6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val3 := omitnull.Val[int]{}
	val3.Set(6)
	v = valgo.Is(OmitNullNumber(val3).Between(2, 6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with float
	val4 := omitnull.Val[float32]{}
	val4.Set(4.0)
	v = valgo.Is(OmitNullNumber(val4).Between(2.0, 6.0))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(OmitNullNumber(myVal).Between(MyNumber(2), MyNumber(6)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullNumberBetweenInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[int]{}
	val1.Set(2)
	v = valgo.Is(OmitNullNumber(val1).Between(3, 6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"3\" and \"6\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := omitnull.Val[int]{}
	val2.Set(7)
	v = valgo.Is(OmitNullNumber(val2).Between(3, 6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"3\" and \"6\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[int]{}
	nullVal.Null()
	v = valgo.Is(OmitNullNumber(nullVal).Between(3, 6))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[int]{}
	v = valgo.Is(OmitNullNumber(unsetVal).Between(3, 6))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(OmitNullNumber(myVal).Between(MyNumber(3), MyNumber(6)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"3\" and \"6\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullNumberZeroValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[int]{}
	val.Set(0)
	v = valgo.Is(OmitNullNumber(val).Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with float
	val2 := omitnull.Val[float32]{}
	val2.Set(0.0)
	v = valgo.Is(OmitNullNumber(val2).Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(0))
	v = valgo.Is(OmitNullNumber(myVal).Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullNumberZeroInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[int]{}
	val.Set(1)
	v = valgo.Is(OmitNullNumber(val).Zero())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[int]{}
	nullVal.Null()
	v = valgo.Is(OmitNullNumber(nullVal).Zero())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[int]{}
	v = valgo.Is(OmitNullNumber(unsetVal).Zero())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(1))
	v = valgo.Is(OmitNullNumber(myVal).Zero())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullNumberSetValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[int]{}
	val1.Set(1)
	v = valgo.Is(OmitNullNumber(val1).Set())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	nullVal := omitnull.Val[int]{}
	nullVal.Null()
	v = valgo.Is(OmitNullNumber(nullVal).Set())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with float
	val2 := omitnull.Val[float32]{}
	val2.Set(1.0)
	v = valgo.Is(OmitNullNumber(val2).Set())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullNumberSetInvalid(t *testing.T) {
	var v *valgo.Validation

	unsetVal := omitnull.Val[int]{}
	v = valgo.Is(OmitNullNumber(unsetVal).Set())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNullNumberPassingValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[int]{}
	val.Set(1)
	v = valgo.Is(OmitNullNumber(val).Passing(func(v omitnull.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 1
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(1))
	v = valgo.Is(OmitNullNumber(myVal).Passing(func(v omitnull.Val[MyNumber]) bool {
		val, ok := v.Get()
		return ok && val == 1
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullNumberPassingInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[int]{}
	val.Set(1)
	v = valgo.Is(OmitNullNumber(val).Passing(func(v omitnull.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 2
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(1))
	v = valgo.Is(OmitNullNumber(myVal).Passing(func(v omitnull.Val[MyNumber]) bool {
		val, ok := v.Get()
		return ok && val == 2
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Test null value
	nullVal := omitnull.Val[int]{}
	nullVal.Null()
	v = valgo.Is(OmitNullNumber(nullVal).Passing(func(v omitnull.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 1
	}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Test unset value
	unsetVal := omitnull.Val[int]{}
	v = valgo.Is(OmitNullNumber(unsetVal).Passing(func(v omitnull.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 1
	}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNullNumberInSliceValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[int]{}
	val.Set(2)
	v = valgo.Is(OmitNullNumber(val).InSlice([]int{1, 2, 3}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with float
	val2 := omitnull.Val[float32]{}
	val2.Set(2.0)
	v = valgo.Is(OmitNullNumber(val2).InSlice([]float32{1.0, 2.0, 3.0}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(OmitNullNumber(myVal).InSlice([]MyNumber{1, 2, 3}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullNumberInSliceInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[int]{}
	val.Set(1)
	v = valgo.Is(OmitNullNumber(val).InSlice([]int{2, 3, 4}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[int]{}
	nullVal.Null()
	v = valgo.Is(OmitNullNumber(nullVal).InSlice([]int{2, 3, 4}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[int]{}
	v = valgo.Is(OmitNullNumber(unsetVal).InSlice([]int{2, 3, 4}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(1))
	v = valgo.Is(OmitNullNumber(myVal).InSlice([]MyNumber{2, 3, 4}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullNumberZeroOrNilValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[int]{}
	val1.Set(0)
	v = valgo.Is(OmitNullNumber(val1).ZeroOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	nullVal := omitnull.Val[int]{}
	nullVal.Null()
	v = valgo.Is(OmitNullNumber(nullVal).ZeroOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(0))
	v = valgo.Is(OmitNullNumber(myVal).ZeroOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullNumberZeroOrNilInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[int]{}
	val.Set(1)
	v = valgo.Is(OmitNullNumber(val).ZeroOrNil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])

	unsetVal := omitnull.Val[int]{}
	v = valgo.Is(OmitNullNumber(unsetVal).ZeroOrNil())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(1))
	v = valgo.Is(OmitNullNumber(myVal).ZeroOrNil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullNumberZeroOrNilOrUnsetValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[int]{}
	val1.Set(0)
	v = valgo.Is(OmitNullNumber(val1).ZeroOrNilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	nullVal := omitnull.Val[int]{}
	nullVal.Null()
	v = valgo.Is(OmitNullNumber(nullVal).ZeroOrNilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	unsetVal := omitnull.Val[int]{}
	v = valgo.Is(OmitNullNumber(unsetVal).ZeroOrNilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(0))
	v = valgo.Is(OmitNullNumber(myVal).ZeroOrNilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullNumberZeroOrNilOrUnsetInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[int]{}
	val.Set(1)
	v = valgo.Is(OmitNullNumber(val).ZeroOrNilOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(1))
	v = valgo.Is(OmitNullNumber(myVal).ZeroOrNilOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullNumberNilIsValid(t *testing.T) {
	var v *valgo.Validation

	nullVal := omitnull.Val[int]{}
	nullVal.Null()
	v = valgo.Is(OmitNullNumber(nullVal).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	nullMyVal := omitnull.Val[MyNumber]{}
	nullMyVal.Null()
	v = valgo.Is(OmitNullNumber(nullMyVal).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullNumberNilIsInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[int]{}
	val.Set(1)
	v = valgo.Is(OmitNullNumber(val).Nil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])

	unsetVal := omitnull.Val[int]{}
	v = valgo.Is(OmitNullNumber(unsetVal).Nil())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(1))
	v = valgo.Is(OmitNullNumber(myVal).Nil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullNumberNilOrUnsetValid(t *testing.T) {
	var v *valgo.Validation

	nullVal := omitnull.Val[int]{}
	nullVal.Null()
	v = valgo.Is(OmitNullNumber(nullVal).NilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	unsetVal := omitnull.Val[int]{}
	v = valgo.Is(OmitNullNumber(unsetVal).NilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	nullMyVal := omitnull.Val[MyNumber]{}
	nullMyVal.Null()
	v = valgo.Is(OmitNullNumber(nullMyVal).NilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullNumberNilOrUnsetInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[int]{}
	val.Set(1)
	v = valgo.Is(OmitNullNumber(val).NilOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(1))
	v = valgo.Is(OmitNullNumber(myVal).NilOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullNumberOrOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	val := omitnull.Val[int]{}
	val.Set(1)

	// Testing Or operation with two valid conditions
	v = valgo.Is(OmitNullNumber(val).EqualTo(1).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	v = valgo.Is(OmitNullNumber(val).EqualTo(0).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	v = valgo.Is(OmitNullNumber(val).EqualTo(1).Or().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	v = valgo.Is(OmitNullNumber(val).EqualTo(0).Or().EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	v = valgo.Is(OmitNullNumber(val).EqualTo(1).EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	v = valgo.Is(OmitNullNumber(val).Not().EqualTo(0).Or().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	v = valgo.Is(OmitNullNumber(val).Not().EqualTo(1).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	v = valgo.Is(OmitNullNumber(val).EqualTo(1).Or().EqualTo(0).Or().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	v = valgo.Is(OmitNullNumber(val).EqualTo(0).Or().EqualTo(0).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	v = valgo.Is(OmitNullNumber(val).EqualTo(0).Or().EqualTo(1).EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	v = valgo.Is(OmitNullNumber(val).EqualTo(0).Or().EqualTo(1).EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	v = valgo.Is(OmitNullNumber(val).EqualTo(1).EqualTo(1).Or().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	v = valgo.Is(OmitNullNumber(val).EqualTo(1).EqualTo(0).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullNumberOrOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	val := omitnull.Val[int]{}
	val.Set(1)

	// Testing Or operation with two valid conditions
	v = valgo.Check(OmitNullNumber(val).EqualTo(1).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	v = valgo.Check(OmitNullNumber(val).EqualTo(0).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	v = valgo.Check(OmitNullNumber(val).EqualTo(1).Or().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	v = valgo.Check(OmitNullNumber(val).EqualTo(0).Or().EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	v = valgo.Check(OmitNullNumber(val).EqualTo(1).EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	v = valgo.Check(OmitNullNumber(val).Not().EqualTo(0).Or().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	v = valgo.Check(OmitNullNumber(val).Not().EqualTo(1).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	v = valgo.Check(OmitNullNumber(val).EqualTo(1).Or().EqualTo(0).Or().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	v = valgo.Check(OmitNullNumber(val).EqualTo(0).Or().EqualTo(0).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	v = valgo.Check(OmitNullNumber(val).EqualTo(0).Or().EqualTo(1).EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	v = valgo.Check(OmitNullNumber(val).EqualTo(0).Or().EqualTo(1).EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	v = valgo.Check(OmitNullNumber(val).EqualTo(1).EqualTo(1).Or().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	v = valgo.Check(OmitNullNumber(val).EqualTo(1).EqualTo(0).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}
