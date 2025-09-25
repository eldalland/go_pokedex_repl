package main
import "testing"
func TestCleanInput(t *testing.T){
	cases := []struct{
		input string
		expected []string
	}{
		{input: "  hello world ",
		expected: []string{"hello", "world"},
	},
	{
		input: "I am    tired",
		expected: []string{"i","am","tired"},
	},
}
for _, c := range cases {
	actual := cleanInput(c.input)
	for i := range(actual){
		word := actual[i]
		if word != c.expected[i]{
			t.Errorf("expected: %s \nactual: %s",c.expected[i],word)
		}
	}
}
}

func TestCommandInput(t *testing.T){

}