package testutil

import types "github.com/aasanchez/ocpp21types"

const (
	// validInteger is the value of each integer field of a class.
	validInteger = 1
	// sampleText is the value of each string field.
	sampleText = "s"
	// sampleIdentifier is the value of each identifierString field.
	sampleIdentifier = "id1"
	// sampleDecimal is the value of each decimal field.
	sampleDecimal = "1"
	// sampleDateTime is the value of each dateTime field.
	sampleDateTime = "2026-01-02T03:04:05Z"
)

// must returns value, or panics with err. A test value is valid by design,
// so an error means a broken test, not a broken message.
func must[T any](value T, err error) T { //nolint:ireturn // T is concrete.
	if err != nil {
		panic(err)
	}

	return value
}

// Integer returns the Integer for value.
func Integer(value int) types.Integer {
	return must(types.NewInteger(value))
}

// Decimal returns a valid Decimal.
func Decimal() types.Decimal {
	return must(types.NewDecimal(sampleDecimal))
}

// DateTime returns a valid DateTime.
func DateTime() types.DateTime {
	return must(types.NewDateTime(sampleDateTime))
}

// String3 returns a valid String3.
func String3() types.String3 {
	return must(types.NewString3(sampleText))
}

// String8 returns a valid String8.
func String8() types.String8 {
	return must(types.NewString8(sampleText))
}

// String16 returns a valid String16.
func String16() types.String16 {
	return must(types.NewString16(sampleText))
}

// String20 returns a valid String20.
func String20() types.String20 {
	return must(types.NewString20(sampleText))
}

// String25 returns a valid String25.
func String25() types.String25 {
	return must(types.NewString25(sampleText))
}

// String32 returns a valid String32.
func String32() types.String32 {
	return must(types.NewString32(sampleText))
}

// String48 returns a valid String48.
func String48() types.String48 {
	return must(types.NewString48(sampleText))
}

// String50 returns a valid String50.
func String50() types.String50 {
	return must(types.NewString50(sampleText))
}

// String60 returns a valid String60.
func String60() types.String60 {
	return must(types.NewString60(sampleText))
}

// String64 returns a valid String64.
func String64() types.String64 {
	return must(types.NewString64(sampleText))
}

// String80 returns a valid String80.
func String80() types.String80 {
	return must(types.NewString80(sampleText))
}

// String88 returns a valid String88.
func String88() types.String88 {
	return must(types.NewString88(sampleText))
}

// String100 returns a valid String100.
func String100() types.String100 {
	return must(types.NewString100(sampleText))
}

// String128 returns a valid String128.
func String128() types.String128 {
	return must(types.NewString128(sampleText))
}

// String160 returns a valid String160.
func String160() types.String160 {
	return must(types.NewString160(sampleText))
}

// String200 returns a valid String200.
func String200() types.String200 {
	return must(types.NewString200(sampleText))
}

// String255 returns a valid String255.
func String255() types.String255 {
	return must(types.NewString255(sampleText))
}

// String256 returns a valid String256.
func String256() types.String256 {
	return must(types.NewString256(sampleText))
}

// String500 returns a valid String500.
func String500() types.String500 {
	return must(types.NewString500(sampleText))
}

// String512 returns a valid String512.
func String512() types.String512 {
	return must(types.NewString512(sampleText))
}

// String800 returns a valid String800.
func String800() types.String800 {
	return must(types.NewString800(sampleText))
}

// String1000 returns a valid String1000.
func String1000() types.String1000 {
	return must(types.NewString1000(sampleText))
}

// String1024 returns a valid String1024.
func String1024() types.String1024 {
	return must(types.NewString1024(sampleText))
}

// String2000 returns a valid String2000.
func String2000() types.String2000 {
	return must(types.NewString2000(sampleText))
}

// String2500 returns a valid String2500.
func String2500() types.String2500 {
	return must(types.NewString2500(sampleText))
}

// String5500 returns a valid String5500.
func String5500() types.String5500 {
	return must(types.NewString5500(sampleText))
}

// String10000 returns a valid String10000.
func String10000() types.String10000 {
	return must(types.NewString10000(sampleText))
}

// String11000 returns a valid String11000.
func String11000() types.String11000 {
	return must(types.NewString11000(sampleText))
}

// String17000 returns a valid String17000.
func String17000() types.String17000 {
	return must(types.NewString17000(sampleText))
}

// String18000 returns a valid String18000.
func String18000() types.String18000 {
	return must(types.NewString18000(sampleText))
}

// String32768 returns a valid String32768.
func String32768() types.String32768 {
	return must(types.NewString32768(sampleText))
}

// Identifier6 returns a valid IdentifierString6.
func Identifier6() types.IdentifierString6 {
	return must(types.NewIdentifierString6(sampleIdentifier))
}

// Identifier20 returns a valid IdentifierString20.
func Identifier20() types.IdentifierString20 {
	return must(types.NewIdentifierString20(sampleIdentifier))
}

// Identifier32 returns a valid IdentifierString32.
func Identifier32() types.IdentifierString32 {
	return must(types.NewIdentifierString32(sampleIdentifier))
}

// Identifier36 returns a valid IdentifierString36.
func Identifier36() types.IdentifierString36 {
	return must(types.NewIdentifierString36(sampleIdentifier))
}

// Identifier40 returns a valid IdentifierString40.
func Identifier40() types.IdentifierString40 {
	return must(types.NewIdentifierString40(sampleIdentifier))
}

// Identifier50 returns a valid IdentifierString50.
func Identifier50() types.IdentifierString50 {
	return must(types.NewIdentifierString50(sampleIdentifier))
}

// Identifier128 returns a valid IdentifierString128.
func Identifier128() types.IdentifierString128 {
	return must(types.NewIdentifierString128(sampleIdentifier))
}

// Identifier255 returns a valid IdentifierString255.
func Identifier255() types.IdentifierString255 {
	return must(types.NewIdentifierString255(sampleIdentifier))
}
