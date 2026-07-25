package valgopt

import (
	"testing"

	"github.com/aarondl/opt/omit"
	"github.com/cohesivestack/valgo"
	"github.com/stretchr/testify/assert"
)

func TestValidatorOmitNumberConstructor(t *testing.T) {
	val1 := omit.Val[int]{}
	val1.Set(1)
	v := valgo.Is(OmitNumber(val1).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omit.Val[float32]{}
	val2.Set(1.0)
	v = valgo.Is(OmitNumber(val2).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val3 := omit.Val[uint]{}
	val3.Set(1)
	v = valgo.Is(OmitNumber(val3).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNumberNot(t *testing.T) {
	val := omit.Val[int]{}
	val.Set(1)
	v := valgo.Is(OmitNumber(val).Not().EqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNumberEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[int]{}
	val.Set(2)
	v = valgo.Is(OmitNumber(val).EqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with float
	val2 := omit.Val[float32]{}
	val2.Set(2.0)
	v = valgo.Is(OmitNumber(val2).EqualTo(2.0))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with uint
	val3 := omit.Val[uint]{}
	val3.Set(2)
	v = valgo.Is(OmitNumber(val3).EqualTo(uint(2)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omit.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(OmitNumber(myVal).EqualTo(MyNumber(2)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNumberEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[int]{}
	val.Set(1)
	v = valgo.Is(OmitNumber(val).EqualTo(2))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
	assert.Equal(t,
		"Value 0 must be equal to \"2\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyNumber int
	myVal := omit.Val[MyNumber]{}
	myVal.Set(MyNumber(1))
	v = valgo.Is(OmitNumber(myVal).EqualTo(MyNumber(2)))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
	assert.Equal(t,
		"Value 0 must be equal to \"2\"",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[int]{}
	v = valgo.Is(OmitNumber(unsetVal).EqualTo(2))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNumberGreaterThanValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[int]{}
	val.Set(3)
	v = valgo.Is(OmitNumber(val).GreaterThan(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with float
	val2 := omit.Val[float32]{}
	val2.Set(3.0)
	v = valgo.Is(OmitNumber(val2).GreaterThan(2.0))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omit.Val[MyNumber]{}
	myVal.Set(MyNumber(3))
	v = valgo.Is(OmitNumber(myVal).GreaterThan(MyNumber(2)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNumberGreaterThanInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[int]{}
	val1.Set(2)
	v = valgo.Is(OmitNumber(val1).GreaterThan(2))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := omit.Val[int]{}
	val2.Set(2)
	v = valgo.Is(OmitNumber(val2).GreaterThan(3))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"3\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyNumber int
	myVal := omit.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(OmitNumber(myVal).GreaterThan(MyNumber(2)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[int]{}
	v = valgo.Is(OmitNumber(unsetVal).GreaterThan(2))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNumberGreaterOrEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[int]{}
	val1.Set(2)
	v = valgo.Is(OmitNumber(val1).GreaterOrEqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omit.Val[int]{}
	val2.Set(3)
	v = valgo.Is(OmitNumber(val2).GreaterOrEqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omit.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(OmitNumber(myVal).GreaterOrEqualTo(MyNumber(2)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNumberGreaterOrEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[int]{}
	val.Set(2)
	v = valgo.Is(OmitNumber(val).GreaterOrEqualTo(3))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than or equal to \"3\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyNumber int
	myVal := omit.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(OmitNumber(myVal).GreaterOrEqualTo(MyNumber(3)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than or equal to \"3\"",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[int]{}
	v = valgo.Is(OmitNumber(unsetVal).GreaterOrEqualTo(2))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNumberLessThanValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[int]{}
	val.Set(2)
	v = valgo.Is(OmitNumber(val).LessThan(3))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omit.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(OmitNumber(myVal).LessThan(MyNumber(3)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNumberLessThanInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[int]{}
	val1.Set(2)
	v = valgo.Is(OmitNumber(val1).LessThan(2))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := omit.Val[int]{}
	val2.Set(3)
	v = valgo.Is(OmitNumber(val2).LessThan(2))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyNumber int
	myVal := omit.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(OmitNumber(myVal).LessThan(MyNumber(2)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[int]{}
	v = valgo.Is(OmitNumber(unsetVal).LessThan(2))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNumberLessOrEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[int]{}
	val1.Set(2)
	v = valgo.Is(OmitNumber(val1).LessOrEqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omit.Val[int]{}
	val2.Set(1)
	v = valgo.Is(OmitNumber(val2).LessOrEqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omit.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(OmitNumber(myVal).LessOrEqualTo(MyNumber(2)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNumberLessOrEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[int]{}
	val.Set(3)
	v = valgo.Is(OmitNumber(val).LessOrEqualTo(2))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than or equal to \"2\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyNumber int
	myVal := omit.Val[MyNumber]{}
	myVal.Set(MyNumber(3))
	v = valgo.Is(OmitNumber(myVal).LessOrEqualTo(MyNumber(2)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than or equal to \"2\"",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[int]{}
	v = valgo.Is(OmitNumber(unsetVal).LessOrEqualTo(2))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNumberBetweenValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[int]{}
	val1.Set(2)
	v = valgo.Is(OmitNumber(val1).Between(2, 6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omit.Val[int]{}
	val2.Set(4)
	v = valgo.Is(OmitNumber(val2).Between(2, 6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val3 := omit.Val[int]{}
	val3.Set(6)
	v = valgo.Is(OmitNumber(val3).Between(2, 6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with float
	val4 := omit.Val[float32]{}
	val4.Set(4.0)
	v = valgo.Is(OmitNumber(val4).Between(2.0, 6.0))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omit.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(OmitNumber(myVal).Between(MyNumber(2), MyNumber(6)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNumberBetweenInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[int]{}
	val1.Set(2)
	v = valgo.Is(OmitNumber(val1).Between(3, 6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"3\" and \"6\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := omit.Val[int]{}
	val2.Set(7)
	v = valgo.Is(OmitNumber(val2).Between(3, 6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"3\" and \"6\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyNumber int
	myVal := omit.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(OmitNumber(myVal).Between(MyNumber(3), MyNumber(6)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"3\" and \"6\"",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[int]{}
	v = valgo.Is(OmitNumber(unsetVal).Between(2, 6))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNumberZeroValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[int]{}
	val.Set(0)
	v = valgo.Is(OmitNumber(val).Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with float
	val2 := omit.Val[float32]{}
	val2.Set(0.0)
	v = valgo.Is(OmitNumber(val2).Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omit.Val[MyNumber]{}
	myVal.Set(MyNumber(0))
	v = valgo.Is(OmitNumber(myVal).Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNumberZeroInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[int]{}
	val.Set(1)
	v = valgo.Is(OmitNumber(val).Zero())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyNumber int
	myVal := omit.Val[MyNumber]{}
	myVal.Set(MyNumber(1))
	v = valgo.Is(OmitNumber(myVal).Zero())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[int]{}
	v = valgo.Is(OmitNumber(unsetVal).Zero())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNumberZeroOrUnsetValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[int]{}
	val1.Set(0)
	v = valgo.Is(OmitNumber(val1).ZeroOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	unsetVal := omit.Val[int]{}
	v = valgo.Is(OmitNumber(unsetVal).ZeroOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omit.Val[MyNumber]{}
	myVal.Set(MyNumber(0))
	v = valgo.Is(OmitNumber(myVal).ZeroOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNumberZeroOrUnsetInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[int]{}
	val.Set(1)
	v = valgo.Is(OmitNumber(val).ZeroOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyNumber int
	myVal := omit.Val[MyNumber]{}
	myVal.Set(MyNumber(1))
	v = valgo.Is(OmitNumber(myVal).ZeroOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNumberSetValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[int]{}
	val1.Set(1)
	v = valgo.Is(OmitNumber(val1).Set())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with float
	val2 := omit.Val[float32]{}
	val2.Set(1.0)
	v = valgo.Is(OmitNumber(val2).Set())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNumberSetInvalid(t *testing.T) {
	var v *valgo.Validation

	unsetVal := omit.Val[int]{}
	v = valgo.Is(OmitNumber(unsetVal).Set())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNumberPassingValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[int]{}
	val.Set(1)
	v = valgo.Is(OmitNumber(val).Passing(func(v omit.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 1
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omit.Val[MyNumber]{}
	myVal.Set(MyNumber(1))
	v = valgo.Is(OmitNumber(myVal).Passing(func(v omit.Val[MyNumber]) bool {
		val, ok := v.Get()
		return ok && val == 1
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNumberPassingInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[int]{}
	val.Set(1)
	v = valgo.Is(OmitNumber(val).Passing(func(v omit.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 2
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyNumber int
	myVal := omit.Val[MyNumber]{}
	myVal.Set(MyNumber(1))
	v = valgo.Is(OmitNumber(myVal).Passing(func(v omit.Val[MyNumber]) bool {
		val, ok := v.Get()
		return ok && val == 2
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[int]{}
	v = valgo.Is(OmitNumber(unsetVal).Passing(func(v omit.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 1
	}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNumberInSliceValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[int]{}
	val.Set(2)
	v = valgo.Is(OmitNumber(val).InSlice([]int{1, 2, 3}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with float
	val2 := omit.Val[float32]{}
	val2.Set(2.0)
	v = valgo.Is(OmitNumber(val2).InSlice([]float32{1.0, 2.0, 3.0}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyNumber int
	myVal := omit.Val[MyNumber]{}
	myVal.Set(MyNumber(2))
	v = valgo.Is(OmitNumber(myVal).InSlice([]MyNumber{1, 2, 3}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNumberInSliceInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[int]{}
	val.Set(1)
	v = valgo.Is(OmitNumber(val).InSlice([]int{2, 3, 4}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyNumber int
	myVal := omit.Val[MyNumber]{}
	myVal.Set(MyNumber(1))
	v = valgo.Is(OmitNumber(myVal).InSlice([]MyNumber{2, 3, 4}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[int]{}
	v = valgo.Is(OmitNumber(unsetVal).InSlice([]int{1, 2, 3}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNumberOrOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	val := omit.Val[int]{}
	val.Set(1)

	// Testing Or operation with two valid conditions
	v = valgo.Is(OmitNumber(val).EqualTo(1).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	v = valgo.Is(OmitNumber(val).EqualTo(0).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	v = valgo.Is(OmitNumber(val).EqualTo(1).Or().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	v = valgo.Is(OmitNumber(val).EqualTo(0).Or().EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	v = valgo.Is(OmitNumber(val).EqualTo(1).EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	v = valgo.Is(OmitNumber(val).Not().EqualTo(0).Or().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	v = valgo.Is(OmitNumber(val).Not().EqualTo(1).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	v = valgo.Is(OmitNumber(val).EqualTo(1).Or().EqualTo(0).Or().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	v = valgo.Is(OmitNumber(val).EqualTo(0).Or().EqualTo(0).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	v = valgo.Is(OmitNumber(val).EqualTo(0).Or().EqualTo(1).EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	v = valgo.Is(OmitNumber(val).EqualTo(0).Or().EqualTo(1).EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	v = valgo.Is(OmitNumber(val).EqualTo(1).EqualTo(1).Or().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	v = valgo.Is(OmitNumber(val).EqualTo(1).EqualTo(0).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNumberOrOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	val := omit.Val[int]{}
	val.Set(1)

	// Testing Or operation with two valid conditions
	v = valgo.Check(OmitNumber(val).EqualTo(1).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	v = valgo.Check(OmitNumber(val).EqualTo(0).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	v = valgo.Check(OmitNumber(val).EqualTo(1).Or().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	v = valgo.Check(OmitNumber(val).EqualTo(0).Or().EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	v = valgo.Check(OmitNumber(val).EqualTo(1).EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	v = valgo.Check(OmitNumber(val).Not().EqualTo(0).Or().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	v = valgo.Check(OmitNumber(val).Not().EqualTo(1).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	v = valgo.Check(OmitNumber(val).EqualTo(1).Or().EqualTo(0).Or().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	v = valgo.Check(OmitNumber(val).EqualTo(0).Or().EqualTo(0).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	v = valgo.Check(OmitNumber(val).EqualTo(0).Or().EqualTo(1).EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	v = valgo.Check(OmitNumber(val).EqualTo(0).Or().EqualTo(1).EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	v = valgo.Check(OmitNumber(val).EqualTo(1).EqualTo(1).Or().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	v = valgo.Check(OmitNumber(val).EqualTo(1).EqualTo(0).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}
