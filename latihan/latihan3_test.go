package latihan

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestReturnLargeValue(t *testing.T) {
	t.Run("TestReturnLargeValueNormal", func(t *testing.T) {
		slice := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
		result, err := ReturnLargeValue(slice...)
		assert.Nil(t, err)
		assert.Equal(t, 9, result)
		fmt.Println("Test TestReturnLargeValueNormal Done")
	})
	t.Run("TestReturnLargeValueKosong", func(t *testing.T) {
		slice := []int{}
		result, err := ReturnLargeValue(slice...)
		assert.NotNil(t, err)
		assert.Equal(t, 0, result)
		assert.Equal(t, "Slice tidak boleh kosong", err.Error())
		fmt.Println("Test TestReturnLargeValueKosong Done")
	})
	t.Run("TestReturnLargeValueNilai0", func(t *testing.T) {
		slice := []int{0}
		result, err := ReturnLargeValue(slice...)
		assert.Nil(t, err)
		assert.Equal(t, 0, result)
		fmt.Println("Test TestReturnLargeValueNilai0 Done")
	})
	t.Run("TestReturnLargeValueSatuElement", func(t *testing.T) {
		slice := []int{1}
		result, err := ReturnLargeValue(slice...)
		assert.Nil(t, err)
		assert.Equal(t, 1, result)
		fmt.Println("Test TestReturnLargeValueSatuElement Done")
	})
}

func TestRataRata(t *testing.T) {
	t.Run("TestRataRataNormal", func(t *testing.T) {
		siswa := map[string]int{
			"siswa1": 100,
			"siswa2": 100,
			"siswa3": 100,
		}
		result, err := RataRata(siswa)
		assert.Nil(t, err)
		assert.Equal(t, float64(100), result)
		fmt.Println("Test TestRataRataNormal Done")
	})
	t.Run("TestRataRataKosong", func(t *testing.T) {
		siswa := map[string]int{}
		result, err := RataRata(siswa)
		assert.NotNil(t, err)
		assert.Equal(t, float64(0), result)
		assert.Equal(t, "Siswa belum ada", err.Error())
		fmt.Println("Test TestRataRataKosong Done")
	})
	t.Run("TestRataRataSatuNilai0", func(t *testing.T) {
		siswa := map[string]int{
			"siswa1": 0,
		}
		result, err := RataRata(siswa)
		assert.Nil(t, err)
		assert.Equal(t, float64(0), result)
		fmt.Println("Test TestRataRataSatuElement Done")
	})
	t.Run("TestRataRataSatuElement", func(t *testing.T) {
		siswa := map[string]int{
			"siswa1": 100,
		}
		result, err := RataRata(siswa)
		assert.Nil(t, err)
		assert.Equal(t, float64(100), result)
		fmt.Println("Test TestRataRataSatuElement Done")
	})
}
