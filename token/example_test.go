package token_test

import (
	"errors"
	"fmt"
	"log"

	"github.com/EnAccess/OpenPAYGO-go/token"
)

func Example() {
	key, err := token.ParseKey("bc41ec9530f6dac86b1a29ab82edc5fb")
	if err != nil {
		log.Fatal(err)
	}
	cfg := token.Config{Key: key, StartingCode: 516959010}

	// Server: a token adding 7 days, after the token with count 1.
	tok, err := token.Encode(cfg, 1, token.AddTime, 7)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("token:", tok.Code, "count:", tok.Count)

	// Device: check the token the user entered.
	decoded, err := token.Decode(cfg, tok.Code, 1, nil)
	switch {
	case errors.Is(err, token.ErrAlreadyUsed):
		fmt.Println("token already used")
	case err != nil:
		fmt.Println("invalid token")
	default:
		fmt.Println(decoded.Type, decoded.Value, "days, count:", decoded.Count)
	}
	// Output:
	// token: 397287017 count: 2
	// AddTime 7 days, count: 2
}
