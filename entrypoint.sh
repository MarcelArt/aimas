#!/bin/sh
set -e

echo "Running database migration..."
./main migrate up

echo "Starting server..."
./main
