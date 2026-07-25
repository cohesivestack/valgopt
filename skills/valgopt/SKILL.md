---
name: valgopt
description: Implement, review, or troubleshoot Go validation for github.com/aarondl/opt null.Val, omit.Val, and omitnull.Val fields using github.com/cohesivestack/valgopt with Valgo. Use when adding validation to Opt-backed request or model fields, choosing a Null/Omit/OmitNull validator, expressing required/null/unset policies, composing Or or OrElse chains, writing custom Passing rules, or migrating ordinary Valgo validators to optional values.
---

# Valgopt

Use Valgopt as the Opt-aware validator layer inside a normal Valgo validation. Preserve the application's distinction between a concrete value, explicit null, and unset.

## Workflow

1. Inspect `go.mod` and the field definitions. Confirm the selected Valgopt, Valgo, and Opt versions instead of assuming the latest API.
2. Classify each field by wrapper state and underlying Go type.
3. Choose the constructor:
   - `null.Val[T]` -> `Null...`
   - `omit.Val[T]` -> `Omit...`
   - `omitnull.Val[T]` -> `OmitNull...`
4. Decide which wrapper states are valid before adding value rules.
5. Compose the validator into `valgo.Is(...)`, `valgo.New().Is(...)`, or the project's existing Valgo flow.
6. Run `gofmt` on edited Go files and run the narrowest relevant tests, followed by `go test ./...` when practical.

Read [references/interfaces.md](references/interfaces.md) when selecting constructors or methods, checking state semantics, or reviewing generated code against the current library surface.

## Express state policy explicitly

Ordinary value rules pass only when the wrapper contains a concrete value. Use `OrElse()` to accept an optional state and otherwise validate all remaining value rules.

```go
// null is allowed; a concrete string must be non-empty.
valgopt.NullString(value, "name").
	Nil().
	OrElse().
	MinLength(1)

// unset is allowed; a set integer must be non-negative.
valgopt.OmitInt(value, "count").
	Not().Set().
	OrElse().
	GreaterOrEqualTo(0)

// null or unset is allowed; a concrete integer must be in range.
valgopt.OmitNullInt(value, "level").
	NilOrUnset().
	OrElse().
	Between(1, 10)
```

Apply these constraints:

- Treat `OmitNull...Set()` as “not unset.” Explicit null is set.
- Express unset with `Not().Set()`; do not invent an `Unset()` method.
- Use `Nil().OrElse().<rules>` for an `omitnull.Val[T]` that must be present but may be null. Unset fails both branches.
- Use a direct value rule when null or unset must fail.
- Prefer `NilOrUnset()` over separate null and unset fragments.
- Prefer combined helpers such as `ZeroOrNilOrUnset`, `EmptyOrNilOrUnset`, or `BlankOrNilOrUnset` when they exactly match the requested policy.

## Choose the narrowest validator

- Use `String`, `Boolean`, `Int`, `Uint`, `Float`, or `Time` to expose type-specific rules.
- Use `Number` for a generic numeric type covered by `valgopt.TypeNumber`.
- Use `Comparable` when equality and membership are sufficient.
- Use `Typed` for arbitrary `T`; use `Any` specifically for `Val[any]`.
- Preserve named underlying Go types. The constructors use `~` constraints where appropriate.

Pass `name` and optionally `title` after the wrapped value:

```go
valgopt.OmitString(value)
valgopt.OmitString(value, "display_name")
valgopt.OmitString(value, "display_name", "Display name")
```

## Compose with Valgo

Keep session ownership, localization, and error handling in Valgo:

```go
validation := valgo.New().
	Is(valgopt.NullInt(input.Age, "age").Between(1, 149)).
	Is(
		valgopt.OmitString(input.DisplayName, "display_name").
			Not().Set().
			OrElse().
			LengthBetween(3, 80),
	)
```

Use `Or()` for a normal OR group. Use `OrElse()` when success on the left must accept the field and skip the remaining chain.

## Write custom rules carefully

Use `Passing` only when the built-in surface cannot express the rule. Its callback receives the original Opt wrapper, not just `T`.

```go
valgopt.OmitNullString(code, "code").
	Passing(func(value omitnull.Val[string]) bool {
		code, ok := value.Get()
		return ok && strings.HasPrefix(code, "AB-")
	})
```

Make the predicate handle every relevant wrapper state. Prefer built-in methods to retain Valgo's standard error keys and localized templates.

## Review checklist

- Match the constructor prefix to the exact Opt wrapper.
- Match the suffix to the underlying Go type.
- Confirm whether null and unset are accepted independently.
- Check `Or`/`OrElse` precedence across the complete chain.
- Distinguish byte length from rune length for strings.
- Avoid deprecated `OfByteLength*` and `OfLength*` names in new code.
- Preserve field names and titles used in validation errors.
- Verify `Passing` uses the matching wrapper type.
- Compile and test the resulting chain.
