#!/bin/bash
# v2.2 生成基线三客户端矩阵：
#   PowerPoint / WPS：COM 打开（超时即判修复提示）+ 重存 + 逐页 PNG 截图；
#   LibreOffice：headless 转 PDF + PNG 截图。
#
# 用法（WSL，Windows 宿主机；需 PowerPoint / WPS / LibreOffice）：
#   bash scripts/l3/generation_matrix.sh
set -u

ROOT_WIN='E:\projects\go-pptx'
OUT='.l3-output/generation'
WIN_OUT="$ROOT_WIN\\.l3-output\\generation"
PS_EXPORT="$ROOT_WIN\\scripts\\l3\\ppt_export_png.ps1"
PS='/mnt/c/Windows/System32/WindowsPowerShell/v1.0/powershell.exe'

echo "== 1) 生成 fixtures =="
go run ./scripts/gen_generation -out "$OUT" || exit 1

echo
echo "== 2) PowerPoint / WPS COM 打开 + 重存 + 截图 =="
printf '%-4s %-22s %-40s %s\n' "app" "sample" "open/resave" "screenshots"
for sample in 01-new 02-title-slide 03-title-and-content 04-two-content 05-batch 06-custom-size; do
  for app in ppt wpp; do
    src="$WIN_OUT\\${sample}.pptx"
    dst="$WIN_OUT\\${sample}.${app}-resaved.pptx"
    result=$(bash scripts/l3/run_client.sh "$app" "$src" "$dst" 2>&1 | tr '\n' ' ')
    shot="$OUT/screenshots/${app}/${sample}"
    rm -rf "$shot"
    mkdir -p "$shot"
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
