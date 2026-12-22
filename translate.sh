rm -rf /tmp/mttrpg /tmp/mttrpg.zip
curl -fsSL "https://drive.google.com/uc?export=download&id=1fGFD0mYkcrWm9IE187DEFhe25dEZLMXZ" -o /tmp/mttrpg.zip
python3 -m zipfile -e /tmp/mttrpg.zip /tmp/mttrpg
rm -f beginnings/cards/born_an_orc.json beginnings/cards/born_an_elf.json beginnings/cards/join_the_thieves_guild.json beginnings/cards/the_first_real_contract.json
cp -r /tmp/mttrpg/Modular-TTRPG/* .
rm -rf /tmp/mttrpg /tmp/mttrpg.zip
go test ./... && git add -A && git commit -m "Rename Beginnings cards with act prefix" && git push origin main
