package structs_interfaces

import "testing"

func TestPerimeter(t *testing.T) {

	t.Run("Compute perimeter", func(t *testing.T) {
		rect := Rectangle{10.0, 10.0}
		got := rect.Perimeter()
		want := 40.0

		if got != want {
			t.Errorf("got %.2f want %.2f", got, want)
		}

	})
}

func TestArea(t *testing.T) {

	checkArea := func(t testing.TB, shape Shape, want float64) {
		t.Helper()
		got := shape.Area()
		if got != want {
			t.Errorf("%#v got %.2f want %.2f", shape, got, want)
		}
	}

	// Anonymous struct
	areaTest := []struct {
		shape Shape
		want  float64
	}{
		{Rectangle{12, 6}, 72},
		{Circle{10}, 314.1592653589793},
		{Triangle{12, 6}, 36.40},
	}

	t.Run("Compute Area Shapes", func(t *testing.T) {

		for _, test := range areaTest {
			checkArea(t, test.shape, test.want)
		}

	})

}
