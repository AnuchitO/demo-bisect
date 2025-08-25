#!/bin/sh
# Run tests quietly and only return exit code
if ! go test -v > /dev/null 2>&1; then
  exit 1  # Test failed
else
  exit 0  # Test passed
fi