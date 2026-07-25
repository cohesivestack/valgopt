package valgopt

import (
	"regexp"
	"testing"

	"github.com/aarondl/opt/null"
	"github.com/cohesivestack/valgo"
	"github.com/stretchr/testify/assert"
)

func TestValidatorNullStringConstructor(t *testing.T) {
	val := null.Val[string]{}
	val.Set("test")
	v := valgo.Is(NullString(val).Not().Empty())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullStringNot(t *testing.T) {
	val := null.Val[string]{}
	val.Set("test")
	v := valgo.Is(NullString(val).Not().EqualTo("other"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullStringEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[string]{}
	val.Set("test")
	v = valgo.Is(NullString(val).EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString("test"))
	v = valgo.Is(NullString(myVal).EqualTo(MyString("test")))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorNullStringEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[string]{}
	val.Set("test")
	v = valgo.Is(NullString(val).EqualTo("other"))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
	assert.Equal(t,
		"Value 0 must be equal to \"other\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString("test"))
	v = valgo.Is(NullString(myVal).EqualTo(MyString("other")))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
	assert.Equal(t,
		"Value 0 must be equal to \"other\"",
		v.Errors()["value_0"].Messages()[0])

	// Test null value
	nullVal := null.Val[string]{}
	v = valgo.Is(NullString(nullVal).EqualTo("test"))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullStringGreaterThanValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[string]{}
	val.Set("bb")
	v = valgo.Is(NullString(val).GreaterThan("ba"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString("bb"))
	v = valgo.Is(NullString(myVal).GreaterThan(MyString("ba")))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullStringGreaterThanInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[string]{}
	val1.Set("ba")
	v = valgo.Is(NullString(val1).GreaterThan("ba"))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"ba\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := null.Val[string]{}
	val2.Set("ba")
	v = valgo.Is(NullString(val2).GreaterThan("bb"))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"bb\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString("ba"))
	v = valgo.Is(NullString(myVal).GreaterThan(MyString("ba")))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"ba\"",
		v.Errors()["value_0"].Messages()[0])

	// Test null value
	nullVal := null.Val[string]{}
	v = valgo.Is(NullString(nullVal).GreaterThan("bb"))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullStringGreaterOrEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[string]{}
	val1.Set("ba")
	v = valgo.Is(NullString(val1).GreaterOrEqualTo("ba"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := null.Val[string]{}
	val2.Set("bb")
	v = valgo.Is(NullString(val2).GreaterOrEqualTo("ba"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString("ba"))
	v = valgo.Is(NullString(myVal).GreaterOrEqualTo(MyString("ba")))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorNullStringGreaterOrEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[string]{}
	val.Set("ba")
	v = valgo.Is(NullString(val).GreaterOrEqualTo("bb"))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than or equal to \"bb\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString("ba"))
	v = valgo.Is(NullString(myVal).GreaterOrEqualTo(MyString("bb")))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than or equal to \"bb\"",
		v.Errors()["value_0"].Messages()[0])

	// Test null value
	nullVal := null.Val[string]{}
	v = valgo.Is(NullString(nullVal).GreaterOrEqualTo("bb"))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullStringLessThanValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[string]{}
	val.Set("ba")
	v = valgo.Is(NullString(val).LessThan("bb"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString("ba"))
	v = valgo.Is(NullString(myVal).LessThan(MyString("bb")))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorNullStringLessThanInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[string]{}
	val1.Set("ba")
	v = valgo.Is(NullString(val1).LessThan("ba"))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"ba\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := null.Val[string]{}
	val2.Set("bb")
	v = valgo.Is(NullString(val2).LessThan("ba"))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"ba\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString("ba"))
	v = valgo.Is(NullString(myVal).LessThan(MyString("ba")))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"ba\"",
		v.Errors()["value_0"].Messages()[0])

	// Test null value
	nullVal := null.Val[string]{}
	v = valgo.Is(NullString(nullVal).LessThan("ba"))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullStringLessOrEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[string]{}
	val1.Set("ba")
	v = valgo.Is(NullString(val1).LessOrEqualTo("ba"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := null.Val[string]{}
	val2.Set("ba")
	v = valgo.Is(NullString(val2).LessOrEqualTo("bb"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString("ba"))
	v = valgo.Is(NullString(myVal).LessOrEqualTo(MyString("ba")))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorNullStringLessOrEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[string]{}
	val.Set("bb")
	v = valgo.Is(NullString(val).LessOrEqualTo("ba"))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than or equal to \"ba\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString("bb"))
	v = valgo.Is(NullString(myVal).LessOrEqualTo(MyString("ba")))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than or equal to \"ba\"",
		v.Errors()["value_0"].Messages()[0])

	// Test null value
	nullVal := null.Val[string]{}
	v = valgo.Is(NullString(nullVal).LessOrEqualTo("ba"))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullStringBetweenValid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[string]{}
	val1.Set("ab")
	v = valgo.Is(NullString(val1).Between("ab", "ae"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := null.Val[string]{}
	val2.Set("ad")
	v = valgo.Is(NullString(val2).Between("ab", "ae"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val3 := null.Val[string]{}
	val3.Set("ae")
	v = valgo.Is(NullString(val3).Between("ab", "ae"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString("ab"))
	v = valgo.Is(NullString(myVal).Between(MyString("ab"), MyString("ae")))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorNullStringBetweenInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[string]{}
	val1.Set("aa")
	v = valgo.Is(NullString(val1).Between("ab", "ae"))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"ab\" and \"ae\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := null.Val[string]{}
	val2.Set("af")
	v = valgo.Is(NullString(val2).Between("ab", "ae"))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"ab\" and \"ae\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString("aa"))
	v = valgo.Is(NullString(myVal).Between(MyString("ab"), MyString("ae")))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"ab\" and \"ae\"",
		v.Errors()["value_0"].Messages()[0])

	// Test null value
	nullVal := null.Val[string]{}
	v = valgo.Is(NullString(nullVal).Between("ab", "ae"))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullStringEmptyValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[string]{}
	val.Set("")
	v = valgo.Is(NullString(val).Empty())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString(""))
	v = valgo.Is(NullString(myVal).Empty())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorNullStringEmptyInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[string]{}
	val.Set("a")
	v = valgo.Is(NullString(val).Empty())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be empty",
		v.Errors()["value_0"].Messages()[0])

	val2 := null.Val[string]{}
	val2.Set(" ")
	v = valgo.Is(NullString(val2).Empty())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be empty",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString("a"))
	v = valgo.Is(NullString(myVal).Empty())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be empty",
		v.Errors()["value_0"].Messages()[0])

	// Test null value
	nullVal := null.Val[string]{}
	v = valgo.Is(NullString(nullVal).Empty())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullStringEmptyOrNilValid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[string]{}
	val1.Set("")
	v = valgo.Is(NullString(val1).EmptyOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	nullVal := null.Val[string]{}
	v = valgo.Is(NullString(nullVal).EmptyOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString(""))
	v = valgo.Is(NullString(myVal).EmptyOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorNullStringEmptyOrNilInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[string]{}
	val.Set("a")
	v = valgo.Is(NullString(val).EmptyOrNil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be empty",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString("a"))
	v = valgo.Is(NullString(myVal).EmptyOrNil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be empty",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullStringBlankValid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[string]{}
	val1.Set("")
	v = valgo.Is(NullString(val1).Blank())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := null.Val[string]{}
	val2.Set(" ")
	v = valgo.Is(NullString(val2).Blank())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString(" "))
	v = valgo.Is(NullString(myVal).Blank())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorNullStringBlankInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[string]{}
	val.Set("a")
	v = valgo.Is(NullString(val).Blank())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be blank",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString("a"))
	v = valgo.Is(NullString(myVal).Blank())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be blank",
		v.Errors()["value_0"].Messages()[0])

	// Test null value
	nullVal := null.Val[string]{}
	v = valgo.Is(NullString(nullVal).Blank())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullStringBlankOrNilValid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[string]{}
	val1.Set("")
	v = valgo.Is(NullString(val1).BlankOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := null.Val[string]{}
	val2.Set(" ")
	v = valgo.Is(NullString(val2).BlankOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	nullVal := null.Val[string]{}
	v = valgo.Is(NullString(nullVal).BlankOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString(" "))
	v = valgo.Is(NullString(myVal).BlankOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullStringBlankOrNilInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[string]{}
	val.Set("a")
	v = valgo.Is(NullString(val).BlankOrNil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be blank",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString("a"))
	v = valgo.Is(NullString(myVal).BlankOrNil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be blank",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullStringPassingValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[string]{}
	val.Set("test")
	v = valgo.Is(NullString(val).Passing(func(v null.Val[string]) bool {
		val, ok := v.Get()
		return ok && val == "test"
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString("test"))
	v = valgo.Is(NullString(myVal).Passing(func(v null.Val[MyString]) bool {
		val, ok := v.Get()
		return ok && val == "test"
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullStringPassingInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[string]{}
	val.Set("test1")
	v = valgo.Is(NullString(val).Passing(func(v null.Val[string]) bool {
		val, ok := v.Get()
		return ok && val == "test2"
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString("test1"))
	v = valgo.Is(NullString(myVal).Passing(func(v null.Val[MyString]) bool {
		val, ok := v.Get()
		return ok && val == "test2"
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Test null value
	nullVal := null.Val[string]{}
	v = valgo.Is(NullString(nullVal).Passing(func(v null.Val[string]) bool {
		val, ok := v.Get()
		return ok && val == "test"
	}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullStringInSliceValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[string]{}
	val.Set("up")
	v = valgo.Is(NullString(val).InSlice([]string{"down", "up", "paused"}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString("up"))
	v = valgo.Is(NullString(myVal).InSlice([]MyString{"down", "up", "paused"}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorNullStringInSliceInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[string]{}
	val.Set("up")
	v = valgo.Is(NullString(val).InSlice([]string{"down", "idle", "paused"}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString("up"))
	v = valgo.Is(NullString(myVal).InSlice([]MyString{"down", "idle", "paused"}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Test null value
	nullVal := null.Val[string]{}
	v = valgo.Is(NullString(nullVal).InSlice([]string{"down", "idle", "paused"}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullStringMatchingToValid(t *testing.T) {
	var v *valgo.Validation

	regex, _ := regexp.Compile("pre-.+")

	val := null.Val[string]{}
	val.Set("pre-approved")
	v = valgo.Is(NullString(val).MatchingTo(regex))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString("pre-approved"))
	v = valgo.Is(NullString(myVal).MatchingTo(regex))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorNullStringMatchingToInvalid(t *testing.T) {
	var v *valgo.Validation

	regex, _ := regexp.Compile("pre-.+")

	val := null.Val[string]{}
	val.Set("pre_approved")
	v = valgo.Is(NullString(val).MatchingTo(regex))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must match to \"pre-.+\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString("pre_approved"))
	v = valgo.Is(NullString(myVal).MatchingTo(regex))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must match to \"pre-.+\"",
		v.Errors()["value_0"].Messages()[0])

	// Test null value
	nullVal := null.Val[string]{}
	v = valgo.Is(NullString(nullVal).MatchingTo(regex))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullStringMaxBytesValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[string]{}
	val.Set("123456")
	v = valgo.Is(NullString(val).MaxBytes(6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := null.Val[string]{}
	val2.Set("12345")
	v = valgo.Is(NullString(val2).MaxBytes(6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString("123456"))
	v = valgo.Is(NullString(myVal).MaxBytes(6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorNullStringMaxBytesInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[string]{}
	val.Set("1234567")
	v = valgo.Is(NullString(val).MaxBytes(6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must not have a length longer than \"6\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString("1234567"))
	v = valgo.Is(NullString(myVal).MaxBytes(6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must not have a length longer than \"6\"",
		v.Errors()["value_0"].Messages()[0])

	// Test null value
	nullVal := null.Val[string]{}
	v = valgo.Is(NullString(nullVal).MaxBytes(6))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullStringMinBytesValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[string]{}
	val.Set("123456")
	v = valgo.Is(NullString(val).MinBytes(6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := null.Val[string]{}
	val2.Set("1234567")
	v = valgo.Is(NullString(val2).MinBytes(6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString("123456"))
	v = valgo.Is(NullString(myVal).MinBytes(6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorNullStringMinBytesInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[string]{}
	val.Set("12345")
	v = valgo.Is(NullString(val).MinBytes(6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must not have a length shorter than \"6\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString("12345"))
	v = valgo.Is(NullString(myVal).MinBytes(6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must not have a length shorter than \"6\"",
		v.Errors()["value_0"].Messages()[0])

	// Test null value
	nullVal := null.Val[string]{}
	v = valgo.Is(NullString(nullVal).MinBytes(6))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullStringOfByteLengthValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[string]{}
	val.Set("123456")
	v = valgo.Is(NullString(val).OfByteLength(6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString("123456"))
	v = valgo.Is(NullString(myVal).OfByteLength(6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorNullStringOfByteLengthInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[string]{}
	val1.Set("12345")
	v = valgo.Is(NullString(val1).OfByteLength(6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length equal to \"6\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := null.Val[string]{}
	val2.Set("1234567")
	v = valgo.Is(NullString(val2).OfByteLength(6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length equal to \"6\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString("12345"))
	v = valgo.Is(NullString(myVal).OfByteLength(6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length equal to \"6\"",
		v.Errors()["value_0"].Messages()[0])

	// Test null value
	nullVal := null.Val[string]{}
	v = valgo.Is(NullString(nullVal).OfByteLength(6))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullStringOfByteLengthBetweenValid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[string]{}
	val1.Set("1234")
	v = valgo.Is(NullString(val1).OfByteLengthBetween(2, 6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := null.Val[string]{}
	val2.Set("12")
	v = valgo.Is(NullString(val2).OfByteLengthBetween(2, 6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val3 := null.Val[string]{}
	val3.Set("123456")
	v = valgo.Is(NullString(val3).OfByteLengthBetween(2, 6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString("1234"))
	v = valgo.Is(NullString(myVal).OfByteLengthBetween(2, 6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorNullStringOfByteLengthBetweenInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[string]{}
	val1.Set("1")
	v = valgo.Is(NullString(val1).OfByteLengthBetween(2, 6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length between \"2\" and \"6\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := null.Val[string]{}
	val2.Set("1234567")
	v = valgo.Is(NullString(val2).OfByteLengthBetween(2, 6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length between \"2\" and \"6\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString("1"))
	v = valgo.Is(NullString(myVal).OfByteLengthBetween(2, 6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length between \"2\" and \"6\"",
		v.Errors()["value_0"].Messages()[0])

	// Test null value
	nullVal := null.Val[string]{}
	v = valgo.Is(NullString(nullVal).OfByteLengthBetween(2, 6))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullStringMaxLengthValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[string]{}
	val.Set("虎視眈々")
	v = valgo.Is(NullString(val).MaxLength(4))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := null.Val[string]{}
	val2.Set("虎視")
	v = valgo.Is(NullString(val2).MaxLength(4))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString("虎視眈々"))
	v = valgo.Is(NullString(myVal).MaxLength(4))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorNullStringMaxLengthInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[string]{}
	val.Set("虎視眈々々")
	v = valgo.Is(NullString(val).MaxLength(4))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must not have a length longer than \"4\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString("虎視眈々々"))
	v = valgo.Is(NullString(myVal).MaxLength(4))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must not have a length longer than \"4\"",
		v.Errors()["value_0"].Messages()[0])

	// Test null value
	nullVal := null.Val[string]{}
	v = valgo.Is(NullString(nullVal).MaxLength(4))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullStringMinLengthValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[string]{}
	val.Set("虎視眈々")
	v = valgo.Is(NullString(val).MinLength(4))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := null.Val[string]{}
	val2.Set("虎視眈々々")
	v = valgo.Is(NullString(val2).MinLength(4))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString("虎視眈々"))
	v = valgo.Is(NullString(myVal).MinLength(4))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorNullStringMinLengthInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[string]{}
	val.Set("虎視")
	v = valgo.Is(NullString(val).MinLength(4))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must not have a length shorter than \"4\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString("虎視"))
	v = valgo.Is(NullString(myVal).MinLength(4))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must not have a length shorter than \"4\"",
		v.Errors()["value_0"].Messages()[0])

	// Test null value
	nullVal := null.Val[string]{}
	v = valgo.Is(NullString(nullVal).MinLength(4))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullStringOfLengthValid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[string]{}
	val.Set("虎視眈々")
	v = valgo.Is(NullString(val).OfLength(4))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString("虎視眈々"))
	v = valgo.Is(NullString(myVal).OfLength(4))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorNullStringOfLengthInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[string]{}
	val1.Set("虎視")
	v = valgo.Is(NullString(val1).OfLength(4))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length equal to \"4\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := null.Val[string]{}
	val2.Set("虎視眈々々")
	v = valgo.Is(NullString(val2).OfLength(4))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length equal to \"4\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString("虎視"))
	v = valgo.Is(NullString(myVal).OfLength(4))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length equal to \"4\"",
		v.Errors()["value_0"].Messages()[0])

	// Test null value
	nullVal := null.Val[string]{}
	v = valgo.Is(NullString(nullVal).OfLength(4))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullStringOfLengthBetweenValid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[string]{}
	val1.Set("虎視")
	v = valgo.Is(NullString(val1).OfLengthBetween(2, 4))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := null.Val[string]{}
	val2.Set("虎視眈々")
	v = valgo.Is(NullString(val2).OfLengthBetween(2, 4))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString("虎視"))
	v = valgo.Is(NullString(myVal).OfLengthBetween(2, 4))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorNullStringOfLengthBetweenInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[string]{}
	val1.Set("虎")
	v = valgo.Is(NullString(val1).OfLengthBetween(2, 4))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length between \"2\" and \"4\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := null.Val[string]{}
	val2.Set("虎視眈々々")
	v = valgo.Is(NullString(val2).OfLengthBetween(2, 4))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length between \"2\" and \"4\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString("虎"))
	v = valgo.Is(NullString(myVal).OfLengthBetween(2, 4))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length between \"2\" and \"4\"",
		v.Errors()["value_0"].Messages()[0])

	// Test null value
	nullVal := null.Val[string]{}
	v = valgo.Is(NullString(nullVal).OfLengthBetween(2, 4))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullStringNilIsValid(t *testing.T) {
	var v *valgo.Validation

	nullVal := null.Val[string]{}
	v = valgo.Is(NullString(nullVal).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	nullMyVal := null.Val[MyString]{}
	v = valgo.Is(NullString(nullMyVal).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullStringNilIsInvalid(t *testing.T) {
	var v *valgo.Validation

	val := null.Val[string]{}
	val.Set("test")
	v = valgo.Is(NullString(val).Nil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string
	myVal := null.Val[MyString]{}
	myVal.Set(MyString("test"))
	v = valgo.Is(NullString(myVal).Nil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullStringOrOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	val := null.Val[string]{}
	val.Set("test")

	// Testing Or operation with two valid conditions
	v = valgo.Is(NullString(val).EqualTo("test").Or().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	v = valgo.Is(NullString(val).EqualTo("other").Or().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	v = valgo.Is(NullString(val).EqualTo("test").Or().EqualTo("other"))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	v = valgo.Is(NullString(val).EqualTo("other").Or().EqualTo("other"))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	v = valgo.Is(NullString(val).EqualTo("test").EqualTo("other"))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	v = valgo.Is(NullString(val).Not().EqualTo("other").Or().EqualTo("other"))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	v = valgo.Is(NullString(val).Not().EqualTo("test").Or().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	v = valgo.Is(NullString(val).EqualTo("test").Or().EqualTo("other").Or().EqualTo("other"))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	v = valgo.Is(NullString(val).EqualTo("other").Or().EqualTo("other").Or().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	v = valgo.Is(NullString(val).EqualTo("other").Or().EqualTo("test").EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	v = valgo.Is(NullString(val).EqualTo("other").Or().EqualTo("test").EqualTo("other"))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	v = valgo.Is(NullString(val).EqualTo("test").EqualTo("test").Or().EqualTo("other"))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	v = valgo.Is(NullString(val).EqualTo("test").EqualTo("other").Or().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())

}

func TestValidatorNullStringOrOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	val := null.Val[string]{}
	val.Set("test")

	// Testing Or operation with two valid conditions
	v = valgo.Check(NullString(val).EqualTo("test").Or().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	v = valgo.Check(NullString(val).EqualTo("other").Or().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	v = valgo.Check(NullString(val).EqualTo("test").Or().EqualTo("other"))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	v = valgo.Check(NullString(val).EqualTo("other").Or().EqualTo("other"))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	v = valgo.Check(NullString(val).EqualTo("test").EqualTo("other"))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	v = valgo.Check(NullString(val).Not().EqualTo("other").Or().EqualTo("other"))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	v = valgo.Check(NullString(val).Not().EqualTo("test").Or().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	v = valgo.Check(NullString(val).EqualTo("test").Or().EqualTo("other").Or().EqualTo("other"))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	v = valgo.Check(NullString(val).EqualTo("other").Or().EqualTo("other").Or().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	v = valgo.Check(NullString(val).EqualTo("other").Or().EqualTo("test").EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	v = valgo.Check(NullString(val).EqualTo("other").Or().EqualTo("test").EqualTo("other"))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	v = valgo.Check(NullString(val).EqualTo("test").EqualTo("test").Or().EqualTo("other"))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	v = valgo.Check(NullString(val).EqualTo("test").EqualTo("other").Or().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullStringOrElseOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	val := null.Val[string]{}
	val.Set("test")

	// Testing OrElse operation with left valid (short-circuits, right not evaluated)
	v = valgo.Is(NullString(val).EqualTo("test").OrElse().EqualTo("other"))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with left invalid (right is evaluated and passes)
	v = valgo.Is(NullString(val).EqualTo("other").OrElse().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with both invalid
	v = valgo.Is(NullString(val).EqualTo("other").OrElse().EqualTo("other"))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing OrElse with Nil (left succeeds, short-circuits)
	nullVal := null.Val[string]{}
	v = valgo.Is(NullString(nullVal).Nil().OrElse().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse with Nil (left fails, right is evaluated)
	val2 := null.Val[string]{}
	val2.Set("test")
	v = valgo.Is(NullString(val2).Nil().OrElse().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C == A OR (B AND C)
	v = valgo.Is(NullString(val).EqualTo("test").OrElse().EqualTo("test").EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C evaluated)
	v = valgo.Is(NullString(val).EqualTo("other").OrElse().EqualTo("test").EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, false || (_true && true), v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C fails)
	v = valgo.Is(NullString(val).EqualTo("other").OrElse().EqualTo("test").EqualTo("other"))
	assert.False(t, v.Valid())
	assert.Equal(t, false || (true && false), v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullStringOrElseOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	val := null.Val[string]{}
	val.Set("test")

	// Testing OrElse operation with left valid (short-circuits, right not evaluated)
	v = valgo.Check(NullString(val).EqualTo("test").OrElse().EqualTo("other"))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with left invalid (right is evaluated and passes)
	v = valgo.Check(NullString(val).EqualTo("other").OrElse().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with both invalid
	v = valgo.Check(NullString(val).EqualTo("other").OrElse().EqualTo("other"))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing OrElse with Nil (left succeeds, short-circuits)
	nullVal := null.Val[string]{}
	v = valgo.Check(NullString(nullVal).Nil().OrElse().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse with Nil (left fails, right is evaluated)
	val2 := null.Val[string]{}
	val2.Set("test")
	v = valgo.Check(NullString(val2).Nil().OrElse().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C == A OR (B AND C)
	v = valgo.Check(NullString(val).EqualTo("test").OrElse().EqualTo("test").EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C evaluated)
	v = valgo.Check(NullString(val).EqualTo("other").OrElse().EqualTo("test").EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, false || (_true && true), v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C fails)
	v = valgo.Check(NullString(val).EqualTo("other").OrElse().EqualTo("test").EqualTo("other"))
	assert.False(t, v.Valid())
	assert.Equal(t, false || (true && false), v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullStringV081LengthMethods(t *testing.T) {
	val := null.Val[string]{}
	val.Set("虎視眈々")

	v := valgo.Is(
		NullString(val).
			ByteLength(12).
			ByteLengthBetween(12, 16).
			Length(4).
			LengthBetween(2, 4),
	)
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	v = valgo.Is(NullString(val).ByteLength(4))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	v = valgo.Is(NullString(val).Length(12))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}
