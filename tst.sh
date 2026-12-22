unzip -o Modular-TTRPG-validated.zip -d /tmp/mttrpg
cp -r /tmp/mttrpg/Modular-TTRPG/* .
rm Modular-TTRPG-validated.zip
go test ./...
git add -A
git commit -m "Update Beginnings validator, card directory, and validated starter cards"
git push origin main
