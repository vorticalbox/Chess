package plancheck

import (
	"testing"

	"github.com/corentings/chess/v3"
)

func TestNetMaterialFromPV(t *testing.T) {
	t.Parallel()
	start, err := chess.ParseFEN("r3r1k1/ppQ2ppp/5n2/3P4/6n1/2Pb3P/P2B1PP1/q4NK1 w - - 0 20")
	if err != nil {
		t.Fatal(err)
	}
	delta, err := netMaterialFromPV(start, chess.Black, []string{"h3g4"})
	if err != nil {
		t.Fatal(err)
	}
	if delta != -3 {
		t.Fatalf("black net material want -3 got %d", delta)
	}
}
