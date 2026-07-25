package valgopt

import (
	"testing"

	"github.com/aarondl/opt/omit"
	"github.com/cohesivestack/valgo"
	"github.com/stretchr/testify/assert"
)

func TestValidatorOmitIntConstructor(t *testing.T) {
	val1 := omit.Val[int]{}
	val1.Set(1)
	v := valgo.Is(OmitInt(val1).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omit.Val[int8]{}
	val2.Set(int8(1))
	v = valgo.Is(OmitInt8(val2).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val3 := omit.Val[int16]{}
	val3.Set(int16(1))
	v = valgo.Is(OmitInt16(val3).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val4 := omit.Val[int32]{}
	val4.Set(int32(1))
	v = valgo.Is(OmitInt32(val4).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val5 := omit.Val[int64]{}
	val5.Set(int64(1))
	v = valgo.Is(OmitInt64(val5).Not().Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitIntNot(t *testing.T) {
	val := omit.Val[int]{}
	val.Set(1)
	v := valgo.Is(OmitInt(val).Not().EqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitIntEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[int]{}
	val.Set(2)
	v = valgo.Is(OmitInt(val).EqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyInt int
	myVal := omit.Val[MyInt]{}
	myVal.Set(MyInt(2))
	v = valgo.Is(OmitInt(myVal).EqualTo(MyInt(2)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorOmitIntEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[int]{}
	val.Set(1)
	v = valgo.Is(OmitInt(val).EqualTo(2))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
	assert.Equal(t,
		"Value 0 must be equal to \"2\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyInt int
	myVal := omit.Val[MyInt]{}
	myVal.Set(MyInt(1))
	v = valgo.Is(OmitInt(myVal).EqualTo(MyInt(2)))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
	assert.Equal(t,
		"Value 0 must be equal to \"2\"",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[int]{}
	v = valgo.Is(OmitInt(unsetVal).EqualTo(2))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitIntGreaterThanValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[int]{}
	val.Set(3)
	v = valgo.Is(OmitInt(val).GreaterThan(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyInt int
	myVal := omit.Val[MyInt]{}
	myVal.Set(MyInt(3))
	v = valgo.Is(OmitInt(myVal).GreaterThan(MyInt(2)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitIntGreaterThanInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[int]{}
	val1.Set(2)
	v = valgo.Is(OmitInt(val1).GreaterThan(2))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := omit.Val[int]{}
	val2.Set(2)
	v = valgo.Is(OmitInt(val2).GreaterThan(3))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"3\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyInt int
	myVal := omit.Val[MyInt]{}
	myVal.Set(MyInt(2))
	v = valgo.Is(OmitInt(myVal).GreaterThan(MyInt(2)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[int]{}
	v = valgo.Is(OmitInt(unsetVal).GreaterThan(2))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitIntGreaterOrEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[int]{}
	val1.Set(2)
	v = valgo.Is(OmitInt(val1).GreaterOrEqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omit.Val[int]{}
	val2.Set(3)
	v = valgo.Is(OmitInt(val2).GreaterOrEqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyInt int
	myVal := omit.Val[MyInt]{}
	myVal.Set(MyInt(2))
	v = valgo.Is(OmitInt(myVal).GreaterOrEqualTo(MyInt(2)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorOmitIntGreaterOrEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[int]{}
	val.Set(2)
	v = valgo.Is(OmitInt(val).GreaterOrEqualTo(3))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than or equal to \"3\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyInt int
	myVal := omit.Val[MyInt]{}
	myVal.Set(MyInt(2))
	v = valgo.Is(OmitInt(myVal).GreaterOrEqualTo(MyInt(3)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than or equal to \"3\"",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[int]{}
	v = valgo.Is(OmitInt(unsetVal).GreaterOrEqualTo(2))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitIntLessThanValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[int]{}
	val.Set(2)
	v = valgo.Is(OmitInt(val).LessThan(3))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyInt int
	myVal := omit.Val[MyInt]{}
	myVal.Set(MyInt(2))
	v = valgo.Is(OmitInt(myVal).LessThan(MyInt(3)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorOmitIntLessThanInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[int]{}
	val1.Set(2)
	v = valgo.Is(OmitInt(val1).LessThan(2))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := omit.Val[int]{}
	val2.Set(3)
	v = valgo.Is(OmitInt(val2).LessThan(2))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyInt int
	myVal := omit.Val[MyInt]{}
	myVal.Set(MyInt(2))
	v = valgo.Is(OmitInt(myVal).LessThan(MyInt(2)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"2\"",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[int]{}
	v = valgo.Is(OmitInt(unsetVal).LessThan(2))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitIntLessOrEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[int]{}
	val1.Set(2)
	v = valgo.Is(OmitInt(val1).LessOrEqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omit.Val[int]{}
	val2.Set(1)
	v = valgo.Is(OmitInt(val2).LessOrEqualTo(2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyInt int
	myVal := omit.Val[MyInt]{}
	myVal.Set(MyInt(2))
	v = valgo.Is(OmitInt(myVal).LessOrEqualTo(MyInt(2)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorOmitIntLessOrEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[int]{}
	val.Set(3)
	v = valgo.Is(OmitInt(val).LessOrEqualTo(2))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than or equal to \"2\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyInt int
	myVal := omit.Val[MyInt]{}
	myVal.Set(MyInt(3))
	v = valgo.Is(OmitInt(myVal).LessOrEqualTo(MyInt(2)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than or equal to \"2\"",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[int]{}
	v = valgo.Is(OmitInt(unsetVal).LessOrEqualTo(2))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitIntBetweenValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[int]{}
	val1.Set(2)
	v = valgo.Is(OmitInt(val1).Between(2, 6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omit.Val[int]{}
	val2.Set(4)
	v = valgo.Is(OmitInt(val2).Between(2, 6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val3 := omit.Val[int]{}
	val3.Set(6)
	v = valgo.Is(OmitInt(val3).Between(2, 6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyInt int
	myVal := omit.Val[MyInt]{}
	myVal.Set(MyInt(2))
	v = valgo.Is(OmitInt(myVal).Between(MyInt(2), MyInt(6)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorOmitIntBetweenInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[int]{}
	val1.Set(2)
	v = valgo.Is(OmitInt(val1).Between(3, 6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"3\" and \"6\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := omit.Val[int]{}
	val2.Set(7)
	v = valgo.Is(OmitInt(val2).Between(3, 6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"3\" and \"6\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyInt int
	myVal := omit.Val[MyInt]{}
	myVal.Set(MyInt(2))
	v = valgo.Is(OmitInt(myVal).Between(MyInt(3), MyInt(6)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"3\" and \"6\"",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[int]{}
	v = valgo.Is(OmitInt(unsetVal).Between(2, 6))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitIntZeroValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[int]{}
	val.Set(0)
	v = valgo.Is(OmitInt(val).Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyInt int
	myVal := omit.Val[MyInt]{}
	myVal.Set(MyInt(0))
	v = valgo.Is(OmitInt(myVal).Zero())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorOmitIntZeroInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[int]{}
	val.Set(1)
	v = valgo.Is(OmitInt(val).Zero())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyInt int
	myVal := omit.Val[MyInt]{}
	myVal.Set(MyInt(1))
	v = valgo.Is(OmitInt(myVal).Zero())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[int]{}
	v = valgo.Is(OmitInt(unsetVal).Zero())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitIntZeroOrUnsetValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[int]{}
	val1.Set(0)
	v = valgo.Is(OmitInt(val1).ZeroOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	unsetVal := omit.Val[int]{}
	v = valgo.Is(OmitInt(unsetVal).ZeroOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyInt int
	myVal := omit.Val[MyInt]{}
	myVal.Set(MyInt(0))
	v = valgo.Is(OmitInt(myVal).ZeroOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitIntZeroOrUnsetInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[int]{}
	val.Set(1)
	v = valgo.Is(OmitInt(val).ZeroOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyInt int
	myVal := omit.Val[MyInt]{}
	myVal.Set(MyInt(1))
	v = valgo.Is(OmitInt(myVal).ZeroOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be zero",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitIntPositiveValid(t *testing.T) {
	val := omit.Val[int]{}
	val.Set(1)
	v := valgo.Is(OmitInt(val).Positive())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorOmitIntPositiveInvalid(t *testing.T) {
	val1 := omit.Val[int]{}
	val1.Set(0)
	v := valgo.Is(OmitInt(val1).Positive())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be positive",
		v.Errors()["value_0"].Messages()[0])

	val2 := omit.Val[int]{}
	val2.Set(-1)
	v = valgo.Is(OmitInt(val2).Positive())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be positive",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[int]{}
	v = valgo.Is(OmitInt(unsetVal).Positive())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitIntNegativeValid(t *testing.T) {
	val := omit.Val[int]{}
	val.Set(-1)
	v := valgo.Is(OmitInt(val).Negative())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitIntNegativeInvalid(t *testing.T) {
	val1 := omit.Val[int]{}
	val1.Set(0)
	v := valgo.Is(OmitInt(val1).Negative())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be negative",
		v.Errors()["value_0"].Messages()[0])

	val2 := omit.Val[int]{}
	val2.Set(1)
	v = valgo.Is(OmitInt(val2).Negative())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be negative",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[int]{}
	v = valgo.Is(OmitInt(unsetVal).Negative())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitIntPassingValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[int]{}
	val.Set(1)
	v = valgo.Is(OmitInt(val).Passing(func(v omit.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 1
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyInt int
	myVal := omit.Val[MyInt]{}
	myVal.Set(MyInt(1))
	v = valgo.Is(OmitInt(myVal).Passing(func(v omit.Val[MyInt]) bool {
		val, ok := v.Get()
		return ok && val == 1
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitIntPassingInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[int]{}
	val.Set(1)
	v = valgo.Is(OmitInt(val).Passing(func(v omit.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 2
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyInt int
	myVal := omit.Val[MyInt]{}
	myVal.Set(MyInt(1))
	v = valgo.Is(OmitInt(myVal).Passing(func(v omit.Val[MyInt]) bool {
		val, ok := v.Get()
		return ok && val == 2
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[int]{}
	v = valgo.Is(OmitInt(unsetVal).Passing(func(v omit.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 1
	}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitIntInSliceValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[int]{}
	val.Set(2)
	v = valgo.Is(OmitInt(val).InSlice([]int{1, 2, 3}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyInt int
	myVal := omit.Val[MyInt]{}
	myVal.Set(MyInt(2))
	v = valgo.Is(OmitInt(myVal).InSlice([]MyInt{1, 2, 3}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitIntInSliceInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[int]{}
	val.Set(4)
	v = valgo.Is(OmitInt(val).InSlice([]int{1, 2, 3}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyInt int
	myVal := omit.Val[MyInt]{}
	myVal.Set(MyInt(4))
	v = valgo.Is(OmitInt(myVal).InSlice([]MyInt{1, 2, 3}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[int]{}
	v = valgo.Is(OmitInt(unsetVal).InSlice([]int{1, 2, 3}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitIntOrOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	// Testing Or operation with two valid conditions
	val1 := omit.Val[int]{}
	val1.Set(1)
	v = valgo.Is(OmitInt(val1).EqualTo(int(1)).Or().EqualTo(int(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	val2 := omit.Val[int]{}
	val2.Set(1)
	v = valgo.Is(OmitInt(val2).EqualTo(int(0)).Or().EqualTo(int(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	val3 := omit.Val[int]{}
	val3.Set(1)
	v = valgo.Is(OmitInt(val3).EqualTo(int(1)).Or().EqualTo(int(0)))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	val4 := omit.Val[int]{}
	val4.Set(1)
	v = valgo.Is(OmitInt(val4).EqualTo(int(0)).Or().EqualTo(int(0)))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	val5 := omit.Val[int]{}
	val5.Set(1)
	v = valgo.Is(OmitInt(val5).EqualTo(int(1)).EqualTo(int(0)))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	val6 := omit.Val[int]{}
	val6.Set(1)
	v = valgo.Is(OmitInt(val6).Not().EqualTo(int(0)).Or().EqualTo(int(0)))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	val7 := omit.Val[int]{}
	val7.Set(1)
	v = valgo.Is(OmitInt(val7).Not().EqualTo(int(1)).Or().EqualTo(int(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	val8 := omit.Val[int]{}
	val8.Set(1)
	v = valgo.Is(OmitInt(val8).EqualTo(int(1)).Or().EqualTo(int(0)).Or().EqualTo(int(0)))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	val9 := omit.Val[int]{}
	val9.Set(1)
	v = valgo.Is(OmitInt(val9).EqualTo(int(0)).Or().EqualTo(int(0)).Or().EqualTo(int(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	val10 := omit.Val[int]{}
	val10.Set(1)
	v = valgo.Is(OmitInt(val10).EqualTo(int(0)).Or().EqualTo(int(1)).EqualTo(int(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	val11 := omit.Val[int]{}
	val11.Set(1)
	v = valgo.Is(OmitInt(val11).EqualTo(int(0)).Or().EqualTo(int(1)).EqualTo(int(0)))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	val12 := omit.Val[int]{}
	val12.Set(1)
	v = valgo.Is(OmitInt(val12).EqualTo(int(1)).EqualTo(int(1)).Or().EqualTo(int(0)))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	val13 := omit.Val[int]{}
	val13.Set(1)
	v = valgo.Is(OmitInt(val13).EqualTo(int(1)).EqualTo(int(0)).Or().EqualTo(int(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())

}

func TestValidatorOmitIntOrOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	// Testing Or operation with two valid conditions
	val1 := omit.Val[int]{}
	val1.Set(1)
	v = valgo.Check(OmitInt(val1).EqualTo(int(1)).Or().EqualTo(int(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	val2 := omit.Val[int]{}
	val2.Set(1)
	v = valgo.Check(OmitInt(val2).EqualTo(int(0)).Or().EqualTo(int(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	val3 := omit.Val[int]{}
	val3.Set(1)
	v = valgo.Check(OmitInt(val3).EqualTo(int(1)).Or().EqualTo(int(0)))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	val4 := omit.Val[int]{}
	val4.Set(1)
	v = valgo.Check(OmitInt(val4).EqualTo(int(0)).Or().EqualTo(int(0)))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	val5 := omit.Val[int]{}
	val5.Set(1)
	v = valgo.Check(OmitInt(val5).EqualTo(int(1)).EqualTo(int(0)))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	val6 := omit.Val[int]{}
	val6.Set(1)
	v = valgo.Check(OmitInt(val6).Not().EqualTo(int(0)).Or().EqualTo(int(0)))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	val7 := omit.Val[int]{}
	val7.Set(1)
	v = valgo.Check(OmitInt(val7).Not().EqualTo(int(1)).Or().EqualTo(int(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	val8 := omit.Val[int]{}
	val8.Set(1)
	v = valgo.Check(OmitInt(val8).EqualTo(int(1)).Or().EqualTo(int(0)).Or().EqualTo(int(0)))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	val9 := omit.Val[int]{}
	val9.Set(1)
	v = valgo.Check(OmitInt(val9).EqualTo(int(0)).Or().EqualTo(int(0)).Or().EqualTo(int(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	val10 := omit.Val[int]{}
	val10.Set(1)
	v = valgo.Check(OmitInt(val10).EqualTo(int(0)).Or().EqualTo(int(1)).EqualTo(int(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	val11 := omit.Val[int]{}
	val11.Set(1)
	v = valgo.Check(OmitInt(val11).EqualTo(int(0)).Or().EqualTo(int(1)).EqualTo(int(0)))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	val12 := omit.Val[int]{}
	val12.Set(1)
	v = valgo.Check(OmitInt(val12).EqualTo(int(1)).EqualTo(int(1)).Or().EqualTo(int(0)))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	val13 := omit.Val[int]{}
	val13.Set(1)
	v = valgo.Check(OmitInt(val13).EqualTo(int(1)).EqualTo(int(0)).Or().EqualTo(int(1)))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitIntOrElseOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	val := omit.Val[int]{}
	val.Set(1)

	// Testing OrElse operation with left valid (short-circuits, right not evaluated)
	v = valgo.Is(OmitInt(val).EqualTo(1).OrElse().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with left invalid (right is evaluated and passes)
	v = valgo.Is(OmitInt(val).EqualTo(0).OrElse().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with both invalid
	v = valgo.Is(OmitInt(val).EqualTo(0).OrElse().EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing OrElse with Unset (left succeeds, short-circuits)
	unsetVal := omit.Val[int]{}
	v = valgo.Is(OmitInt(unsetVal).Not().Set().OrElse().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse with Unset (left fails, right is evaluated)
	val2 := omit.Val[int]{}
	val2.Set(1)
	v = valgo.Is(OmitInt(val2).Not().Set().OrElse().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C == A OR (B AND C)
	v = valgo.Is(OmitInt(val).EqualTo(1).OrElse().EqualTo(1).EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C evaluated)
	v = valgo.Is(OmitInt(val).EqualTo(0).OrElse().EqualTo(1).EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || (_true && true), v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C fails)
	v = valgo.Is(OmitInt(val).EqualTo(0).OrElse().EqualTo(1).EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, false || (true && false), v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitIntOrElseOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	val := omit.Val[int]{}
	val.Set(1)

	// Testing OrElse operation with left valid (short-circuits, right not evaluated)
	v = valgo.Check(OmitInt(val).EqualTo(1).OrElse().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with left invalid (right is evaluated and passes)
	v = valgo.Check(OmitInt(val).EqualTo(0).OrElse().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with both invalid
	v = valgo.Check(OmitInt(val).EqualTo(0).OrElse().EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing OrElse with Unset (left succeeds, short-circuits)
	unsetVal := omit.Val[int]{}
	v = valgo.Check(OmitInt(unsetVal).Not().Set().OrElse().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse with Unset (left fails, right is evaluated)
	val2 := omit.Val[int]{}
	val2.Set(1)
	v = valgo.Check(OmitInt(val2).Not().Set().OrElse().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C == A OR (B AND C)
	v = valgo.Check(OmitInt(val).EqualTo(1).OrElse().EqualTo(1).EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C evaluated)
	v = valgo.Check(OmitInt(val).EqualTo(0).OrElse().EqualTo(1).EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || (_true && true), v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C fails)
	v = valgo.Check(OmitInt(val).EqualTo(0).OrElse().EqualTo(1).EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, false || (true && false), v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitIntSetValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[int]{}
	val.Set(1)
	v = valgo.Is(OmitInt(val).Set())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitIntSetInvalid(t *testing.T) {
	var v *valgo.Validation

	unsetVal := omit.Val[int]{}
	v = valgo.Is(OmitInt(unsetVal).Set())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}
