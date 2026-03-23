package main

import (
	"fmt"
	"html/template"
	"log"
	"math"
	"net/http"
	"strconv"
)

type SolarData struct {
	Pc     float64 // МВт
	Sigma1 float64 // початкова похибка, МВт
	Sigma2 float64 // покращена похибка, МВт
	B      float64 // грн/кВт·год
}

func (s SolarData) Calculate() (before, after Result) {
	d := 0.25 // фіксований діапазон ±0.25 МВт (5%)

	delta1 := s.erfDelta(d, s.Sigma1)
	delta2 := s.erfDelta(d, s.Sigma2)

	wTotal := s.Pc * 24 // МВт·год за добу

	// BEFORE
	wGood1 := wTotal * delta1
	profitGood1 := wGood1 * s.B * 1000
	penalty1 := (wTotal - wGood1) * s.B * 1000
	net1 := profitGood1 - penalty1

	// AFTER
	wGood2 := wTotal * delta2
	profitGood2 := wGood2 * s.B * 1000
	penalty2 := (wTotal - wGood2) * s.B * 1000
	net2 := profitGood2 - penalty2

	before = Result{Delta: delta1 * 100, WGood: wGood1, ProfitGood: profitGood1 / 1000, Penalty: penalty1 / 1000, Net: net1 / 1000}
	after = Result{Delta: delta2 * 100, WGood: wGood2, ProfitGood: profitGood2 / 1000, Penalty: penalty2 / 1000, Net: net2 / 1000}
	return
}

func (s SolarData) erfDelta(d, sigma float64) float64 {
	if sigma == 0 {
		return 1.0
	}
	z := d / (sigma * math.Sqrt(2))
	return math.Erf(z)
}

type Result struct {
	Delta      float64
	WGood      float64
	ProfitGood float64
	Penalty    float64
	Net        float64
}

// === РЕНДЕР (копія з ЛР1/ЛР2) ===
func render(w http.ResponseWriter, r *http.Request, path string, logic func(*http.Request) interface{}) {
	tmpl := template.Must(template.ParseFiles(path))
	if r.Method == http.MethodPost {
		tmpl.Execute(w, logic(r))
	} else {
		tmpl.Execute(w, nil)
	}
}

func mainHandler(w http.ResponseWriter, r *http.Request) {
	render(w, r, "templates/temp.html", func(r *http.Request) interface{} {
		var s SolarData
		s.Pc, _ = strconv.ParseFloat(r.FormValue("pc"), 64)
		s.Sigma1, _ = strconv.ParseFloat(r.FormValue("sigma1"), 64)
		s.Sigma2, _ = strconv.ParseFloat(r.FormValue("sigma2"), 64)
		s.B, _ = strconv.ParseFloat(r.FormValue("b"), 64)

		before, after := s.Calculate()
		return struct {
			In     SolarData
			Before Result
			After  Result
		}{s, before, after}
	})
}

func main() {
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	http.HandleFunc("/", mainHandler)

	fmt.Println("ЛР3 запущено! Відкрий http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
