package handlers

import (
	"encoding/json"
	"math-arif/internal/math"
	"net/http"
)

func GetMath(w http.ResponseWriter, r *http.Request) {
	mE := math.MathExpressions()

	json.NewEncoder(w).Encode(&mE)
}
