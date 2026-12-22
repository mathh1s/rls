package wire

import (
	"math"
	"reflect"
	"testing"

	"github.com/mathh1s/rls/internal/sim"
)

// fill gives every field a distinct value, so one missing from the codec shows up.
func fill(v reflect.Value, next *int) {
	switch v.Kind() {
	case reflect.Struct:
		for i := range v.NumField() {
			fill(v.Field(i), next)
		}
	case reflect.Slice:
		for i := range v.Len() {
			fill(v.Index(i), next)
		}
	case reflect.Float64:
		*next++
		v.SetFloat(float64(*next))
	case reflect.Int:
		*next++
		v.SetInt(int64(*next))
	case reflect.Bool:
		v.SetBool(true)
	}
}

func TestSnapshotCarriesTheWholeMatch(t *testing.T) {
	match := sim.NewMatch(2)
	next := 0
	fill(reflect.ValueOf(match).Elem(), &next)
	got, err := DecodeSnapshot(EncodeSnapshot(Snapshot{Acknowledged: 7, Match: *match}))
	if err != nil {
		t.Fatal(err)
	}
	if got.Acknowledged != 7 || !reflect.DeepEqual(got.Match, *match) {
		t.Fatalf("lost in transit:\n%+v\n%+v", got.Match, *match)
	}
}

func TestHostileInputIsTamed(t *testing.T) {
	fast, err := DecodeInput(EncodeInput(Input{Input: sim.Input{Move: sim.Vec{X: 1000, Y: 0}}}))
	if err != nil || fast.Move.Len() > 1.001 {
		t.Errorf("oversized stick got through: %+v %v", fast, err)
	}
	if _, err := DecodeInput(EncodeInput(Input{Input: sim.Input{Move: sim.Vec{X: math.NaN()}}})); err == nil {
		t.Error("NaN stick got through")
	}
	if _, err := DecodeInput([]byte{byte(KindInput), 1}); err == nil {
		t.Error("cut off message got through")
	}
}
