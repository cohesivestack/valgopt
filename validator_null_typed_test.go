package valgopt

import (
	"testing"

	"github.com/aarondl/opt/null"
	"github.com/cohesivestack/valgo"
	"github.com/stretchr/testify/assert"
)

func TestValidatorNullTypedConstructor(t *testing.T) {
	val1 := null.Val[int]{}
	val1.Set(10)
	v := valgo.Is(NullTyped(val1).Not().Passing(func(v null.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 11
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	type Status string
	val2 := null.Val[Status]{}
	val2.Set(Status("running"))
	v = valgo.Is(NullTyped(val2).Not().Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullTypedNot(t *testing.T) {
	val := null.Val[int]{}
	val.Set(10)
	v := valgo.Is(NullTyped(val).Not().Passing(func(v null.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 11
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullTypedNilValid(t *testing.T) {
	var v *valgo.Validation

	var nilInterface interface{}
	val1 := null.Val[interface{}]{}
	val1.Set(nilInterface)
	v = valgo.Is(NullTyped(val1).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := null.Val[interface{}]{}
	val2.Set(nil)
	v = valgo.Is(NullTyped(val2).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	var a *int
	val3 := null.Val[*int]{}
	val3.Set(a)
	v = valgo.Is(NullTyped(val3).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	type X struct{}
	var x *X
	val4 := null.Val[*X]{}
	val4.Set(x)
	v = valgo.Is(NullTyped(val4).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test null value (empty null.Val)
	nullVal := null.Val[*X]{}
	v = valgo.Is(NullTyped(nullVal).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullTypedNilInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[int]{}
	val1.Set(0)
	v = valgo.Is(NullTyped(val1).Nil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])

	type X struct{}
	x := X{}
	val2 := null.Val[*X]{}
	val2.Set(&x)
	v = valgo.Is(NullTyped(val2).Nil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullTypedPassingValid(t *testing.T) {
	var v *valgo.Validation

	valTen := null.Val[int]{}
	valTen.Set(10)
	v = valgo.Is(NullTyped(valTen).Passing(func(v null.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 10
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	type Status string
	status := null.Val[Status]{}
	status.Set(Status("running"))
	v = valgo.Is(NullTyped(status).Passing(func(v null.Val[Status]) bool {
		s, ok := v.Get()
		return ok && (s == "running" || s == "paused")
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullTypedPassingInvalid(t *testing.T) {
	var v *valgo.Validation

	valTen := null.Val[int]{}
	valTen.Set(10)
	v = valgo.Is(NullTyped(valTen).Passing(func(v null.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 9
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	type Status string
	status := null.Val[Status]{}
	status.Set(Status("stopped"))
	v = valgo.Is(NullTyped(status).Passing(func(v null.Val[Status]) bool {
		s, ok := v.Get()
		return ok && (s == "running" || s == "paused")
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Test null value
	nullVal := null.Val[int]{}
	v = valgo.Is(NullTyped(nullVal).Passing(func(v null.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 10
	}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullTypedEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[string]{}
	val1.Set("running")
	v = valgo.Is(NullTyped(val1).EqualTo("running"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := null.Val[int]{}
	val2.Set(10)
	v = valgo.Is(NullTyped(val2).EqualTo(10))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type Status string
	myVal := null.Val[Status]{}
	myVal.Set(Status("running"))
	v = valgo.Is(NullTyped(myVal).EqualTo(Status("running")))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullTypedEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[string]{}
	val1.Set("stopped")
	v = valgo.Is(NullTyped(val1).EqualTo("running"))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	val2 := null.Val[int]{}
	val2.Set(9)
	v = valgo.Is(NullTyped(val2).EqualTo(10))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type Status string
	myVal := null.Val[Status]{}
	myVal.Set(Status("stopped"))
	v = valgo.Is(NullTyped(myVal).EqualTo(Status("running")))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Test null value
	nullVal := null.Val[string]{}
	v = valgo.Is(NullTyped(nullVal).EqualTo("running"))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullTypedOrOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	// Testing Or operation with two valid conditions
	val1 := null.Val[bool]{}
	val1.Set(true)
	v = valgo.Is(NullTyped(val1).Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Or().Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	val2 := null.Val[bool]{}
	val2.Set(true)
	v = valgo.Is(NullTyped(val2).Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	val3 := null.Val[bool]{}
	val3.Set(true)
	v = valgo.Is(NullTyped(val3).Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Or().Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	val4 := null.Val[bool]{}
	val4.Set(true)
	v = valgo.Is(NullTyped(val4).Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	val5 := null.Val[bool]{}
	val5.Set(true)
	v = valgo.Is(NullTyped(val5).Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	val6 := null.Val[bool]{}
	val6.Set(true)
	v = valgo.Is(NullTyped(val6).Not().Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	val7 := null.Val[bool]{}
	val7.Set(true)
	v = valgo.Is(NullTyped(val7).Not().Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Or().Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	val8 := null.Val[bool]{}
	val8.Set(true)
	v = valgo.Is(NullTyped(val8).Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Or().Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	val9 := null.Val[bool]{}
	val9.Set(true)
	v = valgo.Is(NullTyped(val9).Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	val10 := null.Val[bool]{}
	val10.Set(true)
	v = valgo.Is(NullTyped(val10).Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	val11 := null.Val[bool]{}
	val11.Set(true)
	v = valgo.Is(NullTyped(val11).Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	val12 := null.Val[bool]{}
	val12.Set(true)
	v = valgo.Is(NullTyped(val12).Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Or().Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	val13 := null.Val[bool]{}
	val13.Set(true)
	v = valgo.Is(NullTyped(val13).Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullTypedOrOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	// Testing Or operation with two valid conditions
	val1 := null.Val[bool]{}
	val1.Set(true)
	v = valgo.Check(NullTyped(val1).Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Or().Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	val2 := null.Val[bool]{}
	val2.Set(true)
	v = valgo.Check(NullTyped(val2).Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	val3 := null.Val[bool]{}
	val3.Set(true)
	v = valgo.Check(NullTyped(val3).Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Or().Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	val4 := null.Val[bool]{}
	val4.Set(true)
	v = valgo.Check(NullTyped(val4).Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	val5 := null.Val[bool]{}
	val5.Set(true)
	v = valgo.Check(NullTyped(val5).Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	val6 := null.Val[bool]{}
	val6.Set(true)
	v = valgo.Check(NullTyped(val6).Not().Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	val7 := null.Val[bool]{}
	val7.Set(true)
	v = valgo.Check(NullTyped(val7).Not().Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Or().Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	val8 := null.Val[bool]{}
	val8.Set(true)
	v = valgo.Check(NullTyped(val8).Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Or().Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	val9 := null.Val[bool]{}
	val9.Set(true)
	v = valgo.Check(NullTyped(val9).Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	val10 := null.Val[bool]{}
	val10.Set(true)
	v = valgo.Check(NullTyped(val10).Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	val11 := null.Val[bool]{}
	val11.Set(true)
	v = valgo.Check(NullTyped(val11).Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	val12 := null.Val[bool]{}
	val12.Set(true)
	v = valgo.Check(NullTyped(val12).Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Or().Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	val13 := null.Val[bool]{}
	val13.Set(true)
	v = valgo.Check(NullTyped(val13).Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v null.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullTypedOrElseOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	val := null.Val[string]{}
	val.Set("test")

	// Testing OrElse operation with left valid (short-circuits, right not evaluated)
	v = valgo.Is(NullTyped(val).EqualTo("test").OrElse().EqualTo("other"))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with left invalid (right is evaluated and passes)
	v = valgo.Is(NullTyped(val).EqualTo("other").OrElse().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with both invalid
	v = valgo.Is(NullTyped(val).EqualTo("other").OrElse().EqualTo("other"))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing OrElse with Nil (left succeeds, short-circuits)
	nullVal := null.Val[string]{}
	v = valgo.Is(NullTyped(nullVal).Nil().OrElse().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse with Nil (left fails, right is evaluated)
	val2 := null.Val[string]{}
	val2.Set("test")
	v = valgo.Is(NullTyped(val2).Nil().OrElse().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C == A OR (B AND C)
	v = valgo.Is(NullTyped(val).EqualTo("test").OrElse().EqualTo("test").EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C evaluated)
	v = valgo.Is(NullTyped(val).EqualTo("other").OrElse().EqualTo("test").EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, false || (_true && true), v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C fails)
	v = valgo.Is(NullTyped(val).EqualTo("other").OrElse().EqualTo("test").EqualTo("other"))
	assert.False(t, v.Valid())
	assert.Equal(t, false || (true && false), v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullTypedOrElseOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	val := null.Val[string]{}
	val.Set("test")

	// Testing OrElse operation with left valid (short-circuits, right not evaluated)
	v = valgo.Check(NullTyped(val).EqualTo("test").OrElse().EqualTo("other"))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with left invalid (right is evaluated and passes)
	v = valgo.Check(NullTyped(val).EqualTo("other").OrElse().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with both invalid
	v = valgo.Check(NullTyped(val).EqualTo("other").OrElse().EqualTo("other"))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing OrElse with Nil (left succeeds, short-circuits)
	nullVal := null.Val[string]{}
	v = valgo.Check(NullTyped(nullVal).Nil().OrElse().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse with Nil (left fails, right is evaluated)
	val2 := null.Val[string]{}
	val2.Set("test")
	v = valgo.Check(NullTyped(val2).Nil().OrElse().EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C == A OR (B AND C)
	v = valgo.Check(NullTyped(val).EqualTo("test").OrElse().EqualTo("test").EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C evaluated)
	v = valgo.Check(NullTyped(val).EqualTo("other").OrElse().EqualTo("test").EqualTo("test"))
	assert.True(t, v.Valid())
	assert.Equal(t, false || (_true && true), v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C fails)
	v = valgo.Check(NullTyped(val).EqualTo("other").OrElse().EqualTo("test").EqualTo("other"))
	assert.False(t, v.Valid())
	assert.Equal(t, false || (true && false), v.Valid())
	assert.NotEmpty(t, v.Errors())
}
