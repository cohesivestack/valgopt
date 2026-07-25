package valgopt

import (
	"regexp"
	"testing"

	"github.com/aarondl/opt/omit"
	"github.com/cohesivestack/valgo"
	"github.com/stretchr/testify/assert"
)

func TestValidatorOmitStringConstructor(t *testing.T) {
	val := omit.Val[string]{}
	val.Set("text1")
	v := valgo.Is(OmitString(val).Not().EqualTo("text2"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitStringNot(t *testing.T) {
	val := omit.Val[string]{}
	val.Set("text1")
	v := valgo.Is(OmitString(val).Not().EqualTo("text2"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitStringEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[string]{}
	val.Set("text")
	v = valgo.Is(OmitString(val).EqualTo("text"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omit.Val[MyString]{}
	myVal.Set(MyString("text"))
	v = valgo.Is(OmitString(myVal).EqualTo(MyString("text")))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorOmitStringEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[string]{}
	val.Set("text1")
	v = valgo.Is(OmitString(val).EqualTo("text2"))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
	assert.Equal(t,
		"Value 0 must be equal to \"text2\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string
	myVal := omit.Val[MyString]{}
	myVal.Set(MyString("text1"))
	v = valgo.Is(OmitString(myVal).EqualTo(MyString("text2")))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
	assert.Equal(t,
		"Value 0 must be equal to \"text2\"",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[string]{}
	v = valgo.Is(OmitString(unsetVal).EqualTo("text2"))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitStringGreaterThanValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[string]{}
	val.Set("ab")
	v = valgo.Is(OmitString(val).GreaterThan("aa"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omit.Val[MyString]{}
	myVal.Set(MyString("ab"))
	v = valgo.Is(OmitString(myVal).GreaterThan(MyString("aa")))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitStringGreaterThanInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[string]{}
	val1.Set("aa")
	v = valgo.Is(OmitString(val1).GreaterThan("aa"))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"aa\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := omit.Val[string]{}
	val2.Set("aa")
	v = valgo.Is(OmitString(val2).GreaterThan("ab"))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"ab\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string
	myVal := omit.Val[MyString]{}
	myVal.Set(MyString("aa"))
	v = valgo.Is(OmitString(myVal).GreaterThan(MyString("aa")))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"aa\"",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[string]{}
	v = valgo.Is(OmitString(unsetVal).GreaterThan("aa"))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitStringGreaterOrEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[string]{}
	val.Set("aa")
	v = valgo.Is(OmitString(val).GreaterOrEqualTo("aa"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omit.Val[string]{}
	val2.Set("ab")
	v = valgo.Is(OmitString(val2).GreaterOrEqualTo("aa"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string

	myVal := omit.Val[MyString]{}
	myVal.Set(MyString("aa"))
	v = valgo.Is(OmitString(myVal).GreaterOrEqualTo("aa"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorOmitStringGreaterOrEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[string]{}
	val.Set("aa")
	v = valgo.Is(OmitString(val).GreaterOrEqualTo("ab"))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than or equal to \"ab\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string

	myVal := omit.Val[MyString]{}
	myVal.Set(MyString("aa"))
	v = valgo.Is(OmitString(myVal).GreaterOrEqualTo(MyString("ab")))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than or equal to \"ab\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitStringLessThanValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[string]{}
	val.Set("aa")
	v = valgo.Is(OmitString(val).LessThan("ab"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string

	myVal := omit.Val[MyString]{}
	myVal.Set(MyString("aa"))
	v = valgo.Is(OmitString(myVal).LessThan("ab"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorOmitStringLessThanInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[string]{}
	val.Set("aa")
	v = valgo.Is(OmitString(val).LessThan("aa"))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"aa\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := omit.Val[string]{}
	val2.Set("ab")
	v = valgo.Is(OmitString(val2).LessThan("aa"))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"aa\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string

	myVal := omit.Val[MyString]{}
	myVal.Set(MyString("aa"))
	v = valgo.Is(OmitString(myVal).LessThan(MyString("aa")))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"aa\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitStringLessOrEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[string]{}
	val.Set("aa")
	v = valgo.Is(OmitString(val).LessOrEqualTo("aa"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omit.Val[string]{}
	val2.Set("aa")
	v = valgo.Is(OmitString(val2).LessOrEqualTo("ab"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string

	myVal := omit.Val[MyString]{}
	myVal.Set(MyString("aa"))
	v = valgo.Is(OmitString(myVal).LessOrEqualTo("aa"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorOmitStringLessOrEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[string]{}
	val.Set("ab")
	v = valgo.Is(OmitString(val).LessOrEqualTo("aa"))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than or equal to \"aa\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string

	myVal := omit.Val[MyString]{}
	myVal.Set(MyString("ab"))
	v = valgo.Is(OmitString(myVal).LessOrEqualTo("aa"))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than or equal to \"aa\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitStringBetweenValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[string]{}
	val.Set("aa")
	v = valgo.Is(OmitString(val).Between("aa", "ae"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omit.Val[string]{}
	val2.Set("ac")
	v = valgo.Is(OmitString(val2).Between("aa", "ae"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val3 := omit.Val[string]{}
	val3.Set("ae")
	v = valgo.Is(OmitString(val3).Between("aa", "ae"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string

	myVal := omit.Val[MyString]{}
	myVal.Set(MyString("aa"))
	v = valgo.Is(OmitString(myVal).Between("aa", "ae"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorOmitStringBetweenInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[string]{}
	val.Set("aa")
	v = valgo.Is(OmitString(val).Between("ab", "ae"))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"ab\" and \"ae\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := omit.Val[string]{}
	val2.Set("af")
	v = valgo.Is(OmitString(val2).Between("ab", "ae"))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"ab\" and \"ae\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string
	var myString1 MyString = "aa"
	var myString2 MyString = "ab"
	var myString3 MyString = "ae"

	myVal := omit.Val[MyString]{}
	myVal.Set(myString1)
	v = valgo.Is(OmitString(myVal).Between(myString2, myString3))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"ab\" and \"ae\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitStringEmptyValid(t *testing.T) {
	var v *valgo.Validation

	emptyVal := omit.Val[string]{}
	emptyVal.Set("")
	v = valgo.Is(OmitString(emptyVal).Empty())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string

	myVal := omit.Val[MyString]{}
	myVal.Set(MyString(""))
	v = valgo.Is(OmitString(myVal).Empty())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorOmitStringEmptyInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[string]{}
	val.Set("a")
	v = valgo.Is(OmitString(val).Empty())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be empty",
		v.Errors()["value_0"].Messages()[0])

	val2 := omit.Val[string]{}
	val2.Set(" ")
	v = valgo.Is(OmitString(val2).Empty())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be empty",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string

	myVal := omit.Val[MyString]{}
	myVal.Set(MyString("a"))
	v = valgo.Is(OmitString(myVal).Empty())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be empty",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitStringBlankValid(t *testing.T) {
	var v *valgo.Validation

	emptyVal := omit.Val[string]{}
	emptyVal.Set("")
	v = valgo.Is(OmitString(emptyVal).Blank())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val := omit.Val[string]{}
	val.Set(" ")
	v = valgo.Is(OmitString(val).Blank())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string

	myVal := omit.Val[MyString]{}
	myVal.Set(MyString(" "))
	v = valgo.Is(OmitString(myVal).Blank())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorOmitStringBlankInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[string]{}
	val.Set("a")
	v = valgo.Is(OmitString(val).Blank())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be blank",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string

	myVal := omit.Val[MyString]{}
	myVal.Set(MyString("a"))
	v = valgo.Is(OmitString(myVal).Blank())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be blank",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitStringEmptyOrUnsetValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[string]{}
	val1.Set("")
	v = valgo.Is(OmitString(val1).EmptyOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	unsetVal := omit.Val[string]{}
	v = valgo.Is(OmitString(unsetVal).EmptyOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omit.Val[MyString]{}
	myVal.Set(MyString(""))
	v = valgo.Is(OmitString(myVal).EmptyOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitStringEmptyOrUnsetInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[string]{}
	val.Set("a")
	v = valgo.Is(OmitString(val).EmptyOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be empty",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string
	myVal := omit.Val[MyString]{}
	myVal.Set(MyString("a"))
	v = valgo.Is(OmitString(myVal).EmptyOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be empty",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitStringBlankOrUnsetValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[string]{}
	val1.Set("")
	v = valgo.Is(OmitString(val1).BlankOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omit.Val[string]{}
	val2.Set(" ")
	v = valgo.Is(OmitString(val2).BlankOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	unsetVal := omit.Val[string]{}
	v = valgo.Is(OmitString(unsetVal).BlankOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omit.Val[MyString]{}
	myVal.Set(MyString(" "))
	v = valgo.Is(OmitString(myVal).BlankOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitStringBlankOrUnsetInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[string]{}
	val.Set("a")
	v = valgo.Is(OmitString(val).BlankOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be blank",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string
	myVal := omit.Val[MyString]{}
	myVal.Set(MyString("a"))
	v = valgo.Is(OmitString(myVal).BlankOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be blank",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitStringPassingValid(t *testing.T) {

	var v *valgo.Validation

	val := omit.Val[string]{}
	val.Set("text")
	v = valgo.Is(OmitString(val).Passing(func(v omit.Val[string]) bool {
		val, ok := v.Get()
		return ok && val == "text"
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string

	myVal := omit.Val[MyString]{}
	myVal.Set(MyString("text"))
	v = valgo.Is(OmitString(myVal).Passing(func(v omit.Val[MyString]) bool {
		val, ok := v.Get()
		return ok && val == "text"
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitStringPassingInvalid(t *testing.T) {

	var v *valgo.Validation

	val := omit.Val[string]{}
	val.Set("text1")
	v = valgo.Is(OmitString(val).Passing(func(v omit.Val[string]) bool {
		val, ok := v.Get()
		return ok && val == "text2"
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string

	myVal := omit.Val[MyString]{}
	myVal.Set(MyString("text1"))
	v = valgo.Is(OmitString(myVal).Passing(func(v omit.Val[MyString]) bool {
		val, ok := v.Get()
		return ok && val == "text2"
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitStringInSliceValid(t *testing.T) {

	var v *valgo.Validation

	val := omit.Val[string]{}
	val.Set("up")
	v = valgo.Is(OmitString(val).InSlice([]string{"down", "up", "paused"}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string

	myVal := omit.Val[MyString]{}
	myVal.Set(MyString("up"))
	v = valgo.Is(OmitString(myVal).InSlice([]MyString{"down", "up", "paused"}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitStringInSliceInvalid(t *testing.T) {

	var v *valgo.Validation

	val := omit.Val[string]{}
	val.Set("up")
	v = valgo.Is(OmitString(val).InSlice([]string{"down", "idle", "paused"}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string

	myVal := omit.Val[MyString]{}
	myVal.Set(MyString("up"))
	v = valgo.Is(OmitString(myVal).InSlice([]MyString{"down", "indle", "paused"}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitStringMatchingToValid(t *testing.T) {

	var v *valgo.Validation

	regex, _ := regexp.Compile("pre-.+")

	val := omit.Val[string]{}
	val.Set("pre-approved")
	v = valgo.Is(OmitString(val).MatchingTo(regex))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string

	myVal := omit.Val[MyString]{}
	myVal.Set(MyString("pre-approved"))
	v = valgo.Is(OmitString(myVal).MatchingTo(regex))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorOmitStringMatchingToInvalid(t *testing.T) {

	var v *valgo.Validation

	regex, _ := regexp.Compile("pre-.+")

	val := omit.Val[string]{}
	val.Set("pre_approved")
	v = valgo.Is(OmitString(val).MatchingTo(regex))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must match to \"pre-.+\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string

	myVal := omit.Val[MyString]{}
	myVal.Set(MyString("pre_approved"))
	v = valgo.Is(OmitString(myVal).MatchingTo(regex))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must match to \"pre-.+\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitStringMaxBytesValid(t *testing.T) {

	var v *valgo.Validation

	val := omit.Val[string]{}
	val.Set("123456")
	v = valgo.Is(OmitString(val).MaxBytes(6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omit.Val[string]{}
	val2.Set("12345")
	v = valgo.Is(OmitString(val2).MaxBytes(6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string

	myVal := omit.Val[MyString]{}
	myVal.Set(MyString("123456"))
	v = valgo.Is(OmitString(myVal).MaxBytes(6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorOmitStringMaxBytesInvalid(t *testing.T) {

	var v *valgo.Validation

	val := omit.Val[string]{}
	val.Set("1234567")
	v = valgo.Is(OmitString(val).MaxBytes(6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must not have a length longer than \"6\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string

	myVal := omit.Val[MyString]{}
	myVal.Set(MyString("1234567"))
	v = valgo.Is(OmitString(myVal).MaxBytes(6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must not have a length longer than \"6\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitStringMinBytesValid(t *testing.T) {

	var v *valgo.Validation

	val := omit.Val[string]{}
	val.Set("123456")
	v = valgo.Is(OmitString(val).MinBytes(6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omit.Val[string]{}
	val2.Set("1234567")
	v = valgo.Is(OmitString(val2).MinBytes(6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string

	myVal := omit.Val[MyString]{}
	myVal.Set(MyString("123456"))
	v = valgo.Is(OmitString(myVal).MinBytes(6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorOmitStringMinBytesInvalid(t *testing.T) {

	var v *valgo.Validation

	val := omit.Val[string]{}
	val.Set("12345")
	v = valgo.Is(OmitString(val).MinBytes(6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must not have a length shorter than \"6\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string

	myVal := omit.Val[MyString]{}
	myVal.Set(MyString("12345"))
	v = valgo.Is(OmitString(myVal).MinBytes(6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must not have a length shorter than \"6\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitStringOfByteLengthValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[string]{}
	val.Set("123456")
	v = valgo.Is(OmitString(val).OfByteLength(6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string

	myVal := omit.Val[MyString]{}
	myVal.Set(MyString("123456"))
	v = valgo.Is(OmitString(myVal).OfByteLength(6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorOmitStringOfByteLengthInvalid(t *testing.T) {

	var v *valgo.Validation

	val := omit.Val[string]{}
	val.Set("12345")
	v = valgo.Is(OmitString(val).OfByteLength(6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length equal to \"6\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := omit.Val[string]{}
	val2.Set("1234567")
	v = valgo.Is(OmitString(val2).OfByteLength(6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length equal to \"6\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string

	myVal := omit.Val[MyString]{}
	myVal.Set(MyString("12345"))
	v = valgo.Is(OmitString(myVal).OfByteLength(6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length equal to \"6\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitStringOfByteLengthBetweenValid(t *testing.T) {

	var v *valgo.Validation

	val := omit.Val[string]{}
	val.Set("123456")
	v = valgo.Is(OmitString(val).OfByteLengthBetween(6, 10))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omit.Val[string]{}
	val2.Set("12345678")
	v = valgo.Is(OmitString(val2).OfByteLengthBetween(6, 10))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val3 := omit.Val[string]{}
	val3.Set("1234567890")
	v = valgo.Is(OmitString(val3).OfByteLengthBetween(6, 10))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string

	myVal := omit.Val[MyString]{}
	myVal.Set(MyString("123456"))
	v = valgo.Is(OmitString(myVal).OfByteLengthBetween(6, 10))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}
func TestValidatorOmitStringOfByteLengthBetweenInvalid(t *testing.T) {

	var v *valgo.Validation

	val := omit.Val[string]{}
	val.Set("12345")
	v = valgo.Is(OmitString(val).OfByteLengthBetween(6, 10))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length between \"6\" and \"10\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := omit.Val[string]{}
	val2.Set("12345678901")
	v = valgo.Is(OmitString(val2).OfByteLengthBetween(6, 10))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length between \"6\" and \"10\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string

	myVal := omit.Val[MyString]{}
	myVal.Set(MyString("12345"))
	v = valgo.Is(OmitString(myVal).OfByteLengthBetween(6, 10))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length between \"6\" and \"10\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitStringMaxLengthValid(t *testing.T) {
	var v *valgo.Validation

	// "虎視眈々" has 4 runes, 12 bytes
	val := omit.Val[string]{}
	val.Set("虎視眈々")
	v = valgo.Is(OmitString(val).MaxLength(4))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omit.Val[string]{}
	val2.Set("虎視眈々")
	v = valgo.Is(OmitString(val2).MaxLength(5))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Latin characters - "Hello" has 5 runes
	val3 := omit.Val[string]{}
	val3.Set("Hello")
	v = valgo.Is(OmitString(val3).MaxLength(5))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val4 := omit.Val[string]{}
	val4.Set("Hello")
	v = valgo.Is(OmitString(val4).MaxLength(6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Mixed Latin characters with accents - "Café" has 4 runes
	val5 := omit.Val[string]{}
	val5.Set("Café")
	v = valgo.Is(OmitString(val5).MaxLength(4))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val6 := omit.Val[string]{}
	val6.Set("Café")
	v = valgo.Is(OmitString(val6).MaxLength(5))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string

	myVal := omit.Val[MyString]{}
	myVal.Set(MyString("Hello"))
	v = valgo.Is(OmitString(myVal).MaxLength(5))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitStringMaxLengthInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[string]{}
	val.Set("虎視眈々")
	v = valgo.Is(OmitString(val).MaxLength(3))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must not have a length longer than \"3\"",
		v.Errors()["value_0"].Messages()[0])

	// Latin characters - "Hello" has 5 runes
	val2 := omit.Val[string]{}
	val2.Set("Hello")
	v = valgo.Is(OmitString(val2).MaxLength(4))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must not have a length longer than \"4\"",
		v.Errors()["value_0"].Messages()[0])

	// Mixed Latin characters with accents - "Café" has 4 runes
	val3 := omit.Val[string]{}
	val3.Set("Café")
	v = valgo.Is(OmitString(val3).MaxLength(3))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must not have a length longer than \"3\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string

	myVal := omit.Val[MyString]{}
	myVal.Set(MyString("Hello"))
	v = valgo.Is(OmitString(myVal).MaxLength(4))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must not have a length longer than \"4\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitStringMinLengthValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[string]{}
	val.Set("虎視眈々")
	v = valgo.Is(OmitString(val).MinLength(4))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omit.Val[string]{}
	val2.Set("虎視眈々")
	v = valgo.Is(OmitString(val2).MinLength(3))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Latin characters - "Hello" has 5 runes
	val3 := omit.Val[string]{}
	val3.Set("Hello")
	v = valgo.Is(OmitString(val3).MinLength(5))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val4 := omit.Val[string]{}
	val4.Set("Hello")
	v = valgo.Is(OmitString(val4).MinLength(4))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Mixed Latin characters with accents - "Café" has 4 runes
	val5 := omit.Val[string]{}
	val5.Set("Café")
	v = valgo.Is(OmitString(val5).MinLength(4))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val6 := omit.Val[string]{}
	val6.Set("Café")
	v = valgo.Is(OmitString(val6).MinLength(3))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string

	myVal := omit.Val[MyString]{}
	myVal.Set(MyString("Hello"))
	v = valgo.Is(OmitString(myVal).MinLength(5))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitStringMinLengthInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[string]{}
	val.Set("虎視眈々")
	v = valgo.Is(OmitString(val).MinLength(5))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must not have a length shorter than \"5\"",
		v.Errors()["value_0"].Messages()[0])

	// Latin characters - "Hello" has 5 runes
	val2 := omit.Val[string]{}
	val2.Set("Hello")
	v = valgo.Is(OmitString(val2).MinLength(6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must not have a length shorter than \"6\"",
		v.Errors()["value_0"].Messages()[0])

	// Mixed Latin characters with accents - "Café" has 4 runes
	val3 := omit.Val[string]{}
	val3.Set("Café")
	v = valgo.Is(OmitString(val3).MinLength(5))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must not have a length shorter than \"5\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string

	myVal := omit.Val[MyString]{}
	myVal.Set(MyString("Hello"))
	v = valgo.Is(OmitString(myVal).MinLength(6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must not have a length shorter than \"6\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitStringOfLengthValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[string]{}
	val.Set("虎視眈々")
	v = valgo.Is(OmitString(val).OfLength(4))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Latin characters - "Hello" has 5 runes
	val2 := omit.Val[string]{}
	val2.Set("Hello")
	v = valgo.Is(OmitString(val2).OfLength(5))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Mixed Latin characters with accents - "Café" has 4 runes
	val3 := omit.Val[string]{}
	val3.Set("Café")
	v = valgo.Is(OmitString(val3).OfLength(4))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string

	myVal := omit.Val[MyString]{}
	myVal.Set(MyString("Hello"))
	v = valgo.Is(OmitString(myVal).OfLength(5))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitStringOfLengthInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[string]{}
	val.Set("虎視眈々")
	v = valgo.Is(OmitString(val).OfLength(3))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length equal to \"3\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := omit.Val[string]{}
	val2.Set("虎視眈々")
	v = valgo.Is(OmitString(val2).OfLength(5))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length equal to \"5\"",
		v.Errors()["value_0"].Messages()[0])

	// Latin characters - "Hello" has 5 runes
	val3 := omit.Val[string]{}
	val3.Set("Hello")
	v = valgo.Is(OmitString(val3).OfLength(4))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length equal to \"4\"",
		v.Errors()["value_0"].Messages()[0])

	val4 := omit.Val[string]{}
	val4.Set("Hello")
	v = valgo.Is(OmitString(val4).OfLength(6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length equal to \"6\"",
		v.Errors()["value_0"].Messages()[0])

	// Mixed Latin characters with accents - "Café" has 4 runes
	val5 := omit.Val[string]{}
	val5.Set("Café")
	v = valgo.Is(OmitString(val5).OfLength(3))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length equal to \"3\"",
		v.Errors()["value_0"].Messages()[0])

	val6 := omit.Val[string]{}
	val6.Set("Café")
	v = valgo.Is(OmitString(val6).OfLength(5))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length equal to \"5\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string

	myVal := omit.Val[MyString]{}
	myVal.Set(MyString("Hello"))
	v = valgo.Is(OmitString(myVal).OfLength(4))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length equal to \"4\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitStringOfLengthBetweenValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[string]{}
	val.Set("虎視眈々")
	v = valgo.Is(OmitString(val).OfLengthBetween(4, 10))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omit.Val[string]{}
	val2.Set("虎視眈々")
	v = valgo.Is(OmitString(val2).OfLengthBetween(2, 4))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Latin characters - "Hello" has 5 runes
	val3 := omit.Val[string]{}
	val3.Set("Hello")
	v = valgo.Is(OmitString(val3).OfLengthBetween(4, 6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val4 := omit.Val[string]{}
	val4.Set("Hello")
	v = valgo.Is(OmitString(val4).OfLengthBetween(5, 5))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Mixed Latin characters with accents - "Café" has 4 runes
	val5 := omit.Val[string]{}
	val5.Set("Café")
	v = valgo.Is(OmitString(val5).OfLengthBetween(3, 5))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val6 := omit.Val[string]{}
	val6.Set("Café")
	v = valgo.Is(OmitString(val6).OfLengthBetween(4, 4))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string

	myVal := omit.Val[MyString]{}
	myVal.Set(MyString("Hello"))
	v = valgo.Is(OmitString(myVal).OfLengthBetween(4, 6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitStringOfLengthBetweenInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[string]{}
	val.Set("虎視眈々")
	v = valgo.Is(OmitString(val).OfLengthBetween(5, 10))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length between \"5\" and \"10\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := omit.Val[string]{}
	val2.Set("虎視眈々")
	v = valgo.Is(OmitString(val2).OfLengthBetween(1, 3))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length between \"1\" and \"3\"",
		v.Errors()["value_0"].Messages()[0])

	// Latin characters - "Hello" has 5 runes
	val3 := omit.Val[string]{}
	val3.Set("Hello")
	v = valgo.Is(OmitString(val3).OfLengthBetween(6, 10))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length between \"6\" and \"10\"",
		v.Errors()["value_0"].Messages()[0])

	val4 := omit.Val[string]{}
	val4.Set("Hello")
	v = valgo.Is(OmitString(val4).OfLengthBetween(1, 4))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length between \"1\" and \"4\"",
		v.Errors()["value_0"].Messages()[0])

	// Mixed Latin characters with accents - "Café" has 4 runes
	val5 := omit.Val[string]{}
	val5.Set("Café")
	v = valgo.Is(OmitString(val5).OfLengthBetween(5, 10))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length between \"5\" and \"10\"",
		v.Errors()["value_0"].Messages()[0])

	val6 := omit.Val[string]{}
	val6.Set("Café")
	v = valgo.Is(OmitString(val6).OfLengthBetween(1, 3))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length between \"1\" and \"3\"",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string

	myVal := omit.Val[MyString]{}
	myVal.Set(MyString("Hello"))
	v = valgo.Is(OmitString(myVal).OfLengthBetween(6, 10))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length between \"6\" and \"10\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitStringOrOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	// Testing Or operation with two valid conditions
	val := omit.Val[string]{}
	val.Set("1")
	v = valgo.Is(OmitString(val).EqualTo("1").Or().EqualTo("1"))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	val2 := omit.Val[string]{}
	val2.Set("1")
	v = valgo.Is(OmitString(val2).EqualTo("0").Or().EqualTo("1"))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	val3 := omit.Val[string]{}
	val3.Set("1")
	v = valgo.Is(OmitString(val3).EqualTo("1").Or().EqualTo("0"))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	val4 := omit.Val[string]{}
	val4.Set("1")
	v = valgo.Is(OmitString(val4).EqualTo("0").Or().EqualTo("0"))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	val5 := omit.Val[string]{}
	val5.Set("1")
	v = valgo.Is(OmitString(val5).EqualTo("1").EqualTo("0"))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	val6 := omit.Val[string]{}
	val6.Set("1")
	v = valgo.Is(OmitString(val6).Not().EqualTo("0").Or().EqualTo("0"))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	val7 := omit.Val[string]{}
	val7.Set("1")
	v = valgo.Is(OmitString(val7).Not().EqualTo("1").Or().EqualTo("1"))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	val8 := omit.Val[string]{}
	val8.Set("1")
	v = valgo.Is(OmitString(val8).EqualTo("1").Or().EqualTo("0").Or().EqualTo("0"))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	val9 := omit.Val[string]{}
	val9.Set("1")
	v = valgo.Is(OmitString(val9).EqualTo("0").Or().EqualTo("0").Or().EqualTo("1"))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	val10 := omit.Val[string]{}
	val10.Set("1")
	v = valgo.Is(OmitString(val10).EqualTo("0").Or().EqualTo("1").EqualTo("1"))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	val11 := omit.Val[string]{}
	val11.Set("1")
	v = valgo.Is(OmitString(val11).EqualTo("0").Or().EqualTo("1").EqualTo("0"))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	val12 := omit.Val[string]{}
	val12.Set("1")
	v = valgo.Is(OmitString(val12).EqualTo("1").EqualTo("1").Or().EqualTo("0"))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	val13 := omit.Val[string]{}
	val13.Set("1")
	v = valgo.Is(OmitString(val13).EqualTo("1").EqualTo("0").Or().EqualTo("1"))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())

}

func TestValidatorOmitStringOrOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	// Testing Or operation with two valid conditions
	val := omit.Val[string]{}
	val.Set("1")
	v = valgo.Check(OmitString(val).EqualTo("1").Or().EqualTo("1"))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	val2 := omit.Val[string]{}
	val2.Set("1")
	v = valgo.Check(OmitString(val2).EqualTo("0").Or().EqualTo("1"))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	val3 := omit.Val[string]{}
	val3.Set("1")
	v = valgo.Check(OmitString(val3).EqualTo("1").Or().EqualTo("0"))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	val4 := omit.Val[string]{}
	val4.Set("1")
	v = valgo.Check(OmitString(val4).EqualTo("0").Or().EqualTo("0"))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	val5 := omit.Val[string]{}
	val5.Set("1")
	v = valgo.Check(OmitString(val5).EqualTo("1").EqualTo("0"))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	val6 := omit.Val[string]{}
	val6.Set("1")
	v = valgo.Check(OmitString(val6).Not().EqualTo("0").Or().EqualTo("0"))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	val7 := omit.Val[string]{}
	val7.Set("1")
	v = valgo.Check(OmitString(val7).Not().EqualTo("1").Or().EqualTo("1"))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	val8 := omit.Val[string]{}
	val8.Set("1")
	v = valgo.Check(OmitString(val8).EqualTo("1").Or().EqualTo("0").Or().EqualTo("0"))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	val9 := omit.Val[string]{}
	val9.Set("1")
	v = valgo.Check(OmitString(val9).EqualTo("0").Or().EqualTo("0").Or().EqualTo("1"))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	val10 := omit.Val[string]{}
	val10.Set("1")
	v = valgo.Check(OmitString(val10).EqualTo("0").Or().EqualTo("1").EqualTo("1"))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	val11 := omit.Val[string]{}
	val11.Set("1")
	v = valgo.Check(OmitString(val11).EqualTo("0").Or().EqualTo("1").EqualTo("0"))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	val12 := omit.Val[string]{}
	val12.Set("1")
	v = valgo.Check(OmitString(val12).EqualTo("1").EqualTo("1").Or().EqualTo("0"))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	val13 := omit.Val[string]{}
	val13.Set("1")
	v = valgo.Check(OmitString(val13).EqualTo("1").EqualTo("0").Or().EqualTo("1"))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitStringOrElseOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	val := omit.Val[string]{}
	val.Set("test")

	// Testing OrElse operation with left valid (short-circuits, right not evaluated)
	v = valgo.Is(OmitString(val).EqualTo("test").OrElse().EqualTo("other"))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with left invalid (right is evaluated and passes)
	v = valgo.Is(OmitString(val).EqualTo("other").OrElse().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with both invalid
	v = valgo.Is(OmitString(val).EqualTo("other").OrElse().EqualTo("other"))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing OrElse with Unset (left succeeds, short-circuits)
	unsetVal := omit.Val[string]{}
	v = valgo.Is(OmitString(unsetVal).Not().Set().OrElse().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse with Unset (left fails, right is evaluated)
	val2 := omit.Val[string]{}
	val2.Set("test")
	v = valgo.Is(OmitString(val2).Not().Set().OrElse().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C == A OR (B AND C)
	v = valgo.Is(OmitString(val).EqualTo("test").OrElse().EqualTo("test").EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C evaluated)
	v = valgo.Is(OmitString(val).EqualTo("other").OrElse().EqualTo("test").EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, false || (_true && true), v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C fails)
	v = valgo.Is(OmitString(val).EqualTo("other").OrElse().EqualTo("test").EqualTo("other"))
	assert.False(t, v.Valid())
	assert.Equal(t, false || (true && false), v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitStringOrElseOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	val := omit.Val[string]{}
	val.Set("test")

	// Testing OrElse operation with left valid (short-circuits, right not evaluated)
	v = valgo.Check(OmitString(val).EqualTo("test").OrElse().EqualTo("other"))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with left invalid (right is evaluated and passes)
	v = valgo.Check(OmitString(val).EqualTo("other").OrElse().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with both invalid
	v = valgo.Check(OmitString(val).EqualTo("other").OrElse().EqualTo("other"))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing OrElse with Unset (left succeeds, short-circuits)
	unsetVal := omit.Val[string]{}
	v = valgo.Check(OmitString(unsetVal).Not().Set().OrElse().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse with Unset (left fails, right is evaluated)
	val2 := omit.Val[string]{}
	val2.Set("test")
	v = valgo.Check(OmitString(val2).Not().Set().OrElse().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C == A OR (B AND C)
	v = valgo.Check(OmitString(val).EqualTo("test").OrElse().EqualTo("test").EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C evaluated)
	v = valgo.Check(OmitString(val).EqualTo("other").OrElse().EqualTo("test").EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, false || (_true && true), v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C fails)
	v = valgo.Check(OmitString(val).EqualTo("other").OrElse().EqualTo("test").EqualTo("other"))
	assert.False(t, v.Valid())
	assert.Equal(t, false || (true && false), v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitStringSetValid(t *testing.T) {
	var v *valgo.Validation

	val := omit.Val[string]{}
	val.Set("active")
	v = valgo.Is(OmitString(val).Set())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitStringSetInvalid(t *testing.T) {
	var v *valgo.Validation

	unsetVal := omit.Val[string]{}
	v = valgo.Is(OmitString(unsetVal).Set())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitStringV081LengthMethods(t *testing.T) {
	val := omit.Val[string]{}
	val.Set("虎視眈々")

	v := valgo.Is(
		OmitString(val).
			ByteLength(12).
			ByteLengthBetween(12, 16).
			Length(4).
			LengthBetween(2, 4),
	)
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	v = valgo.Is(OmitString(val).ByteLengthBetween(1, 4))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	v = valgo.Is(OmitString(val).LengthBetween(8, 12))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}
