# Checkout example for Everett

This repository contains a small Go app with an order-dependent bug.
Applying the discount before checkout charges 90. Applying it after
checkout leaves the charge at 100, even though the cart total is 90.

## Test the app by itself

From this repository's root, run `GOWORK=off go test ./...`. The app uses
only the Go standard library. Its test covers the discount-first order.

## Explore both orders with Everett

The [test in the harness module](harness/checkout_test.go) imports the app
and Everett's public `scenario` package. It calls the same cart methods as
the app test and checks that the charge matches the total after both actions.

The harness pins Everett v0.1.0 and imports the checkout app from this
repository. From the repository root, install the matching CLI and run the
harness.

```sh
export GOTOOLCHAIN=go1.26.12
export GOWORK=off
GOBIN="$PWD/.gosim/bin" go install github.com/jalsol/everett/cmd/everett@v0.1.0

cd harness
go test
../.gosim/bin/everett explore --test TestCheckout --format text
```

The harness passes with ordinary `go test`. Everett tries both orders and
reports `checkout -> apply-discount`, with the error `charged 100, expected 90`.
Exit code 1 means Everett confirmed the violation. The report includes an
exact replay command. Run that command from the harness directory.
