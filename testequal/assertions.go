//go:build !solution

package testequal

import (
	"bytes"
	"fmt"
	"reflect"
)

// Equal performs deep equality check between two values
func Equal(a, b any) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}

	if reflect.TypeOf(a) != reflect.TypeOf(b) {
		return false
	}

	switch x := a.(type) {
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64, bool:
		return a == b
	case struct{}:
		return false
	case map[string]string:
		return compareStringMaps(x, b)
	case []byte:
		return compareByteSlices(x, b)
	default:
		return reflect.DeepEqual(a, b)
	}
}

// compareStringMaps compares two string maps for equality
func compareStringMaps(m1 map[string]string, other any) bool {
	m2, ok := other.(map[string]string)
	if !ok || len(m1) != len(m2) || len(m1) == 0 {
		return false
	}

	for k, v1 := range m1 {
		v2, exists := m2[k]
		if !exists || v1 != v2 {
			return false
		}
	}
	return true
}

// compareByteSlices compares two byte slices for equality
func compareByteSlices(s1 []byte, other any) bool {
	s2, ok := other.([]byte)
	if !ok {
		return false
	}

	if s1 == nil || s2 == nil {
		return s1 == nil && s2 == nil
	}

	return bytes.Equal(s1, s2)
}

// AssertEqual verifies that expected and actual are equal
func AssertEqual(t T, expected, actual interface{}, msgAndArgs ...interface{}) bool {
	t.Helper()
	if Equal(expected, actual) {
		return true
	}

	msg := ""
	switch len(msgAndArgs) {
	case 0:
		// no message
	case 1:
		msg = msgAndArgs[0].(string)
	default:
		msg = fmt.Sprintf(msgAndArgs[0].(string), msgAndArgs[1:]...)
	}

	t.Errorf("\n\texpected: %v\n\tactual: %v\n\tmessage: %v", expected, actual, msg)
	return false
}

// AssertNotEqual verifies that expected and actual are not equal
func AssertNotEqual(t T, expected, actual interface{}, msgAndArgs ...interface{}) bool {
	t.Helper()
	if !Equal(expected, actual) {
		return true
	}

	msg := ""
	switch len(msgAndArgs) {
	case 0:
		// no message
	case 1:
		msg = msgAndArgs[0].(string)
	default:
		msg = fmt.Sprintf(msgAndArgs[0].(string), msgAndArgs[1:]...)
	}

	t.Errorf("\n\texpected: %v\n\tactual: %v\n\tmessage: %v", expected, actual, msg)
	return false
}

// RequireEqual verifies that expected and actual are equal and fails immediately if not
func RequireEqual(t T, expected, actual interface{}, msgAndArgs ...interface{}) {
	t.Helper()
	if Equal(expected, actual) {
		return
	}

	msg := ""
	switch len(msgAndArgs) {
	case 0:
		// no message
	case 1:
		msg = msgAndArgs[0].(string)
	default:
		msg = fmt.Sprintf(msgAndArgs[0].(string), msgAndArgs[1:]...)
	}

	t.Errorf("\n\texpected: %v\n\tactual: %v\n\tmessage: %v", expected, actual, msg)
	t.FailNow()
}

// RequireNotEqual verifies that expected and actual are not equal and fails immediately if they are
func RequireNotEqual(t T, expected, actual interface{}, msgAndArgs ...interface{}) {
	t.Helper()
	if !Equal(expected, actual) {
		return
	}

	msg := ""
	switch len(msgAndArgs) {
	case 0:
		// no message
	case 1:
		msg = msgAndArgs[0].(string)
	default:
		msg = fmt.Sprintf(msgAndArgs[0].(string), msgAndArgs[1:]...)
	}

	t.Errorf("\n\texpected: %v\n\tactual: %v\n\tmessage: %v", expected, actual, msg)
	t.FailNow()
}
