package valgopt

import (
	"testing"

	"github.com/aarondl/opt/omit"
	"github.com/cohesivestack/valgo"
	"github.com/stretchr/testify/assert"
)

func TestValidatorOmitTypedConstructor(t *testing.T) {
	val1 := omit.Val[int]{}
	val1.Set(10)
	v := valgo.Is(OmitTyped(val1).Not().Passing(func(v omit.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 11
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	type Status string
	val2 := omit.Val[Status]{}
	val2.Set(Status("running"))
	v = valgo.Is(OmitTyped(val2).Not().Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitTypedNot(t *testing.T) {
	val := omit.Val[int]{}
	val.Set(10)
	v := valgo.Is(OmitTyped(val).Not().Passing(func(v omit.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 11
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitTypedNilValid(t *testing.T) {
	var v *valgo.Validation

	var nilInterface interface{}
	val1 := omit.Val[interface{}]{}
	val1.Set(nilInterface)
	v = valgo.Is(OmitTyped(val1).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omit.Val[interface{}]{}
	val2.Set(nil)
	v = valgo.Is(OmitTyped(val2).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	var a *int
	val3 := omit.Val[*int]{}
	val3.Set(a)
	v = valgo.Is(OmitTyped(val3).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	type X struct{}
	var x *X
	val4 := omit.Val[*X]{}
	val4.Set(x)
	v = valgo.Is(OmitTyped(val4).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitTypedNilInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[int]{}
	val1.Set(0)
	v = valgo.Is(OmitTyped(val1).Nil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])

	type X struct{}
	x := X{}
	val2 := omit.Val[*X]{}
	val2.Set(&x)
	v = valgo.Is(OmitTyped(val2).Nil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[*X]{}
	v = valgo.Is(OmitTyped(unsetVal).Nil())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitTypedPassingValid(t *testing.T) {
	var v *valgo.Validation

	valTen := omit.Val[int]{}
	valTen.Set(10)
	v = valgo.Is(OmitTyped(valTen).Passing(func(v omit.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 10
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	type Status string
	status := omit.Val[Status]{}
	status.Set(Status("running"))
	v = valgo.Is(OmitTyped(status).Passing(func(v omit.Val[Status]) bool {
		s, ok := v.Get()
		return ok && (s == "running" || s == "paused")
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitTypedPassingInvalid(t *testing.T) {
	var v *valgo.Validation

	valTen := omit.Val[int]{}
	valTen.Set(10)
	v = valgo.Is(OmitTyped(valTen).Passing(func(v omit.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 9
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	type Status string
	status := omit.Val[Status]{}
	status.Set(Status("stopped"))
	v = valgo.Is(OmitTyped(status).Passing(func(v omit.Val[Status]) bool {
		s, ok := v.Get()
		return ok && (s == "running" || s == "paused")
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omit.Val[int]{}
	v = valgo.Is(OmitTyped(unsetVal).Passing(func(v omit.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 10
	}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitTypedEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[string]{}
	val1.Set("running")
	v = valgo.Is(OmitTyped(val1).EqualTo("running"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omit.Val[int]{}
	val2.Set(10)
	v = valgo.Is(OmitTyped(val2).EqualTo(10))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type Status string
	myVal := omit.Val[Status]{}
	myVal.Set(Status("running"))
	v = valgo.Is(OmitTyped(myVal).EqualTo(Status("running")))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitTypedEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[string]{}
	val1.Set("stopped")
	v = valgo.Is(OmitTyped(val1).EqualTo("running"))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	val2 := omit.Val[int]{}
	val2.Set(9)
	v = valgo.Is(OmitTyped(val2).EqualTo(10))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type Status string
	myVal := omit.Val[Status]{}
	myVal.Set(Status("stopped"))
	v = valgo.Is(OmitTyped(myVal).EqualTo(Status("running")))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Test unset value
	unsetVal := omit.Val[string]{}
	v = valgo.Is(OmitTyped(unsetVal).EqualTo("running"))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitTypedSetValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omit.Val[int]{}
	val1.Set(10)
	v = valgo.Is(OmitTyped(val1).Set())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	type Status string
	val2 := omit.Val[Status]{}
	val2.Set(Status("running"))
	v = valgo.Is(OmitTyped(val2).Set())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitTypedSetInvalid(t *testing.T) {
	var v *valgo.Validation

	unsetVal1 := omit.Val[int]{}
	v = valgo.Is(OmitTyped(unsetVal1).Set())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	type Status string
	unsetVal2 := omit.Val[Status]{}
	v = valgo.Is(OmitTyped(unsetVal2).Set())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitTypedOrOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	// Testing Or operation with two valid conditions
	val1 := omit.Val[bool]{}
	val1.Set(true)
	v = valgo.Is(OmitTyped(val1).Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Or().Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	val2 := omit.Val[bool]{}
	val2.Set(true)
	v = valgo.Is(OmitTyped(val2).Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	val3 := omit.Val[bool]{}
	val3.Set(true)
	v = valgo.Is(OmitTyped(val3).Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Or().Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	val4 := omit.Val[bool]{}
	val4.Set(true)
	v = valgo.Is(OmitTyped(val4).Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	val5 := omit.Val[bool]{}
	val5.Set(true)
	v = valgo.Is(OmitTyped(val5).Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	val6 := omit.Val[bool]{}
	val6.Set(true)
	v = valgo.Is(OmitTyped(val6).Not().Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	val7 := omit.Val[bool]{}
	val7.Set(true)
	v = valgo.Is(OmitTyped(val7).Not().Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Or().Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	val8 := omit.Val[bool]{}
	val8.Set(true)
	v = valgo.Is(OmitTyped(val8).Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Or().Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	val9 := omit.Val[bool]{}
	val9.Set(true)
	v = valgo.Is(OmitTyped(val9).Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	val10 := omit.Val[bool]{}
	val10.Set(true)
	v = valgo.Is(OmitTyped(val10).Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	val11 := omit.Val[bool]{}
	val11.Set(true)
	v = valgo.Is(OmitTyped(val11).Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	val12 := omit.Val[bool]{}
	val12.Set(true)
	v = valgo.Is(OmitTyped(val12).Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Or().Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	val13 := omit.Val[bool]{}
	val13.Set(true)
	v = valgo.Is(OmitTyped(val13).Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitTypedOrOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	// Testing Or operation with two valid conditions
	val1 := omit.Val[bool]{}
	val1.Set(true)
	v = valgo.Check(OmitTyped(val1).Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Or().Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	val2 := omit.Val[bool]{}
	val2.Set(true)
	v = valgo.Check(OmitTyped(val2).Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	val3 := omit.Val[bool]{}
	val3.Set(true)
	v = valgo.Check(OmitTyped(val3).Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Or().Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	val4 := omit.Val[bool]{}
	val4.Set(true)
	v = valgo.Check(OmitTyped(val4).Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	val5 := omit.Val[bool]{}
	val5.Set(true)
	v = valgo.Check(OmitTyped(val5).Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	val6 := omit.Val[bool]{}
	val6.Set(true)
	v = valgo.Check(OmitTyped(val6).Not().Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	val7 := omit.Val[bool]{}
	val7.Set(true)
	v = valgo.Check(OmitTyped(val7).Not().Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Or().Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	val8 := omit.Val[bool]{}
	val8.Set(true)
	v = valgo.Check(OmitTyped(val8).Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Or().Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	val9 := omit.Val[bool]{}
	val9.Set(true)
	v = valgo.Check(OmitTyped(val9).Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	val10 := omit.Val[bool]{}
	val10.Set(true)
	v = valgo.Check(OmitTyped(val10).Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	val11 := omit.Val[bool]{}
	val11.Set(true)
	v = valgo.Check(OmitTyped(val11).Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	val12 := omit.Val[bool]{}
	val12.Set(true)
	v = valgo.Check(OmitTyped(val12).Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Or().Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	val13 := omit.Val[bool]{}
	val13.Set(true)
	v = valgo.Check(OmitTyped(val13).Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v omit.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}
