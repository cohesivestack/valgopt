package valgopt

import (
	"regexp"
	"testing"

	"github.com/aarondl/opt/omitnull"
	"github.com/cohesivestack/valgo"
	"github.com/stretchr/testify/assert"
)

func TestValidatorOmitNullStringConstructor(t *testing.T) {
	val := omitnull.Val[string]{}
	val.Set("test")
	v := valgo.Is(OmitNullString(val).Not().Empty())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullStringNot(t *testing.T) {
	val := omitnull.Val[string]{}
	val.Set("test")
	v := valgo.Is(OmitNullString(val).Not().EqualTo("other"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullStringEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[string]{}
	val.Set("test")
	v = valgo.Is(OmitNullString(val).EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString("test"))
	v = valgo.Is(OmitNullString(myVal).EqualTo(MyString("test")))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullStringEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[string]{}
	val.Set("test")
	v = valgo.Is(OmitNullString(val).EqualTo("other"))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
	assert.Equal(t,
		"Value 0 must be equal to \"other\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[string]{}
	nullVal.Null()
	v = valgo.Is(OmitNullString(nullVal).EqualTo("test"))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[string]{}
	v = valgo.Is(OmitNullString(unsetVal).EqualTo("test"))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString("test"))
	v = valgo.Is(OmitNullString(myVal).EqualTo(MyString("other")))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
	assert.Equal(t,
		"Value 0 must be equal to \"other\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullStringGreaterThanValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[string]{}
	val.Set("bb")
	v = valgo.Is(OmitNullString(val).GreaterThan("ba"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString("bb"))
	v = valgo.Is(OmitNullString(myVal).GreaterThan(MyString("ba")))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullStringGreaterThanInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[string]{}
	val1.Set("ba")
	v = valgo.Is(OmitNullString(val1).GreaterThan("ba"))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"ba\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := omitnull.Val[string]{}
	val2.Set("ba")
	v = valgo.Is(OmitNullString(val2).GreaterThan("bb"))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"bb\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[string]{}
	nullVal.Null()
	v = valgo.Is(OmitNullString(nullVal).GreaterThan("bb"))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[string]{}
	v = valgo.Is(OmitNullString(unsetVal).GreaterThan("bb"))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString("ba"))
	v = valgo.Is(OmitNullString(myVal).GreaterThan(MyString("ba")))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than \"ba\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullStringGreaterOrEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[string]{}
	val1.Set("ba")
	v = valgo.Is(OmitNullString(val1).GreaterOrEqualTo("ba"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omitnull.Val[string]{}
	val2.Set("bb")
	v = valgo.Is(OmitNullString(val2).GreaterOrEqualTo("ba"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString("ba"))
	v = valgo.Is(OmitNullString(myVal).GreaterOrEqualTo(MyString("ba")))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullStringGreaterOrEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[string]{}
	val.Set("ba")
	v = valgo.Is(OmitNullString(val).GreaterOrEqualTo("bb"))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than or equal to \"bb\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[string]{}
	nullVal.Null()
	v = valgo.Is(OmitNullString(nullVal).GreaterOrEqualTo("bb"))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[string]{}
	v = valgo.Is(OmitNullString(unsetVal).GreaterOrEqualTo("bb"))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString("ba"))
	v = valgo.Is(OmitNullString(myVal).GreaterOrEqualTo(MyString("bb")))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be greater than or equal to \"bb\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullStringLessThanValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[string]{}
	val.Set("ba")
	v = valgo.Is(OmitNullString(val).LessThan("bb"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString("ba"))
	v = valgo.Is(OmitNullString(myVal).LessThan(MyString("bb")))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullStringLessThanInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[string]{}
	val1.Set("ba")
	v = valgo.Is(OmitNullString(val1).LessThan("ba"))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"ba\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := omitnull.Val[string]{}
	val2.Set("bb")
	v = valgo.Is(OmitNullString(val2).LessThan("ba"))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"ba\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[string]{}
	nullVal.Null()
	v = valgo.Is(OmitNullString(nullVal).LessThan("ba"))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[string]{}
	v = valgo.Is(OmitNullString(unsetVal).LessThan("ba"))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString("ba"))
	v = valgo.Is(OmitNullString(myVal).LessThan(MyString("ba")))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than \"ba\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullStringLessOrEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[string]{}
	val1.Set("ba")
	v = valgo.Is(OmitNullString(val1).LessOrEqualTo("ba"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omitnull.Val[string]{}
	val2.Set("ba")
	v = valgo.Is(OmitNullString(val2).LessOrEqualTo("bb"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString("ba"))
	v = valgo.Is(OmitNullString(myVal).LessOrEqualTo(MyString("ba")))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullStringLessOrEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[string]{}
	val.Set("bb")
	v = valgo.Is(OmitNullString(val).LessOrEqualTo("ba"))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than or equal to \"ba\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[string]{}
	nullVal.Null()
	v = valgo.Is(OmitNullString(nullVal).LessOrEqualTo("ba"))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[string]{}
	v = valgo.Is(OmitNullString(unsetVal).LessOrEqualTo("ba"))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString("bb"))
	v = valgo.Is(OmitNullString(myVal).LessOrEqualTo(MyString("ba")))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be less than or equal to \"ba\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullStringBetweenValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[string]{}
	val1.Set("ab")
	v = valgo.Is(OmitNullString(val1).Between("ab", "ae"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omitnull.Val[string]{}
	val2.Set("ad")
	v = valgo.Is(OmitNullString(val2).Between("ab", "ae"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val3 := omitnull.Val[string]{}
	val3.Set("ae")
	v = valgo.Is(OmitNullString(val3).Between("ab", "ae"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString("ab"))
	v = valgo.Is(OmitNullString(myVal).Between(MyString("ab"), MyString("ae")))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullStringBetweenInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[string]{}
	val1.Set("aa")
	v = valgo.Is(OmitNullString(val1).Between("ab", "ae"))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"ab\" and \"ae\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := omitnull.Val[string]{}
	val2.Set("af")
	v = valgo.Is(OmitNullString(val2).Between("ab", "ae"))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"ab\" and \"ae\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[string]{}
	nullVal.Null()
	v = valgo.Is(OmitNullString(nullVal).Between("ab", "ae"))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[string]{}
	v = valgo.Is(OmitNullString(unsetVal).Between("ab", "ae"))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString("aa"))
	v = valgo.Is(OmitNullString(myVal).Between(MyString("ab"), MyString("ae")))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be between \"ab\" and \"ae\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullStringEmptyValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[string]{}
	val.Set("")
	v = valgo.Is(OmitNullString(val).Empty())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString(""))
	v = valgo.Is(OmitNullString(myVal).Empty())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullStringEmptyInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[string]{}
	val.Set("a")
	v = valgo.Is(OmitNullString(val).Empty())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be empty",
		v.Errors()["value_0"].Messages()[0])

	val2 := omitnull.Val[string]{}
	val2.Set(" ")
	v = valgo.Is(OmitNullString(val2).Empty())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be empty",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[string]{}
	nullVal.Null()
	v = valgo.Is(OmitNullString(nullVal).Empty())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[string]{}
	v = valgo.Is(OmitNullString(unsetVal).Empty())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString("a"))
	v = valgo.Is(OmitNullString(myVal).Empty())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be empty",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullStringSetValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[string]{}
	val1.Set("test")
	v = valgo.Is(OmitNullString(val1).Set())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	nullVal := omitnull.Val[string]{}
	nullVal.Null()
	v = valgo.Is(OmitNullString(nullVal).Set())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullStringSetInvalid(t *testing.T) {
	var v *valgo.Validation

	unsetVal := omitnull.Val[string]{}
	v = valgo.Is(OmitNullString(unsetVal).Set())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNullStringBlankValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[string]{}
	val1.Set("")
	v = valgo.Is(OmitNullString(val1).Blank())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omitnull.Val[string]{}
	val2.Set(" ")
	v = valgo.Is(OmitNullString(val2).Blank())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString(" "))
	v = valgo.Is(OmitNullString(myVal).Blank())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullStringBlankInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[string]{}
	val.Set("a")
	v = valgo.Is(OmitNullString(val).Blank())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be blank",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[string]{}
	nullVal.Null()
	v = valgo.Is(OmitNullString(nullVal).Blank())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[string]{}
	v = valgo.Is(OmitNullString(unsetVal).Blank())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString("a"))
	v = valgo.Is(OmitNullString(myVal).Blank())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be blank",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullStringPassingValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[string]{}
	val.Set("test")
	v = valgo.Is(OmitNullString(val).Passing(func(v omitnull.Val[string]) bool {
		val, ok := v.Get()
		return ok && val == "test"
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString("test"))
	v = valgo.Is(OmitNullString(myVal).Passing(func(v omitnull.Val[MyString]) bool {
		val, ok := v.Get()
		return ok && val == "test"
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullStringPassingInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[string]{}
	val.Set("test1")
	v = valgo.Is(OmitNullString(val).Passing(func(v omitnull.Val[string]) bool {
		val, ok := v.Get()
		return ok && val == "test2"
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString("test1"))
	v = valgo.Is(OmitNullString(myVal).Passing(func(v omitnull.Val[MyString]) bool {
		val, ok := v.Get()
		return ok && val == "test2"
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Test null value
	nullVal := omitnull.Val[string]{}
	nullVal.Null()
	v = valgo.Is(OmitNullString(nullVal).Passing(func(v omitnull.Val[string]) bool {
		val, ok := v.Get()
		return ok && val == "test"
	}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Test unset value
	unsetVal := omitnull.Val[string]{}
	v = valgo.Is(OmitNullString(unsetVal).Passing(func(v omitnull.Val[string]) bool {
		val, ok := v.Get()
		return ok && val == "test"
	}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNullStringInSliceValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[string]{}
	val.Set("up")
	v = valgo.Is(OmitNullString(val).InSlice([]string{"down", "up", "paused"}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString("up"))
	v = valgo.Is(OmitNullString(myVal).InSlice([]MyString{"down", "up", "paused"}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullStringInSliceInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[string]{}
	val.Set("up")
	v = valgo.Is(OmitNullString(val).InSlice([]string{"down", "idle", "paused"}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[string]{}
	nullVal.Null()
	v = valgo.Is(OmitNullString(nullVal).InSlice([]string{"down", "idle", "paused"}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[string]{}
	v = valgo.Is(OmitNullString(unsetVal).InSlice([]string{"down", "idle", "paused"}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString("up"))
	v = valgo.Is(OmitNullString(myVal).InSlice([]MyString{"down", "idle", "paused"}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullStringMatchingToValid(t *testing.T) {
	var v *valgo.Validation

	regex, _ := regexp.Compile("pre-.+")

	val := omitnull.Val[string]{}
	val.Set("pre-approved")
	v = valgo.Is(OmitNullString(val).MatchingTo(regex))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString("pre-approved"))
	v = valgo.Is(OmitNullString(myVal).MatchingTo(regex))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullStringMatchingToInvalid(t *testing.T) {
	var v *valgo.Validation

	regex, _ := regexp.Compile("pre-.+")

	val := omitnull.Val[string]{}
	val.Set("pre_approved")
	v = valgo.Is(OmitNullString(val).MatchingTo(regex))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must match to \"pre-.+\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[string]{}
	nullVal.Null()
	v = valgo.Is(OmitNullString(nullVal).MatchingTo(regex))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[string]{}
	v = valgo.Is(OmitNullString(unsetVal).MatchingTo(regex))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString("pre_approved"))
	v = valgo.Is(OmitNullString(myVal).MatchingTo(regex))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must match to \"pre-.+\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullStringMaxBytesValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[string]{}
	val.Set("123456")
	v = valgo.Is(OmitNullString(val).MaxBytes(6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omitnull.Val[string]{}
	val2.Set("12345")
	v = valgo.Is(OmitNullString(val2).MaxBytes(6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString("123456"))
	v = valgo.Is(OmitNullString(myVal).MaxBytes(6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullStringMaxBytesInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[string]{}
	val.Set("1234567")
	v = valgo.Is(OmitNullString(val).MaxBytes(6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must not have a length longer than \"6\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[string]{}
	nullVal.Null()
	v = valgo.Is(OmitNullString(nullVal).MaxBytes(6))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[string]{}
	v = valgo.Is(OmitNullString(unsetVal).MaxBytes(6))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString("1234567"))
	v = valgo.Is(OmitNullString(myVal).MaxBytes(6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must not have a length longer than \"6\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullStringMinBytesValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[string]{}
	val.Set("123456")
	v = valgo.Is(OmitNullString(val).MinBytes(6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omitnull.Val[string]{}
	val2.Set("1234567")
	v = valgo.Is(OmitNullString(val2).MinBytes(6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString("123456"))
	v = valgo.Is(OmitNullString(myVal).MinBytes(6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullStringMinBytesInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[string]{}
	val.Set("12345")
	v = valgo.Is(OmitNullString(val).MinBytes(6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must not have a length shorter than \"6\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[string]{}
	nullVal.Null()
	v = valgo.Is(OmitNullString(nullVal).MinBytes(6))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[string]{}
	v = valgo.Is(OmitNullString(unsetVal).MinBytes(6))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString("12345"))
	v = valgo.Is(OmitNullString(myVal).MinBytes(6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must not have a length shorter than \"6\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullStringOfByteLengthValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[string]{}
	val.Set("123456")
	v = valgo.Is(OmitNullString(val).OfByteLength(6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString("123456"))
	v = valgo.Is(OmitNullString(myVal).OfByteLength(6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullStringOfByteLengthInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[string]{}
	val1.Set("12345")
	v = valgo.Is(OmitNullString(val1).OfByteLength(6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length equal to \"6\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := omitnull.Val[string]{}
	val2.Set("1234567")
	v = valgo.Is(OmitNullString(val2).OfByteLength(6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length equal to \"6\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[string]{}
	nullVal.Null()
	v = valgo.Is(OmitNullString(nullVal).OfByteLength(6))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[string]{}
	v = valgo.Is(OmitNullString(unsetVal).OfByteLength(6))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString("12345"))
	v = valgo.Is(OmitNullString(myVal).OfByteLength(6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length equal to \"6\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullStringOfByteLengthBetweenValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[string]{}
	val1.Set("1234")
	v = valgo.Is(OmitNullString(val1).OfByteLengthBetween(2, 6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omitnull.Val[string]{}
	val2.Set("12")
	v = valgo.Is(OmitNullString(val2).OfByteLengthBetween(2, 6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val3 := omitnull.Val[string]{}
	val3.Set("123456")
	v = valgo.Is(OmitNullString(val3).OfByteLengthBetween(2, 6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString("1234"))
	v = valgo.Is(OmitNullString(myVal).OfByteLengthBetween(2, 6))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullStringOfByteLengthBetweenInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[string]{}
	val1.Set("1")
	v = valgo.Is(OmitNullString(val1).OfByteLengthBetween(2, 6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length between \"2\" and \"6\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := omitnull.Val[string]{}
	val2.Set("1234567")
	v = valgo.Is(OmitNullString(val2).OfByteLengthBetween(2, 6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length between \"2\" and \"6\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[string]{}
	nullVal.Null()
	v = valgo.Is(OmitNullString(nullVal).OfByteLengthBetween(2, 6))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[string]{}
	v = valgo.Is(OmitNullString(unsetVal).OfByteLengthBetween(2, 6))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString("1"))
	v = valgo.Is(OmitNullString(myVal).OfByteLengthBetween(2, 6))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length between \"2\" and \"6\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullStringMaxLengthValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[string]{}
	val.Set("虎視眈々")
	v = valgo.Is(OmitNullString(val).MaxLength(4))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omitnull.Val[string]{}
	val2.Set("虎視")
	v = valgo.Is(OmitNullString(val2).MaxLength(4))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString("虎視眈々"))
	v = valgo.Is(OmitNullString(myVal).MaxLength(4))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullStringMaxLengthInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[string]{}
	val.Set("虎視眈々々")
	v = valgo.Is(OmitNullString(val).MaxLength(4))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must not have a length longer than \"4\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[string]{}
	nullVal.Null()
	v = valgo.Is(OmitNullString(nullVal).MaxLength(4))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[string]{}
	v = valgo.Is(OmitNullString(unsetVal).MaxLength(4))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString("虎視眈々々"))
	v = valgo.Is(OmitNullString(myVal).MaxLength(4))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must not have a length longer than \"4\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullStringMinLengthValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[string]{}
	val.Set("虎視眈々")
	v = valgo.Is(OmitNullString(val).MinLength(4))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omitnull.Val[string]{}
	val2.Set("虎視眈々々")
	v = valgo.Is(OmitNullString(val2).MinLength(4))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString("虎視眈々"))
	v = valgo.Is(OmitNullString(myVal).MinLength(4))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullStringMinLengthInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[string]{}
	val.Set("虎視")
	v = valgo.Is(OmitNullString(val).MinLength(4))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must not have a length shorter than \"4\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[string]{}
	nullVal.Null()
	v = valgo.Is(OmitNullString(nullVal).MinLength(4))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[string]{}
	v = valgo.Is(OmitNullString(unsetVal).MinLength(4))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString("虎視"))
	v = valgo.Is(OmitNullString(myVal).MinLength(4))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must not have a length shorter than \"4\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullStringOfLengthValid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[string]{}
	val.Set("虎視眈々")
	v = valgo.Is(OmitNullString(val).OfLength(4))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString("虎視眈々"))
	v = valgo.Is(OmitNullString(myVal).OfLength(4))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullStringOfLengthInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[string]{}
	val1.Set("虎視")
	v = valgo.Is(OmitNullString(val1).OfLength(4))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length equal to \"4\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := omitnull.Val[string]{}
	val2.Set("虎視眈々々")
	v = valgo.Is(OmitNullString(val2).OfLength(4))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length equal to \"4\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[string]{}
	nullVal.Null()
	v = valgo.Is(OmitNullString(nullVal).OfLength(4))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[string]{}
	v = valgo.Is(OmitNullString(unsetVal).OfLength(4))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString("虎視"))
	v = valgo.Is(OmitNullString(myVal).OfLength(4))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length equal to \"4\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullStringOfLengthBetweenValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[string]{}
	val1.Set("虎視")
	v = valgo.Is(OmitNullString(val1).OfLengthBetween(2, 4))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omitnull.Val[string]{}
	val2.Set("虎視眈々")
	v = valgo.Is(OmitNullString(val2).OfLengthBetween(2, 4))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString("虎視"))
	v = valgo.Is(OmitNullString(myVal).OfLengthBetween(2, 4))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullStringOfLengthBetweenInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[string]{}
	val1.Set("虎")
	v = valgo.Is(OmitNullString(val1).OfLengthBetween(2, 4))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length between \"2\" and \"4\"",
		v.Errors()["value_0"].Messages()[0])

	val2 := omitnull.Val[string]{}
	val2.Set("虎視眈々々")
	v = valgo.Is(OmitNullString(val2).OfLengthBetween(2, 4))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length between \"2\" and \"4\"",
		v.Errors()["value_0"].Messages()[0])

	nullVal := omitnull.Val[string]{}
	nullVal.Null()
	v = valgo.Is(OmitNullString(nullVal).OfLengthBetween(2, 4))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	unsetVal := omitnull.Val[string]{}
	v = valgo.Is(OmitNullString(unsetVal).OfLengthBetween(2, 4))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString("虎"))
	v = valgo.Is(OmitNullString(myVal).OfLengthBetween(2, 4))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must have a length between \"2\" and \"4\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullStringEmptyOrNilValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[string]{}
	val1.Set("")
	v = valgo.Is(OmitNullString(val1).EmptyOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	nullVal := omitnull.Val[string]{}
	nullVal.Null()
	v = valgo.Is(OmitNullString(nullVal).EmptyOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString(""))
	v = valgo.Is(OmitNullString(myVal).EmptyOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullStringEmptyOrNilInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[string]{}
	val.Set("a")
	v = valgo.Is(OmitNullString(val).EmptyOrNil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be empty",
		v.Errors()["value_0"].Messages()[0])

	unsetVal := omitnull.Val[string]{}
	v = valgo.Is(OmitNullString(unsetVal).EmptyOrNil())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString("a"))
	v = valgo.Is(OmitNullString(myVal).EmptyOrNil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be empty",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullStringBlankOrNilValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[string]{}
	val1.Set("")
	v = valgo.Is(OmitNullString(val1).BlankOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omitnull.Val[string]{}
	val2.Set(" ")
	v = valgo.Is(OmitNullString(val2).BlankOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	nullVal := omitnull.Val[string]{}
	nullVal.Null()
	v = valgo.Is(OmitNullString(nullVal).BlankOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString(" "))
	v = valgo.Is(OmitNullString(myVal).BlankOrNil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullStringBlankOrNilInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[string]{}
	val.Set("a")
	v = valgo.Is(OmitNullString(val).BlankOrNil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be blank",
		v.Errors()["value_0"].Messages()[0])

	unsetVal := omitnull.Val[string]{}
	v = valgo.Is(OmitNullString(unsetVal).BlankOrNil())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString("a"))
	v = valgo.Is(OmitNullString(myVal).BlankOrNil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be blank",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullStringEmptyOrNilOrUnsetValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[string]{}
	val1.Set("")
	v = valgo.Is(OmitNullString(val1).EmptyOrNilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	nullVal := omitnull.Val[string]{}
	nullVal.Null()
	v = valgo.Is(OmitNullString(nullVal).EmptyOrNilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	unsetVal := omitnull.Val[string]{}
	v = valgo.Is(OmitNullString(unsetVal).EmptyOrNilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString(""))
	v = valgo.Is(OmitNullString(myVal).EmptyOrNilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullStringEmptyOrNilOrUnsetInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[string]{}
	val.Set("a")
	v = valgo.Is(OmitNullString(val).EmptyOrNilOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be empty",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString("a"))
	v = valgo.Is(OmitNullString(myVal).EmptyOrNilOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be empty",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullStringBlankOrNilOrUnsetValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[string]{}
	val1.Set("")
	v = valgo.Is(OmitNullString(val1).BlankOrNilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omitnull.Val[string]{}
	val2.Set(" ")
	v = valgo.Is(OmitNullString(val2).BlankOrNilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	nullVal := omitnull.Val[string]{}
	nullVal.Null()
	v = valgo.Is(OmitNullString(nullVal).BlankOrNilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	unsetVal := omitnull.Val[string]{}
	v = valgo.Is(OmitNullString(unsetVal).BlankOrNilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString(" "))
	v = valgo.Is(OmitNullString(myVal).BlankOrNilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullStringBlankOrNilOrUnsetInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[string]{}
	val.Set("a")
	v = valgo.Is(OmitNullString(val).BlankOrNilOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be blank",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString("a"))
	v = valgo.Is(OmitNullString(myVal).BlankOrNilOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be blank",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullStringNilIsValid(t *testing.T) {
	var v *valgo.Validation

	nullVal := omitnull.Val[string]{}
	nullVal.Null()
	v = valgo.Is(OmitNullString(nullVal).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	nullMyVal := omitnull.Val[MyString]{}
	nullMyVal.Null()
	v = valgo.Is(OmitNullString(nullMyVal).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullStringNilIsInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[string]{}
	val.Set("test")
	v = valgo.Is(OmitNullString(val).Nil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])

	unsetVal := omitnull.Val[string]{}
	v = valgo.Is(OmitNullString(unsetVal).Nil())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString("test"))
	v = valgo.Is(OmitNullString(myVal).Nil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullStringNilOrUnsetValid(t *testing.T) {
	var v *valgo.Validation

	nullVal := omitnull.Val[string]{}
	nullVal.Null()
	v = valgo.Is(OmitNullString(nullVal).NilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	unsetVal := omitnull.Val[string]{}
	v = valgo.Is(OmitNullString(unsetVal).NilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyString string
	nullMyVal := omitnull.Val[MyString]{}
	nullMyVal.Null()
	v = valgo.Is(OmitNullString(nullMyVal).NilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullStringNilOrUnsetInvalid(t *testing.T) {
	var v *valgo.Validation

	val := omitnull.Val[string]{}
	val.Set("test")
	v = valgo.Is(OmitNullString(val).NilOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyString string
	myVal := omitnull.Val[MyString]{}
	myVal.Set(MyString("test"))
	v = valgo.Is(OmitNullString(myVal).NilOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullStringOrOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	val := omitnull.Val[string]{}
	val.Set("test")

	// Testing Or operation with two valid conditions
	v = valgo.Is(OmitNullString(val).EqualTo("test").Or().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	v = valgo.Is(OmitNullString(val).EqualTo("other").Or().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	v = valgo.Is(OmitNullString(val).EqualTo("test").Or().EqualTo("other"))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	v = valgo.Is(OmitNullString(val).EqualTo("other").Or().EqualTo("other"))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	v = valgo.Is(OmitNullString(val).EqualTo("test").EqualTo("other"))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	v = valgo.Is(OmitNullString(val).Not().EqualTo("other").Or().EqualTo("other"))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	v = valgo.Is(OmitNullString(val).Not().EqualTo("test").Or().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	v = valgo.Is(OmitNullString(val).EqualTo("test").Or().EqualTo("other").Or().EqualTo("other"))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	v = valgo.Is(OmitNullString(val).EqualTo("other").Or().EqualTo("other").Or().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	v = valgo.Is(OmitNullString(val).EqualTo("other").Or().EqualTo("test").EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	v = valgo.Is(OmitNullString(val).EqualTo("other").Or().EqualTo("test").EqualTo("other"))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	v = valgo.Is(OmitNullString(val).EqualTo("test").EqualTo("test").Or().EqualTo("other"))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	v = valgo.Is(OmitNullString(val).EqualTo("test").EqualTo("other").Or().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())

}

func TestValidatorOmitNullStringOrOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	val := omitnull.Val[string]{}
	val.Set("test")

	// Testing Or operation with two valid conditions
	v = valgo.Check(OmitNullString(val).EqualTo("test").Or().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	v = valgo.Check(OmitNullString(val).EqualTo("other").Or().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	v = valgo.Check(OmitNullString(val).EqualTo("test").Or().EqualTo("other"))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	v = valgo.Check(OmitNullString(val).EqualTo("other").Or().EqualTo("other"))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	v = valgo.Check(OmitNullString(val).EqualTo("test").EqualTo("other"))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	v = valgo.Check(OmitNullString(val).Not().EqualTo("other").Or().EqualTo("other"))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	v = valgo.Check(OmitNullString(val).Not().EqualTo("test").Or().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	v = valgo.Check(OmitNullString(val).EqualTo("test").Or().EqualTo("other").Or().EqualTo("other"))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	v = valgo.Check(OmitNullString(val).EqualTo("other").Or().EqualTo("other").Or().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	v = valgo.Check(OmitNullString(val).EqualTo("other").Or().EqualTo("test").EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	v = valgo.Check(OmitNullString(val).EqualTo("other").Or().EqualTo("test").EqualTo("other"))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	v = valgo.Check(OmitNullString(val).EqualTo("test").EqualTo("test").Or().EqualTo("other"))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	v = valgo.Check(OmitNullString(val).EqualTo("test").EqualTo("other").Or().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullStringOrElseOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	val := omitnull.Val[string]{}
	val.Set("test")

	// Testing OrElse operation with left valid (short-circuits, right not evaluated)
	v = valgo.Is(OmitNullString(val).EqualTo("test").OrElse().EqualTo("other"))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with left invalid (right is evaluated and passes)
	v = valgo.Is(OmitNullString(val).EqualTo("other").OrElse().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with both invalid
	v = valgo.Is(OmitNullString(val).EqualTo("other").OrElse().EqualTo("other"))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing OrElse with Nil (left succeeds, short-circuits)
	nullVal := omitnull.Val[string]{}
	nullVal.Null()
	v = valgo.Is(OmitNullString(nullVal).Nil().OrElse().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse with Nil (left fails, right is evaluated)
	val2 := omitnull.Val[string]{}
	val2.Set("test")
	v = valgo.Is(OmitNullString(val2).Nil().OrElse().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C == A OR (B AND C)
	v = valgo.Is(OmitNullString(val).EqualTo("test").OrElse().EqualTo("test").EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C evaluated)
	v = valgo.Is(OmitNullString(val).EqualTo("other").OrElse().EqualTo("test").EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, false || (_true && true), v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C fails)
	v = valgo.Is(OmitNullString(val).EqualTo("other").OrElse().EqualTo("test").EqualTo("other"))
	assert.False(t, v.Valid())
	assert.Equal(t, false || (true && false), v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNullStringOrElseOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	val := omitnull.Val[string]{}
	val.Set("test")

	// Testing OrElse operation with left valid (short-circuits, right not evaluated)
	v = valgo.Check(OmitNullString(val).EqualTo("test").OrElse().EqualTo("other"))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with left invalid (right is evaluated and passes)
	v = valgo.Check(OmitNullString(val).EqualTo("other").OrElse().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with both invalid
	v = valgo.Check(OmitNullString(val).EqualTo("other").OrElse().EqualTo("other"))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing OrElse with Nil (left succeeds, short-circuits)
	nullVal := omitnull.Val[string]{}
	nullVal.Null()
	v = valgo.Check(OmitNullString(nullVal).Nil().OrElse().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse with Nil (left fails, right is evaluated)
	val2 := omitnull.Val[string]{}
	val2.Set("test")
	v = valgo.Check(OmitNullString(val2).Nil().OrElse().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C == A OR (B AND C)
	v = valgo.Check(OmitNullString(val).EqualTo("test").OrElse().EqualTo("test").EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C evaluated)
	v = valgo.Check(OmitNullString(val).EqualTo("other").OrElse().EqualTo("test").EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, false || (_true && true), v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C fails)
	v = valgo.Check(OmitNullString(val).EqualTo("other").OrElse().EqualTo("test").EqualTo("other"))
	assert.False(t, v.Valid())
	assert.Equal(t, false || (true && false), v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNullStringV081LengthMethods(t *testing.T) {
	val := omitnull.Val[string]{}
	val.Set("虎視眈々")

	v := valgo.Is(
		OmitNullString(val).
			ByteLength(12).
			ByteLengthBetween(12, 16).
			Length(4).
			LengthBetween(2, 4),
	)
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	v = valgo.Is(OmitNullString(val).ByteLength(4))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	v = valgo.Is(OmitNullString(val).Length(12))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}
