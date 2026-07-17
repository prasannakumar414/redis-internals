package core

import (
	"errors"
	"log"
	"strconv"
)

// resp is a light weight protocol used by redis for client to server communication.

func Decode(data []byte) (interface{}, error) {
	if len(data) == 0 {
		return nil, errors.New("no data to decode")
	}
	return nil, nil
}

/*
resp protocol has the following structure
+{data}\r\n               simple string
-{data}\r\n               error
:{data}\r\n               int64
${size}\r\n{data}\r\n     Bulk String can contain escape characters, can be sent over network
*{size}\r\n{data}\r\n     Array

decodes the required data type, returns the data type, next position and error.
*/
func DecodeOne(data []byte) (interface{}, int, error) {
	if len(data) == 0 {
		return nil, 0, errors.New("no data to decode")
	}
	switch data[0] {
	case '+':
		log.Println("decoding simple string")
		return decodeSimpleString(data)
	case '-':
		return decodeError(data)
	case ':':
		return decodeInt64(data)
	case '$':
		return decodeBulkString(data)
	case '*':
		return decodeArray(data)
	}
	return nil, 0, nil
}

// Reads a RESP encoded simple string from byte array
// returns the string, delta position, error
func decodeSimpleString(data []byte) (string, int, error) {
	pos := 1
	for pos < len(data)-1 && string(data[pos:pos+2]) != "\r\n" {
		pos += 1
	}
	value := string(data[1:pos])
	return value, pos + 2, nil
}

// Reads a RESP encoded error from data and returns
// the error string, the delta and error
func decodeError(data []byte) (string, int, error) {
	return decodeSimpleString(data)
}

func decodeInt64(data []byte) (int64, int, error) {
	pos := 1
	for pos < len(data)-1 && string(data[pos:pos+2]) != "\r\n" {
		pos += 1
	}
	value, err := strconv.ParseInt(string(data[1:pos]), 10, 64)
	if err != nil {
		return 0, 0, err
	}
	return value, pos + 2, nil
}

func decodeBulkString(data []byte) (string, int, error) {
	length, delta, err := decodeLength(data)
	if err != nil {
		return "", 0, err
	}
	// since first 4 characters are  $ length \r \n
	pos := delta
	stringValue := string(data[pos:(pos + int(length))])
	return stringValue, pos + int(length) + 2, nil
}

func decodeArray(data []byte) ([]interface{}, int, error) {
	length, delta, err := decodeLength(data)
	if err != nil {
		return nil, 0, err
	}
	pos := delta
	arr := make([]interface{}, length)
	for i := 0; i < length; i++ {
		value, delta, err := DecodeOne(data[pos:])
		if err != nil {
			return nil, 0, err
		}
		arr[i] = value
		pos += delta
	}
	return arr, pos, nil
}

func decodeLength(data []byte) (int, int, error) {
	pos := 1
	for pos < len(data)-1 && string(data[pos:pos+2]) != "\r\n" {
		pos += 1
	}
	value, err := strconv.ParseInt(string(data[1:pos]), 10, 64)
	if err != nil {
		return 0, 0, errors.New("invalid conversion for length")
	}
	return int(value), pos + 2, err
}
