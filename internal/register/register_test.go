package register

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestMergeNumbersRepositoriesThatJoinTogetherInTheOrderTheyWereStarted(t *testing.T) {
	r := Register{Org: "o"}
	r.Merge([]Repo{
		{ID: 3, Name: "later", Started: "2026-03-01"},
		{ID: 1, Name: "first", Started: "2018-01-30"},
		{ID: 4, Name: "same-day-b", Started: "2026-01-01"},
		{ID: 2, Name: "same-day-a", Started: "2026-01-01"},
	})
	got := names(r.Sheets)
	want := []string{"first", "same-day-a", "same-day-b", "later"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("sheets = %v, want %v", got, want)
	}
	for i, s := range r.Sheets {
		if s.Number != i+1 {
			t.Errorf("sheet %q is number %d, want %d", s.Name, s.Number, i+1)
		}
	}

	// One started earlier that joins later takes the next number all the same.
	r.Merge([]Repo{
		{ID: 3, Name: "later"}, {ID: 1, Name: "first"}, {ID: 4, Name: "same-day-b"}, {ID: 2, Name: "same-day-a"},
		{ID: 5, Name: "older", Started: "2010-01-01"},
	})
	if s := r.Sheets[len(r.Sheets)-1]; s.Name != "older" || s.Number != 5 {
		t.Errorf("last sheet = %+v, want older as 5", s)
	}
}

func TestMergeKeepsNumbersAndForAcrossARenameAndWithdrawsWhatIsGone(t *testing.T) {
	r := Register{Org: "o", Sheets: []Sheet{
		{Number: 1, ID: 10, Name: "old-name", For: "Written by hand."},
		{Number: 2, ID: 20, Name: "gone", For: "Also by hand.", Description: "From GitHub."},
	}}
	r.Merge([]Repo{
		{ID: 30, Name: "new", Started: "2026-12-01"},
		{ID: 10, Name: "new-name", Description: "From GitHub.", Lines: 7},
	})
	want := []Sheet{
		{Number: 1, ID: 10, Name: "new-name", For: "Written by hand.", Description: "From GitHub.", Lines: 7},
		{Number: 2, ID: 20, Name: "gone", Withdrawn: true},
		{Number: 3, ID: 30, Name: "new", Started: "2026-12-01"},
	}
	if !reflect.DeepEqual(r.Sheets, want) {
		t.Errorf("sheets =\n%+v\nwant\n%+v", r.Sheets, want)
	}
	if got := names(r.Current()); !reflect.DeepEqual(got, []string{"new-name", "new"}) {
		t.Errorf("current = %v", got)
	}

	// A withdrawn repository that is public again comes back under its own number.
	r.Merge([]Repo{{ID: 20, Name: "gone"}, {ID: 10, Name: "new-name"}, {ID: 30, Name: "new"}})
	if r.Sheets[1].Withdrawn || len(r.Sheets) != 3 {
		t.Errorf("after return, sheets = %+v", r.Sheets)
	}
}

func TestANewRepositoryMayTakeAWithdrawnOnesName(t *testing.T) {
	path := filepath.Join(t.TempDir(), "register.json")
	r := Register{Org: "o", Sheets: []Sheet{{Number: 1, ID: 1, Name: "foo", For: "The first foo."}}}
	r.Merge(nil)
	r.Merge([]Repo{{ID: 2, Name: "foo", Started: "2026-12-14"}})
	if err := r.Save(path); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cur := got.Current(); len(cur) != 1 || cur[0].ID != 2 || cur[0].Number != 2 {
		t.Errorf("current = %+v, want the new foo as sheet 2", cur)
	}
}

func TestSaveLoadAndMergeKeepForAsWrittenThroughTheFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "register.json")
	r := Register{Org: "o", Sheets: []Sheet{{Number: 1, ID: 1, Name: "a", For: "R&D on <tags> & such.", Lines: 3}}}
	if err := r.Save(path); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"for": "R&D on <tags> & such."`) || !strings.HasSuffix(string(data), "}\n") {
		t.Errorf("file holds:\n%s", data)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(*got, r) {
		t.Errorf("loaded %+v, want %+v", *got, r)
	}
	got.Merge([]Repo{{ID: 1, Name: "a", Description: "New on GitHub.", Lines: 4}})
	if got.Sheets[0].For != r.Sheets[0].For {
		t.Errorf("after Merge, For = %q", got.Sheets[0].For)
	}
}

func TestLoadRefusesAnUnknownField(t *testing.T) {
	path := filepath.Join(t.TempDir(), "register.json")
	data := `{"org": "o", "sheets": [{"number": 1, "id": 1, "name": "a", "worked": "2026-12-01"}]}`
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil || !strings.Contains(err.Error(), "worked") {
		t.Errorf("Load = %v, want an error naming the unknown field", err)
	}
}

func TestSaveRefusesABrokenRegister(t *testing.T) {
	path := filepath.Join(t.TempDir(), "register.json")
	for name, bad := range map[string]Register{
		"no org":            {Sheets: []Sheet{{Number: 1, ID: 1, Name: "a"}}},
		"out of order":      {Org: "o", Sheets: []Sheet{{Number: 2, ID: 1, Name: "a"}}},
		"no name":           {Org: "o", Sheets: []Sheet{{Number: 1, ID: 1}}},
		"no id":             {Org: "o", Sheets: []Sheet{{Number: 1, Name: "a"}}},
		"repeated id":       {Org: "o", Sheets: []Sheet{{Number: 1, ID: 1, Name: "a"}, {Number: 2, ID: 1, Name: "b"}}},
		"repeated name":     {Org: "o", Sheets: []Sheet{{Number: 1, ID: 1, Name: "a"}, {Number: 2, ID: 2, Name: "a"}}},
		"for of two lines":  {Org: "o", Sheets: []Sheet{{Number: 1, ID: 1, Name: "a", For: "One.\nTwo."}}},
		"for with a return": {Org: "o", Sheets: []Sheet{{Number: 1, ID: 1, Name: "a", For: "One.\r"}}},
	} {
		if err := bad.Save(path); err == nil {
			t.Errorf("%s: Save accepted %+v", name, bad)
		}
	}
}

func names(sheets []Sheet) []string {
	var out []string
	for _, s := range sheets {
		out = append(out, s.Name)
	}
	return out
}
