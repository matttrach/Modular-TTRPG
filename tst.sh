URL="https://drive.google.com/file/d/12ngOw262V3CJ_AfodMKPxXFSY5FLICkh/view?usp=sharing"
ID=$(echo "$URL" | sed -n 's|.*/d/\([^/]*\).*|\1|p')
if [ -n "$ID" ]; then
  DL="https://drive.google.com/uc?export=download&id=$ID"
else
  DL="$URL"
fi

rm -rf /tmp/mttrpg /tmp/mttrpg.zip
curl -fsSL "$DL" -o /tmp/mttrpg.zip
python3 -m zipfile -e /tmp/mttrpg.zip /tmp/mttrpg
cp -r /tmp/mttrpg/Modular-TTRPG/* .
rm -rf /tmp/mttrpg /tmp/mttrpg.zip
go test ./... && git add -A && git commit -m "Update Modular-TTRPG from zip" && git push origin main
