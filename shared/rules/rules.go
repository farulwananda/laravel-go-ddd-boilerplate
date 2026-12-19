// Package rules holds the validation rules of this API with Indonesian messages. Laravel for Go writes its rule
// messages in English, so every form uses these rules and names every field with Field.
package rules

import (
	"reflect"

	"go.laravel.com/hash"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

var (
	Required  = rule.Required.Message(":Attribute wajib diisi.")
	Present   = rule.Present.Message(":Attribute wajib dikirim.")
	Email     = rule.Email.Message(":Attribute harus berupa alamat email yang valid.")
	Confirmed = rule.Confirmed.Message("Konfirmasi :attribute tidak cocok.")
	Distinct  = rule.Distinct.Message(":Attribute tidak boleh berisi data yang sama.")
	// Prohibited refuses a field that must be left out.
	Prohibited = rule.Prohibited.Message(":Attribute tidak boleh diisi.")
)

// Field names a form field in messages and answers a value of the wrong type in Indonesian.
func Field[T any](ptr *T, label string, rules ...validation.Rule) rule.FieldRules {
	return rule.Field(ptr, rules...).Label(label).Invalid(invalidMessage(reflect.TypeFor[T]()))
}

// Each applies rules to every item of a list field.
func Each(label string, rules ...validation.Rule) rule.EachRule {
	return rule.Each(rules...).Label(label)
}

// MaxLength limits text to n characters.
func MaxLength(n int) rule.Check {
	return rule.Max(n).Message(":Attribute tidak boleh lebih dari :max karakter.")
}

// MinLength requires at least n characters.
func MinLength(n int) rule.Check {
	return rule.Min(n).Message(":Attribute minimal berisi :min karakter.")
}

// Min requires a number of at least n.
func Min[T rule.Number](n T) rule.Check {
	return rule.Min(n).Message(":Attribute minimal :min.")
}

// Max allows a number of at most n.
func Max[T rule.Number](n T) rule.Check {
	return rule.Max(n).Message(":Attribute maksimal :max.")
}

// MinItems requires a list of at least n items.
func MinItems(n int) rule.Check {
	return rule.Min(n).Message(":Attribute minimal berisi :min item.")
}

// MaxItems allows a list of at most n items.
func MaxItems(n int) rule.Check {
	return rule.Max(n).Message(":Attribute tidak boleh lebih dari :max item.")
}

// In allows only the given values.
func In[T rule.Scalar](values ...T) rule.Check {
	return rule.In(values...).Message(":Attribute yang dipilih tidak tersedia.")
}

// PublicID accepts a public id (a ULID, in either case).
var PublicID = rule.ULID.Message(":Attribute tidak valid.")

// PasswordBytes keeps a password within what bcrypt can hash.
var PasswordBytes = hash.Password.Message(":Attribute tidak boleh lebih dari :max byte.")

const (
	// MessageUnique is the message of a value that is already taken.
	MessageUnique = ":Attribute sudah dipakai."
	// MessageExists is the message of a reference to a record that does not exist.
	MessageExists = ":Attribute yang dipilih tidak ditemukan."
)

func invalidMessage(t reflect.Type) string {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() == reflect.Struct && t.NumField() > 0 && t.Field(0).Name == "Value" {
		t = t.Field(0).Type
		for t.Kind() == reflect.Pointer {
			t = t.Elem()
		}
	}

	switch t.Kind() {
	case reflect.Bool:
		return ":Attribute harus dipilih ya atau tidak."
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return ":Attribute harus berupa angka bulat."
	case reflect.Float32, reflect.Float64:
		return ":Attribute harus berupa angka."
	case reflect.String:
		return ":Attribute harus berupa teks."
	default:
		return ":Attribute berisi data yang tidak sesuai."
	}
}
