package maps

import "testing"

func Test07_Score(t *testing.T) {
	scores := map[string]int{"ada": 42, "zed": 0, "neg": -3}

	tests := []struct {
		name     string
		lookup   string
		wantVal  int
		wantOkay bool
	}{
		{"known with a positive score", "ada", 42, true},
		{"known with a score of zero", "zed", 0, true},
		{"known with a negative score", "neg", -3, true},
		{"unknown name", "nobody", 0, false},
		{"empty name", "", 0, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotVal, gotOkay := Score(scores, tc.lookup)
			if gotVal != tc.wantVal || gotOkay != tc.wantOkay {
				t.Errorf("Score(scores, %q) = (%d, %t), want (%d, %t)", tc.lookup, gotVal, gotOkay, tc.wantVal, tc.wantOkay)
			}
		})
	}
}

func Test07_ScoreOnNilMap(t *testing.T) {
	gotVal, gotOkay := Score(nil, "anyone")
	if gotVal != 0 || gotOkay {
		t.Errorf("Score(nil, \"anyone\") = (%d, %t), want (0, false)", gotVal, gotOkay)
	}
}
