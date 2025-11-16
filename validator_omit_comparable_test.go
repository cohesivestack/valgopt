package valgopt

import (
	"testing"

	"github.com/aarondl/opt/omit"
	"github.com/cohesivestack/valgo"
	"github.com/stretchr/testify/assert"
)

func TestValidatorOmitComparableNot(t *testing.T) {
	val := omit.Val[int]{}
	val.Set(10)
	v := valgo.Is(OmitComparable(val).Not().EqualTo(11))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitComparableEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[int]{}
	val1.Set(10)
	v = valgo.Is(OmitComparable(val1).EqualTo(10))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with string
	val2 := omit.Val[string]{}
	val2.Set("hello")
	v = valgo.Is(OmitComparable(val2).EqualTo("hello"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with struct (comparable)
	type Point struct {
		X, Y int
	}
	p1 := Point{X: 1, Y: 2}
	p2 := Point{X: 1, Y: 2}
	val3 := omit.Val[Point]{}
	val3.Set(p1)
	v = valgo.Is(OmitComparable(val3).EqualTo(p2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	a := 10
	val4 := omit.Val[*int]{}
	val4.Set(&a)
	v = valgo.Is(OmitComparable(val4).EqualTo(&a))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitComparableEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[int]{}
	val1.Set(11)
	v = valgo.Is(OmitComparable(val1).EqualTo(10))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be equal to \"10\"",
		v.Errors()["value_0"].Messages()[0])

	// Test with string
	val2 := omit.Val[string]{}
	val2.Set("hello")
	v = valgo.Is(OmitComparable(val2).EqualTo("world"))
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
	val3 := omit.Val[Point]{}
	val3.Set(p1)
	v = valgo.Is(OmitComparable(val3).EqualTo(p2))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be equal to \"{1 3}\"",
		v.Errors()["value_0"].Messages()[0])

	a := 10
	b := 10
	val4 := omit.Val[*int]{}
	val4.Set(&a)
	v = valgo.Is(OmitComparable(val4).EqualTo(&b))
	assert.False(t, v.Valid())
	assert.Contains(t,
		v.Errors()["value_0"].Messages()[0],
		"Value 0 must be equal to")

	// Test unset value
	unsetVal := omit.Val[int]{}
	v = valgo.Is(OmitComparable(unsetVal).EqualTo(10))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitComparablePassingValid(t *testing.T) {
	var v *valgo.Validation

	valTen := omit.Val[int]{}
	valTen.Set(10)
	v = valgo.Is(OmitComparable(valTen).Passing(func(v omit.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 10
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitComparablePassingInvalid(t *testing.T) {
	var v *valgo.Validation

	valTen := omit.Val[int]{}
	valTen.Set(10)
	v = valgo.Is(OmitComparable(valTen).Passing(func(v omit.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 9
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[int]{}
	v = valgo.Is(OmitComparable(unsetVal).Passing(func(v omit.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 10
	}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitComparablePassingWithCustomType(t *testing.T) {
	var v *valgo.Validation

	type Status string
	status := Status("running")
	val1 := omit.Val[Status]{}
	val1.Set(status)

	// Test valid status
	v = valgo.Is(OmitComparable(val1).Passing(func(v omit.Val[Status]) bool {
		s, ok := v.Get()
		return ok && (s == "running" || s == "paused")
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test invalid status
	status = Status("stopped")
	val2 := omit.Val[Status]{}
	val2.Set(status)
	v = valgo.Is(OmitComparable(val2).Passing(func(v omit.Val[Status]) bool {
		s, ok := v.Get()
		return ok && (s == "running" || s == "paused")
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitComparablePassingWithStruct(t *testing.T) {
	var v *valgo.Validation

	type User struct {
		Name  string
		Age   int
		Email string
	}

	user := User{Name: "John", Age: 25, Email: "john@example.com"}
	val1 := omit.Val[User]{}
	val1.Set(user)

	// Test valid user
	v = valgo.Is(OmitComparable(val1).Passing(func(v omit.Val[User]) bool {
		u, ok := v.Get()
		return ok && u.Age >= 18 && u.Email != ""
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test invalid user
	user = User{Name: "John", Age: 17, Email: ""}
	val2 := omit.Val[User]{}
	val2.Set(user)
	v = valgo.Is(OmitComparable(val2).Passing(func(v omit.Val[User]) bool {
		u, ok := v.Get()
		return ok && u.Age >= 18 && u.Email != ""
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitComparableSetValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[int]{}
	val1.Set(10)
	v = valgo.Is(OmitComparable(val1).Set())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	type Status string
	val2 := omit.Val[Status]{}
	val2.Set(Status("running"))
	v = valgo.Is(OmitComparable(val2).Set())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitComparableSetInvalid(t *testing.T) {
	var v *valgo.Validation

	unsetVal := omit.Val[int]{}
	v = valgo.Is(OmitComparable(unsetVal).Set())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitComparableOrOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	val := omit.Val[bool]{}
	val.Set(true)

	// Testing Or operation with two valid conditions
	v = valgo.Is(OmitComparable(val).EqualTo(true).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	v = valgo.Is(OmitComparable(val).EqualTo(false).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	v = valgo.Is(OmitComparable(val).EqualTo(true).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	v = valgo.Is(OmitComparable(val).EqualTo(false).Or().EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	v = valgo.Is(OmitComparable(val).EqualTo(true).EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	v = valgo.Is(OmitComparable(val).Not().EqualTo(false).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	v = valgo.Is(OmitComparable(val).Not().EqualTo(true).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	v = valgo.Is(OmitComparable(val).EqualTo(true).Or().EqualTo(false).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	v = valgo.Is(OmitComparable(val).EqualTo(false).Or().EqualTo(false).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	v = valgo.Is(OmitComparable(val).EqualTo(false).Or().EqualTo(true).EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	v = valgo.Is(OmitComparable(val).EqualTo(false).Or().EqualTo(true).EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	v = valgo.Is(OmitComparable(val).EqualTo(true).EqualTo(true).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	v = valgo.Is(OmitComparable(val).EqualTo(true).EqualTo(false).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitComparableOrOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	val := omit.Val[bool]{}
	val.Set(true)

	// Testing Or operation with two valid conditions
	v = valgo.Check(OmitComparable(val).EqualTo(true).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	v = valgo.Check(OmitComparable(val).EqualTo(false).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	v = valgo.Check(OmitComparable(val).EqualTo(true).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	v = valgo.Check(OmitComparable(val).EqualTo(false).Or().EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	v = valgo.Check(OmitComparable(val).EqualTo(true).EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	v = valgo.Check(OmitComparable(val).Not().EqualTo(false).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	v = valgo.Check(OmitComparable(val).Not().EqualTo(true).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	v = valgo.Check(OmitComparable(val).EqualTo(true).Or().EqualTo(false).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	v = valgo.Check(OmitComparable(val).EqualTo(false).Or().EqualTo(false).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	v = valgo.Check(OmitComparable(val).EqualTo(false).Or().EqualTo(true).EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	v = valgo.Check(OmitComparable(val).EqualTo(false).Or().EqualTo(true).EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	v = valgo.Check(OmitComparable(val).EqualTo(true).EqualTo(true).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	v = valgo.Check(OmitComparable(val).EqualTo(true).EqualTo(false).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitComparableWithString(t *testing.T) {
	var v *valgo.Validation

	// Test with string
	text := "hello world"
	val1 := omit.Val[string]{}
	val1.Set(text)
	v = valgo.Is(OmitComparable(val1).Passing(func(v omit.Val[string]) bool {
		s, ok := v.Get()
		return ok && len(s) > 0 && s[0] == 'h'
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with empty string
	emptyText := ""
	val2 := omit.Val[string]{}
	val2.Set(emptyText)
	v = valgo.Is(OmitComparable(val2).Passing(func(v omit.Val[string]) bool {
		s, ok := v.Get()
		return ok && len(s) == 0
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test EqualTo with string
	val3 := omit.Val[string]{}
	val3.Set("test")
	v = valgo.Is(OmitComparable(val3).EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val4 := omit.Val[string]{}
	val4.Set("test")
	v = valgo.Is(OmitComparable(val4).EqualTo("different"))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be equal to \"different\"",
		v.Errors()["value_0"].Messages()[0])

	// Test with another string comparison
	val5 := omit.Val[string]{}
	val5.Set("hello")
	v = valgo.Is(OmitComparable(val5).EqualTo("hello"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitComparableWithNumericTypes(t *testing.T) {
	var v *valgo.Validation

	// Test with int
	val1 := omit.Val[int]{}
	val1.Set(42)
	v = valgo.Is(OmitComparable(val1).EqualTo(42))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omit.Val[int]{}
	val2.Set(42)
	v = valgo.Is(OmitComparable(val2).EqualTo(43))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be equal to \"43\"",
		v.Errors()["value_0"].Messages()[0])

	// Test with float64
	val3 := omit.Val[float64]{}
	val3.Set(3.14)
	v = valgo.Is(OmitComparable(val3).EqualTo(3.14))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val4 := omit.Val[float64]{}
	val4.Set(3.14)
	v = valgo.Is(OmitComparable(val4).EqualTo(3.15))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be equal to \"3.15\"",
		v.Errors()["value_0"].Messages()[0])

	// Test with int32
	val5 := omit.Val[int32]{}
	val5.Set(int32(100))
	v = valgo.Is(OmitComparable(val5).EqualTo(int32(100)))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val6 := omit.Val[int32]{}
	val6.Set(int32(100))
	v = valgo.Is(OmitComparable(val6).EqualTo(int32(101)))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be equal to \"101\"",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitComparableWithCustomStruct(t *testing.T) {
	var v *valgo.Validation

	type Person struct {
		Name string
		Age  int
	}

	person := Person{Name: "Alice", Age: 30}
	val1 := omit.Val[Person]{}
	val1.Set(person)

	// Test EqualTo with struct
	person2 := Person{Name: "Alice", Age: 30}
	v = valgo.Is(OmitComparable(val1).EqualTo(person2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test EqualTo with different struct
	person3 := Person{Name: "Bob", Age: 30}
	v = valgo.Is(OmitComparable(val1).EqualTo(person3))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be equal to \"{Bob 30}\"",
		v.Errors()["value_0"].Messages()[0])

	// Test Passing with struct
	v = valgo.Is(OmitComparable(val1).Passing(func(v omit.Val[Person]) bool {
		p, ok := v.Get()
		return ok && p.Age >= 18 && len(p.Name) > 0
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitComparableWithArray(t *testing.T) {
	var v *valgo.Validation

	// Test with array (comparable)
	arr1 := [3]int{1, 2, 3}
	arr2 := [3]int{1, 2, 3}
	val1 := omit.Val[[3]int]{}
	val1.Set(arr1)
	v = valgo.Is(OmitComparable(val1).EqualTo(arr2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with different array
	arr3 := [3]int{1, 2, 4}
	v = valgo.Is(OmitComparable(val1).EqualTo(arr3))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be equal to \"[1 2 4]\"",
		v.Errors()["value_0"].Messages()[0])

	// Test Passing with array
	v = valgo.Is(OmitComparable(val1).Passing(func(v omit.Val[[3]int]) bool {
		a, ok := v.Get()
		return ok && a[0] == 1 && a[1] == 2
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitComparableWithComplexType(t *testing.T) {
	var v *valgo.Validation

	// Test with complex number
	c1 := complex(1, 2)
	c2 := complex(1, 2)
	val1 := omit.Val[complex128]{}
	val1.Set(c1)
	v = valgo.Is(OmitComparable(val1).EqualTo(c2))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with different complex number
	c3 := complex(1, 3)
	v = valgo.Is(OmitComparable(val1).EqualTo(c3))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be equal to \"(1+3i)\"",
		v.Errors()["value_0"].Messages()[0])

	// Test Passing with complex
	v = valgo.Is(OmitComparable(val1).Passing(func(v omit.Val[complex128]) bool {
		c, ok := v.Get()
		return ok && real(c) == 1 && imag(c) == 2
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitComparableWithChannel(t *testing.T) {
	var v *valgo.Validation

	// Test with channel
	ch1 := make(chan int)
	ch2 := make(chan int)

	val1 := omit.Val[chan int]{}
	val1.Set(ch1)

	// Channels are comparable but different instances are not equal
	v = valgo.Is(OmitComparable(val1).EqualTo(ch2))
	assert.False(t, v.Valid())
	assert.Contains(t,
		v.Errors()["value_0"].Messages()[0],
		"Value 0 must be equal to")

	// Test with same channel
	v = valgo.Is(OmitComparable(val1).EqualTo(ch1))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test Passing with channel
	v = valgo.Is(OmitComparable(val1).Passing(func(v omit.Val[chan int]) bool {
		ch, ok := v.Get()
		return ok && ch != nil
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitComparableInSliceValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[int]{}
	val1.Set(10)
	v = valgo.Is(OmitComparable(val1).InSlice([]int{5, 10, 15}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with string
	val2 := omit.Val[string]{}
	val2.Set("hello")
	v = valgo.Is(OmitComparable(val2).InSlice([]string{"world", "hello", "test"}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with float
	val3 := omit.Val[float64]{}
	val3.Set(3.14)
	v = valgo.Is(OmitComparable(val3).InSlice([]float64{3.13, 3.14, 3.15}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with struct
	type Point struct {
		X, Y int
	}
	p1 := Point{X: 1, Y: 2}
	p2 := Point{X: 1, Y: 2}
	p3 := Point{X: 2, Y: 3}
	val4 := omit.Val[Point]{}
	val4.Set(p1)
	v = valgo.Is(OmitComparable(val4).InSlice([]Point{p2, p3}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with array
	arr1 := [3]int{1, 2, 3}
	arr2 := [3]int{1, 2, 3}
	arr3 := [3]int{2, 3, 4}
	val5 := omit.Val[[3]int]{}
	val5.Set(arr1)
	v = valgo.Is(OmitComparable(val5).InSlice([][3]int{arr2, arr3}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test with complex
	c1 := complex(1, 2)
	c2 := complex(1, 2)
	c3 := complex(2, 3)
	val6 := omit.Val[complex128]{}
	val6.Set(c1)
	v = valgo.Is(OmitComparable(val6).InSlice([]complex128{c2, c3}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type MyInt int
	var myInt1 MyInt = 10
	val7 := omit.Val[MyInt]{}
	val7.Set(myInt1)
	v = valgo.Is(OmitComparable(val7).InSlice([]MyInt{5, 10, 15}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitComparableInSliceInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[int]{}
	val1.Set(10)
	v = valgo.Is(OmitComparable(val1).InSlice([]int{5, 15, 20}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Test with string
	val2 := omit.Val[string]{}
	val2.Set("hello")
	v = valgo.Is(OmitComparable(val2).InSlice([]string{"world", "test", "example"}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Test with float
	val3 := omit.Val[float64]{}
	val3.Set(3.14)
	v = valgo.Is(OmitComparable(val3).InSlice([]float64{3.13, 3.15, 3.16}))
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
	val4 := omit.Val[Point]{}
	val4.Set(p1)
	v = valgo.Is(OmitComparable(val4).InSlice([]Point{p2, p3}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Test with array
	arr1 := [3]int{1, 2, 3}
	arr2 := [3]int{2, 3, 4}
	arr3 := [3]int{3, 4, 5}
	val5 := omit.Val[[3]int]{}
	val5.Set(arr1)
	v = valgo.Is(OmitComparable(val5).InSlice([][3]int{arr2, arr3}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Test with complex
	c1 := complex(1, 2)
	c2 := complex(2, 3)
	c3 := complex(3, 4)
	val6 := omit.Val[complex128]{}
	val6.Set(c1)
	v = valgo.Is(OmitComparable(val6).InSlice([]complex128{c2, c3}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Custom Type
	type MyInt int
	var myInt1 MyInt = 10
	val7 := omit.Val[MyInt]{}
	val7.Set(myInt1)
	v = valgo.Is(OmitComparable(val7).InSlice([]MyInt{5, 15, 20}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[int]{}
	v = valgo.Is(OmitComparable(unsetVal).InSlice([]int{5, 10, 15}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}
