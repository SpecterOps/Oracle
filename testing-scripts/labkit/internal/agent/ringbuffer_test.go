package agent

import (
	"bytes"
	"testing"
)

func TestRingBuffer_BasicWrite(t *testing.T) {
	rb := NewRingBuffer(10)
	rb.Write([]byte("hello"))
	if got := rb.Bytes(); !bytes.Equal(got, []byte("hello")) {
		t.Errorf("got %q, want %q", got, "hello")
	}
	if rb.Len() != 5 {
		t.Errorf("len = %d, want 5", rb.Len())
	}
}

func TestRingBuffer_Overflow(t *testing.T) {
	rb := NewRingBuffer(5)
	rb.Write([]byte("abcdefgh")) // 8 bytes into 5-byte buffer
	got := rb.Bytes()
	if !bytes.Equal(got, []byte("defgh")) {
		t.Errorf("got %q, want %q", got, "defgh")
	}
	if rb.Len() != 5 {
		t.Errorf("len = %d, want 5", rb.Len())
	}
}

func TestRingBuffer_WrapAround(t *testing.T) {
	rb := NewRingBuffer(6)
	rb.Write([]byte("abcd")) // pos=4
	rb.Write([]byte("efgh")) // wraps: "ghcdef" in buffer, should read "cdefgh"
	got := rb.Bytes()
	if !bytes.Equal(got, []byte("cdefgh")) {
		t.Errorf("got %q, want %q", got, "cdefgh")
	}
}

func TestRingBuffer_ExactFit(t *testing.T) {
	rb := NewRingBuffer(5)
	rb.Write([]byte("abcde"))
	got := rb.Bytes()
	if !bytes.Equal(got, []byte("abcde")) {
		t.Errorf("got %q, want %q", got, "abcde")
	}
}

func TestRingBuffer_Empty(t *testing.T) {
	rb := NewRingBuffer(10)
	got := rb.Bytes()
	if len(got) != 0 {
		t.Errorf("got %q, want empty", got)
	}
}

func TestRingBuffer_Reset(t *testing.T) {
	rb := NewRingBuffer(10)
	rb.Write([]byte("hello"))
	rb.Reset()
	got := rb.Bytes()
	if len(got) != 0 {
		t.Errorf("got %q after reset, want empty", got)
	}
	if rb.Len() != 0 {
		t.Errorf("len = %d after reset, want 0", rb.Len())
	}
}

func TestRingBuffer_LargerThanBuffer(t *testing.T) {
	rb := NewRingBuffer(3)
	rb.Write([]byte("abcdefghij")) // 10 bytes into 3-byte buffer
	got := rb.Bytes()
	if !bytes.Equal(got, []byte("hij")) {
		t.Errorf("got %q, want %q", got, "hij")
	}
}

func TestRingBuffer_MultipleSmallWrites(t *testing.T) {
	rb := NewRingBuffer(5)
	for i := 0; i < 10; i++ {
		rb.Write([]byte{byte('a' + i)})
	}
	// Should have last 5: "fghij"
	got := rb.Bytes()
	if !bytes.Equal(got, []byte("fghij")) {
		t.Errorf("got %q, want %q", got, "fghij")
	}
}
