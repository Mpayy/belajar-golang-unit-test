package helper

import (
	"fmt"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func BenchmarkTable(b *testing.B) {
	benchmarks := []struct {
		name    string
		request string
	}{
		{
			name:    "Pai",
			request: "Pai",
		},
		{
			name:    "Aminu",
			request: "Aminu",
		},
	}
	for _, benchmark := range benchmarks {
		b.Run(benchmark.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				HelloWorld(benchmark.request)
			}
		})
	}
}

func BenchmarkSub(b *testing.B) {
	b.Run("Pai", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			HelloWorld("Pai")
		}
	})
	b.Run("Aminu", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			HelloWorld("Aminu")
		}
	})
}

func BenchmarkHelloWorld(b *testing.B) {
	for i := 0; i < b.N; i++ {
		HelloWorld("Pai")
	}
}

func BenchmarkHelloWorldAminu(b *testing.B) {
	for i := 0; i < b.N; i++ {
		HelloWorld("Aminu")
	}
}

func TestHelloWorldTable(t *testing.T) {
	tests := []struct {
		name     string
		request  string
		expected string
	}{
		{
			name:     "Pai",
			request:  "Pai",
			expected: "Hello Pai",
		},
		{
			name:     "Aminu",
			request:  "Aminu",
			expected: "Hello Aminu",
		},
		{
			name:     "Mita",
			request:  "Mita",
			expected: "Hello Mita",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := HelloWorld(test.request)
			assert.Equal(t, test.expected, result)
		})
	}
}

func TestSubTest(t *testing.T) {
	t.Run("Pai", func(t *testing.T) {
		result := HelloWorld("Pai")
		assert.Equal(t, "Hello Pai", result, "Result should be \"Hello Pai\"")
	})
	t.Run("Aminu", func(t *testing.T) {
		result := HelloWorld("Aminu")
		assert.Equal(t, "Hello Aminu", result, "Result should be \"Hello Aminu\"")
	})
}

func TestMain(m *testing.M) {
	//BEFORE
	// disini bsa di taruh apa saja yang di perlukan untuk menjalankan semua test didalam package
	// contohnya nyambungin DB, dsb.
	fmt.Println("Before Test")

	m.Run()

	// AFTER
	fmt.Println("After Test")
}

func TestSkip(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("skipping test on Windows")
	}

	result := HelloWorld("Pai")
	require.Equal(t, "Hello Pai", result, "Result should be \"Hello Pai\"")
}

func TestHelloWorldRequire(t *testing.T) {
	result := HelloWorld("Pai")
	require.Equal(t, "Hello Pai", result, "Result should be \"Hello Pai\"")
	fmt.Println("Test Hello World with Require Done")
}

func TestHelloWorldAssert(t *testing.T) {
	result := HelloWorld("Pai")
	assert.Equal(t, "Hello Pai", result, "Result should be \"Hello Pai\"")
	fmt.Println("Test Hello World with Assertion Done")
}

func TestHelloWorldPai(t *testing.T) {
	result := HelloWorld("Pai")
	if result != "Hello Pai" {
		// error
		t.Error("Result should be \"Hello Pai\"")
	}
	fmt.Println("Test Hello World Pai Done")
}

func TestHelloWorldAminu(t *testing.T) {
	result := HelloWorld("Aminu")
	if result != "Hello Aminu" {
		// error
		t.Fatal("Result should be \"Hello Aminu\"")
	}
	fmt.Println("Test Hello World Aminu Done")
}
