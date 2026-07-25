package valgopt

import (
	"testing"

	"github.com/aarondl/opt/null"
	"github.com/cohesivestack/valgo"
	"github.com/stretchr/testify/assert"
)

func TestValidatorNullComparableNot(t *testing.T) {
	val := null.Val[int]{}
	val.Set(10)
	v := valgo.Is(NullComparable(val).Not().EqualTo(11))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullComparableEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[int]{}
	val1.Set(10)
	v = valgo.Is(NullComparable(val1).EqualTo(10))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with string
	val2 := null.Val[string]{}
	val2.Set("hello")
	v = valgo.Is(NullComparable(val2).EqualTo("hello"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with struct (comparable)
	type Point struct {
		X, Y int
	}
	p1 := Point{X: 1, Y: 2}
	p2 := Point{X: 1, Y: 2}
	val3 := null.Val[Point]{}
	val3.Set(p1)
	v = valgo.Is(NullComparable(val3).EqualTo(p2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	a := 10
	val4 := null.Val[*int]{}
	val4.Set(&a)
	v = valgo.Is(NullComparable(val4).EqualTo(&a))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullComparableEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[int]{}
	val1.Set(11)
	v = valgo.Is(NullComparable(val1).EqualTo(10))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be equal to \"10\"",
		v.Errors()["value_0"].Messages()[0])

	// Test with string
	val2 := null.Val[string]{}
	val2.Set("hello")
	v = valgo.Is(NullComparable(val2).EqualTo("world"))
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
	val3 := null.Val[Point]{}
	val3.Set(p1)
	v = valgo.Is(NullComparable(val3).EqualTo(p2))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be equal to \"{1 3}\"",
		v.Errors()["value_0"].Messages()[0])

	a := 10
	b := 10
	val4 := null.Val[*int]{}
	val4.Set(&a)
	v = valgo.Is(NullComparable(val4).EqualTo(&b))
	assert.False(t, v.Valid())
	assert.Contains(t,
		v.Errors()["value_0"].Messages()[0],
		"Value 0 must be equal to")

	// Test null value
	nullVal := null.Val[int]{}
	v = valgo.Is(NullComparable(nullVal).EqualTo(10))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullComparableNilValid(t *testing.T) {
	var v *valgo.Validation

	// Test null value (empty null.Val)
	nullVal := null.Val[int]{}
	v = valgo.Is(NullComparable(nullVal).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test null value with string
	nullVal2 := null.Val[string]{}
	v = valgo.Is(NullComparable(nullVal2).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullComparableNilInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[int]{}
	val1.Set(0)
	v = valgo.Is(NullComparable(val1).Nil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])

	type X struct{}
	x := X{}
	val2 := null.Val[X]{}
	val2.Set(x)
	v = valgo.Is(NullComparable(val2).Nil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullComparablePassingValid(t *testing.T) {
	var v *valgo.Validation

	valTen := null.Val[int]{}
	valTen.Set(10)
	v = valgo.Is(NullComparable(valTen).Passing(func(v null.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 10
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullComparablePassingInvalid(t *testing.T) {
	var v *valgo.Validation

	valTen := null.Val[int]{}
	valTen.Set(10)
	v = valgo.Is(NullComparable(valTen).Passing(func(v null.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 9
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Test null value
	nullVal := null.Val[int]{}
	v = valgo.Is(NullComparable(nullVal).Passing(func(v null.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 10
	}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullComparablePassingWithCustomType(t *testing.T) {
	var v *valgo.Validation

	type Status string
	status := Status("running")
	val1 := null.Val[Status]{}
	val1.Set(status)

	// Test valid status
	v = valgo.Is(NullComparable(val1).Passing(func(v null.Val[Status]) bool {
		s, ok := v.Get()
		return ok && (s == "running" || s == "paused")
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test invalid status
	status = Status("stopped")
	val2 := null.Val[Status]{}
	val2.Set(status)
	v = valgo.Is(NullComparable(val2).Passing(func(v null.Val[Status]) bool {
		s, ok := v.Get()
		return ok && (s == "running" || s == "paused")
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullComparablePassingWithStruct(t *testing.T) {
	var v *valgo.Validation

	type User struct {
		Name  string
		Age   int
		Email string
	}

	user := User{Name: "John", Age: 25, Email: "john@example.com"}
	val1 := null.Val[User]{}
	val1.Set(user)

	// Test valid user
	v = valgo.Is(NullComparable(val1).Passing(func(v null.Val[User]) bool {
		u, ok := v.Get()
		return ok && u.Age >= 18 && u.Email != ""
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test invalid user
	user = User{Name: "John", Age: 17, Email: ""}
	val2 := null.Val[User]{}
	val2.Set(user)
	v = valgo.Is(NullComparable(val2).Passing(func(v null.Val[User]) bool {
		u, ok := v.Get()
		return ok && u.Age >= 18 && u.Email != ""
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullComparableInSliceValid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[int]{}
	val1.Set(10)
	v = valgo.Is(NullComparable(val1).InSlice([]int{5, 10, 15}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with string
	val2 := null.Val[string]{}
	val2.Set("hello")
	v = valgo.Is(NullComparable(val2).InSlice([]string{"world", "hello", "test"}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyInt int
	var myInt1 MyInt = 10
	val3 := null.Val[MyInt]{}
	val3.Set(myInt1)
	v = valgo.Is(NullComparable(val3).InSlice([]MyInt{5, 10, 15}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullComparableInSliceInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[int]{}
	val1.Set(10)
	v = valgo.Is(NullComparable(val1).InSlice([]int{5, 15, 20}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Test with string
	val2 := null.Val[string]{}
	val2.Set("hello")
	v = valgo.Is(NullComparable(val2).InSlice([]string{"world", "test", "example"}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Test null value
	nullVal := null.Val[int]{}
	v = valgo.Is(NullComparable(nullVal).InSlice([]int{5, 10, 15}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type MyInt int
	var myInt1 MyInt = 10
	val3 := null.Val[MyInt]{}
	val3.Set(myInt1)
	v = valgo.Is(NullComparable(val3).InSlice([]MyInt{5, 15, 20}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullComparableOrOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	val := null.Val[int]{}
	val.Set(1)

	// Testing Or operation with two valid conditions
	v = valgo.Is(NullComparable(val).EqualTo(1).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	v = valgo.Is(NullComparable(val).EqualTo(0).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	v = valgo.Is(NullComparable(val).EqualTo(1).Or().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	v = valgo.Is(NullComparable(val).EqualTo(0).Or().EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullComparableOrOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	val := null.Val[int]{}
	val.Set(1)

	// Testing Or operation with two valid conditions
	v = valgo.Check(NullComparable(val).EqualTo(1).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	v = valgo.Check(NullComparable(val).EqualTo(0).Or().EqualTo(1))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	v = valgo.Check(NullComparable(val).EqualTo(1).Or().EqualTo(0))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	v = valgo.Check(NullComparable(val).EqualTo(0).Or().EqualTo(0))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullComparableOrElseOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	val := null.Val[string]{}
	val.Set("test")

	// Testing OrElse operation with left valid (short-circuits, right not evaluated)
	v = valgo.Is(NullComparable(val).EqualTo("test").OrElse().EqualTo("other"))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with left invalid (right is evaluated and passes)
	v = valgo.Is(NullComparable(val).EqualTo("other").OrElse().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with both invalid
	v = valgo.Is(NullComparable(val).EqualTo("other").OrElse().EqualTo("other"))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing OrElse with Nil (left succeeds, short-circuits)
	nullVal := null.Val[string]{}
	v = valgo.Is(NullComparable(nullVal).Nil().OrElse().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse with Nil (left fails, right is evaluated)
	val2 := null.Val[string]{}
	val2.Set("test")
	v = valgo.Is(NullComparable(val2).Nil().OrElse().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C == A OR (B AND C)
	v = valgo.Is(NullComparable(val).EqualTo("test").OrElse().EqualTo("test").EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C evaluated)
	v = valgo.Is(NullComparable(val).EqualTo("other").OrElse().EqualTo("test").EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, false || (_true && true), v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C fails)
	v = valgo.Is(NullComparable(val).EqualTo("other").OrElse().EqualTo("test").EqualTo("other"))
	assert.False(t, v.Valid())
	assert.Equal(t, false || (true && false), v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullComparableOrElseOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	val := null.Val[string]{}
	val.Set("test")

	// Testing OrElse operation with left valid (short-circuits, right not evaluated)
	v = valgo.Check(NullComparable(val).EqualTo("test").OrElse().EqualTo("other"))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with left invalid (right is evaluated and passes)
	v = valgo.Check(NullComparable(val).EqualTo("other").OrElse().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with both invalid
	v = valgo.Check(NullComparable(val).EqualTo("other").OrElse().EqualTo("other"))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing OrElse with Nil (left succeeds, short-circuits)
	nullVal := null.Val[string]{}
	v = valgo.Check(NullComparable(nullVal).Nil().OrElse().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse with Nil (left fails, right is evaluated)
	val2 := null.Val[string]{}
	val2.Set("test")
	v = valgo.Check(NullComparable(val2).Nil().OrElse().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C == A OR (B AND C)
	v = valgo.Check(NullComparable(val).EqualTo("test").OrElse().EqualTo("test").EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C evaluated)
	v = valgo.Check(NullComparable(val).EqualTo("other").OrElse().EqualTo("test").EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, false || (_true && true), v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C fails)
	v = valgo.Check(NullComparable(val).EqualTo("other").OrElse().EqualTo("test").EqualTo("other"))
	assert.False(t, v.Valid())
	assert.Equal(t, false || (true && false), v.Valid())
	assert.NotEmpty(t, v.Errors())
}
