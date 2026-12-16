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

The test uses the SDK from the Everett development checkout. From this
repository's root, set `everett` to that checkout's absolute path. A temporary
Go workspace brings together the app, the test harness, and the SDK.

```sh
export GOTOOLCHAIN=go1.26.12
everett=/path/to/everett
example=$PWD
work=$(mktemp -d)

(cd "$everett" && go build -o "$work/everett" ./cmd/everett)
(cd "$work" && go work init "$example" "$example/harness" "$everett")

cd "$example/harness"
export GOWORK="$work/go.work"
go test
"$work/everett" explore --test TestCheckout --format text --output "$work/findings"
```

The harness passes with ordinary `go test`. Everett tries both orders and
reports `checkout -> apply-discount`, with the error `charged 100, expected 90`.
Exit code 1 means Everett confirmed the violation. The report includes an
exact replay command. Run that command from the harness directory with the
same `GOWORK` value.
