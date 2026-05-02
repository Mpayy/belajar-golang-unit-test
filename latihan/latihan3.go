package latihan

import (
	"errors"
)

/**
Soal 3 — Unit Test ⬅️ ini yang paling penting
Ambil function returnLargeValue dari latihan1.go dan function rataRata dari latihan4.go kamu sebelumnya — tulis unit testnya.
Yang harus di-cover:

Test normal case
Test edge case (slice kosong, nilai 0, satu elemen)
Minimal pakai t.Run() untuk sub-test
*/

func ReturnLargeValue(slice ...int) (int, error) {
	if len(slice) == 0 {
		return 0, errors.New("Slice tidak boleh kosong")
	} else if len(slice) == 1 {
		return slice[0], nil
	}

	result := slice[0]
	for i := 1; i < len(slice); i++ {
		if result < slice[i] {
			result = slice[i]
		}
	}
	return result, nil
}

func RataRata(siswa map[string]int) (float64, error) {
	if len(siswa) == 0 {
		return 0, errors.New("Siswa belum ada")
	}
	total := 0
	for _, value := range siswa {
		total += value
	}
	return float64(total) / float64(len(siswa)), nil
}
