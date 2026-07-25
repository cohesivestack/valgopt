package valgopt

import (
	"testing"

	"github.com/aarondl/opt/null"
	"github.com/cohesivestack/valgo"
	"github.com/stretchr/testify/assert"
)

func TestValidatorNullAnyNot(t *testing.T) {
	val := null.Val[any]{}
	val.Set(10)
	v := valgo.Is(NullAny(val).Not().EqualTo(11))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullAnyEqualToValid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[any]{}
	val1.Set(10)
	v = valgo.Is(NullAny(val1).EqualTo(10))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	type X struct{ Value int }
	x := X{Value: 10}
	y := X{Value: 10}
	val2 := null.Val[any]{}
	val2.Set(x)
	v = valgo.Is(NullAny(val2).EqualTo(y))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	var a *int
	var b *int
	val3 := null.Val[any]{}
	val3.Set(a)
	val4 := null.Val[any]{}
	val4.Set(b)
	v = valgo.Is(NullAny(val3).EqualTo(b))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullAnyEqualToInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[any]{}
	val1.Set(11)
	v = valgo.Is(NullAny(val1).EqualTo(10))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be equal to \"10\"",
		v.Errors()["value_0"].Messages()[0])

	type X struct{ Value int }
	x := X{Value: 10}
	y := X{Value: 11}
	val2 := null.Val[any]{}
	val2.Set(x)
	v = valgo.Is(NullAny(val2).EqualTo(y))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be equal to \"{11}\"",
		v.Errors()["value_0"].Messages()[0])

	val3 := null.Val[any]{}
	val3.Set(10)
	v = valgo.Is(NullAny(val3).EqualTo(nil))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be equal to \"<nil>\"",
		v.Errors()["value_0"].Messages()[0])

	// Both nil but different types
	var a *int
	var b *int64
	val4 := null.Val[any]{}
	val4.Set(a)
	v = valgo.Is(NullAny(val4).EqualTo(b))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be equal to \"<nil>\"",
		v.Errors()["value_0"].Messages()[0])

	// Test null value
	nullVal := null.Val[any]{}
	v = valgo.Is(NullAny(nullVal).EqualTo(10))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullAnyNilValid(t *testing.T) {
	var v *valgo.Validation

	var a *int
	val1 := null.Val[any]{}
	val1.Set(a)
	v = valgo.Is(NullAny(val1).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	type X struct{}
	var x *X
	val2 := null.Val[any]{}
	val2.Set(x)
	v = valgo.Is(NullAny(val2).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())

	// Test null value (empty null.Val)
	nullVal := null.Val[any]{}
	v = valgo.Is(NullAny(nullVal).Nil())
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullAnyNilInvalid(t *testing.T) {
	var v *valgo.Validation

	val1 := null.Val[any]{}
	val1.Set(0)
	v = valgo.Is(NullAny(val1).Nil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])

	type X struct{}
	x := X{}
	val2 := null.Val[any]{}
	val2.Set(&x)
	v = valgo.Is(NullAny(val2).Nil())
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 must be nil",
		v.Errors()["value_0"].Messages()[0])
}

func TestValidatorNullAnyPassingValid(t *testing.T) {
	var v *valgo.Validation

	valTen := null.Val[any]{}
	valTen.Set(10)
	v = valgo.Is(NullAny(valTen).Passing(func(v null.Val[any]) bool {
		val, ok := v.Get()
		return ok && val == 10
	}))
	assert.True(t, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullAnyPassingInvalid(t *testing.T) {
	var v *valgo.Validation

	valTen := null.Val[any]{}
	valTen.Set(10)
	v = valgo.Is(NullAny(valTen).Passing(func(v null.Val[any]) bool {
		val, ok := v.Get()
		return ok && val == 9
	}))
	assert.False(t, v.Valid())
	assert.Equal(t,
		"Value 0 is not valid",
		v.Errors()["value_0"].Messages()[0])

	// Test null value
	nullVal := null.Val[any]{}
	v = valgo.Is(NullAny(nullVal).Passing(func(v null.Val[any]) bool {
		val, ok := v.Get()
		return ok && val == 10
	}))
	assert.False(t, v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullAnyOrOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	val := null.Val[any]{}
	val.Set(true)

	// Testing Or operation with two valid conditions
	v = valgo.Is(NullAny(val).EqualTo(true).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	v = valgo.Is(NullAny(val).EqualTo(false).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	v = valgo.Is(NullAny(val).EqualTo(true).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	v = valgo.Is(NullAny(val).EqualTo(false).Or().EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	v = valgo.Is(NullAny(val).EqualTo(true).EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	v = valgo.Is(NullAny(val).Not().EqualTo(false).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	v = valgo.Is(NullAny(val).Not().EqualTo(true).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	v = valgo.Is(NullAny(val).EqualTo(true).Or().EqualTo(false).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	v = valgo.Is(NullAny(val).EqualTo(false).Or().EqualTo(false).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	v = valgo.Is(NullAny(val).EqualTo(false).Or().EqualTo(true).EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	v = valgo.Is(NullAny(val).EqualTo(false).Or().EqualTo(true).EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	v = valgo.Is(NullAny(val).EqualTo(true).EqualTo(true).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	v = valgo.Is(NullAny(val).EqualTo(true).EqualTo(false).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullAnyOrOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	val := null.Val[any]{}
	val.Set(true)

	// Testing Or operation with two valid conditions
	v = valgo.Check(NullAny(val).EqualTo(true).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, _true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left invalid and right valid conditions
	v = valgo.Check(NullAny(val).EqualTo(false).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with left valid and right invalid conditions
	v = valgo.Check(NullAny(val).EqualTo(true).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing Or operation with two invalid conditions
	v = valgo.Check(NullAny(val).EqualTo(false).Or().EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing And operation (default when no Or() function is used) with left valid and right invalid conditions
	v = valgo.Check(NullAny(val).EqualTo(true).EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing combination of Not and Or operators with left valid and right invalid conditions
	v = valgo.Check(NullAny(val).Not().EqualTo(false).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, !false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing combination of Not and Or operators with left invalid and right valid conditions
	v = valgo.Check(NullAny(val).Not().EqualTo(true).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, !true || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the first condition being valid
	v = valgo.Check(NullAny(val).EqualTo(true).Or().EqualTo(false).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, true || _false || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing multiple Or operations in sequence with the last condition being valid
	v = valgo.Check(NullAny(val).EqualTo(false).Or().EqualTo(false).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, _false || false || true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid Or operation then valid And operation
	v = valgo.Check(NullAny(val).EqualTo(false).Or().EqualTo(true).EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true && true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing valid Or operation then invalid And operation
	v = valgo.Check(NullAny(val).EqualTo(false).Or().EqualTo(true).EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, false || true && false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing valid And operation then invalid Or operation
	v = valgo.Check(NullAny(val).EqualTo(true).EqualTo(true).Or().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, _true && true || false, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing invalid And operation then valid Or operation
	v = valgo.Check(NullAny(val).EqualTo(true).EqualTo(false).Or().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, true && false || true, v.Valid())
	assert.Empty(t, v.Errors())
}

func TestValidatorNullAnyOrElseOperatorWithIs(t *testing.T) {
	var v *valgo.Validation

	var _true = true
	var _false = false

	val := null.Val[any]{}
	val.Set(true)

	// Testing OrElse operation with left valid (short-circuits, right not evaluated)
	v = valgo.Is(NullAny(val).EqualTo(true).OrElse().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with left invalid (right is evaluated and passes)
	v = valgo.Is(NullAny(val).EqualTo(false).OrElse().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with both invalid
	v = valgo.Is(NullAny(val).EqualTo(false).OrElse().EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing OrElse with Nil (left succeeds, short-circuits)
	nullVal := null.Val[any]{}
	v = valgo.Is(NullAny(nullVal).Nil().OrElse().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse with Nil (left fails, right is evaluated)
	val2 := null.Val[any]{}
	val2.Set(true)
	v = valgo.Is(NullAny(val2).Nil().OrElse().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C == A OR (B AND C)
	v = valgo.Is(NullAny(val).EqualTo(true).OrElse().EqualTo(true).EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C evaluated)
	v = valgo.Is(NullAny(val).EqualTo(false).OrElse().EqualTo(true).EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, false || (_true && true), v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C fails)
	v = valgo.Is(NullAny(val).EqualTo(false).OrElse().EqualTo(true).EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, false || (true && false), v.Valid())
	assert.NotEmpty(t, v.Errors())
}

func TestValidatorNullAnyOrElseOperatorWithCheck(t *testing.T) {
	var v *valgo.Validation

	// Check are Non-Short-circuited operations

	var _true = true
	var _false = false

	val := null.Val[any]{}
	val.Set(true)

	// Testing OrElse operation with left valid (short-circuits, right not evaluated)
	v = valgo.Check(NullAny(val).EqualTo(true).OrElse().EqualTo(false))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with left invalid (right is evaluated and passes)
	v = valgo.Check(NullAny(val).EqualTo(false).OrElse().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse operation with both invalid
	v = valgo.Check(NullAny(val).EqualTo(false).OrElse().EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, _false || false, v.Valid())
	assert.NotEmpty(t, v.Errors())

	// Testing OrElse with Nil (left succeeds, short-circuits)
	nullVal := null.Val[any]{}
	v = valgo.Check(NullAny(nullVal).Nil().OrElse().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse with Nil (left fails, right is evaluated)
	val2 := null.Val[any]{}
	val2.Set(true)
	v = valgo.Check(NullAny(val2).Nil().OrElse().EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, false || _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C == A OR (B AND C)
	v = valgo.Check(NullAny(val).EqualTo(true).OrElse().EqualTo(true).EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, _true, v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C evaluated)
	v = valgo.Check(NullAny(val).EqualTo(false).OrElse().EqualTo(true).EqualTo(true))
	assert.True(t, v.Valid())
	assert.Equal(t, false || (_true && true), v.Valid())
	assert.Empty(t, v.Errors())

	// Testing OrElse precedence: A.OrElse().B.C (A fails, B AND C fails)
	v = valgo.Check(NullAny(val).EqualTo(false).OrElse().EqualTo(true).EqualTo(false))
	assert.False(t, v.Valid())
	assert.Equal(t, false || (true && false), v.Valid())
	assert.NotEmpty(t, v.Errors())
}
