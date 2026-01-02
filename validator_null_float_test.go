package valgopt

import (
	"math"
	"testing"

	"github.com/aarondl/opt/null"
	"github.com/cohesivestack/valgo"
	"github.com/stretchr/testify/assert"
)

func TestValidatorNullFloatConstructor(t *testing.T) {
	val1 := null.Val[float32]{}
	val1.Set(1.0)
	v := valgo.Is(NullFloat32(val1).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := null.Val[float64]{}
	val2.Set(1.0)
	v = valgo.Is(NullFloat64(val2).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullFloatNot(t *testing.T) {
	val := null.Val[float32]{}
	val.Set(2.0)
	v := valgo.Is(NullFloat32(val).Not().EqualTo(3.0))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullFloatEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[float32]{}
	val.Set(2.0)
	v = valgo.Is(NullFloat32(val).EqualTo(2.0))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := null.Val[MyFloat]{}
	myVal.Set(MyFloat(2.0))
	v = valgo.Is(NullFloat32(myVal).EqualTo(MyFloat(2.0)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullFloatEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[float32]{}
	val.Set(2.0)
	v = valgo.Is(NullFloat32(val).EqualTo(3.0))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
	assert.Equal(t,
		"Value 0 must be equal to \"3\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[float32]{}
	v = valgo.Is(NullFloat32(nullVal).EqualTo(3.0))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := null.Val[MyFloat]{}
	myVal.Set(MyFloat(2.0))
	v = valgo.Is(NullFloat32(myVal).EqualTo(MyFloat(3.0)))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
	assert.Equal(t,
		"Value 0 must be equal to \"3\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullFloatGreaterThanValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[float32]{}
	val.Set(3.0)
	v = valgo.Is(NullFloat32(val).GreaterThan(2.0))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := null.Val[MyFloat]{}
	myVal.Set(MyFloat(3.0))
	v = valgo.Is(NullFloat32(myVal).GreaterThan(MyFloat(2.0)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullFloatGreaterThanInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[float32]{}
	val1.Set(2.0)
	v = valgo.Is(NullFloat32(val1).GreaterThan(2.0))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := null.Val[float32]{}
	val2.Set(2.0)
	v = valgo.Is(NullFloat32(val2).GreaterThan(3.0))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"3\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[float32]{}
	v = valgo.Is(NullFloat32(nullVal).GreaterThan(3.0))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := null.Val[MyFloat]{}
	myVal.Set(MyFloat(2.0))
	v = valgo.Is(NullFloat32(myVal).GreaterThan(MyFloat(2.0)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"2\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullFloatGreaterOrEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[float32]{}
	val1.Set(2.0)
	v = valgo.Is(NullFloat32(val1).GreaterOrEqualTo(2.0))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := null.Val[float32]{}
	val2.Set(3.0)
	v = valgo.Is(NullFloat32(val2).GreaterOrEqualTo(2.0))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := null.Val[MyFloat]{}
	myVal.Set(MyFloat(2.0))
	v = valgo.Is(NullFloat32(myVal).GreaterOrEqualTo(MyFloat(2.0)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullFloatGreaterOrEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[float32]{}
	val.Set(2.0)
	v = valgo.Is(NullFloat32(val).GreaterOrEqualTo(3.0))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than or equal to \"3\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[float32]{}
	v = valgo.Is(NullFloat32(nullVal).GreaterOrEqualTo(3.0))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := null.Val[MyFloat]{}
	myVal.Set(MyFloat(2.0))
	v = valgo.Is(NullFloat32(myVal).GreaterOrEqualTo(MyFloat(3.0)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than or equal to \"3\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullFloatLessThanValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[float32]{}
	val.Set(2.0)
	v = valgo.Is(NullFloat32(val).LessThan(3.0))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := null.Val[MyFloat]{}
	myVal.Set(MyFloat(2.0))
	v = valgo.Is(NullFloat32(myVal).LessThan(MyFloat(3.0)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullFloatLessThanInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[float32]{}
	val1.Set(2.0)
	v = valgo.Is(NullFloat32(val1).LessThan(2.0))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := null.Val[float32]{}
	val2.Set(3.0)
	v = valgo.Is(NullFloat32(val2).LessThan(2.0))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[float32]{}
	v = valgo.Is(NullFloat32(nullVal).LessThan(2.0))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := null.Val[MyFloat]{}
	myVal.Set(MyFloat(2.0))
	v = valgo.Is(NullFloat32(myVal).LessThan(MyFloat(2.0)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"2\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullFloatLessOrEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[float32]{}
	val1.Set(2.0)
	v = valgo.Is(NullFloat32(val1).LessOrEqualTo(2.0))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := null.Val[float32]{}
	val2.Set(2.0)
	v = valgo.Is(NullFloat32(val2).LessOrEqualTo(3.0))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := null.Val[MyFloat]{}
	myVal.Set(MyFloat(2.0))
	v = valgo.Is(NullFloat32(myVal).LessOrEqualTo(MyFloat(2.0)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullFloatLessOrEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[float32]{}
	val.Set(3.0)
	v = valgo.Is(NullFloat32(val).LessOrEqualTo(2.0))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than or equal to \"2\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[float32]{}
	v = valgo.Is(NullFloat32(nullVal).LessOrEqualTo(2.0))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := null.Val[MyFloat]{}
	myVal.Set(MyFloat(3.0))
	v = valgo.Is(NullFloat32(myVal).LessOrEqualTo(MyFloat(2.0)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than or equal to \"2\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullFloatBetweenValid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[float32]{}
	val1.Set(2.0)
	v = valgo.Is(NullFloat32(val1).Between(2.0, 6.0))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := null.Val[float32]{}
	val2.Set(4.0)
	v = valgo.Is(NullFloat32(val2).Between(2.0, 6.0))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val3 := null.Val[float32]{}
	val3.Set(6.0)
	v = valgo.Is(NullFloat32(val3).Between(2.0, 6.0))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := null.Val[MyFloat]{}
	myVal.Set(MyFloat(2.0))
	v = valgo.Is(NullFloat32(myVal).Between(MyFloat(2.0), MyFloat(6.0)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullFloatBetweenInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[float32]{}
	val1.Set(2.0)
	v = valgo.Is(NullFloat32(val1).Between(3.0, 6.0))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"3\" and \"6\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := null.Val[float32]{}
	val2.Set(7.0)
	v = valgo.Is(NullFloat32(val2).Between(3.0, 6.0))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"3\" and \"6\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[float32]{}
	v = valgo.Is(NullFloat32(nullVal).Between(3.0, 6.0))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := null.Val[MyFloat]{}
	myVal.Set(MyFloat(2.0))
	v = valgo.Is(NullFloat32(myVal).Between(MyFloat(3.0), MyFloat(6.0)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"3\" and \"6\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullFloatZeroValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[float32]{}
	val.Set(0.0)
	v = valgo.Is(NullFloat32(val).Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := null.Val[MyFloat]{}
	myVal.Set(MyFloat(0.0))
	v = valgo.Is(NullFloat32(myVal).Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullFloatZeroInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[float32]{}
	val.Set(1.0)
	v = valgo.Is(NullFloat32(val).Zero())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[float32]{}
	v = valgo.Is(NullFloat32(nullVal).Zero())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := null.Val[MyFloat]{}
	myVal.Set(MyFloat(1.0))
	v = valgo.Is(NullFloat32(myVal).Zero())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullFloatZeroOrNilValid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[float32]{}
	val1.Set(0.0)
	v = valgo.Is(NullFloat32(val1).ZeroOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	nullVal := null.Val[float32]{}
	v = valgo.Is(NullFloat32(nullVal).ZeroOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := null.Val[MyFloat]{}
	myVal.Set(MyFloat(0.0))
	v = valgo.Is(NullFloat32(myVal).ZeroOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullFloatZeroOrNilInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[float32]{}
	val.Set(1.0)
	v = valgo.Is(NullFloat32(val).ZeroOrNil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyFloat float32
	myVal := null.Val[MyFloat]{}
	myVal.Set(MyFloat(1.0))
	v = valgo.Is(NullFloat32(myVal).ZeroOrNil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullFloatPositiveValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[float32]{}
	val.Set(1.0)
	v = valgo.Is(NullFloat32(val).Positive())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullFloatPositiveInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[float32]{}
	val1.Set(0.0)
	v = valgo.Is(NullFloat32(val1).Positive())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be positive",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[float32]{}
	v = valgo.Is(NullFloat32(nullVal).Positive())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullFloatNegativeValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[float32]{}
	val.Set(-1.0)
	v = valgo.Is(NullFloat32(val).Negative())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullFloatNegativeInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[float32]{}
	val1.Set(0.0)
	v = valgo.Is(NullFloat32(val1).Negative())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be negative",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[float32]{}
	v = valgo.Is(NullFloat32(nullVal).Negative())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullFloatPassingValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[float32]{}
	val.Set(2.0)
	v = valgo.Is(NullFloat32(val).Passing(func(v null.Val[float32]) bool {
		val, ok := v.Get()
		return ok && val == 2.0
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := null.Val[MyFloat]{}
	myVal.Set(MyFloat(2.0))
	v = valgo.Is(NullFloat32(myVal).Passing(func(v null.Val[MyFloat]) bool {
		val, ok := v.Get()
		return ok && val == 2.0
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullFloatPassingInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[float32]{}
	val.Set(1.0)
	v = valgo.Is(NullFloat32(val).Passing(func(v null.Val[float32]) bool {
		val, ok := v.Get()
		return ok && val == 2.0
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyFloat float32
	myVal := null.Val[MyFloat]{}
	myVal.Set(MyFloat(1.0))
	v = valgo.Is(NullFloat32(myVal).Passing(func(v null.Val[MyFloat]) bool {
		val, ok := v.Get()
		return ok && val == 2.0
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Test null value
	nullVal := null.Val[float32]{}
	v = valgo.Is(NullFloat32(nullVal).Passing(func(v null.Val[float32]) bool {
		val, ok := v.Get()
		return ok && val == 1.0
	}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullFloatInSliceValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[float32]{}
	val.Set(2.0)
	v = valgo.Is(NullFloat32(val).InSlice([]float32{1.0, 2.0, 3.0}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := null.Val[MyFloat]{}
	myVal.Set(MyFloat(2.0))
	v = valgo.Is(NullFloat32(myVal).InSlice([]MyFloat{1.0, 2.0, 3.0}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullFloatInSliceInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[float32]{}
	val.Set(1.0)
	v = valgo.Is(NullFloat32(val).InSlice([]float32{2.0, 3.0, 4.0}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[float32]{}
	v = valgo.Is(NullFloat32(nullVal).InSlice([]float32{2.0, 3.0, 4.0}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := null.Val[MyFloat]{}
	myVal.Set(MyFloat(1.0))
	v = valgo.Is(NullFloat32(myVal).InSlice([]MyFloat{2.0, 3.0, 4.0}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullFloatNaNValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[float32]{}
	val.Set(float32(math.NaN()))
	v = valgo.Is(NullFloat32(val).NaN())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullFloatNaNInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[float32]{}
	val.Set(1.0)
	v = valgo.Is(NullFloat32(val).NaN())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	nullVal := null.Val[float32]{}
	v = valgo.Is(NullFloat32(nullVal).NaN())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullFloatInfiniteValid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[float32]{}
	val1.Set(float32(math.Inf(1)))
	v = valgo.Is(NullFloat32(val1).Infinite())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := null.Val[float32]{}
	val2.Set(float32(math.Inf(-1)))
	v = valgo.Is(NullFloat32(val2).Infinite())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullFloatInfiniteInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[float32]{}
	val.Set(1.0)
	v = valgo.Is(NullFloat32(val).Infinite())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	nullVal := null.Val[float32]{}
	v = valgo.Is(NullFloat32(nullVal).Infinite())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullFloatFiniteValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[float32]{}
	val.Set(3.14)
	v = valgo.Is(NullFloat32(val).Finite())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullFloatFiniteInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[float32]{}
	val1.Set(float32(math.NaN()))
	v = valgo.Is(NullFloat32(val1).Finite())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	val2 := null.Val[float32]{}
	val2.Set(float32(math.Inf(1)))
	v = valgo.Is(NullFloat32(val2).Finite())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	nullVal := null.Val[float32]{}
	v = valgo.Is(NullFloat32(nullVal).Finite())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullFloatNilIsValid(t *testing.T) {
	var v *valgo.Validation

	nullVal := null.Val[float32]{}
	v = valgo.Is(NullFloat32(nullVal).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	nullMyVal := null.Val[MyFloat]{}
	v = valgo.Is(NullFloat32(nullMyVal).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullFloatNilIsInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[float32]{}
	val.Set(1.0)
	v = valgo.Is(NullFloat32(val).Nil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyFloat float32
	myVal := null.Val[MyFloat]{}
	myVal.Set(MyFloat(1.0))
	v = valgo.Is(NullFloat32(myVal).Nil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullFloatOrOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	val := null.Val[float32]{}
	val.Set(1.0)

	// Testing Or operation with two valid conditions
	v = valgo.Is(NullFloat32(val).EqualTo(1.0).Or().EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	v = valgo.Is(NullFloat32(val).EqualTo(0.0).Or().EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	v = valgo.Is(NullFloat32(val).EqualTo(1.0).Or().EqualTo(0.0))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	v = valgo.Is(NullFloat32(val).EqualTo(0.0).Or().EqualTo(0.0))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	v = valgo.Is(NullFloat32(val).EqualTo(1.0).EqualTo(0.0))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	v = valgo.Is(NullFloat32(val).Not().EqualTo(0.0).Or().EqualTo(0.0))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	v = valgo.Is(NullFloat32(val).Not().EqualTo(1.0).Or().EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	v = valgo.Is(NullFloat32(val).EqualTo(1.0).Or().EqualTo(0.0).Or().EqualTo(0.0))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	v = valgo.Is(NullFloat32(val).EqualTo(0.0).Or().EqualTo(0.0).Or().EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	v = valgo.Is(NullFloat32(val).EqualTo(0.0).Or().EqualTo(1.0).EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	v = valgo.Is(NullFloat32(val).EqualTo(0.0).Or().EqualTo(1.0).EqualTo(0.0))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	v = valgo.Is(NullFloat32(val).EqualTo(1.0).EqualTo(1.0).Or().EqualTo(0.0))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	v = valgo.Is(NullFloat32(val).EqualTo(1.0).EqualTo(0.0).Or().EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullFloatOrOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	val := null.Val[float32]{}
	val.Set(1.0)

	// Testing Or operation with two valid conditions
	v = valgo.Check(NullFloat32(val).EqualTo(1.0).Or().EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	v = valgo.Check(NullFloat32(val).EqualTo(0.0).Or().EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	v = valgo.Check(NullFloat32(val).EqualTo(1.0).Or().EqualTo(0.0))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	v = valgo.Check(NullFloat32(val).EqualTo(0.0).Or().EqualTo(0.0))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	v = valgo.Check(NullFloat32(val).EqualTo(1.0).EqualTo(0.0))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	v = valgo.Check(NullFloat32(val).Not().EqualTo(0.0).Or().EqualTo(0.0))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	v = valgo.Check(NullFloat32(val).Not().EqualTo(1.0).Or().EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	v = valgo.Check(NullFloat32(val).EqualTo(1.0).Or().EqualTo(0.0).Or().EqualTo(0.0))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	v = valgo.Check(NullFloat32(val).EqualTo(0.0).Or().EqualTo(0.0).Or().EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	v = valgo.Check(NullFloat32(val).EqualTo(0.0).Or().EqualTo(1.0).EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	v = valgo.Check(NullFloat32(val).EqualTo(0.0).Or().EqualTo(1.0).EqualTo(0.0))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	v = valgo.Check(NullFloat32(val).EqualTo(1.0).EqualTo(1.0).Or().EqualTo(0.0))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	v = valgo.Check(NullFloat32(val).EqualTo(1.0).EqualTo(0.0).Or().EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullFloatOrElseOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	val := null.Val[float32]{}
	val.Set(1.0)

	// Testing OrElse operation with left valid (short-circuits, right not evaluated)
	v = valgo.Is(NullFloat32(val).EqualTo(1.0).OrElse().EqualTo(0.0))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with left invalid (right is evaluated and passes)
	v = valgo.Is(NullFloat32(val).EqualTo(0.0).OrElse().EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with both invalid
	v = valgo.Is(NullFloat32(val).EqualTo(0.0).OrElse().EqualTo(0.0))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing OrElse with Nil (left succeeds, short-circuits)
	nullVal := null.Val[float32]{}
	v = valgo.Is(NullFloat32(nullVal).Nil().OrElse().EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse with Nil (left fails, right is evaluated)
	val2 := null.Val[float32]{}
	val2.Set(1.0)
	v = valgo.Is(NullFloat32(val2).Nil().OrElse().EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C == A OR (B AND C)
	v = valgo.Is(NullFloat32(val).EqualTo(1.0).OrElse().EqualTo(1.0).EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C evaluated)
	v = valgo.Is(NullFloat32(val).EqualTo(0.0).OrElse().EqualTo(1.0).EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, false || (_true && true), v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C fails)
	v = valgo.Is(NullFloat32(val).EqualTo(0.0).OrElse().EqualTo(1.0).EqualTo(0.0))
	assert.False(t, v.Valid())
	assert.Equal(t, false || (true && false), v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullFloatOrElseOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	val := null.Val[float32]{}
	val.Set(1.0)

	// Testing OrElse operation with left valid (short-circuits, right not evaluated)
	v = valgo.Check(NullFloat32(val).EqualTo(1.0).OrElse().EqualTo(0.0))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with left invalid (right is evaluated and passes)
	v = valgo.Check(NullFloat32(val).EqualTo(0.0).OrElse().EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with both invalid
	v = valgo.Check(NullFloat32(val).EqualTo(0.0).OrElse().EqualTo(0.0))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing OrElse with Nil (left succeeds, short-circuits)
	nullVal := null.Val[float32]{}
	v = valgo.Check(NullFloat32(nullVal).Nil().OrElse().EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse with Nil (left fails, right is evaluated)
	val2 := null.Val[float32]{}
	val2.Set(1.0)
	v = valgo.Check(NullFloat32(val2).Nil().OrElse().EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C == A OR (B AND C)
	v = valgo.Check(NullFloat32(val).EqualTo(1.0).OrElse().EqualTo(1.0).EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C evaluated)
	v = valgo.Check(NullFloat32(val).EqualTo(0.0).OrElse().EqualTo(1.0).EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, false || (_true && true), v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C fails)
	v = valgo.Check(NullFloat32(val).EqualTo(0.0).OrElse().EqualTo(1.0).EqualTo(0.0))
	assert.False(t, v.Valid())
	assert.Equal(t, false || (true && false), v.Valid())
	assert.NotEmpty(t, v.Errors())
}
