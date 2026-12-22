#!/usr/bin/env bash
set -euo pipefail

# Remove retired pre-v0.5 / renamed card files if still present
rm -f \
  beginnings/cards/born_an_orc.json \
  beginnings/cards/born_an_elf.json \
  beginnings/cards/join_the_thieves_guild.json \
  beginnings/cards/the_first_real_contract.json \
  beginnings/cards/act2-join-thieves-guild.json \
  beginnings/cards/act3-first-real-contract.json \
  beginnings/data/sample_hooks_draft.json \
  out.log

go test -v ./...
go run ./beginnings/cmd/checkhooks -dir beginnings/cards
git status -s
