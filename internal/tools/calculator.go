package tools

import "fmt"

type Calculator struct{}

func (c Calculator) Name() string {
	return "calculator"
}

func (c Calculator) Run(
	input string,
) (string, error) {

	var a, b int

	_, err := fmt.Sscanf(
		input,
		"%d+%d",
		&a,
		&b,
	)

	if err != nil {
		return "",
			err
	}

	return fmt.Sprint(a + b), nil
}
