package main

import "testing"

func TestExamplesPairProgramsWithTheirOutput(t *testing.T) {
	const f = "```"
	got := examples("A diagram:\n\n" + f + "text\nbox\n" + f + "\n\n" + f + "python\na\n" + f + "\n" + f + "java\nb\n" + f +
		"\n\nAll four print:\n\n" + f + "text\none\n" + f + "\n\n" + f + "cpp\nc\n" + f + "\n\nAnother diagram:\n\n" + f + "text\nbox\n" + f + "\n")
	want := []example{{"python", "a\n", "one\n", true}, {"java", "b\n", "one\n", true}, {"cpp", "c\n", "", false}}
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("program %d: got %+v, want %+v", i, got[i], want[i])
		}
	}
}
