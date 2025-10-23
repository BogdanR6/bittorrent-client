package bencode

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

func TestMarshal(t *testing.T) {
	tests := []struct {
		name    string
		input   interface{}
		want    string
		wantErr bool
	}{
		{
			name:  "integer",
			input: 42,
			want:  "i42e",
		},
		{
			name:  "negative integer",
			input: -42,
			want:  "i-42e",
		},
		{
			name:  "zero",
			input: 0,
			want:  "i0e",
		},
		{
			name:  "string",
			input: "spam",
			want:  "4:spam",
		},
		{
			name:  "empty string",
			input: "",
			want:  "0:",
		},
		{
			name:  "list of integers",
			input: []int{1, 2, 3},
			want:  "li1ei2ei3ee",
		},
		{
			name:  "empty list",
			input: []int{},
			want:  "le",
		},
		{
			name: "simple struct",
			input: struct {
				Name string `bencode:"name"`
				Age  int    `bencode:"age"`
			}{
				Name: "alice",
				Age:  30,
			},
			want: "d3:agei30e4:name5:alicee", // Keys are sorted alphabetically
		},
		{
			name: "nested struct",
			input: struct {
				User struct {
					Name string `bencode:"name"`
				} `bencode:"user"`
			}{
				User: struct {
					Name string `bencode:"name"`
				}{
					Name: "bob",
				},
			},
			want: "d4:userd4:name3:bobee",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			err := Marshal(&buf, tt.input)

			if tt.wantErr {
				if err == nil {
					t.Error("Marshal() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("Marshal() unexpected error = %v", err)
			}

			got := buf.String()
			if got != tt.want {
				t.Errorf("Marshal() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestUnmarshal(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		target  interface{}
		check   func(t *testing.T, v interface{})
		wantErr bool
	}{
		{
			name:   "integer",
			input:  "i42e",
			target: new(int),
			check: func(t *testing.T, v interface{}) {
				got := *v.(*int)
				if got != 42 {
					t.Errorf("got %d, want 42", got)
				}
			},
		},
		{
			name:   "negative integer",
			input:  "i-100e",
			target: new(int),
			check: func(t *testing.T, v interface{}) {
				got := *v.(*int)
				if got != -100 {
					t.Errorf("got %d, want -100", got)
				}
			},
		},
		{
			name:   "string",
			input:  "4:spam",
			target: new(string),
			check: func(t *testing.T, v interface{}) {
				got := *v.(*string)
				if got != "spam" {
					t.Errorf("got %q, want %q", got, "spam")
				}
			},
		},
		{
			name:   "empty string",
			input:  "0:",
			target: new(string),
			check: func(t *testing.T, v interface{}) {
				got := *v.(*string)
				if got != "" {
					t.Errorf("got %q, want empty string", got)
				}
			},
		},
		{
			name:   "list",
			input:  "li1ei2ei3ee",
			target: new([]int),
			check: func(t *testing.T, v interface{}) {
				got := *v.(*[]int)
				want := []int{1, 2, 3}
				if len(got) != len(want) {
					t.Fatalf("got len %d, want len %d", len(got), len(want))
				}
				for i := range got {
					if got[i] != want[i] {
						t.Errorf("got[%d] = %d, want %d", i, got[i], want[i])
					}
				}
			},
		},
		{
			name:  "struct",
			input: "d3:agei30e4:name5:alicee",
			target: new(struct {
				Name string `bencode:"name"`
				Age  int    `bencode:"age"`
			}),
			check: func(t *testing.T, v interface{}) {
				got := v.(*struct {
					Name string `bencode:"name"`
					Age  int    `bencode:"age"`
				})
				if got.Name != "alice" {
					t.Errorf("Name = %q, want %q", got.Name, "alice")
				}
				if got.Age != 30 {
					t.Errorf("Age = %d, want %d", got.Age, 30)
				}
			},
		},
		{
			name:    "malformed integer",
			input:   "i42",
			target:  new(int),
			wantErr: true,
		},
		{
			name:    "malformed string",
			input:   "5:spam",
			target:  new(string),
			wantErr: true,
		},
		{
			name:    "invalid bencode",
			input:   "invalid",
			target:  new(string),
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := strings.NewReader(tt.input)
			err := Unmarshal(r, tt.target)

			if tt.wantErr {
				if err == nil {
					t.Error("Unmarshal() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("Unmarshal() unexpected error = %v", err)
			}

			if tt.check != nil {
				tt.check(t, tt.target)
			}
		})
	}
}

func TestMarshalUnmarshalRoundTrip(t *testing.T) {
	tests := []struct {
		name  string
		input interface{}
	}{
		{
			name:  "integer",
			input: 42,
		},
		{
			name:  "string",
			input: "hello world",
		},
		{
			name:  "list",
			input: []int{1, 2, 3, 4, 5},
		},
		{
			name: "struct",
			input: struct {
				Name  string `bencode:"name"`
				Value int    `bencode:"value"`
			}{
				Name:  "test",
				Value: 123,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Marshal
			var buf bytes.Buffer
			if err := Marshal(&buf, tt.input); err != nil {
				t.Fatalf("Marshal() error = %v", err)
			}

			// Unmarshal into same type
			result := reflect.New(reflect.TypeOf(tt.input)).Interface()
			r := bytes.NewReader(buf.Bytes())
			if err := Unmarshal(r, result); err != nil {
				t.Fatalf("Unmarshal() error = %v", err)
			}

			// Compare (basic comparison, might need deep equal for complex types)
			got := reflect.ValueOf(result).Elem().Interface()
			if !reflect.DeepEqual(got, tt.input) {
				t.Errorf("Round trip failed: got %+v, want %+v", got, tt.input)
			}
		})
	}
}

func TestUnmarshalEmptyReader(t *testing.T) {
	var s string
	r := strings.NewReader("")
	err := Unmarshal(r, &s)
	if err == nil {
		t.Error("Unmarshal() with empty reader expected error, got nil")
	}
}

// Benchmark tests
func BenchmarkMarshalInt(b *testing.B) {
	var buf bytes.Buffer
	for i := 0; i < b.N; i++ {
		buf.Reset()
		Marshal(&buf, 42)
	}
}

func BenchmarkMarshalString(b *testing.B) {
	var buf bytes.Buffer
	s := "the quick brown fox jumps over the lazy dog"
	for i := 0; i < b.N; i++ {
		buf.Reset()
		Marshal(&buf, s)
	}
}

func BenchmarkUnmarshalInt(b *testing.B) {
	input := "i42e"
	var n int
	for i := 0; i < b.N; i++ {
		r := strings.NewReader(input)
		Unmarshal(r, &n)
	}
}

func BenchmarkUnmarshalString(b *testing.B) {
	input := "4:spam"
	var s string
	for i := 0; i < b.N; i++ {
		r := strings.NewReader(input)
		Unmarshal(r, &s)
	}
}
