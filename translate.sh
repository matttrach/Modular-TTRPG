#!/usr/bin/env bash
set -euo pipefail

rm -f \
  beginnings/cards/act1-upbringing-laborer.json \
  beginnings/cards/act1-upbringing-artisan.json \
  beginnings/cards/act1-upbringing-merchant.json \
  beginnings/cards/act1-upbringing-noble.json \
  beginnings/cards/act1-upbringing-traveler.json \
  beginnings/cards/act1-upbringing-ward.json

go test -v ./...
go run ./beginnings/cmd/checkhooks -dir beginnings/cards
git status -s

git add -A
git commit -m "translating update"
git push origin main