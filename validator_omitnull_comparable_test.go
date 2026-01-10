package valgopt

import (
	"testing"

	"github.com/aarondl/opt/omitnull"
	"github.com/cohesivestack/valgo"
	"github.com/stretchr/testify/assert"
)

func TestValidatorOmitNullComparableNot(t *testing.T) {
	val := omitnull.Val[int]{}
	val.Set(10)
	v := valgo.Is(OmitNullComparable(val).Not().EqualTo(11))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullComparableEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[int]{}
	val1.Set(10)
	v = valgo.Is(OmitNullComparable(val1).EqualTo(10))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with string
	val2 := omitnull.Val[string]{}
	val2.Set("hello")
	v = valgo.Is(OmitNullComparable(val2).EqualTo("hello"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with struct (comparable)
	type Point struct {
		X, Y int
	}
	p1 := Point{X: 1, Y: 2}
	p2 := Point{X: 1, Y: 2}
	val3 := omitnull.Val[Point]{}
	val3.Set(p1)
	v = valgo.Is(OmitNullComparable(val3).EqualTo(p2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	a := 10
	val4 := omitnull.Val[*int]{}
	val4.Set(&a)
	v = valgo.Is(OmitNullComparable(val4).EqualTo(&a))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullComparableEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[int]{}
	val1.Set(11)
	v = valgo.Is(OmitNullComparable(val1).EqualTo(10))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be equal to \"10\"",
		v.Errors()["value_0"].Messages()[0])

	// Test with string
	val2 := omitnull.Val[string]{}
	val2.Set("hello")
	v = valgo.Is(OmitNullComparable(val2).EqualTo("world"))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be equal to \"world\"",
		v.Errors()["value_0"].Messages()[0])

	// Test with struct (comparable)
	type Point struct {
		X, Y int
	}
	p1 := Point{X: 1, Y: 2}
	p2 := Point{X: 1, Y: 3}
	val3 := omitnull.Val[Point]{}
	val3.Set(p1)
	v = valgo.Is(OmitNullComparable(val3).EqualTo(p2))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be equal to \"{1 3}\"",
		v.Errors()["value_0"].Messages()[0])

	a := 10
	b := 10
	val4 := omitnull.Val[*int]{}
	val4.Set(&a)
	v = valgo.Is(OmitNullComparable(val4).EqualTo(&b))
	assert.False(t, v.Valid())
	assert.Contains(t,
		v.Errors()["value_0"].Messages()[0],
		"Value 0 must be equal to")

	// Test null value
	nullVal := omitnull.Val[int]{}
	nullVal.Null()
	v = valgo.Is(OmitNullComparable(nullVal).EqualTo(10))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Test unset value
	unsetVal := omitnull.Val[int]{}
	v = valgo.Is(OmitNullComparable(unsetVal).EqualTo(10))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNullComparableNilValid(t *testing.T) {
	var v *valgo.Validation

	// Test null value (using Null())
	nullVal := omitnull.Val[int]{}
	nullVal.Null()
	v = valgo.Is(OmitNullComparable(nullVal).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test null value with string
	nullVal2 := omitnull.Val[string]{}
	nullVal2.Null()
	v = valgo.Is(OmitNullComparable(nullVal2).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullComparableNilInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[int]{}
	val1.Set(0)
	v = valgo.Is(OmitNullComparable(val1).Nil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])

	type X struct{}
	x := X{}
	val2 := omitnull.Val[X]{}
	val2.Set(x)
	v = valgo.Is(OmitNullComparable(val2).Nil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omitnull.Val[int]{}
	v = valgo.Is(OmitNullComparable(unsetVal).Nil())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNullComparableNilOrUnsetValid(t *testing.T) {
	var v *valgo.Validation

	nullVal := omitnull.Val[int]{}
	nullVal.Null()
	v = valgo.Is(OmitNullComparable(nullVal).NilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	unsetVal := omitnull.Val[int]{}
	v = valgo.Is(OmitNullComparable(unsetVal).NilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type Status string
	nullStatus := omitnull.Val[Status]{}
	nullStatus.Null()
	v = valgo.Is(OmitNullComparable(nullStatus).NilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullComparableNilOrUnsetInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[int]{}
	val1.Set(0)
	v = valgo.Is(OmitNullComparable(val1).NilOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])

	type X struct{}
	x := X{}
	val2 := omitnull.Val[X]{}
	val2.Set(x)
	v = valgo.Is(OmitNullComparable(val2).NilOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullComparablePassingValid(t *testing.T) {
	var v *valgo.Validation

	valTen := omitnull.Val[int]{}
	valTen.Set(10)
	v = valgo.Is(OmitNullComparable(valTen).Passing(func(v omitnull.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 10
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullComparablePassingInvalid(t *testing.T) {
	var v *valgo.Validation

	valTen := omitnull.Val[int]{}
	valTen.Set(10)
	v = valgo.Is(OmitNullComparable(valTen).Passing(func(v omitnull.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 9
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Test null value
	nullVal := omitnull.Val[int]{}
	nullVal.Null()
	v = valgo.Is(OmitNullComparable(nullVal).Passing(func(v omitnull.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 10
	}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Test unset value
	unsetVal := omitnull.Val[int]{}
	v = valgo.Is(OmitNullComparable(unsetVal).Passing(func(v omitnull.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 10
	}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNullComparablePassingWithCustomType(t *testing.T) {
	var v *valgo.Validation

	type Status string
	status := Status("running")
	val1 := omitnull.Val[Status]{}
	val1.Set(status)

	// Test valid status
	v = valgo.Is(OmitNullComparable(val1).Passing(func(v omitnull.Val[Status]) bool {
		s, ok := v.Get()
		return ok && (s == "running" || s == "paused")
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test invalid status
	status = Status("stopped")
	val2 := omitnull.Val[Status]{}
	val2.Set(status)
	v = valgo.Is(OmitNullComparable(val2).Passing(func(v omitnull.Val[Status]) bool {
		s, ok := v.Get()
		return ok && (s == "running" || s == "paused")
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullComparablePassingWithStruct(t *testing.T) {
	var v *valgo.Validation

	type User struct {
		Name  string
		Age   int
		Email string
	}

	user := User{Name: "John", Age: 25, Email: "john@example.com"}
	val1 := omitnull.Val[User]{}
	val1.Set(user)

	// Test valid user
	v = valgo.Is(OmitNullComparable(val1).Passing(func(v omitnull.Val[User]) bool {
		u, ok := v.Get()
		return ok && u.Age >= 18 && u.Email != ""
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test invalid user
	user = User{Name: "John", Age: 17, Email: ""}
	val2 := omitnull.Val[User]{}
	val2.Set(user)
	v = valgo.Is(OmitNullComparable(val2).Passing(func(v omitnull.Val[User]) bool {
		u, ok := v.Get()
		return ok && u.Age >= 18 && u.Email != ""
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullComparableSetValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[int]{}
	val1.Set(10)
	v = valgo.Is(OmitNullComparable(val1).Set())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	type Status string
	val2 := omitnull.Val[Status]{}
	val2.Set(Status("running"))
	v = valgo.Is(OmitNullComparable(val2).Set())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test null value (set to null)
	nullVal := omitnull.Val[int]{}
	nullVal.Null()
	v = valgo.Is(OmitNullComparable(nullVal).Set())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullComparableSetInvalid(t *testing.T) {
	var v *valgo.Validation

	unsetVal := omitnull.Val[int]{}
	v = valgo.Is(OmitNullComparable(unsetVal).Set())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNullComparableOrOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	val := omitnull.Val[bool]{}
	val.Set(true)

	// Testing Or operation with two valid conditions
	v = valgo.Is(OmitNullComparable(val).EqualTo(true).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	v = valgo.Is(OmitNullComparable(val).EqualTo(false).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	v = valgo.Is(OmitNullComparable(val).EqualTo(true).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	v = valgo.Is(OmitNullComparable(val).EqualTo(false).Or().EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	v = valgo.Is(OmitNullComparable(val).EqualTo(true).EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	v = valgo.Is(OmitNullComparable(val).Not().EqualTo(false).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	v = valgo.Is(OmitNullComparable(val).Not().EqualTo(true).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	v = valgo.Is(OmitNullComparable(val).EqualTo(true).Or().EqualTo(false).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	v = valgo.Is(OmitNullComparable(val).EqualTo(false).Or().EqualTo(false).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	v = valgo.Is(OmitNullComparable(val).EqualTo(false).Or().EqualTo(true).EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	v = valgo.Is(OmitNullComparable(val).EqualTo(false).Or().EqualTo(true).EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	v = valgo.Is(OmitNullComparable(val).EqualTo(true).EqualTo(true).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	v = valgo.Is(OmitNullComparable(val).EqualTo(true).EqualTo(false).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullComparableOrOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	val := omitnull.Val[bool]{}
	val.Set(true)

	// Testing Or operation with two valid conditions
	v = valgo.Check(OmitNullComparable(val).EqualTo(true).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	v = valgo.Check(OmitNullComparable(val).EqualTo(false).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	v = valgo.Check(OmitNullComparable(val).EqualTo(true).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	v = valgo.Check(OmitNullComparable(val).EqualTo(false).Or().EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	v = valgo.Check(OmitNullComparable(val).EqualTo(true).EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	v = valgo.Check(OmitNullComparable(val).Not().EqualTo(false).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	v = valgo.Check(OmitNullComparable(val).Not().EqualTo(true).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	v = valgo.Check(OmitNullComparable(val).EqualTo(true).Or().EqualTo(false).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	v = valgo.Check(OmitNullComparable(val).EqualTo(false).Or().EqualTo(false).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	v = valgo.Check(OmitNullComparable(val).EqualTo(false).Or().EqualTo(true).EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	v = valgo.Check(OmitNullComparable(val).EqualTo(false).Or().EqualTo(true).EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	v = valgo.Check(OmitNullComparable(val).EqualTo(true).EqualTo(true).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	v = valgo.Check(OmitNullComparable(val).EqualTo(true).EqualTo(false).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullComparableWithString(t *testing.T) {
	var v *valgo.Validation

	// Test with string
	text := "hello world"
	val1 := omitnull.Val[string]{}
	val1.Set(text)
	v = valgo.Is(OmitNullComparable(val1).Passing(func(v omitnull.Val[string]) bool {
		s, ok := v.Get()
		return ok && len(s) > 0 && s[0] == 'h'
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with empty string
	emptyText := ""
	val2 := omitnull.Val[string]{}
	val2.Set(emptyText)
	v = valgo.Is(OmitNullComparable(val2).Passing(func(v omitnull.Val[string]) bool {
		s, ok := v.Get()
		return ok && len(s) == 0
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test EqualTo with string
	val3 := omitnull.Val[string]{}
	val3.Set("test")
	v = valgo.Is(OmitNullComparable(val3).EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val4 := omitnull.Val[string]{}
	val4.Set("test")
	v = valgo.Is(OmitNullComparable(val4).EqualTo("different"))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be equal to \"different\"",
		v.Errors()["value_0"].Messages()[0])

	// Test with another string comparison
	val5 := omitnull.Val[string]{}
	val5.Set("hello")
	v = valgo.Is(OmitNullComparable(val5).EqualTo("hello"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullComparableWithNumericTypes(t *testing.T) {
	var v *valgo.Validation

	// Test with int
	val1 := omitnull.Val[int]{}
	val1.Set(42)
	v = valgo.Is(OmitNullComparable(val1).EqualTo(42))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omitnull.Val[int]{}
	val2.Set(42)
	v = valgo.Is(OmitNullComparable(val2).EqualTo(43))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be equal to \"43\"",
		v.Errors()["value_0"].Messages()[0])

	// Test with float64
	val3 := omitnull.Val[float64]{}
	val3.Set(3.14)
	v = valgo.Is(OmitNullComparable(val3).EqualTo(3.14))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val4 := omitnull.Val[float64]{}
	val4.Set(3.14)
	v = valgo.Is(OmitNullComparable(val4).EqualTo(3.15))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be equal to \"3.15\"",
		v.Errors()["value_0"].Messages()[0])

	// Test with int32
	val5 := omitnull.Val[int32]{}
	val5.Set(int32(100))
	v = valgo.Is(OmitNullComparable(val5).EqualTo(int32(100)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val6 := omitnull.Val[int32]{}
	val6.Set(int32(100))
	v = valgo.Is(OmitNullComparable(val6).EqualTo(int32(101)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be equal to \"101\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullComparableWithCustomStruct(t *testing.T) {
	var v *valgo.Validation

	type Person struct {
		Name string
		Age  int
	}

	person := Person{Name: "Alice", Age: 30}
	val1 := omitnull.Val[Person]{}
	val1.Set(person)

	// Test EqualTo with struct
	person2 := Person{Name: "Alice", Age: 30}
	v = valgo.Is(OmitNullComparable(val1).EqualTo(person2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test EqualTo with different struct
	person3 := Person{Name: "Bob", Age: 30}
	v = valgo.Is(OmitNullComparable(val1).EqualTo(person3))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be equal to \"{Bob 30}\"",
		v.Errors()["value_0"].Messages()[0])

	// Test Passing with struct
	v = valgo.Is(OmitNullComparable(val1).Passing(func(v omitnull.Val[Person]) bool {
		p, ok := v.Get()
		return ok && p.Age >= 18 && len(p.Name) > 0
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullComparableWithArray(t *testing.T) {
	var v *valgo.Validation

	// Test with array (comparable)
	arr1 := [3]int{1, 2, 3}
	arr2 := [3]int{1, 2, 3}
	val1 := omitnull.Val[[3]int]{}
	val1.Set(arr1)
	v = valgo.Is(OmitNullComparable(val1).EqualTo(arr2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with different array
	arr3 := [3]int{1, 2, 4}
	v = valgo.Is(OmitNullComparable(val1).EqualTo(arr3))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be equal to \"[1 2 4]\"",
		v.Errors()["value_0"].Messages()[0])

	// Test Passing with array
	v = valgo.Is(OmitNullComparable(val1).Passing(func(v omitnull.Val[[3]int]) bool {
		a, ok := v.Get()
		return ok && a[0] == 1 && a[1] == 2
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullComparableWithComplexType(t *testing.T) {
	var v *valgo.Validation

	// Test with complex number
	c1 := complex(1, 2)
	c2 := complex(1, 2)
	val1 := omitnull.Val[complex128]{}
	val1.Set(c1)
	v = valgo.Is(OmitNullComparable(val1).EqualTo(c2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with different complex number
	c3 := complex(1, 3)
	v = valgo.Is(OmitNullComparable(val1).EqualTo(c3))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be equal to \"(1+3i)\"",
		v.Errors()["value_0"].Messages()[0])

	// Test Passing with complex
	v = valgo.Is(OmitNullComparable(val1).Passing(func(v omitnull.Val[complex128]) bool {
		c, ok := v.Get()
		return ok && real(c) == 1 && imag(c) == 2
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullComparableWithChannel(t *testing.T) {
	var v *valgo.Validation

	// Test with channel
	ch1 := make(chan int)
	ch2 := make(chan int)

	val1 := omitnull.Val[chan int]{}
	val1.Set(ch1)

	// Channels are comparable but different instances are not equal
	v = valgo.Is(OmitNullComparable(val1).EqualTo(ch2))
	assert.False(t, v.Valid())
	assert.Contains(t,
		v.Errors()["value_0"].Messages()[0],
		"Value 0 must be equal to")

	// Test with same channel
	v = valgo.Is(OmitNullComparable(val1).EqualTo(ch1))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test Passing with channel
	v = valgo.Is(OmitNullComparable(val1).Passing(func(v omitnull.Val[chan int]) bool {
		ch, ok := v.Get()
		return ok && ch != nil
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullComparableInSliceValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[int]{}
	val1.Set(10)
	v = valgo.Is(OmitNullComparable(val1).InSlice([]int{5, 10, 15}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with string
	val2 := omitnull.Val[string]{}
	val2.Set("hello")
	v = valgo.Is(OmitNullComparable(val2).InSlice([]string{"world", "hello", "test"}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with float
	val3 := omitnull.Val[float64]{}
	val3.Set(3.14)
	v = valgo.Is(OmitNullComparable(val3).InSlice([]float64{3.13, 3.14, 3.15}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with struct
	type Point struct {
		X, Y int
	}
	p1 := Point{X: 1, Y: 2}
	p2 := Point{X: 1, Y: 2}
	p3 := Point{X: 2, Y: 3}
	val4 := omitnull.Val[Point]{}
	val4.Set(p1)
	v = valgo.Is(OmitNullComparable(val4).InSlice([]Point{p2, p3}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with array
	arr1 := [3]int{1, 2, 3}
	arr2 := [3]int{1, 2, 3}
	arr3 := [3]int{2, 3, 4}
	val5 := omitnull.Val[[3]int]{}
	val5.Set(arr1)
	v = valgo.Is(OmitNullComparable(val5).InSlice([][3]int{arr2, arr3}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with complex
	c1 := complex(1, 2)
	c2 := complex(1, 2)
	c3 := complex(2, 3)
	val6 := omitnull.Val[complex128]{}
	val6.Set(c1)
	v = valgo.Is(OmitNullComparable(val6).InSlice([]complex128{c2, c3}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyInt int
	var myInt1 MyInt = 10
	val7 := omitnull.Val[MyInt]{}
	val7.Set(myInt1)
	v = valgo.Is(OmitNullComparable(val7).InSlice([]MyInt{5, 10, 15}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullComparableInSliceInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[int]{}
	val1.Set(10)
	v = valgo.Is(OmitNullComparable(val1).InSlice([]int{5, 15, 20}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Test with string
	val2 := omitnull.Val[string]{}
	val2.Set("hello")
	v = valgo.Is(OmitNullComparable(val2).InSlice([]string{"world", "test", "example"}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Test with float
	val3 := omitnull.Val[float64]{}
	val3.Set(3.14)
	v = valgo.Is(OmitNullComparable(val3).InSlice([]float64{3.13, 3.15, 3.16}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Test with struct
	type Point struct {
		X, Y int
	}
	p1 := Point{X: 1, Y: 2}
	p2 := Point{X: 2, Y: 3}
	p3 := Point{X: 3, Y: 4}
	val4 := omitnull.Val[Point]{}
	val4.Set(p1)
	v = valgo.Is(OmitNullComparable(val4).InSlice([]Point{p2, p3}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Test with array
	arr1 := [3]int{1, 2, 3}
	arr2 := [3]int{2, 3, 4}
	arr3 := [3]int{3, 4, 5}
	val5 := omitnull.Val[[3]int]{}
	val5.Set(arr1)
	v = valgo.Is(OmitNullComparable(val5).InSlice([][3]int{arr2, arr3}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Test with complex
	c1 := complex(1, 2)
	c2 := complex(2, 3)
	c3 := complex(3, 4)
	val6 := omitnull.Val[complex128]{}
	val6.Set(c1)
	v = valgo.Is(OmitNullComparable(val6).InSlice([]complex128{c2, c3}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyInt int
	var myInt1 MyInt = 10
	val7 := omitnull.Val[MyInt]{}
	val7.Set(myInt1)
	v = valgo.Is(OmitNullComparable(val7).InSlice([]MyInt{5, 15, 20}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Test null value
	nullVal := omitnull.Val[int]{}
	nullVal.Null()
	v = valgo.Is(OmitNullComparable(nullVal).InSlice([]int{5, 10, 15}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Test unset value
	unsetVal := omitnull.Val[int]{}
	v = valgo.Is(OmitNullComparable(unsetVal).InSlice([]int{5, 10, 15}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}
