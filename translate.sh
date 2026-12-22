#!/usr/bin/env bash
set -euo pipefail

rm -f \
  beginnings/cards/act1-born-human.json \
  beginnings/cards/act1-born-elf.json \
  beginnings/cards/act1-born-dwarf.json \
  beginnings/cards/act1-born-halfling.json \
  beginnings/cards/act1-born-gnome.json \
  beginnings/cards/act1-born-orc.json

go test -v ./...
go run ./beginnings/cmd/checkhooks -dir beginnings/cards
git status -s
