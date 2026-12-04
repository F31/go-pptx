# L3 页面截图：通过 PowerPoint/WPS COM 打开 PPTX 并逐页导出 PNG。
#
# 用法（Windows PowerShell，从 WSL 调用见 generation_matrix.sh）：
#   powershell -File ppt_export_png.ps1 -App ppt -Src <file> -OutDir <dir>
param(
  [ValidateSet('ppt', 'wpp')][string]$App,
  [string]$Src,
  [string]$OutDir
)
$ErrorActionPreference = 'Stop'
$progID = if ($App -eq 'ppt') { 'PowerPoint.Application' } else { 'Kwpp.Application' }
New-Item -ItemType Directory -Force -Path $OutDir | Out-Null
$client = $null
$pres = $null
try {
  $client = New-Object -ComObject $progID
  $pres = $client.Presentations.Open($Src)
  $width = 1280
  $height = [int][Math]::Round($width * ($pres.PageSetup.SlideHeight / $pres.PageSetup.SlideWidth))
  for ($i = 1; $i -le $pres.Slides.Count; $i++) {
    $path = Join-Path $OutDir ("slide{0}.png" -f $i)
    $pres.Slides.Item($i).Export($path, "PNG", $width, $height)
  }
  Write-Output ("EXPORT=ok SLIDES=" + $pres.Slides.Count)
} finally {
  if ($pres -ne $null) { $pres.Close() }
  if ($client -ne $null) {
    $client.Quit()
    [System.Runtime.Interopservices.Marshal]::ReleaseComObject($client) | Out-Null
  }
}
