package countries_test

import (
	"errors"
	"fmt"

	"github.com/coreyhaines31/go-countries/countries"
)

func ExampleResolve() {
	us, err := countries.Resolve("United States of America")
	if err != nil {
		panic(err)
	}
	fmt.Println(us.Alpha2, us.Alpha3, us.Numeric, us.Name)

	_, err = countries.Resolve("Atlantis")
	var unknown *countries.UnknownCountryError
	fmt.Println(errors.As(err, &unknown), err)
	// Output:
	// US USA 840 United States
	// true unknown country: "Atlantis"
}

func ExampleFindSubdivision() {
	qc, err := countries.FindSubdivision("Canada", "Quebec")
	if err != nil {
		panic(err)
	}
	fmt.Println(qc.Code, qc.Name)
	// Output: CA-QC Quebec
}

func ExampleSubdivisionByCode() {
	_, err := countries.SubdivisionByCode("CN-11")
	fmt.Println(err)
	// Output: unknown subdivision: "CN-11" (retired; replaced by CN-BJ)
}
