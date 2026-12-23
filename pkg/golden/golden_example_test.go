package golden

import "fmt"

func ExampleDeserialize() {
	doc, err := Deserialize([]byte(`
cases:
  - name: greeting
    template: "Hello, {{.name}}!"
`))
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(doc.Cases[0].Name)

	// Output:
	// greeting
}

func ExampleInterpolate() {
	out, err := Interpolate(
		"Hello, {{.name}}!",
		map[string]any{"name": "SoroVista"},
	)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(out)

	// Output:
	// Hello, SoroVista!
}
