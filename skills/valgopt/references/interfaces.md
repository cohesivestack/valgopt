# Valgopt interface reference

This reference describes the exported constructor and validator surface in this repository. For another selected module version, verify exact signatures with:

```bash
go doc github.com/cohesivestack/valgopt
```

## Constructor contract

All constructors accept the wrapped value followed by zero, one, or two strings:

```go
Constructor(value)
Constructor(value, name)
Constructor(value, name, title)
```

With no name, Valgo generates `value_N`. With a name but no title, Valgo humanizes the name.

Choose one prefix:

| Wrapper | Prefix |
| --- | --- |
| `null.Val[T]` | `Null` |
| `omit.Val[T]` | `Omit` |
| `omitnull.Val[T]` | `OmitNull` |

Append one of these suffixes:

| Interface | Constructors for each prefix |
| --- | --- |
| Any | `Any` |
| Arbitrary typed value | `Typed` |
| Comparable | `Comparable` |
| Boolean | `Boolean` |
| String | `String` |
| Generic number | `Number` |
| Signed integer | `Int`, `Int8`, `Int16`, `Int32`, `Int64` |
| Unsigned integer | `Uint`, `Uint8`, `Uint16`, `Uint32`, `Uint64`, `Byte` |
| Floating point | `Float32`, `Float64` |
| Time | `Time` |

Examples include `NullString`, `OmitUint16`, and `OmitNullTime`.

`Int` accepts types with underlying `int`, `int8`, `int16`, `int32`, or `int64`. The width-specific constructors restrict the underlying type to that width. `Uint` accepts underlying `uint`; use the width-specific constructor for other unsigned widths. `Number` accepts `TypeNumber`.

## Methods common to validator families

Every validator exposes:

- `Context() *valgo.ValidatorContext`
- `Not()`
- `Or()`
- `OrElse()`
- `EqualTo(...)`
- `Passing(...)`

`Passing` receives the original `null.Val[T]`, `omit.Val[T]`, or `omitnull.Val[T]`.

Most scalar and comparable validators also expose `InSlice`. `Typed` and `Any` omit it because arbitrary values need not be comparable.

## Value methods by interface

The table omits the common methods above.

| Interface | Additional value methods |
| --- | --- |
| Any / Typed | `Nil` |
| Comparable | `InSlice` |
| Boolean | `True`, `False`, `InSlice` |
| String | `GreaterThan`, `GreaterOrEqualTo`, `LessThan`, `LessOrEqualTo`, `Between`, `Empty`, `Blank`, `InSlice`, `MatchingTo`, `MaxBytes`, `MinBytes`, `ByteLength`, `ByteLengthBetween`, `MaxLength`, `MinLength`, `Length`, `LengthBetween` |
| Number | `GreaterThan`, `GreaterOrEqualTo`, `LessThan`, `LessOrEqualTo`, `Between`, `Zero`, `InSlice` |
| Int | Number methods plus `Positive`, `Negative` |
| Uint | Number methods plus `Positive` |
| Float | Number methods plus `Positive`, `Negative`, `NaN`, `Infinite`, `Finite` |
| Time | `After`, `AfterOrEqualTo`, `Before`, `BeforeOrEqualTo`, `Between`, `Zero`, `InSlice` |

The string aliases `OfByteLength`, `OfByteLengthBetween`, `OfLength`, and `OfLengthBetween` remain available for compatibility but are deprecated. Use `ByteLength`, `ByteLengthBetween`, `Length`, and `LengthBetween`.

## Wrapper-state methods

### `Null...`

Every `Null...` validator exposes `Nil`.

Additional combined rules:

| Interface | Combined rules |
| --- | --- |
| Boolean | `FalseOrNil` |
| String | `EmptyOrNil`, `BlankOrNil` |
| Number / Int / Uint / Float / Time | `ZeroOrNil` |

For `NullAny` and `NullTyped`, `Nil` passes for a null wrapper or a contained nil-capable value whose value is nil.

### `Omit...`

Every `Omit...` validator exposes `Set`.

Additional rules:

| Interface | Rules |
| --- | --- |
| Any / Typed | `Nil` for a set, contained nil value |
| String | `EmptyOrUnset`, `BlankOrUnset` |
| Number / Int / Uint / Float | `ZeroOrUnset` |

Time and Boolean do not provide a combined `...OrUnset` helper. Use `Not().Set().OrElse().<value rule>`.

### `OmitNull...`

Every `OmitNull...` validator exposes `Set`, `Nil`, and `NilOrUnset`.

Additional combined rules:

| Interface | Rules |
| --- | --- |
| Boolean | `FalseOrNil` |
| String | `EmptyOrNil`, `BlankOrNil`, `EmptyOrNilOrUnset`, `BlankOrNilOrUnset` |
| Number / Int / Uint / Float | `ZeroOrNil`, `ZeroOrNilOrUnset` |
| Time | `ZeroOrNil` |

For `OmitNullAny` and `OmitNullTyped`, `Nil` passes for an explicitly null wrapper or a contained nil-capable value whose value is nil. It does not pass for unset. `NilOrUnset` accepts explicit null or unset.

`Set` means the wrapper is not unset. It accepts both a concrete value and explicit null.

## State-policy recipes

| Intended policy | Validator shape |
| --- | --- |
| `null.Val[T]`: require concrete value | direct value rules |
| `null.Val[T]`: allow null | `Nil().OrElse().<value rules>` |
| `omit.Val[T]`: require set value | direct value rules |
| `omit.Val[T]`: allow unset | `Not().Set().OrElse().<value rules>` |
| `omitnull.Val[T]`: require concrete value | direct value rules |
| `omitnull.Val[T]`: require presence, allow null | `Nil().OrElse().<value rules>` |
| `omitnull.Val[T]`: allow null or unset | `NilOrUnset().OrElse().<value rules>` |

There is no `Unset()` method. Use `Not().Set()`.

## String length

Byte-oriented methods count bytes:

- `MinBytes`
- `MaxBytes`
- `ByteLength`
- `ByteLengthBetween`

Character-oriented methods count runes:

- `MinLength`
- `MaxLength`
- `Length`
- `LengthBetween`

For example, `"虎視眈々"` is 12 bytes and 4 runes.
