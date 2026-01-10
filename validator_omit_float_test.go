package valgopt

import (
	"math"
	"testing"

	"github.com/aarondl/opt/omit"
	"github.com/cohesivestack/valgo"
	"github.com/stretchr/testify/assert"
)

func TestValidatorOmitFloatConstructor(t *testing.T) {
	val1 := omit.Val[float32]{}
	val1.Set(1.0)
	v := valgo.Is(OmitFloat32(val1).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omit.Val[float64]{}
	val2.Set(1.0)
	v = valgo.Is(OmitFloat64(val2).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitFloatNot(t *testing.T) {
	val := omit.Val[float32]{}
	val.Set(1.0)
	v := valgo.Is(OmitFloat32(val).Not().EqualTo(2.0))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitFloatEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[float32]{}
	val.Set(2.0)
	v = valgo.Is(OmitFloat32(val).EqualTo(2.0))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := omit.Val[MyFloat]{}
	myVal.Set(MyFloat(2.0))
	v = valgo.Is(OmitFloat32(myVal).EqualTo(MyFloat(2.0)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitFloatEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[float32]{}
	val.Set(1.0)
	v = valgo.Is(OmitFloat32(val).EqualTo(2.0))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
	assert.Equal(t,
		"Value 0 must be equal to \"2\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyFloat float32
	myVal := omit.Val[MyFloat]{}
	myVal.Set(MyFloat(1.0))
	v = valgo.Is(OmitFloat32(myVal).EqualTo(MyFloat(2.0)))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
	assert.Equal(t,
		"Value 0 must be equal to \"2\"",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[float32]{}
	v = valgo.Is(OmitFloat32(unsetVal).EqualTo(2.0))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitFloatGreaterThanValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[float32]{}
	val.Set(3.0)
	v = valgo.Is(OmitFloat32(val).GreaterThan(2.0))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := omit.Val[MyFloat]{}
	myVal.Set(MyFloat(3.0))
	v = valgo.Is(OmitFloat32(myVal).GreaterThan(MyFloat(2.0)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitFloatGreaterThanInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[float32]{}
	val1.Set(2.0)
	v = valgo.Is(OmitFloat32(val1).GreaterThan(2.0))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := omit.Val[float32]{}
	val2.Set(2.0)
	v = valgo.Is(OmitFloat32(val2).GreaterThan(3.0))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"3\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyFloat float32
	myVal := omit.Val[MyFloat]{}
	myVal.Set(MyFloat(2.0))
	v = valgo.Is(OmitFloat32(myVal).GreaterThan(MyFloat(2.0)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[float32]{}
	v = valgo.Is(OmitFloat32(unsetVal).GreaterThan(2.0))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitFloatGreaterOrEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[float32]{}
	val1.Set(2.0)
	v = valgo.Is(OmitFloat32(val1).GreaterOrEqualTo(2.0))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omit.Val[float32]{}
	val2.Set(3.0)
	v = valgo.Is(OmitFloat32(val2).GreaterOrEqualTo(2.0))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := omit.Val[MyFloat]{}
	myVal.Set(MyFloat(2.0))
	v = valgo.Is(OmitFloat32(myVal).GreaterOrEqualTo(MyFloat(2.0)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitFloatGreaterOrEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[float32]{}
	val.Set(2.0)
	v = valgo.Is(OmitFloat32(val).GreaterOrEqualTo(3.0))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than or equal to \"3\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyFloat float32
	myVal := omit.Val[MyFloat]{}
	myVal.Set(MyFloat(2.0))
	v = valgo.Is(OmitFloat32(myVal).GreaterOrEqualTo(MyFloat(3.0)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than or equal to \"3\"",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[float32]{}
	v = valgo.Is(OmitFloat32(unsetVal).GreaterOrEqualTo(2.0))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitFloatLessThanValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[float32]{}
	val.Set(2.0)
	v = valgo.Is(OmitFloat32(val).LessThan(3.0))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := omit.Val[MyFloat]{}
	myVal.Set(MyFloat(2.0))
	v = valgo.Is(OmitFloat32(myVal).LessThan(MyFloat(3.0)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitFloatLessThanInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[float32]{}
	val1.Set(2.0)
	v = valgo.Is(OmitFloat32(val1).LessThan(2.0))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := omit.Val[float32]{}
	val2.Set(3.0)
	v = valgo.Is(OmitFloat32(val2).LessThan(2.0))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyFloat float32
	myVal := omit.Val[MyFloat]{}
	myVal.Set(MyFloat(2.0))
	v = valgo.Is(OmitFloat32(myVal).LessThan(MyFloat(2.0)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[float32]{}
	v = valgo.Is(OmitFloat32(unsetVal).LessThan(2.0))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitFloatLessOrEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[float32]{}
	val1.Set(2.0)
	v = valgo.Is(OmitFloat32(val1).LessOrEqualTo(2.0))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omit.Val[float32]{}
	val2.Set(1.0)
	v = valgo.Is(OmitFloat32(val2).LessOrEqualTo(2.0))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := omit.Val[MyFloat]{}
	myVal.Set(MyFloat(2.0))
	v = valgo.Is(OmitFloat32(myVal).LessOrEqualTo(MyFloat(2.0)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitFloatLessOrEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[float32]{}
	val.Set(3.0)
	v = valgo.Is(OmitFloat32(val).LessOrEqualTo(2.0))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than or equal to \"2\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyFloat float32
	myVal := omit.Val[MyFloat]{}
	myVal.Set(MyFloat(3.0))
	v = valgo.Is(OmitFloat32(myVal).LessOrEqualTo(MyFloat(2.0)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than or equal to \"2\"",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[float32]{}
	v = valgo.Is(OmitFloat32(unsetVal).LessOrEqualTo(2.0))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitFloatBetweenValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[float32]{}
	val1.Set(2.0)
	v = valgo.Is(OmitFloat32(val1).Between(2.0, 6.0))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omit.Val[float32]{}
	val2.Set(4.0)
	v = valgo.Is(OmitFloat32(val2).Between(2.0, 6.0))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val3 := omit.Val[float32]{}
	val3.Set(6.0)
	v = valgo.Is(OmitFloat32(val3).Between(2.0, 6.0))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := omit.Val[MyFloat]{}
	myVal.Set(MyFloat(2.0))
	v = valgo.Is(OmitFloat32(myVal).Between(MyFloat(2.0), MyFloat(6.0)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitFloatBetweenInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[float32]{}
	val1.Set(2.0)
	v = valgo.Is(OmitFloat32(val1).Between(3.0, 6.0))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"3\" and \"6\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := omit.Val[float32]{}
	val2.Set(7.0)
	v = valgo.Is(OmitFloat32(val2).Between(3.0, 6.0))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"3\" and \"6\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyFloat float32
	myVal := omit.Val[MyFloat]{}
	myVal.Set(MyFloat(2.0))
	v = valgo.Is(OmitFloat32(myVal).Between(MyFloat(3.0), MyFloat(6.0)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"3\" and \"6\"",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[float32]{}
	v = valgo.Is(OmitFloat32(unsetVal).Between(2.0, 6.0))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitFloatZeroValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[float32]{}
	val.Set(0.0)
	v = valgo.Is(OmitFloat32(val).Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := omit.Val[MyFloat]{}
	myVal.Set(MyFloat(0.0))
	v = valgo.Is(OmitFloat32(myVal).Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitFloatZeroInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[float32]{}
	val.Set(1.0)
	v = valgo.Is(OmitFloat32(val).Zero())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyFloat float32
	myVal := omit.Val[MyFloat]{}
	myVal.Set(MyFloat(1.0))
	v = valgo.Is(OmitFloat32(myVal).Zero())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[float32]{}
	v = valgo.Is(OmitFloat32(unsetVal).Zero())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitFloatZeroOrUnsetValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[float32]{}
	val1.Set(0.0)
	v = valgo.Is(OmitFloat32(val1).ZeroOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	unsetVal := omit.Val[float32]{}
	v = valgo.Is(OmitFloat32(unsetVal).ZeroOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := omit.Val[MyFloat]{}
	myVal.Set(MyFloat(0.0))
	v = valgo.Is(OmitFloat32(myVal).ZeroOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitFloatZeroOrUnsetInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[float32]{}
	val.Set(1.0)
	v = valgo.Is(OmitFloat32(val).ZeroOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyFloat float32
	myVal := omit.Val[MyFloat]{}
	myVal.Set(MyFloat(1.0))
	v = valgo.Is(OmitFloat32(myVal).ZeroOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitFloatPositiveValid(t *testing.T) {
	val := omit.Val[float32]{}
	val.Set(1.0)
	v := valgo.Is(OmitFloat32(val).Positive())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitFloatPositiveInvalid(t *testing.T) {
	val1 := omit.Val[float32]{}
	val1.Set(0.0)
	v := valgo.Is(OmitFloat32(val1).Positive())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be positive",
		v.Errors()["value_0"].Messages()[0])

	val2 := omit.Val[float32]{}
	val2.Set(-1.0)
	v = valgo.Is(OmitFloat32(val2).Positive())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be positive",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[float32]{}
	v = valgo.Is(OmitFloat32(unsetVal).Positive())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitFloatNegativeValid(t *testing.T) {
	val := omit.Val[float32]{}
	val.Set(-1.0)
	v := valgo.Is(OmitFloat32(val).Negative())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitFloatNegativeInvalid(t *testing.T) {
	val1 := omit.Val[float32]{}
	val1.Set(0.0)
	v := valgo.Is(OmitFloat32(val1).Negative())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be negative",
		v.Errors()["value_0"].Messages()[0])

	val2 := omit.Val[float32]{}
	val2.Set(1.0)
	v = valgo.Is(OmitFloat32(val2).Negative())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be negative",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[float32]{}
	v = valgo.Is(OmitFloat32(unsetVal).Negative())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitFloatPassingValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[float32]{}
	val.Set(1.0)
	v = valgo.Is(OmitFloat32(val).Passing(func(v omit.Val[float32]) bool {
		val, ok := v.Get()
		return ok && val == 1.0
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := omit.Val[MyFloat]{}
	myVal.Set(MyFloat(1.0))
	v = valgo.Is(OmitFloat32(myVal).Passing(func(v omit.Val[MyFloat]) bool {
		val, ok := v.Get()
		return ok && val == 1.0
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitFloatPassingInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[float32]{}
	val.Set(1.0)
	v = valgo.Is(OmitFloat32(val).Passing(func(v omit.Val[float32]) bool {
		val, ok := v.Get()
		return ok && val == 2.0
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyFloat float32
	myVal := omit.Val[MyFloat]{}
	myVal.Set(MyFloat(1.0))
	v = valgo.Is(OmitFloat32(myVal).Passing(func(v omit.Val[MyFloat]) bool {
		val, ok := v.Get()
		return ok && val == 2.0
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[float32]{}
	v = valgo.Is(OmitFloat32(unsetVal).Passing(func(v omit.Val[float32]) bool {
		val, ok := v.Get()
		return ok && val == 1.0
	}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitFloatInSliceValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[float32]{}
	val.Set(2.0)
	v = valgo.Is(OmitFloat32(val).InSlice([]float32{1.0, 2.0, 3.0}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyFloat float32
	myVal := omit.Val[MyFloat]{}
	myVal.Set(MyFloat(2.0))
	v = valgo.Is(OmitFloat32(myVal).InSlice([]MyFloat{1.0, 2.0, 3.0}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitFloatInSliceInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[float32]{}
	val.Set(4.0)
	v = valgo.Is(OmitFloat32(val).InSlice([]float32{1.0, 2.0, 3.0}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyFloat float32
	myVal := omit.Val[MyFloat]{}
	myVal.Set(MyFloat(4.0))
	v = valgo.Is(OmitFloat32(myVal).InSlice([]MyFloat{1.0, 2.0, 3.0}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[float32]{}
	v = valgo.Is(OmitFloat32(unsetVal).InSlice([]float32{1.0, 2.0, 3.0}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitFloatNaNValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[float32]{}
	val.Set(float32(math.NaN()))
	v = valgo.Is(OmitFloat32(val).NaN())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitFloatNaNInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[float32]{}
	val.Set(1.0)
	v = valgo.Is(OmitFloat32(val).NaN())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Test unset value
	unsetVal := omit.Val[float32]{}
	v = valgo.Is(OmitFloat32(unsetVal).NaN())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitFloatInfiniteValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[float32]{}
	val1.Set(float32(math.Inf(1)))
	v = valgo.Is(OmitFloat32(val1).Infinite())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omit.Val[float32]{}
	val2.Set(float32(math.Inf(-1)))
	v = valgo.Is(OmitFloat32(val2).Infinite())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitFloatInfiniteInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[float32]{}
	val.Set(1.0)
	v = valgo.Is(OmitFloat32(val).Infinite())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Test unset value
	unsetVal := omit.Val[float32]{}
	v = valgo.Is(OmitFloat32(unsetVal).Infinite())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitFloatFiniteValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[float32]{}
	val.Set(3.14)
	v = valgo.Is(OmitFloat32(val).Finite())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitFloatFiniteInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[float32]{}
	val1.Set(float32(math.NaN()))
	v = valgo.Is(OmitFloat32(val1).Finite())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	val2 := omit.Val[float32]{}
	val2.Set(float32(math.Inf(1)))
	v = valgo.Is(OmitFloat32(val2).Finite())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Test unset value
	unsetVal := omit.Val[float32]{}
	v = valgo.Is(OmitFloat32(unsetVal).Finite())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitFloatOrOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	// Testing Or operation with two valid conditions
	val1 := omit.Val[float32]{}
	val1.Set(1.0)
	v = valgo.Is(OmitFloat32(val1).EqualTo(float32(1.0)).Or().EqualTo(float32(1.0)))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	val2 := omit.Val[float32]{}
	val2.Set(1.0)
	v = valgo.Is(OmitFloat32(val2).EqualTo(float32(0.0)).Or().EqualTo(float32(1.0)))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	val3 := omit.Val[float32]{}
	val3.Set(1.0)
	v = valgo.Is(OmitFloat32(val3).EqualTo(float32(1.0)).Or().EqualTo(float32(0.0)))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	val4 := omit.Val[float32]{}
	val4.Set(1.0)
	v = valgo.Is(OmitFloat32(val4).EqualTo(float32(0.0)).Or().EqualTo(float32(0.0)))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	val5 := omit.Val[float32]{}
	val5.Set(1.0)
	v = valgo.Is(OmitFloat32(val5).EqualTo(float32(1.0)).EqualTo(float32(0.0)))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	val6 := omit.Val[float32]{}
	val6.Set(1.0)
	v = valgo.Is(OmitFloat32(val6).Not().EqualTo(float32(0.0)).Or().EqualTo(float32(0.0)))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	val7 := omit.Val[float32]{}
	val7.Set(1.0)
	v = valgo.Is(OmitFloat32(val7).Not().EqualTo(float32(1.0)).Or().EqualTo(float32(1.0)))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	val8 := omit.Val[float32]{}
	val8.Set(1.0)
	v = valgo.Is(OmitFloat32(val8).EqualTo(float32(1.0)).Or().EqualTo(float32(0.0)).Or().EqualTo(float32(0.0)))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	val9 := omit.Val[float32]{}
	val9.Set(1.0)
	v = valgo.Is(OmitFloat32(val9).EqualTo(float32(0.0)).Or().EqualTo(float32(0.0)).Or().EqualTo(float32(1.0)))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	val10 := omit.Val[float32]{}
	val10.Set(1.0)
	v = valgo.Is(OmitFloat32(val10).EqualTo(float32(0.0)).Or().EqualTo(float32(1.0)).EqualTo(float32(1.0)))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	val11 := omit.Val[float32]{}
	val11.Set(1.0)
	v = valgo.Is(OmitFloat32(val11).EqualTo(float32(0.0)).Or().EqualTo(float32(1.0)).EqualTo(float32(0.0)))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	val12 := omit.Val[float32]{}
	val12.Set(1.0)
	v = valgo.Is(OmitFloat32(val12).EqualTo(float32(1.0)).EqualTo(float32(1.0)).Or().EqualTo(float32(0.0)))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	val13 := omit.Val[float32]{}
	val13.Set(1.0)
	v = valgo.Is(OmitFloat32(val13).EqualTo(float32(1.0)).EqualTo(float32(0.0)).Or().EqualTo(float32(1.0)))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitFloatOrOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	// Testing Or operation with two valid conditions
	val1 := omit.Val[float32]{}
	val1.Set(1.0)
	v = valgo.Check(OmitFloat32(val1).EqualTo(float32(1.0)).Or().EqualTo(float32(1.0)))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	val2 := omit.Val[float32]{}
	val2.Set(1.0)
	v = valgo.Check(OmitFloat32(val2).EqualTo(float32(0.0)).Or().EqualTo(float32(1.0)))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	val3 := omit.Val[float32]{}
	val3.Set(1.0)
	v = valgo.Check(OmitFloat32(val3).EqualTo(float32(1.0)).Or().EqualTo(float32(0.0)))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	val4 := omit.Val[float32]{}
	val4.Set(1.0)
	v = valgo.Check(OmitFloat32(val4).EqualTo(float32(0.0)).Or().EqualTo(float32(0.0)))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	val5 := omit.Val[float32]{}
	val5.Set(1.0)
	v = valgo.Check(OmitFloat32(val5).EqualTo(float32(1.0)).EqualTo(float32(0.0)))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	val6 := omit.Val[float32]{}
	val6.Set(1.0)
	v = valgo.Check(OmitFloat32(val6).Not().EqualTo(float32(0.0)).Or().EqualTo(float32(0.0)))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	val7 := omit.Val[float32]{}
	val7.Set(1.0)
	v = valgo.Check(OmitFloat32(val7).Not().EqualTo(float32(1.0)).Or().EqualTo(float32(1.0)))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	val8 := omit.Val[float32]{}
	val8.Set(1.0)
	v = valgo.Check(OmitFloat32(val8).EqualTo(float32(1.0)).Or().EqualTo(float32(0.0)).Or().EqualTo(float32(0.0)))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	val9 := omit.Val[float32]{}
	val9.Set(1.0)
	v = valgo.Check(OmitFloat32(val9).EqualTo(float32(0.0)).Or().EqualTo(float32(0.0)).Or().EqualTo(float32(1.0)))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	val10 := omit.Val[float32]{}
	val10.Set(1.0)
	v = valgo.Check(OmitFloat32(val10).EqualTo(float32(0.0)).Or().EqualTo(float32(1.0)).EqualTo(float32(1.0)))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	val11 := omit.Val[float32]{}
	val11.Set(1.0)
	v = valgo.Check(OmitFloat32(val11).EqualTo(float32(0.0)).Or().EqualTo(float32(1.0)).EqualTo(float32(0.0)))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	val12 := omit.Val[float32]{}
	val12.Set(1.0)
	v = valgo.Check(OmitFloat32(val12).EqualTo(float32(1.0)).EqualTo(float32(1.0)).Or().EqualTo(float32(0.0)))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	val13 := omit.Val[float32]{}
	val13.Set(1.0)
	v = valgo.Check(OmitFloat32(val13).EqualTo(float32(1.0)).EqualTo(float32(0.0)).Or().EqualTo(float32(1.0)))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitFloatOrElseOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	val := omit.Val[float32]{}
	val.Set(1.0)

	// Testing OrElse operation with left valid (short-circuits, right not evaluated)
	v = valgo.Is(OmitFloat32(val).EqualTo(1.0).OrElse().EqualTo(0.0))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with left invalid (right is evaluated and passes)
	v = valgo.Is(OmitFloat32(val).EqualTo(0.0).OrElse().EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with both invalid
	v = valgo.Is(OmitFloat32(val).EqualTo(0.0).OrElse().EqualTo(0.0))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing OrElse with Unset (left succeeds, short-circuits)
	unsetVal := omit.Val[float32]{}
	v = valgo.Is(OmitFloat32(unsetVal).Not().Set().OrElse().EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse with Unset (left fails, right is evaluated)
	val2 := omit.Val[float32]{}
	val2.Set(1.0)
	v = valgo.Is(OmitFloat32(val2).Not().Set().OrElse().EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C == A OR (B AND C)
	v = valgo.Is(OmitFloat32(val).EqualTo(1.0).OrElse().EqualTo(1.0).EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C evaluated)
	v = valgo.Is(OmitFloat32(val).EqualTo(0.0).OrElse().EqualTo(1.0).EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, false || (_true && true), v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C fails)
	v = valgo.Is(OmitFloat32(val).EqualTo(0.0).OrElse().EqualTo(1.0).EqualTo(0.0))
	assert.False(t, v.Valid())
	assert.Equal(t, false || (true && false), v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitFloatOrElseOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	val := omit.Val[float32]{}
	val.Set(1.0)

	// Testing OrElse operation with left valid (short-circuits, right not evaluated)
	v = valgo.Check(OmitFloat32(val).EqualTo(1.0).OrElse().EqualTo(0.0))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with left invalid (right is evaluated and passes)
	v = valgo.Check(OmitFloat32(val).EqualTo(0.0).OrElse().EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with both invalid
	v = valgo.Check(OmitFloat32(val).EqualTo(0.0).OrElse().EqualTo(0.0))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing OrElse with Unset (left succeeds, short-circuits)
	unsetVal := omit.Val[float32]{}
	v = valgo.Check(OmitFloat32(unsetVal).Not().Set().OrElse().EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse with Unset (left fails, right is evaluated)
	val2 := omit.Val[float32]{}
	val2.Set(1.0)
	v = valgo.Check(OmitFloat32(val2).Not().Set().OrElse().EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C == A OR (B AND C)
	v = valgo.Check(OmitFloat32(val).EqualTo(1.0).OrElse().EqualTo(1.0).EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C evaluated)
	v = valgo.Check(OmitFloat32(val).EqualTo(0.0).OrElse().EqualTo(1.0).EqualTo(1.0))
	assert.True(t, v.Valid())
	assert.Equal(t, false || (_true && true), v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C fails)
	v = valgo.Check(OmitFloat32(val).EqualTo(0.0).OrElse().EqualTo(1.0).EqualTo(0.0))
	assert.False(t, v.Valid())
	assert.Equal(t, false || (true && false), v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitFloatSetValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[float32]{}
	val.Set(1.0)
	v = valgo.Is(OmitFloat32(val).Set())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitFloatSetInvalid(t *testing.T) {
	var v *valgo.Validation

	unsetVal := omit.Val[float32]{}
	v = valgo.Is(OmitFloat32(unsetVal).Set())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}
