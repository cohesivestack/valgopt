package valgopt

import (
	"testing"

	"github.com/aarondl/opt/omitnull"
	"github.com/cohesivestack/valgo"
	"github.com/stretchr/testify/assert"
)

func TestValidatorOmitNullTypedConstructor(t *testing.T) {
	val1 := omitnull.Val[int]{}
	val1.Set(10)
	v := valgo.Is(OmitNullTyped(val1).Not().Passing(func(v omitnull.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 11
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	type Status string
	val2 := omitnull.Val[Status]{}
	val2.Set(Status("running"))
	v = valgo.Is(OmitNullTyped(val2).Not().Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullTypedNot(t *testing.T) {
	val := omitnull.Val[int]{}
	val.Set(10)
	v := valgo.Is(OmitNullTyped(val).Not().Passing(func(v omitnull.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 11
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullTypedNilValid(t *testing.T) {
	var v *valgo.Validation

	var nilInterface interface{}
	val1 := omitnull.Val[interface{}]{}
	val1.Set(nilInterface)
	v = valgo.Is(OmitNullTyped(val1).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omitnull.Val[interface{}]{}
	val2.Set(nil)
	v = valgo.Is(OmitNullTyped(val2).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	var a *int
	val3 := omitnull.Val[*int]{}
	val3.Set(a)
	v = valgo.Is(OmitNullTyped(val3).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	type X struct{}
	var x *X
	val4 := omitnull.Val[*X]{}
	val4.Set(x)
	v = valgo.Is(OmitNullTyped(val4).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test null value (using Null())
	nullVal := omitnull.Val[*X]{}
	nullVal.Null()
	v = valgo.Is(OmitNullTyped(nullVal).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullTypedNilInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[int]{}
	val1.Set(0)
	v = valgo.Is(OmitNullTyped(val1).Nil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])

	type X struct{}
	x := X{}
	val2 := omitnull.Val[*X]{}
	val2.Set(&x)
	v = valgo.Is(OmitNullTyped(val2).Nil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])

	// Test unset value
	unsetVal := omitnull.Val[*X]{}
	v = valgo.Is(OmitNullTyped(unsetVal).Nil())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNullTypedNilOrUnsetValid(t *testing.T) {
	var v *valgo.Validation

	nullVal := omitnull.Val[int]{}
	nullVal.Null()
	v = valgo.Is(OmitNullTyped(nullVal).NilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	unsetVal := omitnull.Val[int]{}
	v = valgo.Is(OmitNullTyped(unsetVal).NilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type Status string
	nullStatus := omitnull.Val[Status]{}
	nullStatus.Null()
	v = valgo.Is(OmitNullTyped(nullStatus).NilOrUnset())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullTypedNilOrUnsetInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[int]{}
	val1.Set(0)
	v = valgo.Is(OmitNullTyped(val1).NilOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])

	type X struct{}
	x := X{}
	val2 := omitnull.Val[*X]{}
	val2.Set(&x)
	v = valgo.Is(OmitNullTyped(val2).NilOrUnset())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorOmitNullTypedPassingValid(t *testing.T) {
	var v *valgo.Validation

	valTen := omitnull.Val[int]{}
	valTen.Set(10)
	v = valgo.Is(OmitNullTyped(valTen).Passing(func(v omitnull.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 10
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	type Status string
	status := omitnull.Val[Status]{}
	status.Set(Status("running"))
	v = valgo.Is(OmitNullTyped(status).Passing(func(v omitnull.Val[Status]) bool {
		s, ok := v.Get()
		return ok && (s == "running" || s == "paused")
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullTypedPassingInvalid(t *testing.T) {
	var v *valgo.Validation

	valTen := omitnull.Val[int]{}
	valTen.Set(10)
	v = valgo.Is(OmitNullTyped(valTen).Passing(func(v omitnull.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 9
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	type Status string
	status := omitnull.Val[Status]{}
	status.Set(Status("stopped"))
	v = valgo.Is(OmitNullTyped(status).Passing(func(v omitnull.Val[Status]) bool {
		s, ok := v.Get()
		return ok && (s == "running" || s == "paused")
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Test null value
	nullVal := omitnull.Val[int]{}
	nullVal.Null()
	v = valgo.Is(OmitNullTyped(nullVal).Passing(func(v omitnull.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 10
	}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Test unset value
	unsetVal := omitnull.Val[int]{}
	v = valgo.Is(OmitNullTyped(unsetVal).Passing(func(v omitnull.Val[int]) bool {
		val, ok := v.Get()
		return ok && val == 10
	}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNullTypedEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[string]{}
	val1.Set("running")
	v = valgo.Is(OmitNullTyped(val1).EqualTo("running"))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	val2 := omitnull.Val[int]{}
	val2.Set(10)
	v = valgo.Is(OmitNullTyped(val2).EqualTo(10))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Custom Type
	type Status string
	myVal := omitnull.Val[Status]{}
	myVal.Set(Status("running"))
	v = valgo.Is(OmitNullTyped(myVal).EqualTo(Status("running")))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullTypedEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[string]{}
	val1.Set("stopped")
	v = valgo.Is(OmitNullTyped(val1).EqualTo("running"))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	val2 := omitnull.Val[int]{}
	val2.Set(9)
	v = valgo.Is(OmitNullTyped(val2).EqualTo(10))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Custom Type
	type Status string
	myVal := omitnull.Val[Status]{}
	myVal.Set(Status("stopped"))
	v = valgo.Is(OmitNullTyped(myVal).EqualTo(Status("running")))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Test null value
	nullVal := omitnull.Val[string]{}
	nullVal.Null()
	v = valgo.Is(OmitNullTyped(nullVal).EqualTo("running"))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Test unset value
	unsetVal := omitnull.Val[string]{}
	v = valgo.Is(OmitNullTyped(unsetVal).EqualTo("running"))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNullTypedSetValid(t *testing.T) {
	var v *valgo.Validation

	val1 := omitnull.Val[int]{}
	val1.Set(10)
	v = valgo.Is(OmitNullTyped(val1).Set())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	type Status string
	val2 := omitnull.Val[Status]{}
	val2.Set(Status("running"))
	v = valgo.Is(OmitNullTyped(val2).Set())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test null value (set to null)
	nullVal := omitnull.Val[int]{}
	nullVal.Null()
	v = valgo.Is(OmitNullTyped(nullVal).Set())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullTypedSetInvalid(t *testing.T) {
	var v *valgo.Validation

	unsetVal1 := omitnull.Val[int]{}
	v = valgo.Is(OmitNullTyped(unsetVal1).Set())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())

	type Status string
	unsetVal2 := omitnull.Val[Status]{}
	v = valgo.Is(OmitNullTyped(unsetVal2).Set())
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorOmitNullTypedOrOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	// Testing Or operation with two valid conditions
	val1 := omitnull.Val[bool]{}
	val1.Set(true)
	v = valgo.Is(OmitNullTyped(val1).Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Or().Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	val2 := omitnull.Val[bool]{}
	val2.Set(true)
	v = valgo.Is(OmitNullTyped(val2).Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	val3 := omitnull.Val[bool]{}
	val3.Set(true)
	v = valgo.Is(OmitNullTyped(val3).Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Or().Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	val4 := omitnull.Val[bool]{}
	val4.Set(true)
	v = valgo.Is(OmitNullTyped(val4).Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	val5 := omitnull.Val[bool]{}
	val5.Set(true)
	v = valgo.Is(OmitNullTyped(val5).Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	val6 := omitnull.Val[bool]{}
	val6.Set(true)
	v = valgo.Is(OmitNullTyped(val6).Not().Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	val7 := omitnull.Val[bool]{}
	val7.Set(true)
	v = valgo.Is(OmitNullTyped(val7).Not().Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Or().Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	val8 := omitnull.Val[bool]{}
	val8.Set(true)
	v = valgo.Is(OmitNullTyped(val8).Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Or().Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	val9 := omitnull.Val[bool]{}
	val9.Set(true)
	v = valgo.Is(OmitNullTyped(val9).Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	val10 := omitnull.Val[bool]{}
	val10.Set(true)
	v = valgo.Is(OmitNullTyped(val10).Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	val11 := omitnull.Val[bool]{}
	val11.Set(true)
	v = valgo.Is(OmitNullTyped(val11).Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	val12 := omitnull.Val[bool]{}
	val12.Set(true)
	v = valgo.Is(OmitNullTyped(val12).Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Or().Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	val13 := omitnull.Val[bool]{}
	val13.Set(true)
	v = valgo.Is(OmitNullTyped(val13).Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorOmitNullTypedOrOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	// Testing Or operation with two valid conditions
	val1 := omitnull.Val[bool]{}
	val1.Set(true)
	v = valgo.Check(OmitNullTyped(val1).Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Or().Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	val2 := omitnull.Val[bool]{}
	val2.Set(true)
	v = valgo.Check(OmitNullTyped(val2).Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	val3 := omitnull.Val[bool]{}
	val3.Set(true)
	v = valgo.Check(OmitNullTyped(val3).Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Or().Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	val4 := omitnull.Val[bool]{}
	val4.Set(true)
	v = valgo.Check(OmitNullTyped(val4).Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	val5 := omitnull.Val[bool]{}
	val5.Set(true)
	v = valgo.Check(OmitNullTyped(val5).Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	val6 := omitnull.Val[bool]{}
	val6.Set(true)
	v = valgo.Check(OmitNullTyped(val6).Not().Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	val7 := omitnull.Val[bool]{}
	val7.Set(true)
	v = valgo.Check(OmitNullTyped(val7).Not().Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Or().Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	val8 := omitnull.Val[bool]{}
	val8.Set(true)
	v = valgo.Check(OmitNullTyped(val8).Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Or().Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	val9 := omitnull.Val[bool]{}
	val9.Set(true)
	v = valgo.Check(OmitNullTyped(val9).Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	val10 := omitnull.Val[bool]{}
	val10.Set(true)
	v = valgo.Check(OmitNullTyped(val10).Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	val11 := omitnull.Val[bool]{}
	val11.Set(true)
	v = valgo.Check(OmitNullTyped(val11).Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	val12 := omitnull.Val[bool]{}
	val12.Set(true)
	v = valgo.Check(OmitNullTyped(val12).Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Or().Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	val13 := omitnull.Val[bool]{}
	val13.Set(true)
	v = valgo.Check(OmitNullTyped(val13).Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }).Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == false }).Or().Passing(func(v omitnull.Val[bool]) bool { val, ok := v.Get(); return ok && val == true }))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}
