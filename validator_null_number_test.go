package valgopt

import (
	"testing"

	"github.com/aarondl/opt/null"
	"github.com/cohesivestack/valgo"
	"github.com/stretchr/testify/assert"
)

func TestValidatorNullNumberConstructor(t *testing.T) {
	val1 := null.Val[int]{}
	val1.Set(1)
	v := valgo.Is(NullNumber(val1).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := null.Val[float32]{}
	val2.Set(1.0)
	v = valgo.Is(NullNumber(val2).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val3 := null.Val[uint]{}
	val3.Set(1)
	v = valgo.Is(NullNumber(val3).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullNumberNot(t *testing.T) {
	val := null.Val[int]{}
	val.Set(1)
	v := valgo.Is(NullNumber(val).Not().EqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullNumberEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[int]{}
	val.Set(2)
	v = valgo.Is(NullNumber(val).EqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with float
	val2 := null.Val[float32]{}
	val2.Set(2.0)
	v = valgo.Is(NullNumber(val2).EqualTo(2.0))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with uint
	val3 := null.Val[uint]{}
	val3.Set(2)
	v = valgo.Is(NullNumber(val3).EqualTo(uint(2)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := null.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(NullNumber(myVal).EqualTo(MyNumber(2)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullNumberEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[int]{}
	val.Set(2)
	v = valgo.Is(NullNumber(val).EqualTo(3))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
	assert.Equal(t,
		"Value 0 must be equal to \"3\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[int]{}
	v = valgo.Is(NullNumber(nullVal).EqualTo(3))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := null.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(NullNumber(myVal).EqualTo(MyNumber(3)))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
	assert.Equal(t,
		"Value 0 must be equal to \"3\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullNumberGreaterThanValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[int]{}
	val.Set(3)
	v = valgo.Is(NullNumber(val).GreaterThan(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with float
	val2 := null.Val[float32]{}
	val2.Set(3.0)
	v = valgo.Is(NullNumber(val2).GreaterThan(2.0))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := null.Val[MyNumber]{}
	myVal.Set(MyNumber(3))
	v = valgo.Is(NullNumber(myVal).GreaterThan(MyNumber(2)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullNumberGreaterThanInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[int]{}
	val1.Set(2)
	v = valgo.Is(NullNumber(val1).GreaterThan(2))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := null.Val[int]{}
	val2.Set(2)
	v = valgo.Is(NullNumber(val2).GreaterThan(3))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"3\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[int]{}
	v = valgo.Is(NullNumber(nullVal).GreaterThan(3))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := null.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(NullNumber(myVal).GreaterThan(MyNumber(2)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"2\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullNumberGreaterOrEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[int]{}
	val1.Set(2)
	v = valgo.Is(NullNumber(val1).GreaterOrEqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := null.Val[int]{}
	val2.Set(3)
	v = valgo.Is(NullNumber(val2).GreaterOrEqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := null.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(NullNumber(myVal).GreaterOrEqualTo(MyNumber(2)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullNumberGreaterOrEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[int]{}
	val.Set(2)
	v = valgo.Is(NullNumber(val).GreaterOrEqualTo(3))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than or equal to \"3\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[int]{}
	v = valgo.Is(NullNumber(nullVal).GreaterOrEqualTo(3))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := null.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(NullNumber(myVal).GreaterOrEqualTo(MyNumber(3)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than or equal to \"3\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullNumberLessThanValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[int]{}
	val.Set(2)
	v = valgo.Is(NullNumber(val).LessThan(3))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := null.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(NullNumber(myVal).LessThan(MyNumber(3)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullNumberLessThanInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[int]{}
	val1.Set(2)
	v = valgo.Is(NullNumber(val1).LessThan(2))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := null.Val[int]{}
	val2.Set(3)
	v = valgo.Is(NullNumber(val2).LessThan(2))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[int]{}
	v = valgo.Is(NullNumber(nullVal).LessThan(2))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := null.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(NullNumber(myVal).LessThan(MyNumber(2)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"2\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullNumberLessOrEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[int]{}
	val1.Set(2)
	v = valgo.Is(NullNumber(val1).LessOrEqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := null.Val[int]{}
	val2.Set(1)
	v = valgo.Is(NullNumber(val2).LessOrEqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := null.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(NullNumber(myVal).LessOrEqualTo(MyNumber(2)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullNumberLessOrEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[int]{}
	val.Set(3)
	v = valgo.Is(NullNumber(val).LessOrEqualTo(2))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than or equal to \"2\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[int]{}
	v = valgo.Is(NullNumber(nullVal).LessOrEqualTo(2))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := null.Val[MyNumber]{}
	myVal.Set(MyNumber(3))
	v = valgo.Is(NullNumber(myVal).LessOrEqualTo(MyNumber(2)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than or equal to \"2\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullNumberBetweenValid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[int]{}
	val1.Set(2)
	v = valgo.Is(NullNumber(val1).Between(2, 6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := null.Val[int]{}
	val2.Set(4)
	v = valgo.Is(NullNumber(val2).Between(2, 6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val3 := null.Val[int]{}
	val3.Set(6)
	v = valgo.Is(NullNumber(val3).Between(2, 6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with float
	val4 := null.Val[float32]{}
	val4.Set(4.0)
	v = valgo.Is(NullNumber(val4).Between(2.0, 6.0))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := null.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(NullNumber(myVal).Between(MyNumber(2), MyNumber(6)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullNumberBetweenInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[int]{}
	val1.Set(2)
	v = valgo.Is(NullNumber(val1).Between(3, 6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"3\" and \"6\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := null.Val[int]{}
	val2.Set(7)
	v = valgo.Is(NullNumber(val2).Between(3, 6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"3\" and \"6\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[int]{}
	v = valgo.Is(NullNumber(nullVal).Between(3, 6))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := null.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(NullNumber(myVal).Between(MyNumber(3), MyNumber(6)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"3\" and \"6\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullNumberZeroValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[int]{}
	val.Set(0)
	v = valgo.Is(NullNumber(val).Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with float
	val2 := null.Val[float32]{}
	val2.Set(0.0)
	v = valgo.Is(NullNumber(val2).Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := null.Val[MyNumber]{}
	myVal.Set(MyNumber(0))
	v = valgo.Is(NullNumber(myVal).Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullNumberZeroInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[int]{}
	val.Set(1)
	v = valgo.Is(NullNumber(val).Zero())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[int]{}
	v = valgo.Is(NullNumber(nullVal).Zero())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := null.Val[MyNumber]{}
	myVal.Set(MyNumber(1))
	v = valgo.Is(NullNumber(myVal).Zero())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullNumberZeroOrNilValid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[int]{}
	val1.Set(0)
	v = valgo.Is(NullNumber(val1).ZeroOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	nullVal := null.Val[int]{}
	v = valgo.Is(NullNumber(nullVal).ZeroOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := null.Val[MyNumber]{}
	myVal.Set(MyNumber(0))
	v = valgo.Is(NullNumber(myVal).ZeroOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullNumberZeroOrNilInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[int]{}
	val.Set(1)
	v = valgo.Is(NullNumber(val).ZeroOrNil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyNumber int
	myVal := null.Val[MyNumber]{}
	myVal.Set(MyNumber(1))
	v = valgo.Is(NullNumber(myVal).ZeroOrNil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullNumberNilIsValid(t *testing.T) {
	var v *valgo.Validation

	nullVal := null.Val[int]{}
	v = valgo.Is(NullNumber(nullVal).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	nullMyVal := null.Val[MyNumber]{}
	v = valgo.Is(NullNumber(nullMyVal).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullNumberNilIsInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[int]{}
	val.Set(1)
	v = valgo.Is(NullNumber(val).Nil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyNumber int
	myVal := null.Val[MyNumber]{}
	myVal.Set(MyNumber(1))
	v = valgo.Is(NullNumber(myVal).Nil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullNumberPassingValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[int]{}
	val.Set(1)
	v = valgo.Is(NullNumber(val).Passing(func(v null.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 1
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := null.Val[MyNumber]{}
	myVal.Set(MyNumber(1))
	v = valgo.Is(NullNumber(myVal).Passing(func(v null.Val[MyNumber]) bool {
		val, ok := v.Get()
		return ok && val == 1
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullNumberPassingInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[int]{}
	val.Set(1)
	v = valgo.Is(NullNumber(val).Passing(func(v null.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 2
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyNumber int
	myVal := null.Val[MyNumber]{}
	myVal.Set(MyNumber(1))
	v = valgo.Is(NullNumber(myVal).Passing(func(v null.Val[MyNumber]) bool {
		val, ok := v.Get()
		return ok && val == 2
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Test null value
	nullVal := null.Val[int]{}
	v = valgo.Is(NullNumber(nullVal).Passing(func(v null.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 1
	}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullNumberInSliceValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[int]{}
	val.Set(2)
	v = valgo.Is(NullNumber(val).InSlice([]int{1, 2, 3}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with float
	val2 := null.Val[float32]{}
	val2.Set(2.0)
	v = valgo.Is(NullNumber(val2).InSlice([]float32{1.0, 2.0, 3.0}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := null.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(NullNumber(myVal).InSlice([]MyNumber{1, 2, 3}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullNumberInSliceInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[int]{}
	val.Set(1)
	v = valgo.Is(NullNumber(val).InSlice([]int{2, 3, 4}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[int]{}
	v = valgo.Is(NullNumber(nullVal).InSlice([]int{2, 3, 4}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := null.Val[MyNumber]{}
	myVal.Set(MyNumber(1))
	v = valgo.Is(NullNumber(myVal).InSlice([]MyNumber{2, 3, 4}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullNumberOrOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	val := null.Val[int]{}
	val.Set(1)

	// Testing Or operation with two valid conditions
	v = valgo.Is(NullNumber(val).EqualTo(1).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	v = valgo.Is(NullNumber(val).EqualTo(0).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	v = valgo.Is(NullNumber(val).EqualTo(1).Or().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	v = valgo.Is(NullNumber(val).EqualTo(0).Or().EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	v = valgo.Is(NullNumber(val).EqualTo(1).EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	v = valgo.Is(NullNumber(val).Not().EqualTo(0).Or().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	v = valgo.Is(NullNumber(val).Not().EqualTo(1).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	v = valgo.Is(NullNumber(val).EqualTo(1).Or().EqualTo(0).Or().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	v = valgo.Is(NullNumber(val).EqualTo(0).Or().EqualTo(0).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	v = valgo.Is(NullNumber(val).EqualTo(0).Or().EqualTo(1).EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	v = valgo.Is(NullNumber(val).EqualTo(0).Or().EqualTo(1).EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	v = valgo.Is(NullNumber(val).EqualTo(1).EqualTo(1).Or().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	v = valgo.Is(NullNumber(val).EqualTo(1).EqualTo(0).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullNumberOrOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	val := null.Val[int]{}
	val.Set(1)

	// Testing Or operation with two valid conditions
	v = valgo.Check(NullNumber(val).EqualTo(1).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	v = valgo.Check(NullNumber(val).EqualTo(0).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	v = valgo.Check(NullNumber(val).EqualTo(1).Or().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	v = valgo.Check(NullNumber(val).EqualTo(0).Or().EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	v = valgo.Check(NullNumber(val).EqualTo(1).EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	v = valgo.Check(NullNumber(val).Not().EqualTo(0).Or().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	v = valgo.Check(NullNumber(val).Not().EqualTo(1).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	v = valgo.Check(NullNumber(val).EqualTo(1).Or().EqualTo(0).Or().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	v = valgo.Check(NullNumber(val).EqualTo(0).Or().EqualTo(0).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	v = valgo.Check(NullNumber(val).EqualTo(0).Or().EqualTo(1).EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	v = valgo.Check(NullNumber(val).EqualTo(0).Or().EqualTo(1).EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	v = valgo.Check(NullNumber(val).EqualTo(1).EqualTo(1).Or().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	v = valgo.Check(NullNumber(val).EqualTo(1).EqualTo(0).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullNumberOrElseOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	val := null.Val[int]{}
	val.Set(1)

	// Testing OrElse operation with left valid (short-circuits, right not evaluated)
	v = valgo.Is(NullNumber(val).EqualTo(1).OrElse().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with left invalid (right is evaluated and passes)
	v = valgo.Is(NullNumber(val).EqualTo(0).OrElse().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with both invalid
	v = valgo.Is(NullNumber(val).EqualTo(0).OrElse().EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing OrElse with Nil (left succeeds, short-circuits)
	nullVal := null.Val[int]{}
	v = valgo.Is(NullNumber(nullVal).Nil().OrElse().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse with Nil (left fails, right is evaluated)
	val2 := null.Val[int]{}
	val2.Set(1)
	v = valgo.Is(NullNumber(val2).Nil().OrElse().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C == A OR (B AND C)
	v = valgo.Is(NullNumber(val).EqualTo(1).OrElse().EqualTo(1).EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C evaluated)
	v = valgo.Is(NullNumber(val).EqualTo(0).OrElse().EqualTo(1).EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || (_true && true), v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C fails)
	v = valgo.Is(NullNumber(val).EqualTo(0).OrElse().EqualTo(1).EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, false || (true && false), v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullNumberOrElseOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	val := null.Val[int]{}
	val.Set(1)

	// Testing OrElse operation with left valid (short-circuits, right not evaluated)
	v = valgo.Check(NullNumber(val).EqualTo(1).OrElse().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with left invalid (right is evaluated and passes)
	v = valgo.Check(NullNumber(val).EqualTo(0).OrElse().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with both invalid
	v = valgo.Check(NullNumber(val).EqualTo(0).OrElse().EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing OrElse with Nil (left succeeds, short-circuits)
	nullVal := null.Val[int]{}
	v = valgo.Check(NullNumber(nullVal).Nil().OrElse().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse with Nil (left fails, right is evaluated)
	val2 := null.Val[int]{}
	val2.Set(1)
	v = valgo.Check(NullNumber(val2).Nil().OrElse().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C == A OR (B AND C)
	v = valgo.Check(NullNumber(val).EqualTo(1).OrElse().EqualTo(1).EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C evaluated)
	v = valgo.Check(NullNumber(val).EqualTo(0).OrElse().EqualTo(1).EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || (_true && true), v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C fails)
	v = valgo.Check(NullNumber(val).EqualTo(0).OrElse().EqualTo(1).EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, false || (true && false), v.Valid())
	assert.NotEmpty(t, v.Errors())
}
