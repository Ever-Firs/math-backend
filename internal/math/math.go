package math

import (
	"math-arif/internal/models"
	"math/rand"
	"strconv"
)

func MathExpressions() models.MathExpressions {
	var mE models.MathExpressions

	n := 1 + rand.Intn(4)

	var expression string
	var result int

	if n == 1 {
		args := randomNumbers(2)
		expression = strconv.Itoa(args[0]) + " + " + strconv.Itoa(args[1]) + " = ?"
		result = args[0] + args[1]
	}

	if n == 2 {
		args := randomNumbers(2)
		expression = strconv.Itoa(args[0]) + " - " + strconv.Itoa(args[1]) + " = ?"
		result = args[0] - args[1]
	}

	if n == 3 {
		args := randomNumbers(2)
		expression = strconv.Itoa(args[0]) + " * " + strconv.Itoa(args[1]) + " = ?"
		result = args[0] * args[1]
	}

	if n == 4 {
		args := randomNumbers(3)
		expression = "(" + strconv.Itoa(args[0]) + " + " + strconv.Itoa(args[1]) + ")" + " * " + strconv.Itoa(args[2]) + " = ?"
		result = (args[0] + args[1]) * args[2]
	}

	mE = models.MathExpressions{
		Expressions: expression,
		Result:      result,
	}

	return mE
}

func randomNumbers(numbArgs int) []int {
	var arr []int

	a := 1 + rand.Intn(201)
	b := 1 + rand.Intn(100-1)
	c := 1 + rand.Intn(21)

	if numbArgs == 2 {
		arr = []int{a, b}
	}

	if numbArgs == 3 {
		arr = []int{a, b, c}
	}

	return arr
}

// A + B = C
// A - B = C
// A * B = C
// (A + B) * C = D
