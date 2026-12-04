package main

import "math/big"

func mustRat(s string) *big.Rat {
	r, ok := new(big.Rat).SetString(s)
	if !ok {
		panic("invalid number in demo data: " + s)
	}
	return r
}
