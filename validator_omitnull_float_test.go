package valgopt

import (
	"math"
	"testing"

	"github.com/aarondl/opt/omitnull"
	"github.com/cohesivestack/valgo"
	"github.com/stretchr/testify/assert"
)

func TestValidatorOmitNullFloatConstructor(t *testing.T) {
	val1 := omitnull.Val[float32]{}
	val1.Set(1.0)
	v := valgo.Is(OmitNullFloat32(val1).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omitnull.Val[float64]{}
	val2.Set(1.0)
	v = valgo.Is(OmitNullFloat64(val2).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullFloatNot(t *testing.T) {
	val := omitnull.Val[float32]{}
	val.Set(2.0)
	v := valgo.Is(OmitNullFloat32(val).Not().EqualTo(3.0))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullFloatEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[float32]{}
	val.Set(2.0)
	v = valgo.Is(OmitNullFloat32(val).EqualTo(2.0))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := omitnull.Val[MyFloat]{}
	myVal.Set(MyFloat(2.0))
	v = valgo.Is(OmitNullFloat32(myVal).EqualTo(MyFloat(2.0)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullFloatEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[float32]{}
	val.Set(2.0)
	v = valgo.Is(OmitNullFloat32(val).EqualTo(3.0))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
	assert.Equal(t,
		"Value 0 must be equal to \"3\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[float32]{}
	nullVal.Null()
	v = valgo.Is(OmitNullFloat32(nullVal).EqualTo(3.0))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[float32]{}
	v = valgo.Is(OmitNullFloat32(unsetVal).EqualTo(3.0))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := omitnull.Val[MyFloat]{}
	myVal.Set(MyFloat(2.0))
	v = valgo.Is(OmitNullFloat32(myVal).EqualTo(MyFloat(3.0)))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
	assert.Equal(t,
		"Value 0 must be equal to \"3\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullFloatGreaterThanValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[float32]{}
	val.Set(3.0)
	v = valgo.Is(OmitNullFloat32(val).GreaterThan(2.0))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := omitnull.Val[MyFloat]{}
	myVal.Set(MyFloat(3.0))
	v = valgo.Is(OmitNullFloat32(myVal).GreaterThan(MyFloat(2.0)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullFloatGreaterThanInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[float32]{}
	val1.Set(2.0)
	v = valgo.Is(OmitNullFloat32(val1).GreaterThan(2.0))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := omitnull.Val[float32]{}
	val2.Set(2.0)
	v = valgo.Is(OmitNullFloat32(val2).GreaterThan(3.0))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"3\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[float32]{}
	nullVal.Null()
	v = valgo.Is(OmitNullFloat32(nullVal).GreaterThan(3.0))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[float32]{}
	v = valgo.Is(OmitNullFloat32(unsetVal).GreaterThan(3.0))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := omitnull.Val[MyFloat]{}
	myVal.Set(MyFloat(2.0))
	v = valgo.Is(OmitNullFloat32(myVal).GreaterThan(MyFloat(2.0)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"2\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullFloatGreaterOrEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[float32]{}
	val1.Set(2.0)
	v = valgo.Is(OmitNullFloat32(val1).GreaterOrEqualTo(2.0))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omitnull.Val[float32]{}
	val2.Set(3.0)
	v = valgo.Is(OmitNullFloat32(val2).GreaterOrEqualTo(2.0))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := omitnull.Val[MyFloat]{}
	myVal.Set(MyFloat(2.0))
	v = valgo.Is(OmitNullFloat32(myVal).GreaterOrEqualTo(MyFloat(2.0)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullFloatGreaterOrEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[float32]{}
	val.Set(2.0)
	v = valgo.Is(OmitNullFloat32(val).GreaterOrEqualTo(3.0))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than or equal to \"3\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[float32]{}
	nullVal.Null()
	v = valgo.Is(OmitNullFloat32(nullVal).GreaterOrEqualTo(3.0))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[float32]{}
	v = valgo.Is(OmitNullFloat32(unsetVal).GreaterOrEqualTo(3.0))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := omitnull.Val[MyFloat]{}
	myVal.Set(MyFloat(2.0))
	v = valgo.Is(OmitNullFloat32(myVal).GreaterOrEqualTo(MyFloat(3.0)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than or equal to \"3\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullFloatLessThanValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[float32]{}
	val.Set(2.0)
	v = valgo.Is(OmitNullFloat32(val).LessThan(3.0))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := omitnull.Val[MyFloat]{}
	myVal.Set(MyFloat(2.0))
	v = valgo.Is(OmitNullFloat32(myVal).LessThan(MyFloat(3.0)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullFloatLessThanInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[float32]{}
	val1.Set(2.0)
	v = valgo.Is(OmitNullFloat32(val1).LessThan(2.0))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := omitnull.Val[float32]{}
	val2.Set(3.0)
	v = valgo.Is(OmitNullFloat32(val2).LessThan(2.0))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[float32]{}
	nullVal.Null()
	v = valgo.Is(OmitNullFloat32(nullVal).LessThan(2.0))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[float32]{}
	v = valgo.Is(OmitNullFloat32(unsetVal).LessThan(2.0))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := omitnull.Val[MyFloat]{}
	myVal.Set(MyFloat(2.0))
	v = valgo.Is(OmitNullFloat32(myVal).LessThan(MyFloat(2.0)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"2\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullFloatLessOrEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[float32]{}
	val1.Set(2.0)
	v = valgo.Is(OmitNullFloat32(val1).LessOrEqualTo(2.0))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omitnull.Val[float32]{}
	val2.Set(2.0)
	v = valgo.Is(OmitNullFloat32(val2).LessOrEqualTo(3.0))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := omitnull.Val[MyFloat]{}
	myVal.Set(MyFloat(2.0))
	v = valgo.Is(OmitNullFloat32(myVal).LessOrEqualTo(MyFloat(2.0)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullFloatLessOrEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[float32]{}
	val.Set(3.0)
	v = valgo.Is(OmitNullFloat32(val).LessOrEqualTo(2.0))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than or equal to \"2\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[float32]{}
	nullVal.Null()
	v = valgo.Is(OmitNullFloat32(nullVal).LessOrEqualTo(2.0))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[float32]{}
	v = valgo.Is(OmitNullFloat32(unsetVal).LessOrEqualTo(2.0))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := omitnull.Val[MyFloat]{}
	myVal.Set(MyFloat(3.0))
	v = valgo.Is(OmitNullFloat32(myVal).LessOrEqualTo(MyFloat(2.0)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than or equal to \"2\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullFloatBetweenValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[float32]{}
	val1.Set(2.0)
	v = valgo.Is(OmitNullFloat32(val1).Between(2.0, 6.0))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omitnull.Val[float32]{}
	val2.Set(4.0)
	v = valgo.Is(OmitNullFloat32(val2).Between(2.0, 6.0))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val3 := omitnull.Val[float32]{}
	val3.Set(6.0)
	v = valgo.Is(OmitNullFloat32(val3).Between(2.0, 6.0))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := omitnull.Val[MyFloat]{}
	myVal.Set(MyFloat(2.0))
	v = valgo.Is(OmitNullFloat32(myVal).Between(MyFloat(2.0), MyFloat(6.0)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullFloatBetweenInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[float32]{}
	val1.Set(2.0)
	v = valgo.Is(OmitNullFloat32(val1).Between(3.0, 6.0))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"3\" and \"6\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := omitnull.Val[float32]{}
	val2.Set(7.0)
	v = valgo.Is(OmitNullFloat32(val2).Between(3.0, 6.0))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"3\" and \"6\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[float32]{}
	nullVal.Null()
	v = valgo.Is(OmitNullFloat32(nullVal).Between(3.0, 6.0))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[float32]{}
	v = valgo.Is(OmitNullFloat32(unsetVal).Between(3.0, 6.0))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := omitnull.Val[MyFloat]{}
	myVal.Set(MyFloat(2.0))
	v = valgo.Is(OmitNullFloat32(myVal).Between(MyFloat(3.0), MyFloat(6.0)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"3\" and \"6\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullFloatZeroValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[float32]{}
	val.Set(0.0)
	v = valgo.Is(OmitNullFloat32(val).Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := omitnull.Val[MyFloat]{}
	myVal.Set(MyFloat(0.0))
	v = valgo.Is(OmitNullFloat32(myVal).Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullFloatZeroInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[float32]{}
	val.Set(1.0)
	v = valgo.Is(OmitNullFloat32(val).Zero())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[float32]{}
	nullVal.Null()
	v = valgo.Is(OmitNullFloat32(nullVal).Zero())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[float32]{}
	v = valgo.Is(OmitNullFloat32(unsetVal).Zero())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := omitnull.Val[MyFloat]{}
	myVal.Set(MyFloat(1.0))
	v = valgo.Is(OmitNullFloat32(myVal).Zero())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullFloatSetValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[float32]{}
	val1.Set(1.0)
	v = valgo.Is(OmitNullFloat32(val1).Set())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	nullVal := omitnull.Val[float32]{}
	nullVal.Null()
	v = valgo.Is(OmitNullFloat32(nullVal).Set())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullFloatSetInvalid(t *testing.T) {
	var v *valgo.Validation

	unsetVal := omitnull.Val[float32]{}
	v = valgo.Is(OmitNullFloat32(unsetVal).Set())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNullFloatPositiveValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[float32]{}
	val.Set(1.0)
	v = valgo.Is(OmitNullFloat32(val).Positive())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullFloatPositiveInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[float32]{}
	val1.Set(0.0)
	v = valgo.Is(OmitNullFloat32(val1).Positive())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be positive",
		v.Errors()["value_0"].Messages()[0])

	val2 := omitnull.Val[float32]{}
	val2.Set(-1.0)
	v = valgo.Is(OmitNullFloat32(val2).Positive())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be positive",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[float32]{}
	nullVal.Null()
	v = valgo.Is(OmitNullFloat32(nullVal).Positive())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[float32]{}
	v = valgo.Is(OmitNullFloat32(unsetVal).Positive())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNullFloatNegativeValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[float32]{}
	val.Set(-1.0)
	v = valgo.Is(OmitNullFloat32(val).Negative())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullFloatNegativeInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[float32]{}
	val1.Set(0.0)
	v = valgo.Is(OmitNullFloat32(val1).Negative())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be negative",
		v.Errors()["value_0"].Messages()[0])

	val2 := omitnull.Val[float32]{}
	val2.Set(1.0)
	v = valgo.Is(OmitNullFloat32(val2).Negative())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be negative",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[float32]{}
	nullVal.Null()
	v = valgo.Is(OmitNullFloat32(nullVal).Negative())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[float32]{}
	v = valgo.Is(OmitNullFloat32(unsetVal).Negative())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNullFloatPassingValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[float32]{}
	val.Set(2.0)
	v = valgo.Is(OmitNullFloat32(val).Passing(func(v omitnull.Val[float32]) bool {
		val, ok := v.Get()
		return ok && val == 2.0
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := omitnull.Val[MyFloat]{}
	myVal.Set(MyFloat(2.0))
	v = valgo.Is(OmitNullFloat32(myVal).Passing(func(v omitnull.Val[MyFloat]) bool {
		val, ok := v.Get()
		return ok && val == 2.0
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullFloatPassingInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[float32]{}
	val.Set(1.0)
	v = valgo.Is(OmitNullFloat32(val).Passing(func(v omitnull.Val[float32]) bool {
		val, ok := v.Get()
		return ok && val == 2.0
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyFloat float32
	myVal := omitnull.Val[MyFloat]{}
	myVal.Set(MyFloat(1.0))
	v = valgo.Is(OmitNullFloat32(myVal).Passing(func(v omitnull.Val[MyFloat]) bool {
		val, ok := v.Get()
		return ok && val == 2.0
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Test null value
	nullVal := omitnull.Val[float32]{}
	nullVal.Null()
	v = valgo.Is(OmitNullFloat32(nullVal).Passing(func(v omitnull.Val[float32]) bool {
		val, ok := v.Get()
		return ok && val == 1.0
	}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Test unset value
	unsetVal := omitnull.Val[float32]{}
	v = valgo.Is(OmitNullFloat32(unsetVal).Passing(func(v omitnull.Val[float32]) bool {
		val, ok := v.Get()
		return ok && val == 1.0
	}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNullFloatInSliceValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[float32]{}
	val.Set(2.0)
	v = valgo.Is(OmitNullFloat32(val).InSlice([]float32{1.0, 2.0, 3.0}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := omitnull.Val[MyFloat]{}
	myVal.Set(MyFloat(2.0))
	v = valgo.Is(OmitNullFloat32(myVal).InSlice([]MyFloat{1.0, 2.0, 3.0}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullFloatInSliceInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[float32]{}
	val.Set(1.0)
	v = valgo.Is(OmitNullFloat32(val).InSlice([]float32{2.0, 3.0, 4.0}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[float32]{}
	nullVal.Null()
	v = valgo.Is(OmitNullFloat32(nullVal).InSlice([]float32{2.0, 3.0, 4.0}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[float32]{}
	v = valgo.Is(OmitNullFloat32(unsetVal).InSlice([]float32{2.0, 3.0, 4.0}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := omitnull.Val[MyFloat]{}
	myVal.Set(MyFloat(1.0))
	v = valgo.Is(OmitNullFloat32(myVal).InSlice([]MyFloat{2.0, 3.0, 4.0}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullFloatZeroOrNilValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[float32]{}
	val1.Set(0.0)
	v = valgo.Is(OmitNullFloat32(val1).ZeroOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	nullVal := omitnull.Val[float32]{}
	nullVal.Null()
	v = valgo.Is(OmitNullFloat32(nullVal).ZeroOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := omitnull.Val[MyFloat]{}
	myVal.Set(MyFloat(0.0))
	v = valgo.Is(OmitNullFloat32(myVal).ZeroOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullFloatZeroOrNilInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[float32]{}
	val.Set(1.0)
	v = valgo.Is(OmitNullFloat32(val).ZeroOrNil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])

	unsetVal := omitnull.Val[float32]{}
	v = valgo.Is(OmitNullFloat32(unsetVal).ZeroOrNil())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := omitnull.Val[MyFloat]{}
	myVal.Set(MyFloat(1.0))
	v = valgo.Is(OmitNullFloat32(myVal).ZeroOrNil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullFloatZeroOrNilOrUnsetValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[float32]{}
	val1.Set(0.0)
	v = valgo.Is(OmitNullFloat32(val1).ZeroOrNilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	nullVal := omitnull.Val[float32]{}
	nullVal.Null()
	v = valgo.Is(OmitNullFloat32(nullVal).ZeroOrNilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	unsetVal := omitnull.Val[float32]{}
	v = valgo.Is(OmitNullFloat32(unsetVal).ZeroOrNilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := omitnull.Val[MyFloat]{}
	myVal.Set(MyFloat(0.0))
	v = valgo.Is(OmitNullFloat32(myVal).ZeroOrNilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullFloatZeroOrNilOrUnsetInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[float32]{}
	val.Set(1.0)
	v = valgo.Is(OmitNullFloat32(val).ZeroOrNilOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyFloat float32
	myVal := omitnull.Val[MyFloat]{}
	myVal.Set(MyFloat(1.0))
	v = valgo.Is(OmitNullFloat32(myVal).ZeroOrNilOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullFloatNilIsValid(t *testing.T) {
	var v *valgo.Validation

	nullVal := omitnull.Val[float32]{}
	nullVal.Null()
	v = valgo.Is(OmitNullFloat32(nullVal).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	nullMyVal := omitnull.Val[MyFloat]{}
	nullMyVal.Null()
	v = valgo.Is(OmitNullFloat32(nullMyVal).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullFloatNilIsInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[float32]{}
	val.Set(1.0)
	v = valgo.Is(OmitNullFloat32(val).Nil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])

	unsetVal := omitnull.Val[float32]{}
	v = valgo.Is(OmitNullFloat32(unsetVal).Nil())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := omitnull.Val[MyFloat]{}
	myVal.Set(MyFloat(1.0))
	v = valgo.Is(OmitNullFloat32(myVal).Nil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullFloatNilOrUnsetValid(t *testing.T) {
	var v *valgo.Validation

	nullVal := omitnull.Val[float32]{}
	nullVal.Null()
	v = valgo.Is(OmitNullFloat32(nullVal).NilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	unsetVal := omitnull.Val[float32]{}
	v = valgo.Is(OmitNullFloat32(unsetVal).NilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	nullMyVal := omitnull.Val[MyFloat]{}
	nullMyVal.Null()
	v = valgo.Is(OmitNullFloat32(nullMyVal).NilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullFloatNilOrUnsetInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[float32]{}
	val.Set(1.0)
	v = valgo.Is(OmitNullFloat32(val).NilOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyFloat float32
	myVal := omitnull.Val[MyFloat]{}
	myVal.Set(MyFloat(1.0))
	v = valgo.Is(OmitNullFloat32(myVal).NilOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullFloatNaNValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[float32]{}
	val.Set(float32(math.NaN()))
	v = valgo.Is(OmitNullFloat32(val).NaN())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullFloatNaNInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[float32]{}
	val.Set(1.0)
	v = valgo.Is(OmitNullFloat32(val).NaN())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	nullVal := omitnull.Val[float32]{}
	nullVal.Null()
	v = valgo.Is(OmitNullFloat32(nullVal).NaN())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[float32]{}
	v = valgo.Is(OmitNullFloat32(unsetVal).NaN())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNullFloatInfiniteValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[float32]{}
	val1.Set(float32(math.Inf(1)))
	v = valgo.Is(OmitNullFloat32(val1).Infinite())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omitnull.Val[float32]{}
	val2.Set(float32(math.Inf(-1)))
	v = valgo.Is(OmitNullFloat32(val2).Infinite())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullFloatInfiniteInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[float32]{}
	val.Set(1.0)
	v = valgo.Is(OmitNullFloat32(val).Infinite())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	nullVal := omitnull.Val[float32]{}
	nullVal.Null()
	v = valgo.Is(OmitNullFloat32(nullVal).Infinite())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[float32]{}
	v = valgo.Is(OmitNullFloat32(unsetVal).Infinite())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNullFloatFiniteValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[float32]{}
	val.Set(3.14)
	v = valgo.Is(OmitNullFloat32(val).Finite())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullFloatFiniteInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[float32]{}
	val1.Set(float32(math.NaN()))
	v = valgo.Is(OmitNullFloat32(val1).Finite())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	val2 := omitnull.Val[float32]{}
	val2.Set(float32(math.Inf(1)))
	v = valgo.Is(OmitNullFloat32(val2).Finite())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	nullVal := omitnull.Val[float32]{}
	nullVal.Null()
	v = valgo.Is(OmitNullFloat32(nullVal).Finite())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[float32]{}
	v = valgo.Is(OmitNullFloat32(unsetVal).Finite())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNullFloatOrOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	val := omitnull.Val[float32]{}
	val.Set(1.0)

	// Testing Or operation with two valid conditions
	v = valgo.Is(OmitNullFloat32(val).EqualTo(1.0).Or().EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	v = valgo.Is(OmitNullFloat32(val).EqualTo(0.0).Or().EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	v = valgo.Is(OmitNullFloat32(val).EqualTo(1.0).Or().EqualTo(0.0))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	v = valgo.Is(OmitNullFloat32(val).EqualTo(0.0).Or().EqualTo(0.0))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	v = valgo.Is(OmitNullFloat32(val).EqualTo(1.0).EqualTo(0.0))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	v = valgo.Is(OmitNullFloat32(val).Not().EqualTo(0.0).Or().EqualTo(0.0))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	v = valgo.Is(OmitNullFloat32(val).Not().EqualTo(1.0).Or().EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	v = valgo.Is(OmitNullFloat32(val).EqualTo(1.0).Or().EqualTo(0.0).Or().EqualTo(0.0))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	v = valgo.Is(OmitNullFloat32(val).EqualTo(0.0).Or().EqualTo(0.0).Or().EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	v = valgo.Is(OmitNullFloat32(val).EqualTo(0.0).Or().EqualTo(1.0).EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	v = valgo.Is(OmitNullFloat32(val).EqualTo(0.0).Or().EqualTo(1.0).EqualTo(0.0))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	v = valgo.Is(OmitNullFloat32(val).EqualTo(1.0).EqualTo(1.0).Or().EqualTo(0.0))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	v = valgo.Is(OmitNullFloat32(val).EqualTo(1.0).EqualTo(0.0).Or().EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullFloatOrOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	val := omitnull.Val[float32]{}
	val.Set(1.0)

	// Testing Or operation with two valid conditions
	v = valgo.Check(OmitNullFloat32(val).EqualTo(1.0).Or().EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	v = valgo.Check(OmitNullFloat32(val).EqualTo(0.0).Or().EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	v = valgo.Check(OmitNullFloat32(val).EqualTo(1.0).Or().EqualTo(0.0))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	v = valgo.Check(OmitNullFloat32(val).EqualTo(0.0).Or().EqualTo(0.0))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	v = valgo.Check(OmitNullFloat32(val).EqualTo(1.0).EqualTo(0.0))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	v = valgo.Check(OmitNullFloat32(val).Not().EqualTo(0.0).Or().EqualTo(0.0))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	v = valgo.Check(OmitNullFloat32(val).Not().EqualTo(1.0).Or().EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	v = valgo.Check(OmitNullFloat32(val).EqualTo(1.0).Or().EqualTo(0.0).Or().EqualTo(0.0))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	v = valgo.Check(OmitNullFloat32(val).EqualTo(0.0).Or().EqualTo(0.0).Or().EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	v = valgo.Check(OmitNullFloat32(val).EqualTo(0.0).Or().EqualTo(1.0).EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	v = valgo.Check(OmitNullFloat32(val).EqualTo(0.0).Or().EqualTo(1.0).EqualTo(0.0))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	v = valgo.Check(OmitNullFloat32(val).EqualTo(1.0).EqualTo(1.0).Or().EqualTo(0.0))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	v = valgo.Check(OmitNullFloat32(val).EqualTo(1.0).EqualTo(0.0).Or().EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}
