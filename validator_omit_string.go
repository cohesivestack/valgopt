package valgopt

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/aarondl/opt/omit"
	"github.com/cohesivestack/valgo"
)

func isStringBlank[T ~string](v T) bool {
	return len(strings.TrimSpace(string(v))) == 0
}
func isStringInSlice[T ~string](v T, slice []T) bool {
	for _, _v := range slice {
		if v == _v {
			return true
		}
	}
	return false
}
func isStringMatchingTo[T ~string](v T, regex *regexp.Regexp) bool {
	return regex.MatchString(string(v))
}
func isStringByteMaxLength[T ~string](v T, length int) bool {
	return len(v) <= length
}
func isStringByteMinLength[T ~string](v T, length int) bool {
	return len(v) >= length
}
func isStringByteLength[T ~string](v T, length int) bool {
	return len(v) == length
}
func isStringByteLengthBetween[T ~string](v T, min int, max int) bool {
	return len(v) >= min && len(v) <= max
}
func isStringRuneMaxLength[T ~string](v T, length int) bool {
	return utf8.RuneCountInString(string(v)) <= length
}
func isStringRuneMinLength[T ~string](v T, length int) bool {
	return utf8.RuneCountInString(string(v)) >= length
}
func isStringRuneLength[T ~string](v T, length int) bool {
	return utf8.RuneCountInString(string(v)) == length
}
func isStringRuneLengthBetween[T ~string](v T, min int, max int) bool {
	l := utf8.RuneCountInString(string(v))
	return l >= min && l <= max
}

// The [ValidatorOmitString] provides functions for setting validation rules for
// optional string value types from the Opt library (omit.Val[T]), or a custom type
// based on a string. These validators properly handle the optional nature of
// omit.Val[T] types, only validating when a value is set.
type ValidatorOmitString[T ~string] struct {
	context *valgo.ValidatorContext
}

// Receives an optional string value (omit.Val[T]) to validate.
//
// The value can also be a custom string type such as type Status string, wrapped in omit.Val.
// The validator will only perform validation checks when the value is set.
//
// Optionally, the function can receive a name and title, in that order,
// to be displayed in the error messages. A `value_%N" pattern is used as a name in
// error messages if a name and title are not supplied; for example: value_0.
// When the name is provided but not the title, then the name is humanized to be
// used as the title as well; for example the name `phone_number` will be
// humanized as `Phone Number`
func OmitString[T ~string](value omit.Val[T], nameAndTitle ...string) *ValidatorOmitString[T] {
	return &ValidatorOmitString[T]{context: valgo.NewContext(value, nameAndTitle...)}
}

// Return the context of the validator. The context is useful to create a custom
// validator by extending this validator.
func (validator *ValidatorOmitString[T]) Context() *valgo.ValidatorContext {
	return validator.context
}

// Invert the logical value associated with the next validator function.
// For example:
//
//	// It will return false because Not() inverts the boolean value associated with the Empty() function
//	status := omit.Val[string]{}
//	status.Set("")
//	Is(v.OmitString(status).Not().Empty()).Valid()
func (validator *ValidatorOmitString[T]) Not() *ValidatorOmitString[T] {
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
//	val := omit.Val[string]{}
//	val.Set("test")
//	isValid := v.Is(v.OmitString(val).EqualTo("other").Or().EqualTo("test")).Valid()
func (validator *ValidatorOmitString[T]) Or() *ValidatorOmitString[T] {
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
//	// If val is unset, the chain succeeds and EqualTo() is not evaluated.
//	// Otherwise, val must equal "test".
//	val := omit.Val[string]{}
//	isValid := v.Is(v.OmitString(val).Unset().OrElse().EqualTo("test")).Valid()
func (validator *ValidatorOmitString[T]) OrElse() *ValidatorOmitString[T] {
	validator.context.OrElse()

	return validator
}

// Validate if an optional string value is equal to another. This function
// internally uses the golang `==` operator. The validation only passes if the
// value is set and equal to the provided value.
// For example:
//
//	status := omit.Val[string]{}
//	status.Set("running")
//	Is(v.OmitString(status).EqualTo("running"))
func (validator *ValidatorOmitString[T]) EqualTo(value T, template ...string) *ValidatorOmitString[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
			return isSet && _value == value
		},
		valgo.ErrorKeyEqualTo, value, template...)

	return validator
}

// Validate if an optional string value is greater than another. This function
// internally uses the golang `>` operator. The validation only passes if the
// value is set and greater than the provided value.
// For example:
//
//	section := omit.Val[string]{}
//	section.Set("bb")
//	Is(v.OmitString(section).GreaterThan("ba"))
func (validator *ValidatorOmitString[T]) GreaterThan(value T, template ...string) *ValidatorOmitString[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
			return isSet && _value > value
		},
		valgo.ErrorKeyGreaterThan, value, template...)

	return validator
}

// Validate if an optional string value is greater than or equal to another.
// This function internally uses the golang `>=` operator. The validation only
// passes if the value is set and greater than or equal to the provided value.
// For example:
//
//	section := omit.Val[string]{}
//	section.Set("bc")
//	Is(v.OmitString(section).GreaterOrEqualTo("bc"))
func (validator *ValidatorOmitString[T]) GreaterOrEqualTo(value T, template ...string) *ValidatorOmitString[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
			return isSet && _value >= value
		},
		valgo.ErrorKeyGreaterOrEqualTo, value, template...)

	return validator
}

// Validate if an optional string value is less than another. This function
// internally uses the golang `<` operator. The validation only passes if the
// value is set and less than the provided value.
// For example:
//
//	section := omit.Val[string]{}
//	section.Set("bb")
//	Is(v.OmitString(section).LessThan("bc"))
func (validator *ValidatorOmitString[T]) LessThan(value T, template ...string) *ValidatorOmitString[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
			return isSet && _value < value
		},
		valgo.ErrorKeyLessThan, value, template...)

	return validator
}

// Validate if an optional string value is less than or equal to another.
// This function internally uses the golang `<=` operator. The validation only
// passes if the value is set and less than or equal to the provided value.
// For example:
//
//	section := omit.Val[string]{}
//	section.Set("bc")
//	Is(v.OmitString(section).LessOrEqualTo("bc"))
func (validator *ValidatorOmitString[T]) LessOrEqualTo(value T, template ...string) *ValidatorOmitString[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
			return isSet && _value <= value
		},
		valgo.ErrorKeyLessOrEqualTo, value, template...)

	return validator
}

// Validate if an optional string value is empty. Return false if the length of
// the string is greater than zero, even if the string has only spaces. The
// validation only passes if the value is set and empty.
//
// For checking if the string has only spaces, use the function `Blank()`
// instead.
// For example:
//
//	status := omit.Val[string]{}
//	status.Set("")
//	Is(v.OmitString(status).Empty()) // Will be true
func (validator *ValidatorOmitString[T]) Empty(template ...string) *ValidatorOmitString[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
			return isSet && len(_value) == 0
		},
		valgo.ErrorKeyEmpty, validator.context.Value(), template...)

	return validator
}

// Validate if an optional string value is blank. Blank will be true if the
// length of the string is zero or if the string only has spaces. The validation
// only passes if the value is set and blank.
// For example:
//
//	status := omit.Val[string]{}
//	status.Set("")
//	Is(v.OmitString(status).Blank()) // Will be true
//
//	status2 := omit.Val[string]{}
//	status2.Set(" ")
//	Is(v.OmitString(status2).Blank()) // Will be true
func (validator *ValidatorOmitString[T]) Blank(template ...string) *ValidatorOmitString[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
			return isSet && isStringBlank(_value)
		},
		valgo.ErrorKeyBlank, validator.context.Value(), template...)

	return validator
}

// Validate if an optional string value is empty or unset. The validation passes
// if the value is unset or (set and empty).
//
// For example:
//
//	status := omit.Val[string]{}
//	status.Set("")
//	Is(v.OmitString(status).EmptyOrUnset())
//
//	unsetStatus := omit.Val[string]{}
//	Is(v.OmitString(unsetStatus).EmptyOrUnset())
func (validator *ValidatorOmitString[T]) EmptyOrUnset(template ...string) *ValidatorOmitString[T] {
	validator.context.AddWithValue(
		func() bool {
			val := validator.context.Value().(omit.Val[T])
			if val.IsUnset() {
				return true
			}
			_value, isSet := val.Get()
			return isSet && len(_value) == 0
		},
		valgo.ErrorKeyEmpty, validator.context.Value(), template...)

	return validator
}

// Validate if an optional string value is blank or unset. The validation passes
// if the value is unset or (set and blank).
//
// For example:
//
//	status := omit.Val[string]{}
//	status.Set("")
//	Is(v.OmitString(status).BlankOrUnset())
//
//	status2 := omit.Val[string]{}
//	status2.Set(" ")
//	Is(v.OmitString(status2).BlankOrUnset())
//
//	unsetStatus := omit.Val[string]{}
//	Is(v.OmitString(unsetStatus).BlankOrUnset())
func (validator *ValidatorOmitString[T]) BlankOrUnset(template ...string) *ValidatorOmitString[T] {
	validator.context.AddWithValue(
		func() bool {
			val := validator.context.Value().(omit.Val[T])
			if val.IsUnset() {
				return true
			}
			_value, isSet := val.Get()
			return isSet && isStringBlank(_value)
		},
		valgo.ErrorKeyBlank, validator.context.Value(), template...)

	return validator
}

// Validate if an optional string value passes a custom function. The validation
// only passes if the value is set and the custom function returns true.
// For example:
//
//	status := omit.Val[string]{}
//	status.Set("")
//	Is(v.OmitString(status).Passing((v string) bool {
//		return v == getNewStatus()
//	})
func (validator *ValidatorOmitString[T]) Passing(function func(v omit.Val[T]) bool, template ...string) *ValidatorOmitString[T] {
	validator.context.AddWithValue(
		func() bool {
			return function(validator.context.Value().(omit.Val[T]))
		},
		valgo.ErrorKeyPassing, validator.context.Value(), template...)

	return validator
}

// Validate if an optional string is present in a string slice. The validation
// only passes if the value is set and found in the provided slice.
// For example:
//
//	status := omit.Val[string]{}
//	status.Set("idle")
//	validStatus := []string{"idle", "paused", "stopped"}
//	Is(v.OmitString(status).InSlice(validStatus))
func (validator *ValidatorOmitString[T]) InSlice(slice []T, template ...string) *ValidatorOmitString[T] {
	validator.context.AddWithValue(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
			if !isSet {
				return false
			}
			return isStringInSlice(_value, slice)
		},
		valgo.ErrorKeyInSlice, validator.context.Value(), template...)

	return validator
}

// Validate if an optional string matches a regular expression. The validation
// only passes if the value is set and matches the provided regex.
// For example:
//
//	status := omit.Val[string]{}
//	status.Set("pre-approved")
//	regex, _ := regexp.Compile("pre-.+")
//	Is(v.OmitString(status).MatchingTo(regex))
func (validator *ValidatorOmitString[T]) MatchingTo(regex *regexp.Regexp, template ...string) *ValidatorOmitString[T] {
	validator.context.AddWithParams(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
			return isSet && isStringMatchingTo(_value, regex)
		},
		valgo.ErrorKeyMatchingTo,
		map[string]any{"regexp": regex, "value": validator.context.Value()},
		template...)

	return validator
}

// Validate the maximum length (in bytes) of an optional string. The validation
// only passes if the value is set and its byte length is less than or equal to
// the provided length.
// For example:
//
//	slug := omit.Val[string]{}
//	slug.Set("myname")
//	Is(v.OmitString(slug).MaxBytes(6))
//
// For character count, use `MaxLength` instead.
func (validator *ValidatorOmitString[T]) MaxBytes(length int, template ...string) *ValidatorOmitString[T] {
	validator.context.AddWithParams(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
			return isSet && isStringByteMaxLength(_value, length)
		},
		valgo.ErrorKeyMaxLength,
		map[string]any{"length": length},
		template...)

	return validator
}

// Validate the minimum length (in bytes) of an optional string. The validation
// only passes if the value is set and its byte length is greater than or equal
// to the provided length.
// For example:
//
//	slug := omit.Val[string]{}
//	slug.Set("myname")
//	Is(v.OmitString(slug).MinBytes(6))
//
// For character count, use `MinLength` instead.
func (validator *ValidatorOmitString[T]) MinBytes(length int, template ...string) *ValidatorOmitString[T] {
	validator.context.AddWithParams(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
			return isSet && isStringByteMinLength(_value, length)
		},
		valgo.ErrorKeyMinLength,
		map[string]any{"length": length, "value": validator.context.Value()},
		template...)

	return validator
}

// Validate the length (in bytes) of an optional string. The validation only
// passes if the value is set and its byte length equals the provided length.
// For example:
//
//	slug := omit.Val[string]{}
//	slug.Set("myname")
//	Is(v.OmitString(slug).ByteLength(6))
//
// For character count, use `Length` instead.
func (validator *ValidatorOmitString[T]) ByteLength(length int, template ...string) *ValidatorOmitString[T] {
	validator.context.AddWithParams(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
			return isSet && isStringByteLength(_value, length)
		},
		valgo.ErrorKeyLength,
		map[string]any{"length": length, "value": validator.context.Value()},
		template...)

	return validator
}

// OfByteLength validates the length (in bytes) of an optional string.
//
// Deprecated: use ByteLength instead. OfByteLength will be removed in v1.0.
func (validator *ValidatorOmitString[T]) OfByteLength(length int, template ...string) *ValidatorOmitString[T] {
	return validator.ByteLength(length, template...)
}

// Validate if the length (in bytes) of an optional string is within a range
// (inclusive). The validation only passes if the value is set and its byte
// length is within the specified range.
// For example:
//
//	slug := omit.Val[string]{}
//	slug.Set("myname")
//	Is(v.OmitString(slug).ByteLengthBetween(2, 6))
//
// For character count, use `LengthBetween` instead.
func (validator *ValidatorOmitString[T]) ByteLengthBetween(min int, max int, template ...string) *ValidatorOmitString[T] {
	validator.context.AddWithParams(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
			return isSet && isStringByteLengthBetween(_value, min, max)
		},
		valgo.ErrorKeyLengthBetween,
		map[string]any{"min": min, "max": max, "value": validator.context.Value()},
		template...)

	return validator
}

// OfByteLengthBetween validates if the length (in bytes) of an optional string
// is within a range (inclusive).
//
// Deprecated: use ByteLengthBetween instead. OfByteLengthBetween will be removed in v1.0.
func (validator *ValidatorOmitString[T]) OfByteLengthBetween(min int, max int, template ...string) *ValidatorOmitString[T] {
	return validator.ByteLengthBetween(min, max, template...)
}

// Validate the maximum length (in runes/characters) of an optional string.
// The validation only passes if the value is set and its rune length is less
// than or equal to the provided length.
// For example:
//
//	word := omit.Val[string]{}
//	word.Set("虎視眈々") // 4 runes, len(word) = 12 bytes
//	Is(v.OmitString(word).MaxLength(4))
func (validator *ValidatorOmitString[T]) MaxLength(length int, template ...string) *ValidatorOmitString[T] {
	validator.context.AddWithParams(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
			return isSet && isStringRuneMaxLength(_value, length)
		},
		valgo.ErrorKeyMaxLength,
		map[string]any{"length": length, "value": validator.context.Value()},
		template...)

	return validator
}

// Validate the minimum length (in runes/characters) of an optional string.
// The validation only passes if the value is set and its rune length is greater
// than or equal to the provided length.
// For example:
//
//	word := omit.Val[string]{}
//	word.Set("虎視眈々") // 4 runes, len(word) = 12 bytes
//	Is(v.OmitString(word).MinLength(4))
func (validator *ValidatorOmitString[T]) MinLength(length int, template ...string) *ValidatorOmitString[T] {
	validator.context.AddWithParams(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
			return isSet && isStringRuneMinLength(_value, length)
		},
		valgo.ErrorKeyMinLength,
		map[string]any{"length": length, "value": validator.context.Value()},
		template...)

	return validator
}

// Validate the length (in runes/characters) of an optional string. The
// validation only passes if the value is set and its rune length equals the
// provided length.
// For example:
//
//	word := omit.Val[string]{}
//	word.Set("虎視眈々") // 4 runes, len(word) = 12 bytes
//	Is(v.OmitString(word).Length(4))
func (validator *ValidatorOmitString[T]) Length(length int, template ...string) *ValidatorOmitString[T] {
	validator.context.AddWithParams(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
			return isSet && isStringRuneLength(_value, length)
		},
		valgo.ErrorKeyLength,
		map[string]any{"length": length, "value": validator.context.Value()},
		template...)

	return validator
}

// OfLength validates the length (in runes/characters) of an optional string.
//
// Deprecated: use Length instead. OfLength will be removed in v1.0.
func (validator *ValidatorOmitString[T]) OfLength(length int, template ...string) *ValidatorOmitString[T] {
	return validator.Length(length, template...)
}

// Validate if the length (in runes/characters) of an optional string is within
// a range (inclusive). The validation only passes if the value is set and its
// rune length is within the specified range.
// For example:
//
//	word := omit.Val[string]{}
//	word.Set("虎視眈々") // 4 runes, len(word) = 12 bytes
//	Is(v.OmitString(word).LengthBetween(2, 4))
func (validator *ValidatorOmitString[T]) LengthBetween(min int, max int, template ...string) *ValidatorOmitString[T] {
	validator.context.AddWithParams(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
			return isSet && isStringRuneLengthBetween(_value, min, max)
		},
		valgo.ErrorKeyLengthBetween,
		map[string]any{"min": min, "max": max, "value": validator.context.Value()},
		template...)

	return validator
}

// OfLengthBetween validates if the length (in runes/characters) of an optional
// string is within a range (inclusive).
//
// Deprecated: use LengthBetween instead. OfLengthBetween will be removed in v1.0.
func (validator *ValidatorOmitString[T]) OfLengthBetween(min int, max int, template ...string) *ValidatorOmitString[T] {
	return validator.LengthBetween(min, max, template...)
}

// Validate if the value of an optional string is within a range (inclusive).
// The validation only passes if the value is set and within the specified range.
// For example:
//
//	slug := omit.Val[string]{}
//	slug.Set("ab")
//	Is(v.OmitString(slug).Between("ab", "ac"))
func (validator *ValidatorOmitString[T]) Between(min T, max T, template ...string) *ValidatorOmitString[T] {
	validator.context.AddWithParams(
		func() bool {
			_value, isSet := validator.context.Value().(omit.Val[T]).Get()
			if !isSet {
				return false
			}
			return _value >= min && _value <= max
		},
		valgo.ErrorKeyBetween,
		map[string]any{"min": min, "max": max, "value": validator.context.Value()},
		template...)

	return validator
}

// Validate if an optional string value is set. The validation only passes
// if the value is set.
// For example:
//
//	status := omit.Val[string]{}
//	status.Set("active")
//	Is(v.OmitString(status).Set())
func (validator *ValidatorOmitString[T]) Set(template ...string) *ValidatorOmitString[T] {
	validator.context.AddWithValue(
		func() bool {
			return !validator.context.Value().(omit.Val[T]).IsUnset()
		},
		"error_key_set", validator.context.Value(), template...)

	return validator
}
