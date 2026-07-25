package valgopt

import (
	"regexp"

	"github.com/aarondl/opt/omitnull"
	"github.com/cohesivestack/valgo"
)

// The [ValidatorOmitNullString] provides functions for setting validation rules for
// optional and nullable string value types from the Opt library (omitnull.Val[T]), or a custom type
// based on a string. These validators properly handle the optional and nullable
// nature of omitnull.Val[T] types, only validating when a value is set and not null.
type ValidatorOmitNullString[T ~string] struct {
	context *valgo.ValidatorContext
}

// Receives an optional and nullable string value (omitnull.Val[T]) to validate.
//
// The value can also be a custom string type such as type Status string, wrapped in omitnull.Val.
// The validator will only perform validation checks when the value is set and not null.
//
// Optionally, the function can receive a name and title, in that order,
// to be displayed in the error messages. A `value_%N" pattern is used as a name in
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name `phone_number` will be
// humanized as `Phone Number`
func OmitNullString[T ~string](value omitnull.Val[T], nameAndTitle ...string) *ValidatorOmitNullString[T] {
	return &ValidatorOmitNullString[T]{context: valgo.NewContext(value, nameAndTitle...)}
}

// Return the context of the validator. The context is useful to create a custom
// validator by extending this validator.
func (validator *ValidatorOmitNullString[T]) Context() *valgo.ValidatorContext {
	return validator.context
}

// Invert the logical value associated with the next validator function.
// For example:
//
//	// It will return false because Not() inverts the boolean value associated with the Empty() function
//	status := omitnull.Val[string]{}
//	status.Set("")
//	Is(v.OmitNullString(status).Not().Empty()).Valid()
func (validator *ValidatorOmitNullString[T]) Not() *ValidatorOmitNullString[T] {
	validator.context.Not()

	return validator
}

// Or introduces a logical OR boundary in the current validator chain.
//
// Or groups adjacent validation fragments into a single OR-group that is
// evaluated left-to-right until one fragment succeeds. The OR-group succeeds
// if any fragment succeeds; it fails only if all fragments fail.
//
// Precedence: the OR-group is evaluated as a unit before the implicit AND
// that continues the chain. For example:
//
//	A.Or().B.C   == (A OR B) AND C
//
// Error reporting: if the OR-group fails, the error message for that group is
// a single message composed by joining the failing fragments' messages using
// the localized OR list format.
//
// Example:
//
//	// Passes because val equals "test" (second EqualTo() check).
//	val := omitnull.Val[string]{}
//	val.Set("test")
//	isValid := v.Is(v.OmitNullString(val).EqualTo("other").Or().EqualTo("test")).Valid()
func (validator *ValidatorOmitNullString[T]) Or() *ValidatorOmitNullString[T] {
	validator.context.Or()

	return validator
}

// OrElse introduces a logical OR boundary with a cut (short-circuit) in the
// validator chain.
//
// OrElse behaves like Or for building an OR-group, but with an additional rule:
// if the left side (a single fragment, or the entire OR-group accumulated to
// the left of OrElse) succeeds, validation stops and no fragments to the right
// of OrElse are evaluated.
//
// This is primarily used to express "accept X, otherwise validate the rest"
// without repeating X across multiple OR fragments.
//
// Precedence: OrElse still participates in OR-grouping precedence. For example:
//
//	A.OrElse().B.C  == A OR (B AND C)   (with a cut if A succeeds)
//
// Error reporting: if the OR-group fails, its message is composed the same way
// as Or (localized OR list join).
//
// Example:
//
//	// If val is null, the chain succeeds and EqualTo() is not evaluated.
//	// Otherwise, val must equal "test".
//	val := omitnull.Val[string]{}
//	isValid := v.Is(v.OmitNullString(val).Nil().OrElse().EqualTo("test")).Valid()
func (validator *ValidatorOmitNullString[T]) OrElse() *ValidatorOmitNullString[T] {
	validator.context.OrElse()

	return validator
}

// Validate if an optional and nullable string value is equal to another. This function
// internally uses the golang `==` operator. The validation only passes if the
// value is set and not null and equal to the provided value.
// For example:
//
//	status := omitnull.Val[string]{}
//	status.Set("running")
//	Is(v.OmitNullString(status).EqualTo("running"))
func (validator *ValidatorOmitNullString[T]) EqualTo(value T, template ...string) *ValidatorOmitNullString[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isValue := validator.context.Value().(omitnull.Val[T]).Get()
			return isValue && _value == value
		},
		valgo.ErrorKeyEqualTo, value, template...)

	return validator
}

// Validate if an optional and nullable string value is greater than another. This function
// internally uses the golang `>` operator. The validation only passes if the
// value is set and not null and greater than the provided value.
// For example:
//
//	section := omitnull.Val[string]{}
//	section.Set("bb")
//	Is(v.OmitNullString(section).GreaterThan("ba"))
func (validator *ValidatorOmitNullString[T]) GreaterThan(value T, template ...string) *ValidatorOmitNullString[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isValue := validator.context.Value().(omitnull.Val[T]).Get()
			return isValue && _value > value
		},
		valgo.ErrorKeyGreaterThan, value, template...)

	return validator
}

// Validate if an optional and nullable string value is greater than or equal to another.
// This function internally uses the golang `>=` operator. The validation only
// passes if the value is set and not null and greater than or equal to the provided value.
// For example:
//
//	section := omitnull.Val[string]{}
//	section.Set("bc")
//	Is(v.OmitNullString(section).GreaterOrEqualTo("bc"))
func (validator *ValidatorOmitNullString[T]) GreaterOrEqualTo(value T, template ...string) *ValidatorOmitNullString[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isValue := validator.context.Value().(omitnull.Val[T]).Get()
			return isValue && _value >= value
		},
		valgo.ErrorKeyGreaterOrEqualTo, value, template...)

	return validator
}

// Validate if an optional and nullable string value is less than another. This function
// internally uses the golang `<` operator. The validation only passes if the
// value is set and not null and less than the provided value.
// For example:
//
//	section := omitnull.Val[string]{}
//	section.Set("bb")
//	Is(v.OmitNullString(section).LessThan("bc"))
func (validator *ValidatorOmitNullString[T]) LessThan(value T, template ...string) *ValidatorOmitNullString[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isValue := validator.context.Value().(omitnull.Val[T]).Get()
			return isValue && _value < value
		},
		valgo.ErrorKeyLessThan, value, template...)

	return validator
}

// Validate if an optional and nullable string value is less than or equal to another.
// This function internally uses the golang `<=` operator. The validation only
// passes if the value is set and not null and less than or equal to the provided value.
// For example:
//
//	section := omitnull.Val[string]{}
//	section.Set("bc")
//	Is(v.OmitNullString(section).LessOrEqualTo("bc"))
func (validator *ValidatorOmitNullString[T]) LessOrEqualTo(value T, template ...string) *ValidatorOmitNullString[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isValue := validator.context.Value().(omitnull.Val[T]).Get()
			return isValue && _value <= value
		},
		valgo.ErrorKeyLessOrEqualTo, value, template...)

	return validator
}

// Validate if an optional and nullable string value is empty. Return false if the length of
// the string is greater than zero, even if the string has only spaces. The
// validation only passes if the value is set and not null and empty.
//
// For checking if the string has only spaces, use the function `Blank()`
// instead.
// For example:
//
//	status := omitnull.Val[string]{}
//	status.Set("")
//	Is(v.OmitNullString(status).Empty()) // Will be true
func (validator *ValidatorOmitNullString[T]) Empty(template ...string) *ValidatorOmitNullString[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isValue := validator.context.Value().(omitnull.Val[T]).Get()
			return isValue && len(_value) == 0
		},
		valgo.ErrorKeyEmpty, validator.context.Value(), template...)

	return validator
}

// Validate if an optional and nullable string value is blank. Blank will be true if the
// length of the string is zero or if the string only has spaces. The validation
// only passes if the value is set and not null and blank.
// For example:
//
//	status := omitnull.Val[string]{}
//	status.Set("")
//	Is(v.OmitNullString(status).Blank()) // Will be true
//
//	status2 := omitnull.Val[string]{}
//	status2.Set(" ")
//	Is(v.OmitNullString(status2).Blank()) // Will be true
func (validator *ValidatorOmitNullString[T]) Blank(template ...string) *ValidatorOmitNullString[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isValue := validator.context.Value().(omitnull.Val[T]).Get()
			return isValue && isStringBlank(_value)
		},
		valgo.ErrorKeyBlank, validator.context.Value(), template...)

	return validator
}

// Validate if an optional and nullable string value passes a custom function. The validation
// only passes if the value is set and not null and the custom function returns true.
// For example:
//
//	status := omitnull.Val[string]{}
//	status.Set("")
//	Is(v.OmitNullString(status).Passing((v string) bool {
//		return v == getNewStatus()
//	})
func (validator *ValidatorOmitNullString[T]) Passing(function func(v omitnull.Val[T]) bool, template ...string) *ValidatorOmitNullString[T] {
	validator.context.AddWithValue(
		func() bool {
			return function(validator.context.Value().(omitnull.Val[T]))
		},
		valgo.ErrorKeyPassing, validator.context.Value(), template...)

	return validator
}

// Validate if an optional and nullable string is present in a string slice. The validation
// only passes if the value is set and not null and found in the provided slice.
// For example:
//
//	status := omitnull.Val[string]{}
//	status.Set("idle")
//	validStatus := []string{"idle", "paused", "stopped"}
//	Is(v.OmitNullString(status).InSlice(validStatus))
func (validator *ValidatorOmitNullString[T]) InSlice(slice []T, template ...string) *ValidatorOmitNullString[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isValue := validator.context.Value().(omitnull.Val[T]).Get()
			if !isValue {
				return false
			}
			return isStringInSlice(_value, slice)
		},
		valgo.ErrorKeyInSlice, validator.context.Value(), template...)

	return validator
}

// Validate if an optional and nullable string matches a regular expression. The validation
// only passes if the value is set and not null and matches the provided regex.
// For example:
//
//	status := omitnull.Val[string]{}
//	status.Set("pre-approved")
//	regex, _ := regexp.Compile("pre-.+")
//	Is(v.OmitNullString(status).MatchingTo(regex))
func (validator *ValidatorOmitNullString[T]) MatchingTo(regex *regexp.Regexp, template ...string) *ValidatorOmitNullString[T] {
	validator.context.AddWithParams(
		func() bool {
			_value, isValue := validator.context.Value().(omitnull.Val[T]).Get()
			return isValue && isStringMatchingTo(_value, regex)
		},
		valgo.ErrorKeyMatchingTo,
		map[string]any{"regexp": regex, "value": validator.context.Value()},
		template...)

	return validator
}

// Validate the maximum length (in bytes) of an optional and nullable string. The validation
// only passes if the value is set and not null and its byte length is less than or equal to
// the provided length.
// For example:
//
//	slug := omitnull.Val[string]{}
//	slug.Set("myname")
//	Is(v.OmitNullString(slug).MaxBytes(6))
//
// For character count, use `MaxLength` instead.
func (validator *ValidatorOmitNullString[T]) MaxBytes(length int, template ...string) *ValidatorOmitNullString[T] {
	validator.context.AddWithParams(
		func() bool {
			_value, isValue := validator.context.Value().(omitnull.Val[T]).Get()
			return isValue && isStringByteMaxLength(_value, length)
		},
		valgo.ErrorKeyMaxLength,
		map[string]any{"length": length},
		template...)

	return validator
}

// Validate the minimum length (in bytes) of an optional and nullable string. The validation
// only passes if the value is set and not null and its byte length is greater than or equal
// to the provided length.
// For example:
//
//	slug := omitnull.Val[string]{}
//	slug.Set("myname")
//	Is(v.OmitNullString(slug).MinBytes(6))
//
// For character count, use `MinLength` instead.
func (validator *ValidatorOmitNullString[T]) MinBytes(length int, template ...string) *ValidatorOmitNullString[T] {
	validator.context.AddWithParams(
		func() bool {
			_value, isValue := validator.context.Value().(omitnull.Val[T]).Get()
			return isValue && isStringByteMinLength(_value, length)
		},
		valgo.ErrorKeyMinLength,
		map[string]any{"length": length, "value": validator.context.Value()},
		template...)

	return validator
}

// Validate the length (in bytes) of an optional and nullable string. The validation only
// passes if the value is set and not null and its byte length equals the provided length.
// For example:
//
//	slug := omitnull.Val[string]{}
//	slug.Set("myname")
//	Is(v.OmitNullString(slug).ByteLength(6))
//
// For character count, use `Length` instead.
func (validator *ValidatorOmitNullString[T]) ByteLength(length int, template ...string) *ValidatorOmitNullString[T] {
	validator.context.AddWithParams(
		func() bool {
			_value, isValue := validator.context.Value().(omitnull.Val[T]).Get()
			return isValue && isStringByteLength(_value, length)
		},
		valgo.ErrorKeyLength,
		map[string]any{"length": length, "value": validator.context.Value()},
		template...)

	return validator
}

// OfByteLength validates the length (in bytes) of an optional and nullable string.
//
// Deprecated: use ByteLength instead. OfByteLength will be removed in v1.0.
func (validator *ValidatorOmitNullString[T]) OfByteLength(length int, template ...string) *ValidatorOmitNullString[T] {
	return validator.ByteLength(length, template...)
}

// Validate if the length (in bytes) of an optional and nullable string is within a range
// (inclusive). The validation only passes if the value is set and not null and its byte
// length is within the specified range.
// For example:
//
//	slug := omitnull.Val[string]{}
//	slug.Set("myname")
//	Is(v.OmitNullString(slug).ByteLengthBetween(2, 6))
//
// For character count, use `LengthBetween` instead.
func (validator *ValidatorOmitNullString[T]) ByteLengthBetween(min int, max int, template ...string) *ValidatorOmitNullString[T] {
	validator.context.AddWithParams(
		func() bool {
			_value, isValue := validator.context.Value().(omitnull.Val[T]).Get()
			return isValue && isStringByteLengthBetween(_value, min, max)
		},
		valgo.ErrorKeyLengthBetween,
		map[string]any{"min": min, "max": max, "value": validator.context.Value()},
		template...)

	return validator
}

// OfByteLengthBetween validates if the length (in bytes) of an optional and
// nullable string is within a range (inclusive).
//
// Deprecated: use ByteLengthBetween instead. OfByteLengthBetween will be removed in v1.0.
func (validator *ValidatorOmitNullString[T]) OfByteLengthBetween(min int, max int, template ...string) *ValidatorOmitNullString[T] {
	return validator.ByteLengthBetween(min, max, template...)
}

// Validate the maximum length (in runes/characters) of an optional and nullable string.
// The validation only passes if the value is set and not null and its rune length is less
// than or equal to the provided length.
// For example:
//
//	word := omitnull.Val[string]{}
//	word.Set("虎視眈々") // 4 runes, len(word) = 12 bytes
//	Is(v.OmitNullString(word).MaxLength(4))
func (validator *ValidatorOmitNullString[T]) MaxLength(length int, template ...string) *ValidatorOmitNullString[T] {
	validator.context.AddWithParams(
		func() bool {
			_value, isValue := validator.context.Value().(omitnull.Val[T]).Get()
			return isValue && isStringRuneMaxLength(_value, length)
		},
		valgo.ErrorKeyMaxLength,
		map[string]any{"length": length, "value": validator.context.Value()},
		template...)

	return validator
}

// Validate the minimum length (in runes/characters) of an optional and nullable string.
// The validation only passes if the value is set and not null and its rune length is greater
// than or equal to the provided length.
// For example:
//
//	word := omitnull.Val[string]{}
//	word.Set("虎視眈々") // 4 runes, len(word) = 12 bytes
//	Is(v.OmitNullString(word).MinLength(4))
func (validator *ValidatorOmitNullString[T]) MinLength(length int, template ...string) *ValidatorOmitNullString[T] {
	validator.context.AddWithParams(
		func() bool {
			_value, isValue := validator.context.Value().(omitnull.Val[T]).Get()
			return isValue && isStringRuneMinLength(_value, length)
		},
		valgo.ErrorKeyMinLength,
		map[string]any{"length": length, "value": validator.context.Value()},
		template...)

	return validator
}

// Validate the length (in runes/characters) of an optional and nullable string. The
// validation only passes if the value is set and not null and its rune length equals the
// provided length.
// For example:
//
//	word := omitnull.Val[string]{}
//	word.Set("虎視眈々") // 4 runes, len(word) = 12 bytes
//	Is(v.OmitNullString(word).Length(4))
func (validator *ValidatorOmitNullString[T]) Length(length int, template ...string) *ValidatorOmitNullString[T] {
	validator.context.AddWithParams(
		func() bool {
			_value, isValue := validator.context.Value().(omitnull.Val[T]).Get()
			return isValue && isStringRuneLength(_value, length)
		},
		valgo.ErrorKeyLength,
		map[string]any{"length": length, "value": validator.context.Value()},
		template...)

	return validator
}

// OfLength validates the length (in runes/characters) of an optional and
// nullable string.
//
// Deprecated: use Length instead. OfLength will be removed in v1.0.
func (validator *ValidatorOmitNullString[T]) OfLength(length int, template ...string) *ValidatorOmitNullString[T] {
	return validator.Length(length, template...)
}

// Validate if the length (in runes/characters) of an optional and nullable string is within
// a range (inclusive). The validation only passes if the value is set and not null and its
// rune length is within the specified range.
// For example:
//
//	word := omitnull.Val[string]{}
//	word.Set("虎視眈々") // 4 runes, len(word) = 12 bytes
//	Is(v.OmitNullString(word).LengthBetween(2, 4))
func (validator *ValidatorOmitNullString[T]) LengthBetween(min int, max int, template ...string) *ValidatorOmitNullString[T] {
	validator.context.AddWithParams(
		func() bool {
			_value, isValue := validator.context.Value().(omitnull.Val[T]).Get()
			return isValue && isStringRuneLengthBetween(_value, min, max)
		},
		valgo.ErrorKeyLengthBetween,
		map[string]any{"min": min, "max": max, "value": validator.context.Value()},
		template...)

	return validator
}

// OfLengthBetween validates if the length (in runes/characters) of an optional
// and nullable string is within a range (inclusive).
//
// Deprecated: use LengthBetween instead. OfLengthBetween will be removed in v1.0.
func (validator *ValidatorOmitNullString[T]) OfLengthBetween(min int, max int, template ...string) *ValidatorOmitNullString[T] {
	return validator.LengthBetween(min, max, template...)
}

// Validate if the value of an optional and nullable string is within a range (inclusive).
// The validation only passes if the value is set and not null and within the specified range.
// For example:
//
//	slug := omitnull.Val[string]{}
//	slug.Set("ab")
//	Is(v.OmitNullString(slug).Between("ab", "ac"))
func (validator *ValidatorOmitNullString[T]) Between(min T, max T, template ...string) *ValidatorOmitNullString[T] {
	validator.context.AddWithParams(
		func() bool {
			_value, isValue := validator.context.Value().(omitnull.Val[T]).Get()
			if !isValue {
				return false
			}
			return _value >= min && _value <= max
		},
		valgo.ErrorKeyBetween,
		map[string]any{"min": min, "max": max, "value": validator.context.Value()},
		template...)

	return validator
}

// Validate if an optional and nullable string value is set (not unset). The validation only passes
// if the value is set (either has a value or is null, but not unset).
// For example:
//
//	status := omitnull.Val[string]{}
//	status.Set("active")
//	Is(v.OmitNullString(status).Set())
//
//	nullStatus := omitnull.Val[string]{}
//	nullStatus.Null()
//	Is(v.OmitNullString(nullStatus).Set())
func (validator *ValidatorOmitNullString[T]) Set(template ...string) *ValidatorOmitNullString[T] {
	validator.context.AddWithValue(
		func() bool {
			return !validator.context.Value().(omitnull.Val[T]).IsUnset()
		},
		"error_key_set", validator.context.Value(), template...)

	return validator
}

// Validate if an optional and nullable string value is empty or null. The validation passes
// if the value is null or (set and not null and equal to an empty string).
//
// For example:
//
//	status := omitnull.Val[string]{}
//	status.Set("")
//	Is(v.OmitNullString(status).EmptyOrNil())
//
//	nullStatus := omitnull.Val[string]{}
//	nullStatus.Null()
//	Is(v.OmitNullString(nullStatus).EmptyOrNil())
func (validator *ValidatorOmitNullString[T]) EmptyOrNil(template ...string) *ValidatorOmitNullString[T] {
	validator.context.AddWithValue(
		func() bool {
			val := validator.context.Value().(omitnull.Val[T])
			if val.IsNull() {
				return true
			}
			_value, isValue := val.Get()
			return isValue && len(_value) == 0
		},
		valgo.ErrorKeyEmpty, validator.context.Value(), template...)

	return validator
}

// Validate if an optional and nullable string value is blank or null. The validation passes
// if the value is null or (set and not null and blank).
//
// For example:
//
//	status := omitnull.Val[string]{}
//	status.Set("")
//	Is(v.OmitNullString(status).BlankOrNil())
//
//	status2 := omitnull.Val[string]{}
//	status2.Set(" ")
//	Is(v.OmitNullString(status2).BlankOrNil())
//
//	nullStatus := omitnull.Val[string]{}
//	nullStatus.Null()
//	Is(v.OmitNullString(nullStatus).BlankOrNil())
func (validator *ValidatorOmitNullString[T]) BlankOrNil(template ...string) *ValidatorOmitNullString[T] {
	validator.context.AddWithValue(
		func() bool {
			val := validator.context.Value().(omitnull.Val[T])
			if val.IsNull() {
				return true
			}
			_value, isValue := val.Get()
			return isValue && isStringBlank(_value)
		},
		valgo.ErrorKeyBlank, validator.context.Value(), template...)

	return validator
}

// Validate if an optional and nullable string value is empty or null or unset. The validation passes
// if the value is unset or null or (set and not null and empty).
//
// For example:
//
//	status := omitnull.Val[string]{}
//	status.Set("")
//	Is(v.OmitNullString(status).EmptyOrNilOrUnset())
//
//	nullStatus := omitnull.Val[string]{}
//	nullStatus.Null()
//	Is(v.OmitNullString(nullStatus).EmptyOrNilOrUnset())
//
//	unsetStatus := omitnull.Val[string]{}
//	Is(v.OmitNullString(unsetStatus).EmptyOrNilOrUnset())
func (validator *ValidatorOmitNullString[T]) EmptyOrNilOrUnset(template ...string) *ValidatorOmitNullString[T] {
	validator.context.AddWithValue(
		func() bool {
			val := validator.context.Value().(omitnull.Val[T])
			if val.IsUnset() || val.IsNull() {
				return true
			}
			_value, isValue := val.Get()
			return isValue && len(_value) == 0
		},
		valgo.ErrorKeyEmpty, validator.context.Value(), template...)

	return validator
}

// Validate if an optional and nullable string value is blank or null or unset. The validation passes
// if the value is unset or null or (set and not null and blank).
//
// For example:
//
//	status := omitnull.Val[string]{}
//	status.Set("")
//	Is(v.OmitNullString(status).BlankOrNilOrUnset())
//
//	status2 := omitnull.Val[string]{}
//	status2.Set(" ")
//	Is(v.OmitNullString(status2).BlankOrNilOrUnset())
//
//	nullStatus := omitnull.Val[string]{}
//	nullStatus.Null()
//	Is(v.OmitNullString(nullStatus).BlankOrNilOrUnset())
//
//	unsetStatus := omitnull.Val[string]{}
//	Is(v.OmitNullString(unsetStatus).BlankOrNilOrUnset())
func (validator *ValidatorOmitNullString[T]) BlankOrNilOrUnset(template ...string) *ValidatorOmitNullString[T] {
	validator.context.AddWithValue(
		func() bool {
			val := validator.context.Value().(omitnull.Val[T])
			if val.IsUnset() || val.IsNull() {
				return true
			}
			_value, isValue := val.Get()
			return isValue && isStringBlank(_value)
		},
		valgo.ErrorKeyBlank, validator.context.Value(), template...)

	return validator
}

// Validate if an optional and nullable string value is null. The validation only passes
// if the value is null.
//
// For example:
//
//	nullStatus := omitnull.Val[string]{}
//	nullStatus.Null()
//	Is(v.OmitNullString(nullStatus).Nil())
func (validator *ValidatorOmitNullString[T]) Nil(template ...string) *ValidatorOmitNullString[T] {
	validator.context.AddWithValue(
		func() bool {
			return validator.context.Value().(omitnull.Val[T]).IsNull()
		},
		valgo.ErrorKeyNil, validator.context.Value(), template...)

	return validator
}

// Validate if an optional and nullable string value is null or unset. The validation passes
// if the value is null or unset.
//
// For example:
//
//	nullStatus := omitnull.Val[string]{}
//	nullStatus.Null()
//	Is(v.OmitNullString(nullStatus).NilOrUnset())
//
//	unsetStatus := omitnull.Val[string]{}
//	Is(v.OmitNullString(unsetStatus).NilOrUnset())
func (validator *ValidatorOmitNullString[T]) NilOrUnset(template ...string) *ValidatorOmitNullString[T] {
	validator.context.AddWithValue(
		func() bool {
			val := validator.context.Value().(omitnull.Val[T])
			return val.IsNull() || val.IsUnset()
		},
		valgo.ErrorKeyNil, validator.context.Value(), template...)

	return validator
}
