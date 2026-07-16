package core

import (
	"slices"
	"testing"
)

func TestDecodeSimpleString(t *testing.T) {
	cases := map[string]string{
		"+OK\r\n":   "OK",
		"+PING\r\n": "PING",
	}
	for k, v := range cases {
		value, pos, err := decodeSimpleString([]byte(k))
		if err != nil {
			t.Errorf("error is %v", err)
		}
		if value != v {
			t.Errorf("assertion failed value is %q", value)
		}
		if pos != len(k) {
			t.Errorf("pos Assertion failed, pos is %v", pos)
		}
	}
}

func TestDecodeError(t *testing.T) {
	cases := map[string]string{
		"-error-message\r\n": "error-message",
	}
	for k, v := range cases {
		value, pos, err := decodeError([]byte(k))
		if err != nil {
			t.Errorf("error is %v", err)
		}
		if value != v {
			t.Errorf("assertion failed value is %q", value)
		}
		if pos != len(k) {
			t.Errorf("pos assertion failed, pos is %v", pos)
		}
	}
}

func TestDecodeInt64(t *testing.T) {
	cases := map[string]int64{
		":345\r\n": 345,
		":30\r\n":  30,
		":21\r\n":  21,
	}
	for k, v := range cases {
		val, pos, err := decodeInt64([]byte(k))
		if err != nil {
			t.Errorf("error is %v", err)
		}
		if val != v {
			t.Errorf("assertion failed value is %q", val)
		}
		if pos != len(k) {
			t.Errorf("pos assertion failed, pos is %v", pos)
		}
	}
}

func TestDecodeBulkString(t *testing.T) {
	cases := map[string]string{
		"$5\r\nhello\r\n": "hello",
		"$4\r\npras\r\n":  "pras",
		"$2\r\npj\r\n":    "pj",
	}
	for k, v := range cases {
		val, pos, err := decodeBulkString([]byte(k))
		if err != nil {
			t.Errorf("error is %v", err)
		}
		if val != v {
			t.Errorf("assertion failed value is %q", val)
		}
		if pos != len(k) {
			t.Errorf("pos assertion failed, pos is %v", pos)
		}
	}
}

func TestDecodeArray(t *testing.T) {
	cases := map[string][]interface{}{
		"*2\r\n$5\r\nhello\r\n:1\r\n": {"hello", int64(1)},
		"*2\r\n$4\r\npras\r\n:2\r\n":  {"pras", int64(2)},
		"*2\r\n$2\r\npj\r\n:3\r\n":    {"pj", int64(3)},
	}
	for k, v := range cases {
		val, pos, err := decodeArray([]byte(k))
		if err != nil {
			t.Errorf("error is %v", err)
		}
		if !slices.Equal(val, v) {
			t.Errorf("assertion failed value is %v but required value is %v", val, v)
		}
		if pos != len(k) {
			t.Errorf("pos assertion failed, pos is %v", pos)
		}
	}
}
