#!/usr/bin/env bash
set -euo pipefail

rm -f \
  beginnings/cards/act3-defeated-ruler-1.json \
  beginnings/cards/act3-defeated-ruler-2.json

go test -v ./...
go run ./beginnings/cmd/checkhooks -dir beginnings/cards
git status -s

git add -A
git commit -m "translating update"
git push origin main