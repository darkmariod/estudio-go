package ejercicios

import "testing"

func TestIsEven(t *testing.T) {
	if !isEven(4) {
		t.Errorf("isEven(4) = false, se esperaba true")
	}
	if isEven(7) {
		t.Errorf("isEven(7) = true, se esperaba false")
	}
	if !isEven(0) {
		t.Errorf("isEven(0) = false, se esperaba true")
	}
}

func TestDivMod(t *testing.T) {
	q, r := divMod(17, 5)
	if q != 3 || r != 2 {
		t.Errorf("divMod(17, 5) = (%d, %d), se esperaba (3, 2)", q, r)
	}
}

func TestSafeDivide(t *testing.T) {
	got, err := safeDivide(10, 4)
	if err != nil {
		t.Fatalf("safeDivide(10, 4) devolvió error: %v", err)
	}
	if got != 2.5 {
		t.Errorf("safeDivide(10, 4) = %v, se esperaba 2.5", got)
	}

	_, err = safeDivide(1, 0)
	if err == nil {
		t.Errorf("safeDivide(1, 0) no devolvió error")
	}
}

func TestLastDigit(t *testing.T) {
	if got := lastDigit(1234); got != 4 {
		t.Errorf("lastDigit(1234) = %d, se esperaba 4", got)
	}
	if got := lastDigit(7); got != 7 {
		t.Errorf("lastDigit(7) = %d, se esperaba 7", got)
	}
}

func TestDropLastDigit(t *testing.T) {
	if got := dropLastDigit(1234); got != 123 {
		t.Errorf("dropLastDigit(1234) = %d, se esperaba 123", got)
	}
	if got := dropLastDigit(7); got != 0 {
		t.Errorf("dropLastDigit(7) = %d, se esperaba 0", got)
	}
}
