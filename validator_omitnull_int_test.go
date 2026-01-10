package valgopt

import (
	"testing"

	"github.com/aarondl/opt/omitnull"
	"github.com/cohesivestack/valgo"
	"github.com/stretchr/testify/assert"
)

func TestValidatorOmitNullIntConstructor(t *testing.T) {
	val1 := omitnull.Val[int]{}
	val1.Set(1)
	v := valgo.Is(OmitNullInt(val1).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omitnull.Val[int8]{}
	val2.Set(int8(1))
	v = valgo.Is(OmitNullInt8(val2).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val3 := omitnull.Val[int16]{}
	val3.Set(int16(1))
	v = valgo.Is(OmitNullInt16(val3).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val4 := omitnull.Val[int32]{}
	val4.Set(int32(1))
	v = valgo.Is(OmitNullInt32(val4).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val5 := omitnull.Val[int64]{}
	val5.Set(int64(1))
	v = valgo.Is(OmitNullInt64(val5).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullIntNot(t *testing.T) {
	val := omitnull.Val[int]{}
	val.Set(2)
	v := valgo.Is(OmitNullInt(val).Not().EqualTo(3))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullIntEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[int]{}
	val.Set(2)
	v = valgo.Is(OmitNullInt(val).EqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(OmitNullInt(myVal).EqualTo(MyNumber(2)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullIntEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[int]{}
	val.Set(2)
	v = valgo.Is(OmitNullInt(val).EqualTo(3))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
	assert.Equal(t,
		"Value 0 must be equal to \"3\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[int]{}
	nullVal.Null()
	v = valgo.Is(OmitNullInt(nullVal).EqualTo(3))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[int]{}
	v = valgo.Is(OmitNullInt(unsetVal).EqualTo(3))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(OmitNullInt(myVal).EqualTo(MyNumber(3)))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
	assert.Equal(t,
		"Value 0 must be equal to \"3\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullIntGreaterThanValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[int]{}
	val.Set(3)
	v = valgo.Is(OmitNullInt(val).GreaterThan(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(3))
	v = valgo.Is(OmitNullInt(myVal).GreaterThan(MyNumber(2)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullIntGreaterThanInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[int]{}
	val1.Set(2)
	v = valgo.Is(OmitNullInt(val1).GreaterThan(2))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := omitnull.Val[int]{}
	val2.Set(2)
	v = valgo.Is(OmitNullInt(val2).GreaterThan(3))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"3\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[int]{}
	nullVal.Null()
	v = valgo.Is(OmitNullInt(nullVal).GreaterThan(3))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[int]{}
	v = valgo.Is(OmitNullInt(unsetVal).GreaterThan(3))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(OmitNullInt(myVal).GreaterThan(MyNumber(2)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"2\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullIntGreaterOrEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[int]{}
	val1.Set(2)
	v = valgo.Is(OmitNullInt(val1).GreaterOrEqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omitnull.Val[int]{}
	val2.Set(3)
	v = valgo.Is(OmitNullInt(val2).GreaterOrEqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(OmitNullInt(myVal).GreaterOrEqualTo(MyNumber(2)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullIntGreaterOrEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[int]{}
	val.Set(2)
	v = valgo.Is(OmitNullInt(val).GreaterOrEqualTo(3))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than or equal to \"3\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[int]{}
	nullVal.Null()
	v = valgo.Is(OmitNullInt(nullVal).GreaterOrEqualTo(3))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[int]{}
	v = valgo.Is(OmitNullInt(unsetVal).GreaterOrEqualTo(3))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(OmitNullInt(myVal).GreaterOrEqualTo(MyNumber(3)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than or equal to \"3\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullIntLessThanValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[int]{}
	val.Set(2)
	v = valgo.Is(OmitNullInt(val).LessThan(3))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(OmitNullInt(myVal).LessThan(MyNumber(3)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullIntLessThanInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[int]{}
	val1.Set(2)
	v = valgo.Is(OmitNullInt(val1).LessThan(2))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := omitnull.Val[int]{}
	val2.Set(3)
	v = valgo.Is(OmitNullInt(val2).LessThan(2))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[int]{}
	nullVal.Null()
	v = valgo.Is(OmitNullInt(nullVal).LessThan(2))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[int]{}
	v = valgo.Is(OmitNullInt(unsetVal).LessThan(2))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(OmitNullInt(myVal).LessThan(MyNumber(2)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"2\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullIntLessOrEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[int]{}
	val1.Set(2)
	v = valgo.Is(OmitNullInt(val1).LessOrEqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omitnull.Val[int]{}
	val2.Set(2)
	v = valgo.Is(OmitNullInt(val2).LessOrEqualTo(3))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(OmitNullInt(myVal).LessOrEqualTo(MyNumber(2)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullIntLessOrEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[int]{}
	val.Set(3)
	v = valgo.Is(OmitNullInt(val).LessOrEqualTo(2))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than or equal to \"2\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[int]{}
	nullVal.Null()
	v = valgo.Is(OmitNullInt(nullVal).LessOrEqualTo(2))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[int]{}
	v = valgo.Is(OmitNullInt(unsetVal).LessOrEqualTo(2))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(3))
	v = valgo.Is(OmitNullInt(myVal).LessOrEqualTo(MyNumber(2)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than or equal to \"2\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullIntBetweenValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[int]{}
	val1.Set(2)
	v = valgo.Is(OmitNullInt(val1).Between(2, 6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omitnull.Val[int]{}
	val2.Set(4)
	v = valgo.Is(OmitNullInt(val2).Between(2, 6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val3 := omitnull.Val[int]{}
	val3.Set(6)
	v = valgo.Is(OmitNullInt(val3).Between(2, 6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(OmitNullInt(myVal).Between(MyNumber(2), MyNumber(6)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullIntBetweenInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[int]{}
	val1.Set(2)
	v = valgo.Is(OmitNullInt(val1).Between(3, 6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"3\" and \"6\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := omitnull.Val[int]{}
	val2.Set(7)
	v = valgo.Is(OmitNullInt(val2).Between(3, 6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"3\" and \"6\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[int]{}
	nullVal.Null()
	v = valgo.Is(OmitNullInt(nullVal).Between(3, 6))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[int]{}
	v = valgo.Is(OmitNullInt(unsetVal).Between(3, 6))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(OmitNullInt(myVal).Between(MyNumber(3), MyNumber(6)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"3\" and \"6\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullIntZeroValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[int]{}
	val.Set(0)
	v = valgo.Is(OmitNullInt(val).Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(0))
	v = valgo.Is(OmitNullInt(myVal).Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullIntZeroInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[int]{}
	val.Set(1)
	v = valgo.Is(OmitNullInt(val).Zero())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[int]{}
	nullVal.Null()
	v = valgo.Is(OmitNullInt(nullVal).Zero())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[int]{}
	v = valgo.Is(OmitNullInt(unsetVal).Zero())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(1))
	v = valgo.Is(OmitNullInt(myVal).Zero())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullIntSetValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[int]{}
	val1.Set(1)
	v = valgo.Is(OmitNullInt(val1).Set())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	nullVal := omitnull.Val[int]{}
	nullVal.Null()
	v = valgo.Is(OmitNullInt(nullVal).Set())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullIntSetInvalid(t *testing.T) {
	var v *valgo.Validation

	unsetVal := omitnull.Val[int]{}
	v = valgo.Is(OmitNullInt(unsetVal).Set())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNullIntPositiveValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[int]{}
	val.Set(1)
	v = valgo.Is(OmitNullInt(val).Positive())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullIntPositiveInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[int]{}
	val1.Set(0)
	v = valgo.Is(OmitNullInt(val1).Positive())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be positive",
		v.Errors()["value_0"].Messages()[0])

	val2 := omitnull.Val[int]{}
	val2.Set(-1)
	v = valgo.Is(OmitNullInt(val2).Positive())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be positive",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[int]{}
	nullVal.Null()
	v = valgo.Is(OmitNullInt(nullVal).Positive())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[int]{}
	v = valgo.Is(OmitNullInt(unsetVal).Positive())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNullIntNegativeValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[int]{}
	val.Set(-1)
	v = valgo.Is(OmitNullInt(val).Negative())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullIntNegativeInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[int]{}
	val1.Set(0)
	v = valgo.Is(OmitNullInt(val1).Negative())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be negative",
		v.Errors()["value_0"].Messages()[0])

	val2 := omitnull.Val[int]{}
	val2.Set(1)
	v = valgo.Is(OmitNullInt(val2).Negative())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be negative",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[int]{}
	nullVal.Null()
	v = valgo.Is(OmitNullInt(nullVal).Negative())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[int]{}
	v = valgo.Is(OmitNullInt(unsetVal).Negative())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNullIntPassingValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[int]{}
	val.Set(2)
	v = valgo.Is(OmitNullInt(val).Passing(func(v omitnull.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 2
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(OmitNullInt(myVal).Passing(func(v omitnull.Val[MyNumber]) bool {
		val, ok := v.Get()
		return ok && val == 2
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullIntPassingInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[int]{}
	val.Set(1)
	v = valgo.Is(OmitNullInt(val).Passing(func(v omitnull.Val[int]) bool {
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
	v = valgo.Is(OmitNullInt(myVal).Passing(func(v omitnull.Val[MyNumber]) bool {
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
	v = valgo.Is(OmitNullInt(nullVal).Passing(func(v omitnull.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 1
	}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Test unset value
	unsetVal := omitnull.Val[int]{}
	v = valgo.Is(OmitNullInt(unsetVal).Passing(func(v omitnull.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 1
	}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNullIntInSliceValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[int]{}
	val.Set(2)
	v = valgo.Is(OmitNullInt(val).InSlice([]int{1, 2, 3}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(OmitNullInt(myVal).InSlice([]MyNumber{1, 2, 3}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullIntInSliceInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[int]{}
	val.Set(1)
	v = valgo.Is(OmitNullInt(val).InSlice([]int{2, 3, 4}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[int]{}
	nullVal.Null()
	v = valgo.Is(OmitNullInt(nullVal).InSlice([]int{2, 3, 4}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[int]{}
	v = valgo.Is(OmitNullInt(unsetVal).InSlice([]int{2, 3, 4}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(1))
	v = valgo.Is(OmitNullInt(myVal).InSlice([]MyNumber{2, 3, 4}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullIntZeroOrNilValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[int]{}
	val1.Set(0)
	v = valgo.Is(OmitNullInt(val1).ZeroOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	nullVal := omitnull.Val[int]{}
	nullVal.Null()
	v = valgo.Is(OmitNullInt(nullVal).ZeroOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(0))
	v = valgo.Is(OmitNullInt(myVal).ZeroOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullIntZeroOrNilInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[int]{}
	val.Set(1)
	v = valgo.Is(OmitNullInt(val).ZeroOrNil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])

	unsetVal := omitnull.Val[int]{}
	v = valgo.Is(OmitNullInt(unsetVal).ZeroOrNil())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(1))
	v = valgo.Is(OmitNullInt(myVal).ZeroOrNil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullIntZeroOrNilOrUnsetValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[int]{}
	val1.Set(0)
	v = valgo.Is(OmitNullInt(val1).ZeroOrNilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	nullVal := omitnull.Val[int]{}
	nullVal.Null()
	v = valgo.Is(OmitNullInt(nullVal).ZeroOrNilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	unsetVal := omitnull.Val[int]{}
	v = valgo.Is(OmitNullInt(unsetVal).ZeroOrNilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(0))
	v = valgo.Is(OmitNullInt(myVal).ZeroOrNilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullIntZeroOrNilOrUnsetInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[int]{}
	val.Set(1)
	v = valgo.Is(OmitNullInt(val).ZeroOrNilOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(1))
	v = valgo.Is(OmitNullInt(myVal).ZeroOrNilOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullIntNilIsValid(t *testing.T) {
	var v *valgo.Validation

	nullVal := omitnull.Val[int]{}
	nullVal.Null()
	v = valgo.Is(OmitNullInt(nullVal).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	nullMyVal := omitnull.Val[MyNumber]{}
	nullMyVal.Null()
	v = valgo.Is(OmitNullInt(nullMyVal).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullIntNilIsInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[int]{}
	val.Set(1)
	v = valgo.Is(OmitNullInt(val).Nil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])

	unsetVal := omitnull.Val[int]{}
	v = valgo.Is(OmitNullInt(unsetVal).Nil())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(1))
	v = valgo.Is(OmitNullInt(myVal).Nil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullIntNilOrUnsetValid(t *testing.T) {
	var v *valgo.Validation

	nullVal := omitnull.Val[int]{}
	nullVal.Null()
	v = valgo.Is(OmitNullInt(nullVal).NilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	unsetVal := omitnull.Val[int]{}
	v = valgo.Is(OmitNullInt(unsetVal).NilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	nullMyVal := omitnull.Val[MyNumber]{}
	nullMyVal.Null()
	v = valgo.Is(OmitNullInt(nullMyVal).NilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullIntNilOrUnsetInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[int]{}
	val.Set(1)
	v = valgo.Is(OmitNullInt(val).NilOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyNumber int
	myVal := omitnull.Val[MyNumber]{}
	myVal.Set(MyNumber(1))
	v = valgo.Is(OmitNullInt(myVal).NilOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullIntOrOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	val := omitnull.Val[int]{}
	val.Set(1)

	// Testing Or operation with two valid conditions
	v = valgo.Is(OmitNullInt(val).EqualTo(1).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	v = valgo.Is(OmitNullInt(val).EqualTo(0).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	v = valgo.Is(OmitNullInt(val).EqualTo(1).Or().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	v = valgo.Is(OmitNullInt(val).EqualTo(0).Or().EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	v = valgo.Is(OmitNullInt(val).EqualTo(1).EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	v = valgo.Is(OmitNullInt(val).Not().EqualTo(0).Or().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	v = valgo.Is(OmitNullInt(val).Not().EqualTo(1).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	v = valgo.Is(OmitNullInt(val).EqualTo(1).Or().EqualTo(0).Or().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	v = valgo.Is(OmitNullInt(val).EqualTo(0).Or().EqualTo(0).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	v = valgo.Is(OmitNullInt(val).EqualTo(0).Or().EqualTo(1).EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	v = valgo.Is(OmitNullInt(val).EqualTo(0).Or().EqualTo(1).EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	v = valgo.Is(OmitNullInt(val).EqualTo(1).EqualTo(1).Or().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	v = valgo.Is(OmitNullInt(val).EqualTo(1).EqualTo(0).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullIntOrOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	val := omitnull.Val[int]{}
	val.Set(1)

	// Testing Or operation with two valid conditions
	v = valgo.Check(OmitNullInt(val).EqualTo(1).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	v = valgo.Check(OmitNullInt(val).EqualTo(0).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	v = valgo.Check(OmitNullInt(val).EqualTo(1).Or().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	v = valgo.Check(OmitNullInt(val).EqualTo(0).Or().EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	v = valgo.Check(OmitNullInt(val).EqualTo(1).EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	v = valgo.Check(OmitNullInt(val).Not().EqualTo(0).Or().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	v = valgo.Check(OmitNullInt(val).Not().EqualTo(1).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	v = valgo.Check(OmitNullInt(val).EqualTo(1).Or().EqualTo(0).Or().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	v = valgo.Check(OmitNullInt(val).EqualTo(0).Or().EqualTo(0).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	v = valgo.Check(OmitNullInt(val).EqualTo(0).Or().EqualTo(1).EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	v = valgo.Check(OmitNullInt(val).EqualTo(0).Or().EqualTo(1).EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	v = valgo.Check(OmitNullInt(val).EqualTo(1).EqualTo(1).Or().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	v = valgo.Check(OmitNullInt(val).EqualTo(1).EqualTo(0).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}
