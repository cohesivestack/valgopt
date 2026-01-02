package valgopt

import (
	"testing"

	"github.com/aarondl/opt/null"
	"github.com/cohesivestack/valgo"
	"github.com/stretchr/testify/assert"
)

func TestValidatorNullIntConstructor(t *testing.T) {
	val1 := null.Val[int]{}
	val1.Set(1)
	v := valgo.Is(NullInt(val1).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := null.Val[int8]{}
	val2.Set(int8(1))
	v = valgo.Is(NullInt8(val2).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val3 := null.Val[int16]{}
	val3.Set(int16(1))
	v = valgo.Is(NullInt16(val3).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val4 := null.Val[int32]{}
	val4.Set(int32(1))
	v = valgo.Is(NullInt32(val4).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val5 := null.Val[int64]{}
	val5.Set(int64(1))
	v = valgo.Is(NullInt64(val5).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullIntNot(t *testing.T) {
	val := null.Val[int]{}
	val.Set(2)
	v := valgo.Is(NullInt(val).Not().EqualTo(3))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullIntEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[int]{}
	val.Set(2)
	v = valgo.Is(NullInt(val).EqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := null.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(NullInt(myVal).EqualTo(MyNumber(2)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorNullIntEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[int]{}
	val.Set(2)
	v = valgo.Is(NullInt(val).EqualTo(3))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
	assert.Equal(t,
		"Value 0 must be equal to \"3\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[int]{}
	v = valgo.Is(NullInt(nullVal).EqualTo(3))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := null.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(NullInt(myVal).EqualTo(MyNumber(3)))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
	assert.Equal(t,
		"Value 0 must be equal to \"3\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullIntGreaterThanValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[int]{}
	val.Set(3)
	v = valgo.Is(NullInt(val).GreaterThan(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := null.Val[MyNumber]{}
	myVal.Set(MyNumber(3))
	v = valgo.Is(NullInt(myVal).GreaterThan(MyNumber(2)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullIntGreaterThanInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[int]{}
	val1.Set(2)
	v = valgo.Is(NullInt(val1).GreaterThan(2))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := null.Val[int]{}
	val2.Set(2)
	v = valgo.Is(NullInt(val2).GreaterThan(3))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"3\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[int]{}
	v = valgo.Is(NullInt(nullVal).GreaterThan(3))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := null.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(NullInt(myVal).GreaterThan(MyNumber(2)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"2\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullIntGreaterOrEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[int]{}
	val1.Set(2)
	v = valgo.Is(NullInt(val1).GreaterOrEqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := null.Val[int]{}
	val2.Set(3)
	v = valgo.Is(NullInt(val2).GreaterOrEqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := null.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(NullInt(myVal).GreaterOrEqualTo(MyNumber(2)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorNullIntGreaterOrEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[int]{}
	val.Set(2)
	v = valgo.Is(NullInt(val).GreaterOrEqualTo(3))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than or equal to \"3\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[int]{}
	v = valgo.Is(NullInt(nullVal).GreaterOrEqualTo(3))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := null.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(NullInt(myVal).GreaterOrEqualTo(MyNumber(3)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than or equal to \"3\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullIntLessThanValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[int]{}
	val.Set(2)
	v = valgo.Is(NullInt(val).LessThan(3))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := null.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(NullInt(myVal).LessThan(MyNumber(3)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorNullIntLessThanInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[int]{}
	val1.Set(2)
	v = valgo.Is(NullInt(val1).LessThan(2))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := null.Val[int]{}
	val2.Set(3)
	v = valgo.Is(NullInt(val2).LessThan(2))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[int]{}
	v = valgo.Is(NullInt(nullVal).LessThan(2))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := null.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(NullInt(myVal).LessThan(MyNumber(2)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"2\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullIntLessOrEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[int]{}
	val1.Set(2)
	v = valgo.Is(NullInt(val1).LessOrEqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := null.Val[int]{}
	val2.Set(2)
	v = valgo.Is(NullInt(val2).LessOrEqualTo(3))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := null.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(NullInt(myVal).LessOrEqualTo(MyNumber(2)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorNullIntLessOrEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[int]{}
	val.Set(3)
	v = valgo.Is(NullInt(val).LessOrEqualTo(2))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than or equal to \"2\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[int]{}
	v = valgo.Is(NullInt(nullVal).LessOrEqualTo(2))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := null.Val[MyNumber]{}
	myVal.Set(MyNumber(3))
	v = valgo.Is(NullInt(myVal).LessOrEqualTo(MyNumber(2)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than or equal to \"2\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullIntBetweenValid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[int]{}
	val1.Set(2)
	v = valgo.Is(NullInt(val1).Between(2, 6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := null.Val[int]{}
	val2.Set(4)
	v = valgo.Is(NullInt(val2).Between(2, 6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val3 := null.Val[int]{}
	val3.Set(6)
	v = valgo.Is(NullInt(val3).Between(2, 6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := null.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(NullInt(myVal).Between(MyNumber(2), MyNumber(6)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorNullIntBetweenInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[int]{}
	val1.Set(2)
	v = valgo.Is(NullInt(val1).Between(3, 6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"3\" and \"6\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := null.Val[int]{}
	val2.Set(7)
	v = valgo.Is(NullInt(val2).Between(3, 6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"3\" and \"6\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[int]{}
	v = valgo.Is(NullInt(nullVal).Between(3, 6))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := null.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(NullInt(myVal).Between(MyNumber(3), MyNumber(6)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"3\" and \"6\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullIntZeroValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[int]{}
	val.Set(0)
	v = valgo.Is(NullInt(val).Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := null.Val[MyNumber]{}
	myVal.Set(MyNumber(0))
	v = valgo.Is(NullInt(myVal).Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorNullIntZeroInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[int]{}
	val.Set(1)
	v = valgo.Is(NullInt(val).Zero())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[int]{}
	v = valgo.Is(NullInt(nullVal).Zero())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := null.Val[MyNumber]{}
	myVal.Set(MyNumber(1))
	v = valgo.Is(NullInt(myVal).Zero())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullIntZeroOrNilValid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[int]{}
	val1.Set(0)
	v = valgo.Is(NullInt(val1).ZeroOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	nullVal := null.Val[int]{}
	v = valgo.Is(NullInt(nullVal).ZeroOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := null.Val[MyNumber]{}
	myVal.Set(MyNumber(0))
	v = valgo.Is(NullInt(myVal).ZeroOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorNullIntZeroOrNilInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[int]{}
	val.Set(1)
	v = valgo.Is(NullInt(val).ZeroOrNil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyNumber int
	myVal := null.Val[MyNumber]{}
	myVal.Set(MyNumber(1))
	v = valgo.Is(NullInt(myVal).ZeroOrNil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullIntPositiveValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[int]{}
	val.Set(1)
	v = valgo.Is(NullInt(val).Positive())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorNullIntPositiveInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[int]{}
	val1.Set(0)
	v = valgo.Is(NullInt(val1).Positive())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be positive",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[int]{}
	v = valgo.Is(NullInt(nullVal).Positive())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullIntNegativeValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[int]{}
	val.Set(-1)
	v = valgo.Is(NullInt(val).Negative())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullIntNegativeInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[int]{}
	val1.Set(0)
	v = valgo.Is(NullInt(val1).Negative())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be negative",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[int]{}
	v = valgo.Is(NullInt(nullVal).Negative())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullIntPassingValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[int]{}
	val.Set(2)
	v = valgo.Is(NullInt(val).Passing(func(v null.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 2
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := null.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(NullInt(myVal).Passing(func(v null.Val[MyNumber]) bool {
		val, ok := v.Get()
		return ok && val == 2
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullIntPassingInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[int]{}
	val.Set(1)
	v = valgo.Is(NullInt(val).Passing(func(v null.Val[int]) bool {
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
	v = valgo.Is(NullInt(myVal).Passing(func(v null.Val[MyNumber]) bool {
		val, ok := v.Get()
		return ok && val == 2
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Test null value
	nullVal := null.Val[int]{}
	v = valgo.Is(NullInt(nullVal).Passing(func(v null.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 1
	}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullIntInSliceValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[int]{}
	val.Set(2)
	v = valgo.Is(NullInt(val).InSlice([]int{1, 2, 3}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := null.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(NullInt(myVal).InSlice([]MyNumber{1, 2, 3}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorNullIntInSliceInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[int]{}
	val.Set(1)
	v = valgo.Is(NullInt(val).InSlice([]int{2, 3, 4}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	nullVal := null.Val[int]{}
	v = valgo.Is(NullInt(nullVal).InSlice([]int{2, 3, 4}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := null.Val[MyNumber]{}
	myVal.Set(MyNumber(1))
	v = valgo.Is(NullInt(myVal).InSlice([]MyNumber{2, 3, 4}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullIntNilIsValid(t *testing.T) {
	var v *valgo.Validation

	nullVal := null.Val[int]{}
	v = valgo.Is(NullInt(nullVal).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	nullMyVal := null.Val[MyNumber]{}
	v = valgo.Is(NullInt(nullMyVal).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullIntNilIsInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[int]{}
	val.Set(1)
	v = valgo.Is(NullInt(val).Nil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyNumber int
	myVal := null.Val[MyNumber]{}
	myVal.Set(MyNumber(1))
	v = valgo.Is(NullInt(myVal).Nil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullIntOrOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	val := null.Val[int]{}
	val.Set(1)

	// Testing Or operation with two valid conditions
	v = valgo.Is(NullInt(val).EqualTo(1).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	v = valgo.Is(NullInt(val).EqualTo(0).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	v = valgo.Is(NullInt(val).EqualTo(1).Or().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	v = valgo.Is(NullInt(val).EqualTo(0).Or().EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	v = valgo.Is(NullInt(val).EqualTo(1).EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	v = valgo.Is(NullInt(val).Not().EqualTo(0).Or().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	v = valgo.Is(NullInt(val).Not().EqualTo(1).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	v = valgo.Is(NullInt(val).EqualTo(1).Or().EqualTo(0).Or().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	v = valgo.Is(NullInt(val).EqualTo(0).Or().EqualTo(0).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	v = valgo.Is(NullInt(val).EqualTo(0).Or().EqualTo(1).EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	v = valgo.Is(NullInt(val).EqualTo(0).Or().EqualTo(1).EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	v = valgo.Is(NullInt(val).EqualTo(1).EqualTo(1).Or().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	v = valgo.Is(NullInt(val).EqualTo(1).EqualTo(0).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())

}

func TestValidatorNullIntOrOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	val := null.Val[int]{}
	val.Set(1)

	// Testing Or operation with two valid conditions
	v = valgo.Check(NullInt(val).EqualTo(1).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	v = valgo.Check(NullInt(val).EqualTo(0).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	v = valgo.Check(NullInt(val).EqualTo(1).Or().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	v = valgo.Check(NullInt(val).EqualTo(0).Or().EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	v = valgo.Check(NullInt(val).EqualTo(1).EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	v = valgo.Check(NullInt(val).Not().EqualTo(0).Or().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	v = valgo.Check(NullInt(val).Not().EqualTo(1).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	v = valgo.Check(NullInt(val).EqualTo(1).Or().EqualTo(0).Or().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	v = valgo.Check(NullInt(val).EqualTo(0).Or().EqualTo(0).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	v = valgo.Check(NullInt(val).EqualTo(0).Or().EqualTo(1).EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	v = valgo.Check(NullInt(val).EqualTo(0).Or().EqualTo(1).EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	v = valgo.Check(NullInt(val).EqualTo(1).EqualTo(1).Or().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	v = valgo.Check(NullInt(val).EqualTo(1).EqualTo(0).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullIntOrElseOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	val := null.Val[int]{}
	val.Set(1)

	// Testing OrElse operation with left valid (short-circuits, right not evaluated)
	v = valgo.Is(NullInt(val).EqualTo(1).OrElse().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with left invalid (right is evaluated and passes)
	v = valgo.Is(NullInt(val).EqualTo(0).OrElse().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with both invalid
	v = valgo.Is(NullInt(val).EqualTo(0).OrElse().EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing OrElse with Nil (left succeeds, short-circuits)
	nullVal := null.Val[int]{}
	v = valgo.Is(NullInt(nullVal).Nil().OrElse().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse with Nil (left fails, right is evaluated)
	val2 := null.Val[int]{}
	val2.Set(1)
	v = valgo.Is(NullInt(val2).Nil().OrElse().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C == A OR (B AND C)
	v = valgo.Is(NullInt(val).EqualTo(1).OrElse().EqualTo(1).EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C evaluated)
	v = valgo.Is(NullInt(val).EqualTo(0).OrElse().EqualTo(1).EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || (_true && true), v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C fails)
	v = valgo.Is(NullInt(val).EqualTo(0).OrElse().EqualTo(1).EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, false || (true && false), v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullIntOrElseOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	val := null.Val[int]{}
	val.Set(1)

	// Testing OrElse operation with left valid (short-circuits, right not evaluated)
	v = valgo.Check(NullInt(val).EqualTo(1).OrElse().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with left invalid (right is evaluated and passes)
	v = valgo.Check(NullInt(val).EqualTo(0).OrElse().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with both invalid
	v = valgo.Check(NullInt(val).EqualTo(0).OrElse().EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing OrElse with Nil (left succeeds, short-circuits)
	nullVal := null.Val[int]{}
	v = valgo.Check(NullInt(nullVal).Nil().OrElse().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse with Nil (left fails, right is evaluated)
	val2 := null.Val[int]{}
	val2.Set(1)
	v = valgo.Check(NullInt(val2).Nil().OrElse().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C == A OR (B AND C)
	v = valgo.Check(NullInt(val).EqualTo(1).OrElse().EqualTo(1).EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C evaluated)
	v = valgo.Check(NullInt(val).EqualTo(0).OrElse().EqualTo(1).EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || (_true && true), v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C fails)
	v = valgo.Check(NullInt(val).EqualTo(0).OrElse().EqualTo(1).EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, false || (true && false), v.Valid())
	assert.NotEmpty(t, v.Errors())
}
