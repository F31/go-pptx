#!/bin/bash
# v2.3 视觉写入三客户端矩阵：PowerPoint/WPS 打开+重存+截图，LibreOffice PDF/PNG。
set -u
ROOT_WIN='E:\projects\go-pptx'
OUT='.l3-output/visual'
WIN_OUT="$ROOT_WIN\\.l3-output\\visual"
PS_EXPORT="$ROOT_WIN\\scripts\\l3\\ppt_export_png.ps1"
PS='/mnt/c/Windows/System32/WindowsPowerShell/v1.0/powershell.exe'

echo "== 1) 生成 fixtures =="
go run ./scripts/gen_visual -out "$OUT" || exit 1

echo
echo "== 2) PowerPoint / WPS COM 打开 + 重存 + 截图 =="
printf '%-4s %-22s %-40s %s\n' "app" "sample" "open/resave" "screenshots"
for sample in 01-fill-line 02-background 03-image-crop-svg 04-theme-layout 05-batch-media; do
  for app in ppt wpp; do
    src="$WIN_OUT\\${sample}.pptx"
    dst="$WIN_OUT\\${sample}.${app}-resaved.pptx"
    result=$(bash scripts/l3/run_client.sh "$app" "$src" "$dst" 2>&1 | tr '\n' ' ')
    rm -rf "$OUT/screenshots/${app}/${sample}"
    mkdir -p "$OUT/screenshots/${app}/${sample}"
    exp=$("$PS" -NoProfile -ExecutionPolicy Bypass -File "$PS_EXPORT" -App "$app" -Src "$dst" -OutDir "$WIN_OUT\\screenshots\\${app}\\${sample}" 2>&1 | tr '\n' ' ')
    printf '%-4s %-22s %-40s %s\n' "$app" "$sample" "$result" "$exp"
  done
done

echo
echo "== 3) LibreOffice headless PDF + PNG 截图 =="
mkdir -p "$OUT/libreoffice" "$OUT/screenshots/libreoffice"
rm -f "$OUT"/libreoffice/*.pdf "$OUT"/screenshots/libreoffice/*.png
soffice --headless --nologo --nofirststartwizard --convert-to pdf --outdir "$OUT/libreoffice" "$OUT"/*.pptx 2>&1 | sed 's/^/  /'
for f in "$OUT"/libreoffice/*.pdf; do
  base=$(basename "$f" .pdf)
  pdftoppm -png -r 100 -singlefile "$f" "$OUT/screenshots/libreoffice/$base" >/dev/null 2>&1
done
printf 'LibreOffice PDFs: %s\n' "$(find "$OUT/libreoffice" -name '*.pdf' | wc -l)"
printf 'LibreOffice PNGs: %s\n' "$(find "$OUT/screenshots/libreoffice" -name '*.png' | wc -l)"
echo
echo "evidence: $OUT"
