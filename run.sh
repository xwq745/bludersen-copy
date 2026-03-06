#!/bin/bash

GOOS=$(go env GOOS)
GOARCH=$(go env GOARCH)

./dist/$GOOS/$GOARCH/blundersen