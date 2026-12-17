package sfv

import (
	"fmt"
	"runtime"
	"strings"
	"testing"
	"time"
)

func BenchmarkDecodeInteger(b *testing.B) {
	v := []string{"-123456789012345"}
	for i := 0; i < b.N; i++ {
		got, err := DecodeItem(v)
		if err != nil {
			b.Error(err)
		}
		runtime.KeepAlive(got)
	}
}

func BenchmarkDecodeDecimal(b *testing.B) {
	v := []string{"-123456789012.345"}
	for i := 0; i < b.N; i++ {
		got, err := DecodeItem(v)
		if err != nil {
			b.Error(err)
		}
		runtime.KeepAlive(got)
	}
}

func BenchmarkDecodeString(b *testing.B) {
	v := []string{`"hello"`}
	for i := 0; i < b.N; i++ {
		got, err := DecodeItem(v)
		if err != nil {
			b.Error(err)
		}
		runtime.KeepAlive(got)
	}
}

func BenchmarkDecodeToken(b *testing.B) {
	v := []string{"hello"}
	for i := 0; i < b.N; i++ {
		got, err := DecodeItem(v)
		if err != nil {
			b.Error(err)
		}
		runtime.KeepAlive(got)
	}
}

func BenchmarkDecodeBinary(b *testing.B) {
	v := []string{":AQID:"}
	for i := 0; i < b.N; i++ {
		got, err := DecodeItem(v)
		if err != nil {
			b.Error(err)
		}
		runtime.KeepAlive(got)
	}
}

func BenchmarkDecodeBoolean(b *testing.B) {
	v := []string{"?1"}
	for i := 0; i < b.N; i++ {
		got, err := DecodeItem(v)
		if err != nil {
			b.Error(err)
		}
		runtime.KeepAlive(got)
	}
}

func BenchmarkDecodeDate(b *testing.B) {
	v := []string{"@1659578233"}
	for i := 0; i < b.N; i++ {
		got, err := DecodeItem(v)
		if err != nil {
			b.Error(err)
		}
		runtime.KeepAlive(got)
	}
}

func BenchmarkDecodeDisplayString(b *testing.B) {
	v := []string{`%"%e3%81%93%e3%82%93%e3%81%ab%e3%81%a1%e3%82%8f%e3%80%9co(^^)o"`}
	for i := 0; i < b.N; i++ {
		got, err := DecodeItem(v)
		if err != nil {
			b.Error(err)
		}
		runtime.KeepAlive(got)
	}
}

func BenchmarkDecodeItem(b *testing.B) {
	item := Item{
		Value: []byte("こんにちわ〜o(^^)o"),
		Parameters: []Parameter{
			{
				Key: "integer", Value: int64(1),
			},
			{
				Key: "decimal", Value: 1.234,
			},
			{
				Key: "binary", Value: []byte("こんにちわ〜o(^^)o"),
			},
			{
				Key: "token", Value: Token("hello"),
			},
			{
				Key: "string", Value: "hello world!",
			},
			{
				Key: "boolean", Value: false,
			},
			{
				Key: "date", Value: time.Unix(1659578233, 0),
			},
			{
				Key: "display-string", Value: DisplayString("こんにちわ〜o(^^)o"),
			},
		},
	}
	v, err := EncodeItem(item)
	if err != nil {
		b.Error(err)
	}
	vv := []string{v}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		got, err := DecodeItem(vv)
		if err != nil {
			b.Error(err)
		}
		runtime.KeepAlive(got)
	}
}

func BenchmarkDecodeList(b *testing.B) {
	item := Item{
		Value: []byte("こんにちわ〜o(^^)o"),
		Parameters: []Parameter{
			{
				Key: "integer", Value: int64(1),
			},
			{
				Key: "decimal", Value: 1.234,
			},
			{
				Key: "binary", Value: []byte("こんにちわ〜o(^^)o"),
			},
			{
				Key: "token", Value: Token("hello"),
			},
			{
				Key: "string", Value: "hello world!",
			},
			{
				Key: "boolean", Value: false,
			},
			{
				Key: "date", Value: time.Unix(1659578233, 0),
			},
			{
				Key: "display-string", Value: DisplayString("こんにちわ〜o(^^)o"),
			},
		},
	}
	v, err := EncodeItem(item)
	if err != nil {
		b.Error(err)
	}

	var list []string
	for i := 0; i < 1024; i++ {
		list = append(list, v)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if got, err := DecodeList(list); err != nil {
			b.Error(err)
		} else {
			runtime.KeepAlive(got)
		}
	}
}

func BenchmarkDecodeDictionary(b *testing.B) {
	item := Item{
		Value: []byte("こんにちわ〜o(^^)o"),
		Parameters: []Parameter{
			{
				Key: "integer", Value: int64(1),
			},
			{
				Key: "decimal", Value: 1.234,
			},
			{
				Key: "binary", Value: []byte("こんにちわ〜o(^^)o"),
			},
			{
				Key: "token", Value: Token("hello"),
			},
			{
				Key: "string", Value: "hello world!",
			},
			{
				Key: "boolean", Value: false,
			},
			{
				Key: "date", Value: time.Unix(1659578233, 0),
			},
			{
				Key: "display-string", Value: DisplayString("こんにちわ〜o(^^)o"),
			},
		},
	}
	var dict []string
	for i := 0; i < 1024; i++ {
		member, err := EncodeDictionary([]DictMember{
			{
				Key:  fmt.Sprintf("key%d", i),
				Item: item,
			},
		})
		if err != nil {
			b.Error(err)
		}
		dict = append(dict, member)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if got, err := DecodeDictionary(dict); err != nil {
			b.Error(err)
		} else {
			runtime.KeepAlive(got)
		}
	}
}

func TestDecodeEmptyInput(t *testing.T) {
	list, err := DecodeList(nil)
	if err != nil {
		t.Errorf("DecodeList(nil) returns error: %v", err)
	}
	if len(list) != 0 {
		t.Errorf("DecodeList(nil) = %#v, want empty", list)
	}

	dict, err := DecodeDictionary([]string{})
	if err != nil {
		t.Errorf("DecodeDictionary([]string{}) returns error: %v", err)
	}
	if len(dict) != 0 {
		t.Errorf("DecodeDictionary([]string{}) = %#v, want empty", dict)
	}
}

func TestDecodeMultipleFields(t *testing.T) {
	list, err := DecodeList([]string{"a", "b"})
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].Value != Token("a") || list[1].Value != Token("b") {
		t.Errorf("unexpected result: %#v", list)
	}
}

func TestDecodeState_skipEmptyFields(t *testing.T) {
	// a single empty field is not skipped.
	s := newDecodeState([]string{""})
	if s.line != 0 || s.endOfField {
		t.Errorf("[\"\"]: got line = %d, endOfField = %v, want line = 0, endOfField = false", s.line, s.endOfField)
	}
	if ch := s.peek(); ch != endOfInput {
		t.Errorf("[\"\"]: peek() = %q, want endOfInput", ch)
	}

	// a leading empty field is skipped, and it contributes a separator.
	s = newDecodeState([]string{"", "a"})
	if s.line != 1 || !s.endOfField {
		t.Errorf("[\"\", \"a\"]: got line = %d, endOfField = %v, want line = 1, endOfField = true", s.line, s.endOfField)
	}

	// the last empty field is not skipped.
	s = newDecodeState([]string{"a", ""})
	s.next() // skip 'a'
	s.next() // skip ','
	s.next() // skip ' '
	if s.line != 1 || s.endOfField {
		t.Errorf("[\"a\", \"\"]: got line = %d, endOfField = %v, want line = 1, endOfField = false", s.line, s.endOfField)
	}
}

func TestDecodeState_nextAtEndOfInput(t *testing.T) {
	s := newDecodeState([]string{"a"})
	s.next() // skip 'a'

	// calling next at the end of the input does nothing.
	for i := 0; i < 4; i++ {
		s.next()
		if ch := s.peek(); ch != endOfInput {
			t.Fatalf("peek() = %q, want endOfInput", ch)
		}
	}
}

func TestDecodeErrorMessage(t *testing.T) {
	_, err := DecodeItem([]string{"("})
	if err == nil || !strings.Contains(err.Error(), "unexpected character") {
		t.Errorf("want unexpected character error, got %v", err)
	}

	_, err = DecodeItem([]string{"@"})
	if err == nil || !strings.Contains(err.Error(), "unexpected the end of the input") {
		t.Errorf("want unexpected end of input error, got %v", err)
	}
}

func TestDecodeDisplayString_hexDigits(t *testing.T) {
	item, err := DecodeItem([]string{`%"%30%39%c3%a9"`})
	if err != nil {
		t.Fatal(err)
	}
	if item.Value != DisplayString("09\u00e9") {
		t.Errorf("want %q, got %#v", "09\u00e9", item.Value)
	}
}
